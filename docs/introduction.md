---
title: Introduction
weight: 1
---

This package can create URLs with a limited lifetime. This is done by adding an expiration date and a signature to the URL.

```go
signer, err := urlsigner.New("randomkey")
if err != nil {
    return err
}

signedURL, err := signer.Sign("https://myapp.com", 30*time.Second)
if err != nil {
    return err
}
```

This will output a URL that looks like `https://myapp.com?expires=xxxx&signature=xxxx`.

Imagine mailing this URL out to the users of your application. When a user clicks on a signed URL your application can validate it with:

```go
// Returns true if valid, false if not.
valid := signer.Validate(signedURL)
```

Examples use the `urlsigner` and standard-library `time` imports inside a function returning an error.

You can share signed links with applications using [spatie/url-signer](https://github.com/spatie/url-signer). See [usage](usage.md#url-normalization-and-shared-links) for URL normalization and the runtime settings needed for shared links.

Continue with [installation and setup](installation-and-setup.md).
