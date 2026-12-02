package urlsigner_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"os"
	"os/exec"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/spatie/url-signer-go"
)

type interopCase struct {
	URL             string   `json:"url"`
	Key             string   `json:"key"`
	OverrideKey     *string  `json:"override_key"`
	ExpiresName     string   `json:"expires_name"`
	SignatureName   string   `json:"signature_name"`
	MD5             bool     `json:"md5"`
	Now             int64    `json:"now"`
	Expiration      int64    `json:"expiration"`
	ReferenceSigned string   `json:"rust_signed"`
	Checks          []string `json:"checks"`
}

type interopResult struct {
	Signed     string `json:"signed"`
	Validation []bool `json:"validation"`
}

func evaluate(t *testing.T, c interopCase) interopResult {
	t.Helper()
	now := c.Now
	signer, err := urlsigner.New(c.Key, func(config *urlsigner.Config) {
		config.ExpiresParameter, config.SignatureParameter = c.ExpiresName, c.SignatureName
		config.Now = func() time.Time { return time.Unix(now, 0) }
		if c.MD5 {
			config.Signature = urlsigner.MD5
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	key := c.Key
	if c.OverrideKey != nil {
		key = *c.OverrideKey
	}
	signed, err := signer.SignUntilWithKey(c.URL, time.Unix(c.Expiration, 0), key)
	if err != nil {
		t.Fatal(err)
	}
	result := interopResult{Signed: signed}
	for _, now = range []int64{c.Expiration - 1, c.Expiration, c.Expiration + 1} {
		for _, raw := range append([]string{signed, c.ReferenceSigned}, c.Checks...) {
			result.Validation = append(result.Validation, signer.ValidateWithKey(raw, key))
		}
	}
	return result
}

func fixtureCases(t *testing.T) ([]interopCase, []interopResult) {
	t.Helper()
	data, err := os.ReadFile("testdata/php-fixtures.json")
	if err != nil {
		t.Fatal(err)
	}
	var parts [2]json.RawMessage
	if err := json.Unmarshal(data, &parts); err != nil {
		t.Fatal(err)
	}
	var cases []interopCase
	var expected []interopResult
	if err := json.Unmarshal(parts[0], &cases); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(parts[1], &expected); err != nil {
		t.Fatal(err)
	}
	return cases, expected
}

func compareInterop(t *testing.T, cases []interopCase, expected []interopResult) {
	t.Helper()
	if len(cases) != len(expected) {
		t.Fatal("oracle result count differs")
	}
	validations := 0
	for i, c := range cases {
		actual := evaluate(t, c)
		if !reflect.DeepEqual(actual, expected[i]) {
			t.Fatalf("case %d URL %q\ngot  %#v\nwant %#v", i, c.URL, actual, expected[i])
		}
		validations += len(actual.Validation)
	}
	t.Logf("%d exact signed URLs and %d validation outcomes matched PHP", len(cases), validations)
}

func TestPHPFixtures(t *testing.T) {
	cases, expected := fixtureCases(t)
	compareInterop(t, cases, expected)
}

func TestPHPDifferential(t *testing.T) {
	if os.Getenv("PHP_URL_SIGNER_SOURCE") == "" {
		t.Skip("set PHP_URL_SIGNER_SOURCE to run against the pinned PHP package")
	}
	cases, _ := fixtureCases(t)
	atoms := []string{"a", "b", "a.b", "a+b", "a[]", "a[0]", "a[-3]", "a[02]", "a[b]", "a[b][]", "a[b][c]", "a[", "a[b][", "0", "17", "-1", "01", "%FF", "a%00b"}
	values := []string{"", "plain", "a+b", "%20%2B", "%FF%00", "#frag", "x=y", "~*.", "é"}
	random := rand.New(rand.NewPCG(1729, 42))
	for i := 0; i < 2000; i++ {
		var pairs []string
		for j := 0; j < 8; j++ {
			pairs = append(pairs, atoms[random.IntN(len(atoms))]+"="+values[random.IntN(len(values))])
		}
		c := interopCase{URL: "relative/path?" + strings.Join(pairs, "&"), Key: "random_monkey", ExpiresName: "expires", SignatureName: "signature", MD5: i%2 == 0, Now: 1700000000, Expiration: 4000000000}
		if i%3 != 0 {
			key := ""
			if i%3 == 1 {
				key = "custom-key"
			}
			c.OverrideKey = &key
		}
		c.ReferenceSigned = evaluate(t, c).Signed
		for _, suffix := range []string{"expires=1e10", "expires[]=4000000000", "signature[]=bad", "signature=bad", "tampered=true"} {
			c.Checks = append(c.Checks, c.ReferenceSigned+"&"+suffix)
		}
		cases = append(cases, c)
	}
	for _, count := range []int{63, 64, 65, 998, 999, 1000, 1001} {
		c := interopCase{Key: "key", ExpiresName: "expires", SignatureName: "signature", Now: 1700000000, Expiration: 4000000000, Checks: []string{}}
		if count < 100 {
			c.URL = "https://example.com?a=old&a" + strings.Repeat("[b]", count) + "=value&b=retained"
		} else {
			var pairs []string
			for j := 0; j < count; j++ {
				pairs = append(pairs, fmt.Sprintf("q%d=v", j))
			}
			c.URL = "https://example.com?" + strings.Join(pairs, "&")
		}
		c.ReferenceSigned = evaluate(t, c).Signed
		cases = append(cases, c)
	}
	input, err := json.Marshal(cases)
	if err != nil {
		t.Fatal(err)
	}
	command := exec.Command("php", "-d", "arg_separator.input=&", "-d", "arg_separator.output=&", "-d", "max_input_vars=1000", "-d", "max_input_nesting_level=64", "testdata/oracle.php")
	command.Stdin = bytes.NewReader(input)
	command.Stderr = os.Stderr
	output, err := command.Output()
	if err != nil {
		t.Fatal(err)
	}
	var expected []interopResult
	if err := json.Unmarshal(output, &expected); err != nil {
		t.Fatal(err)
	}
	compareInterop(t, cases, expected)
}
