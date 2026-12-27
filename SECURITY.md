# Security Policy

Supported version: v0.1.0, the initial public release.

Known limits: no credentials header, no Vary: Origin, no max age, no exposed headers, any OPTIONS with an allowed Origin is treated as preflight, and a star entry echoes any requesting origin. CORS is not authentication and does not stop non browser clients. Never combine origin echoing with credentials. Report security concerns privately through https://muhammadrauf.com/ai-solutions/ with a minimal reproduction.
