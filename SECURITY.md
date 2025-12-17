# Security Policy

## Supported Versions

| Version | Supported          |
| ------- | ------------------ |
| 1.x     | :white_check_mark: |

## Reporting a Vulnerability

We take security seriously at Quester. If you discover a security vulnerability, please report it responsibly.

### How to Report

**DO NOT** create a public GitHub issue for security vulnerabilities.

Instead:

1. **Email**: Send details to <security@quester.app>
2. **Include**:
   - Description of the vulnerability
   - Steps to reproduce
   - Potential impact
   - Any suggested fixes

### What to Expect

- **Acknowledgment**: Within 48 hours
- **Initial Assessment**: Within 5 business days
- **Resolution Timeline**: Depends on severity
  - Critical: 24-48 hours
  - High: 1 week
  - Medium: 2 weeks
  - Low: Next release

### Disclosure Policy

- We follow responsible disclosure
- We will credit reporters (unless anonymity is requested)
- We will not take legal action against good-faith reporters

## Security Features

Quester implements the following security measures:

### Authentication

- JWT tokens with configurable expiry
- Secure refresh token rotation
- Bcrypt password hashing (cost 12)
- OAuth 2.0 with Google and Apple

### Authorization

- Role-based access control (RBAC)
- Permission-based resource access
- Multi-tenant data isolation

### Data Protection

- TenantID filtering on all queries
- Input validation and sanitization
- SQL injection prevention (parameterized queries via GORM)
- XSS prevention

### Infrastructure

- HTTPS/TLS encryption
- Rate limiting
- Security headers
- Container security (non-root user)

## Security Best Practices for Developers

### Secrets

- Never commit secrets to version control
- Use environment variables or secret managers
- Rotate secrets regularly

### Dependencies

- Keep dependencies updated (Dependabot enabled)
- Review security advisories
- Use `npm audit` and `go mod verify`

### Code

- Always validate user input
- Never log sensitive data
- Use parameterized queries
- Follow the principle of least privilege

## Compliance

For Enterprise customers, Quester supports:

- SOC 2 Type II readiness
- GDPR compliance
- Data residency requirements

Contact <enterprise@quester.app> for details.
