# Go Custom CORS Handler

![License](https://img.shields.io/badge/license-MIT-blue.svg)

This repository implements a lightweight **CORS Configurator Middleware** in Go. When building API-first applications (such as LLM proxy gateways), managing Cross-Origin Resource Sharing (CORS) is crucial for allowing frontend web clients to securely communicate with the backend.

> **White-Hat Educational Disclaimer:** This tool is purely for educational backend engineering and complies fully with GitHub's Terms of Service and Community Guidelines. 

## Features
- **Preflight Support:** Automatically intercepts `OPTIONS` requests and returns a `204 No Content` along with the necessary CORS headers.
- **Origin Validation:** Strict string matching prevents unauthorized domains from accessing the API, mitigating Cross-Origin attacks.
- **Zero Dependencies:** Fully native implementation using Go's `net/http` standard library.

## Setup & Testing
This project requires Go 1.20+.

```bash
# Run tests
go test ./cors/... -v
```

## License
MIT License. See the `LICENSE` file for details.
