package urlsigner_test

import (
	"errors"
	"fmt"
	"math"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/spatie/url-signer-go"
)

func TestSign(t *testing.T) {
	signed, err := urlsigner.Sign("secret", "https://example.com?x=1", 1500*time.Millisecond, func(c *urlsigner.Config) {
		c.Now = func() time.Time { return time.Unix(100, 0) }
		c.ExpiresParameter = "until"
		c.SignatureParameter = "hash"
	}, func(c *urlsigner.Config) {
		c.Signature = func(raw, expiration, key string) string { return raw + ":" + expiration + ":" + key }
	})
	want := "https://example.com?x=1&until=101&hash=https%3A%2F%2Fexample.com%3Fx%3D1%3A101%3Asecret"
	if err != nil || signed != want {
		t.Fatalf("signed URL = %q, %v", signed, err)
	}
	if _, err := urlsigner.Sign("", "url", time.Second); !errors.Is(err, urlsigner.ErrInvalidSignatureKey) {
		t.Fatal(err)
	}
	if _, err := urlsigner.Sign("secret", "url", time.Second, func(c *urlsigner.Config) { c.Signature = nil }); !errors.Is(err, urlsigner.ErrInvalidConfig) {
		t.Fatal(err)
	}
	if _, err := urlsigner.Sign("secret", "url", -time.Nanosecond); !errors.Is(err, urlsigner.ErrInvalidExpiration) {
		t.Fatal(err)
	}
	signed, err = urlsigner.Sign("secret", "https://example.com", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	signer, err := urlsigner.New("secret")
	if err != nil || !signer.Validate(signed) {
		t.Fatalf("default signature = %q, %v", signed, err)
	}
}

func TestExpirationAndKeys(t *testing.T) {
	now := int64(1700000000)
	s, err := urlsigner.New("secret", func(c *urlsigner.Config) { c.Now = func() time.Time { return time.Unix(now, 0) } })
	if err != nil {
		t.Fatal(err)
	}
	signed, err := s.Sign("https://example.com?z=last&a=first", 1500*time.Millisecond)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(signed, "?z=last&a=first&expires=1700000001&signature=") {
		t.Fatal(signed)
	}
	for _, clock := range []int64{1700000000, 1700000001, 1700000002} {
		now = clock
		if got := s.Validate(signed); got != (clock <= 1700000001) {
			t.Fatalf("at %d Validate = %v", clock, got)
		}
	}
	if s.Validate(strings.Replace(signed, "example.com", "forged.com", 1)) {
		t.Fatal("forged URL accepted")
	}
	for _, lifetime := range []time.Duration{-time.Second, -time.Nanosecond} {
		if _, err := s.Sign("url", lifetime); !errors.Is(err, urlsigner.ErrInvalidExpiration) {
			t.Fatal(err)
		}
	}
	if _, err := s.SignUntil("url", time.Unix(now-1, 0)); !errors.Is(err, urlsigner.ErrInvalidExpiration) {
		t.Fatal(err)
	}
	for _, key := range []string{"custom-key", ""} {
		link, err := s.SignWithKey("https://example.com", time.Minute, key)
		if err != nil {
			t.Fatal(err)
		}
		if !s.ValidateWithKey(link, key) || s.Validate(link) || s.ValidateWithKey(link, "wrong") {
			t.Fatal("key override not honored")
		}
	}
	zero, err := s.Sign("url", 0)
	if err != nil || !s.Validate(zero) {
		t.Fatalf("zero lifetime: %s %v", zero, err)
	}
	now = math.MaxInt64
	if _, err := s.Sign("url", time.Second); !errors.Is(err, urlsigner.ErrInvalidExpiration) {
		t.Fatal(err)
	}
}

func TestConfiguration(t *testing.T) {
	if _, err := urlsigner.New(""); !errors.Is(err, urlsigner.ErrInvalidSignatureKey) {
		t.Fatal(err)
	}
	for _, names := range [][2]string{{"", "hash"}, {"same", "same"}, {"a.b", "hash"}, {"expires[]", "hash"}, {"0", "hash"}, {"expires", "with space"}, {"expires", "hash\x00"}} {
		_, err := urlsigner.New("key", func(c *urlsigner.Config) { c.ExpiresParameter, c.SignatureParameter = names[0], names[1] })
		if !errors.Is(err, urlsigner.ErrInvalidParameterNames) {
			t.Fatalf("%q: %v", names, err)
		}
	}
	for _, configure := range []func(*urlsigner.Config){func(c *urlsigner.Config) { c.Now = nil }, func(c *urlsigner.Config) { c.Signature = nil }} {
		if _, err := urlsigner.New("key", configure); !errors.Is(err, urlsigner.ErrInvalidConfig) {
			t.Fatal(err)
		}
	}
	custom := func(raw, expiration, key string) string { return "custom:" + urlsigner.SHA256(raw, expiration, key) }
	s, err := urlsigner.New("key", func(c *urlsigner.Config) {
		c.Signature = custom
		c.ExpiresParameter = "until"
		c.SignatureParameter = "hash+value"
		c.Now = func() time.Time { return time.Unix(100, 0) }
	})
	if err != nil {
		t.Fatal(err)
	}
	signed, err := s.Sign("url?signature=ordinary&expires=retained", time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(signed, "&until=101&hash%2Bvalue=custom%3A") || !s.Validate(signed) {
		t.Fatal(signed)
	}
	if s.Validate(strings.Replace(signed, "ordinary", "changed", 1)) {
		t.Fatal("ordinary query not protected")
	}
	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Go(func() {
			if !s.Validate(signed) {
				t.Error("concurrent validation failed")
			}
		})
	}
	wg.Wait()
}

func Example() {
	signer, err := urlsigner.New("mysecretkey")
	if err != nil {
		panic(err)
	}
	signed, err := signer.Sign("https://myapp.com", 30*time.Second)
	if err != nil {
		panic(err)
	}
	fmt.Println(signer.Validate(signed))
	// Output: true
}

func ExampleNew() {
	now := int64(100)
	signer, err := urlsigner.New("mysecretkey", func(config *urlsigner.Config) {
		config.ExpiresParameter = "until"
		config.SignatureParameter = "hash"
		config.Now = func() time.Time { return time.Unix(now, 0) }
	})
	if err != nil {
		panic(err)
	}
	signed, err := signer.SignUntilWithKey("https://myapp.com", time.Unix(101, 0), "custom-key")
	if err != nil {
		panic(err)
	}
	now = 101
	fmt.Println(signer.ValidateWithKey(signed, "custom-key"))
	now = 102
	fmt.Println(signer.ValidateWithKey(signed, "custom-key"))
	// Output:
	// true
	// false
}
