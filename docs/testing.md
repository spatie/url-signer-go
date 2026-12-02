---
title: Testing
weight: 90
---

Run `go test -race ./...` to execute the tests and examples. Run `go vet ./...` for static checks and `go mod tidy -diff` to check dependency metadata. Format code with `gofmt -w .`.

The normal suite checks exact URLs and validation outcomes against committed PHP-generated fixtures. It also tests custom signing functions, key overrides, query parameter names, invalid configuration, concurrent validation and expiry boundaries. Public examples execute as Go examples.

To run live differential checks, clone `spatie/url-signer`, check out commit `3cddceff31fcbffc19ee21e5abf7cbf6c196292e`, install PHP 8.3 or newer, and set `PHP_URL_SIGNER_SOURCE` to that checkout's absolute path:

```sh
PHP_URL_SIGNER_SOURCE=/path/to/url-signer go test -race -run TestPHPDifferential -v
```

The oracle calls the real PHP package for exact signing and validation before, at and after expiration. The cases include seeded combinations of query arrays, overwrites, malformed encodings, duplicate keys, parser limits, legacy MD5 and SHA256. This test is optional locally and required in CI on PHP 8.3 and 8.4. Go-only fixtures run on Linux, macOS and Windows.
