---
trigger: always_on
---

# Security Rules

## Secrets

Never expose or log:

* passwords
* JWT tokens
* refresh tokens
* API keys
* private keys
* database credentials
* cloud credentials

Never commit secrets.

## Authentication

Use established cryptographic libraries.

Never implement custom cryptography.

Verify:

* password hashing
* token expiration
* token validation
* refresh token handling
* token revocation

## Authorization

Authentication does not imply authorization.

Always verify resource ownership where required.

## API keys

Never store raw API keys when a secure hash-based design is appropriate.

Generate secrets using cryptographically secure randomness.

## Input validation

Validate untrusted input.

Consider:

* injection
* excessive length
* malformed input
* path traversal
* SSRF
* open redirect
* abuse cases

## Logging

Logs must never contain secrets.

Sensitive values must be masked or omitted.

## Security changes

Do not weaken:

* authentication
* authorization
* validation
* rate limiting
* TLS/security configuration

for convenience.
