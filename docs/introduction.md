---
title: Introduction
weight: 1
---

This package can create URLs with a limited lifetime. This is done by adding an expiration date and a signature to the URL.

```go
func signedLink(key, url string) (string, error) {
    return urlsigner.Sign(key, url, 30*time.Second)
}
```

Calling `signedLink(key, "https://myapp.com")` returns a URL that looks like `https://myapp.com?expires=xxxx&signature=xxxx`. Check the returned error before sharing it.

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

Import `github.com/spatie/url-signer-go` and `time`. `Sign` accepts the same configuration callbacks as `New`. Keep the key in application configuration and keep a signer from `New` when signing or validating multiple links.

You can share signed links with applications using [spatie/url-signer](https://github.com/spatie/url-signer). See [usage](usage.md#url-normalization-and-shared-links) for URL normalization and the runtime settings needed for shared links.

Continue with [installation and setup](installation-and-setup.md).
