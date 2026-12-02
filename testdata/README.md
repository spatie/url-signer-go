# PHP interoperability fixtures

`php-fixtures.json` and `oracle.php` are reused from `spatie/url-signer-rust` at `221b9713ac2380cd796b8f062a87e43deb603194`, under the MIT license in this repository. Copyright (c) 2026 Freek Van der Herten <freek@spatie.be>.

The fixtures contain input cases and results from the actual PHP package at `3cddceff31fcbffc19ee21e5abf7cbf6c196292e`. The `rust_signed` field retains its upstream name and reference link. The oracle loads that PHP source rather than reimplementing its algorithm. Go compares exact signatures and validation results for both the reference and Go-generated links.

Set `PHP_URL_SIGNER_SOURCE` to a checkout of that PHP commit and run `go test -run TestPHPDifferential -v`. This also compares 2,000 seeded combinations of meaningful PHP query forms and parser-limit boundaries with the real PHP implementation.
