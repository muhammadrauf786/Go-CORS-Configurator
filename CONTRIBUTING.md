# Contributing

Thanks for your interest in the Go CORS Configurator.

## Setup

- Go 1.20 or newer
- Clone the repo and run `go test ./cors/... -v`

## Process

- Open an issue first for new Config fields such as credentials, max age, or exposed headers.
- Every behaviour change needs table driven tests: allowed, disallowed, spoofed suffix, trailing slash, wildcard, no origin, preflight, and genuine OPTIONS.
- Never propose reflecting arbitrary origins or pairing a star with credentials.
- Keep the package dependency free, standard library only.
- One focused change per pull request, with test output in the description.
