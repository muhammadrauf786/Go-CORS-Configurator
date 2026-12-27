# Go CORS Configurator: CORS Middleware for net/http

A small Go CORS middleware that checks the Origin header against an exact allowlist, answers preflight OPTIONS requests with 204, and echoes allowed origins in Access-Control-Allow-Origin, using only the standard library.

Full write-up: https://muhammadrauf.com/go-cors-middleware/

## Features

- Exact origin matching, so subdomain spoofing such as example.com.evil.example is rejected
- Star entry in AllowedOrigins allows every origin, with the requesting origin echoed back
- Preflight OPTIONS requests answered 204 No Content without calling the next handler
- Access-Control-Allow-Methods and Access-Control-Allow-Headers from configuration, joined with comma space
- Requests without an Origin header pass through untouched, so curl and health checks are unaffected
- Disallowed origins receive 403 Forbidden and the next handler never runs
- Standard middleware shape, func(http.Handler) http.Handler, no dependencies

## Installation

Requires Go 1.20 or newer. Clone the repository:

```bash
git clone https://github.com/muhammadrauf786/Go-CORS-Configurator.git
cd Go-CORS-Configurator
go test ./cors/... -v
```

The module is declared as `cors_handler`, a local name. It is not a go gettable public module path, so vendor or copy the cors package into your project with attribution.

## Usage

```go
handler := cors.Middleware(cors.Config{
    AllowedOrigins: []string{"https://example.com", "https://app.example.com"},
    AllowedMethods: []string{"GET", "POST", "OPTIONS"},
    AllowedHeaders: []string{"Authorization", "Content-Type"},
})(mux)
```

Configure origins exactly as the browser sends them: scheme and host, no trailing slash, no path. `https://example.com/` and `https://example.com:443` do not match `https://example.com`.

Check preflight from a terminal:

```bash
curl -i -X OPTIONS http://localhost:8080/api/data \
  -H "Origin: https://example.com" \
  -H "Access-Control-Request-Method: POST"
```

## Configuration

No environment variables. All settings are the Config struct fields AllowedOrigins, AllowedMethods, and AllowedHeaders. Empty method or header lists omit those response headers. An empty origin list rejects every CORS request with 403.

## Testing

```bash
go test ./cors/... -v
```

One test function with four cases: non CORS passthrough, valid origin, invalid origin returning 403, and preflight returning 204. Wildcard, trailing slash, credentials, and Vary behaviour are not covered yet.

## Limitations

- No credentials support: no AllowCredentials field and no Access-Control-Allow-Credentials header, so credentialed browser requests will fail.
- No Vary: Origin header, so shared caches can serve a response decorated for one origin to another. Add Vary before production caching.
- No Access-Control-Max-Age and no Access-Control-Expose-Headers.
- Any OPTIONS request with an allowed Origin is treated as preflight, including a genuine OPTIONS API request. Access-Control-Request-Method is not checked.
- Requested methods and headers are not validated against the lists; the browser enforces the returned lists.
- A star origin entry echoes any requesting origin. Never combine origin echoing with credentials.
- CORS is a browser reading permission, not authentication. Non browser clients can send any Origin or none.

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md).

## License

MIT. See [LICENSE](LICENSE). Copyright holder as stated in the LICENSE file.

Maintainer: Muhammad Rauf. Related work: https://muhammadrauf.com/ai-solutions/
