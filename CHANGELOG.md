# Changelog

## v0.1.1

- Add `Sign(key, url, lifetime, configure...)` for one-call URL signing with all configuration callbacks.
- Keep reusable signers, validation and per-call key overrides unchanged.
- Simplify the getting-started examples.

## v0.1.0

- Create and validate expiring URLs with HMAC-SHA256 and legacy MD5.
- Preserve PHP query normalization and inclusive expiration checks.
- Customize signature generation, clocks, query parameter names and per-call keys.
- Include PHP interoperability fixtures, live differential checks and Go documentation.
