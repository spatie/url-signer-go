// Package urlsigner creates and validates expiring URLs compatible with Spatie's PHP URL Signer.
package urlsigner

import (
	"crypto/hmac"
	"crypto/md5"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"math"
	"strconv"
	"time"
)

var (
	ErrInvalidSignatureKey   = errors.New("urlsigner: the default signature key must not be empty")
	ErrInvalidExpiration     = errors.New("urlsigner: expiration is in the past or overflows a Unix timestamp")
	ErrInvalidParameterNames = errors.New("urlsigner: signing parameter names must be distinct, nonempty and unchanged by PHP query parsing")
	ErrInvalidConfig         = errors.New("urlsigner: signature function and clock must not be nil")
)

// SignatureFunc signs the normalized URL and original expiration text with key.
// The returned text is stored in the URL and compared in constant time.
type SignatureFunc func(url, expiration, key string) string

// SHA256 returns the recommended hex HMAC-SHA256 signature.
func SHA256(url, expiration, key string) string {
	mac := hmac.New(sha256.New, []byte(key))
	mac.Write([]byte(url + "::" + expiration))
	return hex.EncodeToString(mac.Sum(nil))
}

// MD5 implements PHP's legacy MD5 concatenation, not HMAC-MD5.
// Deprecated: use SHA256 for new links.
func MD5(url, expiration, key string) string {
	digest := md5.Sum([]byte(url + "::" + expiration + "::" + key))
	return hex.EncodeToString(digest[:])
}

// Config exposes the PHP signer's customization points. New supplies defaults
// before applying callbacks. A custom Signature and Now must be concurrency-safe
// when the signer is shared between goroutines.
type Config struct {
	ExpiresParameter   string
	SignatureParameter string
	Signature          SignatureFunc
	Now                func() time.Time
}

// Signer holds immutable configuration. Construct it with New.
type Signer struct {
	key    string
	config Config
}

// New creates a SHA256 signer using expires, signature and the system clock.
// Callbacks can customize the signature function, query names and clock.
func New(key string, configure ...func(*Config)) (*Signer, error) {
	if key == "" {
		return nil, ErrInvalidSignatureKey
	}
	config := Config{"expires", "signature", SHA256, time.Now}
	for _, configure := range configure {
		configure(&config)
	}
	if config.ExpiresParameter == config.SignatureParameter || !validParameterName(config.ExpiresParameter) || !validParameterName(config.SignatureParameter) {
		return nil, ErrInvalidParameterNames
	}
	if config.Signature == nil || config.Now == nil {
		return nil, ErrInvalidConfig
	}
	return &Signer{key: key, config: config}, nil
}

// Sign configures a signer and signs a URL for lifetime.
// Use New to reuse a signer for signing and validation.
func Sign(key, url string, lifetime time.Duration, configure ...func(*Config)) (string, error) {
	signer, err := New(key, configure...)
	if err != nil {
		return "", err
	}
	return signer.Sign(url, lifetime)
}

// Sign signs a URL for lifetime. Durations are truncated to whole seconds.
// Zero is allowed. Negative durations return ErrInvalidExpiration.
func (s *Signer) Sign(url string, lifetime time.Duration) (string, error) {
	return s.SignWithKey(url, lifetime, s.key)
}

// SignWithKey signs with a per-call key override, which may be empty as in PHP.
func (s *Signer) SignWithKey(url string, lifetime time.Duration, key string) (string, error) {
	now := s.config.Now().Unix()
	seconds := int64(lifetime / time.Second)
	if lifetime < 0 || now > math.MaxInt64-seconds {
		return "", ErrInvalidExpiration
	}
	return s.sign(url, now+seconds, key), nil
}

// SignUntil signs a URL until an absolute time, at Unix-second precision.
func (s *Signer) SignUntil(url string, expiration time.Time) (string, error) {
	return s.SignUntilWithKey(url, expiration, s.key)
}

// SignUntilWithKey signs until expiration with a per-call key override.
func (s *Signer) SignUntilWithKey(url string, expiration time.Time, key string) (string, error) {
	if expiration.Unix() < s.config.Now().Unix() {
		return "", ErrInvalidExpiration
	}
	return s.sign(url, expiration.Unix(), key), nil
}

func (s *Signer) sign(url string, timestamp int64, key string) string {
	intended := withoutParameters(url, s.config.ExpiresParameter, s.config.SignatureParameter)
	expiration := strconv.FormatInt(timestamp, 10)
	signature := s.config.Signature(intended, expiration, key)
	parameters := queryParameters(intended)
	parameters.put(s.config.ExpiresParameter, queryValue{text: expiration})
	parameters.put(s.config.SignatureParameter, queryValue{text: signature})
	// PHP array_merge renumbers integer keys at the top level only.
	next := 0
	for i := range parameters {
		if _, ok := numericKey(parameters[i].name); ok {
			parameters[i].name = strconv.Itoa(next)
			next++
		}
	}
	return baseURL(intended) + "?" + parameters.encode("")
}

// Validate checks signature and expiration. A link remains valid at its expiry
// second. Missing, malformed and array-valued signing parameters return false.
func (s *Signer) Validate(url string) bool {
	return s.ValidateWithKey(url, s.key)
}

// ValidateWithKey validates using a per-call key override.
func (s *Signer) ValidateWithKey(url, key string) bool {
	parameters := queryParameters(url)
	expiration, ok := parameters.scalar(s.config.ExpiresParameter)
	if !ok {
		return false
	}
	provided, ok := parameters.scalar(s.config.SignatureParameter)
	if !ok {
		return false
	}
	timestamp, ok := integer(expiration)
	if !ok || timestamp < s.config.Now().Unix() {
		return false
	}
	intended := withoutParameters(url, s.config.ExpiresParameter, s.config.SignatureParameter)
	valid := s.config.Signature(intended, expiration, key)
	return hmac.Equal([]byte(valid), []byte(provided))
}
