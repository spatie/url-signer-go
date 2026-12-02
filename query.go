package urlsigner

import (
	"math"
	"net/url"
	"strconv"
	"strings"
	"unicode"
)

// PHP parse_str and http_build_query preserve insertion order and nested arrays.
// net/url.Values sorts keys and cannot represent those overwrite rules.
type queryValue struct {
	text  string
	array *query
}

type queryEntry struct {
	name  string
	value queryValue
}

type query []queryEntry

func (q *query) put(name string, value queryValue) {
	for i := range *q {
		if (*q)[i].name == name {
			(*q)[i].value = value
			return
		}
	}
	*q = append(*q, queryEntry{name, value})
}

func (q query) scalar(name string) (string, bool) {
	for _, entry := range q {
		if entry.name == name {
			return entry.value.text, entry.value.array == nil
		}
	}
	return "", false
}

type queryIndex struct {
	name   string
	append bool
}

func (q *query) assign(path []queryIndex, value string) {
	name := path[0].name
	if path[0].append {
		var next int64
		found := false
		for _, entry := range *q {
			if n, ok := numericKey(entry.name); ok && (!found || n >= next) {
				if n == math.MaxInt64 {
					return
				}
				next, found = n+1, true
			}
		}
		name = strconv.FormatInt(next, 10)
	}
	if len(path) == 1 {
		q.put(name, queryValue{text: value})
		return
	}
	for i := range *q {
		if (*q)[i].name == name {
			if (*q)[i].value.array == nil {
				(*q)[i].value = queryValue{array: new(query)}
			}
			(*q)[i].value.array.assign(path[1:], value)
			return
		}
	}
	array := new(query)
	array.assign(path[1:], value)
	q.put(name, queryValue{array: array})
}

func (q query) encode(prefix string) string {
	var pairs []string
	for _, entry := range q {
		name := entry.name
		if prefix != "" {
			name = prefix + "[" + name + "]"
		}
		if entry.value.array != nil {
			if encoded := entry.value.array.encode(name); encoded != "" {
				pairs = append(pairs, encoded)
			}
		} else {
			// PHP's RFC 1738 encoding escapes '~' too.
			pairs = append(pairs, strings.ReplaceAll(url.QueryEscape(name)+"="+url.QueryEscape(entry.value.text), "~", "%7E"))
		}
	}
	return strings.Join(pairs, "&")
}

func numericKey(text string) (int64, bool) {
	number, err := strconv.ParseInt(text, 10, 64)
	return number, err == nil && strconv.FormatInt(number, 10) == text
}

func validParameterName(name string) bool {
	_, numeric := numericKey(name)
	return name != "" && !numeric && !strings.ContainsAny(name, ".[]") && !strings.ContainsFunc(name, func(r rune) bool {
		return unicode.IsSpace(r) || unicode.IsControl(r)
	})
}

func decode(text string) string {
	// PHP preserves malformed percent escapes instead of rejecting the query.
	var out strings.Builder
	for i := 0; i < len(text); i++ {
		if text[i] == '+' {
			out.WriteByte(' ')
		} else if text[i] == '%' && i+2 < len(text) {
			if n, err := strconv.ParseUint(text[i+1:i+3], 16, 8); err == nil {
				out.WriteByte(byte(n))
				i += 2
			} else {
				out.WriteByte(text[i])
			}
		} else {
			out.WriteByte(text[i])
		}
	}
	return out.String()
}

func queryParameters(raw string) query {
	var result query
	_, rest, _ := strings.Cut(raw, "?")
	rest, _, _ = strings.Cut(rest, "\x00")
	count := 0
	for pair := range strings.SplitSeq(rest, "&") {
		if pair == "" {
			continue
		}
		count++
		if count > 1000 {
			break
		}
		key, value, _ := strings.Cut(pair, "=")
		key, _, _ = strings.Cut(decode(key), "\x00")
		key = strings.TrimLeft(key, " ")
		root, suffix, bracket := strings.Cut(key, "[")
		if root == "" {
			continue
		}
		root = strings.NewReplacer(" ", "_", ".", "_").Replace(root)
		path := []queryIndex{{name: root}}
		if bracket {
			suffix = "[" + suffix
		}
		for strings.HasPrefix(suffix, "[") {
			if len(path) > 64 {
				path = append(path, queryIndex{})
				break
			}
			index, tail, closed := strings.Cut(suffix[1:], "]")
			if !closed {
				if len(path) == 1 {
					path[0].name = strings.NewReplacer(" ", "_", ".", "_", "[", "_").Replace(key)
				}
				break
			}
			path = append(path, queryIndex{name: index, append: index == "" || (len(index) == 1 && strings.ContainsAny(index, " \t\n\r\v\f"))})
			suffix = tail
		}
		if len(path) > 65 {
			result = result.without(root)
			continue
		}
		result.assign(path, decode(value))
	}
	return result
}

func (q query) without(names ...string) query {
	result := q[:0]
	for _, entry := range q {
		remove := false
		for _, name := range names {
			remove = remove || entry.name == name
		}
		if !remove {
			result = append(result, entry)
		}
	}
	return result
}

func baseURL(raw string) string {
	base, _, _ := strings.Cut(raw, "?")
	return base
}

func withoutParameters(raw string, names ...string) string {
	parameters := queryParameters(raw).without(names...)
	if len(parameters) == 0 {
		return baseURL(raw)
	}
	return baseURL(raw) + "?" + parameters.encode("")
}

func integer(text string) (int64, bool) {
	text = strings.Trim(text, " \t\r\n\v\f")
	digits := strings.TrimPrefix(strings.TrimPrefix(text, "+"), "-")
	if digits == "" || (len(digits) > 1 && digits[0] == '0') || strings.IndexFunc(digits, func(r rune) bool { return r < '0' || r > '9' }) >= 0 {
		return 0, false
	}
	value, err := strconv.ParseInt(text, 10, 64)
	return value, err == nil
}
