# Changelog

## [0.1.0] - 2026-12-27

Initial public release, published 2026-12-27.

Repository created: 2026-08-02. First commit committer date: 2026-06-18, which predates repository creation and is labelled here for honesty, not as the release date.

### Added

- Go CORS middleware with exact origin allowlist, star support, preflight OPTIONS handling, and passthrough for requests without an Origin header
- One test function with four cases covering passthrough, valid origin, invalid origin, and preflight
- Professional README and community files, with verified limitations including no credentials, no Vary header, and genuine OPTIONS being swallowed
