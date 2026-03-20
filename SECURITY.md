# Security Policy

## Reporting a Vulnerability

If you discover a security vulnerability in Palisade, please report it responsibly.

**Do NOT open a public GitHub issue for security vulnerabilities.**

Instead, please email: security@palisade-dev.org

Include:
- Description of the vulnerability
- Steps to reproduce
- Potential impact
- Suggested fix (if any)

## Response Timeline

- **Acknowledgment**: Within 48 hours
- **Initial Assessment**: Within 5 business days
- **Fix Release**: Critical vulnerabilities within 7 days

## Scope

The following are in scope:
- Signing key compromise or bypass
- Approval token forgery or replay
- Policy evaluation bypass
- Audit log tampering
- Command injection via tool execution
- Unauthorized state modification

## Security Design

Palisade's security model includes:
- **HMAC-SHA256 signed approval tokens** bound to specific plan hashes
- **Hash-chained audit logs** for tamper detection
- **Policy-as-code** with OPA/Rego for deterministic evaluation
- **Dangerous flag stripping** from tool commands
- **Saved-plan enforcement** preventing plan/apply divergence
