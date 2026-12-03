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

Import `github.com/spatie/url-signer-go` and `time`. The generated URL will be valid for 30 seconds and looks like `https://myapp.com?expires=xxxx&signature=xxxx`.

Imagine mailing this URL out to the users of your application. When a user clicks on a signed URL your application can validate it with:

```go
func validLink(key, signedURL string) (bool, error) {
    signer, err := urlsigner.New(key)
    if err != nil {
        return false, err
    }
    return signer.Validate(signedURL), nil
}
```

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

A signer can sign URLs and validate signed URLs. A secret key is used to generate signatures.

### Generating URLs

Use `urlsigner.Sign` with a `time.Duration`, as shown above. For an expiration date, create a signer with `urlsigner.New(key)` and call `SignUntil(url, expiration)` with a `time.Time`.

### Validating URLs

To validate a signed URL, simply call the `Validate` method on your signer. This will return a boolean.

## Writing custom signers

This package provides a signer that uses SHA256 to generate signatures. You can create your own signer by supplying `Config.Signature` in a callback passed to `New` or `Sign`.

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
