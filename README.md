# Create signed URLs with a limited lifetime

[![Latest version](https://img.shields.io/github/v/release/spatie/url-signer-go?style=flat-square)](https://github.com/spatie/url-signer-go/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/spatie/url-signer-go/ci.yml?branch=main&style=flat-square)](https://github.com/spatie/url-signer-go/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/spatie/url-signer-go.svg)](https://pkg.go.dev/github.com/spatie/url-signer-go)

This package can create URLs with a limited lifetime. This is done by adding an expiration date and a signature to the URL.

```go
func signedLink(key, url string) (string, error) {
    return urlsigner.Sign(key, url, 30*time.Second)
}
```

Import `github.com/spatie/url-signer-go` and `time`. The link is valid for 30 seconds. `Sign` accepts the same configuration callbacks as `New`. Keep `New` for a reusable signer and call `signer.Validate(signedURL)` to validate links. URLs signed by the PHP package can be validated in Go, and vice versa, with the [shared-link settings](docs/usage.md#url-normalization-and-shared-links).

## Support us

[<img src="https://spatie.be/github-ad-image/url-signer-go.jpg" alt="Support Spatie's open source work" width="419px" />](https://spatie.be/github-ad-click/url-signer-go)

We invest a lot of resources into creating [best in class open source packages](https://spatie.be/open-source). You can support us by [buying one of our paid products](https://spatie.be/open-source/support-us).

We highly appreciate you sending us a postcard from your hometown, mentioning which of our package(s) you are using. You'll find our address on [our contact page](https://spatie.be/about-us). We publish all received postcards on [our virtual postcard wall](https://spatie.be/open-source/postcards).

## Installation

Requires Go 1.27 or newer.

```sh
go get github.com/spatie/url-signer-go@v0.1.1
```

## Usage

A signer can sign URLs and validate signed URLs. A secret key is used to generate signatures. `New` uses HMAC-SHA256 by default.

Use `urlsigner.Sign(key, url, 30*time.Second, configure...)` for a one-call signature. A reusable signer has `Sign(url, lifetime)` and `SignUntil(url, expiration)` methods, and `Validate(url)` returns a boolean. Both construction paths support custom query parameter names, signature functions and clocks. Reusable signers also support per-call key overrides.

See the [documentation](https://spatie.be/docs/url-signer-go/v1/introduction).

## Testing

```sh
go test -race ./...
```

## Changelog

Please see [CHANGELOG](CHANGELOG.md) for more information on what has changed recently.

## Contributing

Please see [CONTRIBUTING](CONTRIBUTING.md) for details. Coding agents should read [AGENTS.md](AGENTS.md) and load the relevant skills in `.agents/skills/`.

## Security Vulnerabilities

Please review [our security policy](SECURITY.md) on how to report security vulnerabilities.

## Credits

- [Freek Van der Herten](https://github.com/freekmurze)
- [Sebastian De Deyne](https://github.com/sebastiandedeyne)
- [All Contributors](https://github.com/spatie/url-signer-go/graphs/contributors)

## License

The MIT License (MIT). Please see [License File](LICENSE.md) for more information.
