# Security Policy

---

## Supported Versions

We actively support the following versions with security updates:

| Version | Supported          |
| ------- | ------------------ |
| Latest  | Yes                |
| < Latest | No                 |

---

## Reporting a Vulnerability

We take security vulnerabilities seriously. If you discover a security vulnerability, please follow these steps:

### How to Report

1. Do NOT open a public issue for security vulnerabilities
2. Email security details to: **security@edamplified.com**
3. Include:
   - Description of the vulnerability
   - Steps to reproduce
   - Potential impact
   - Suggested fix (if any)

### What to Expect

- **Acknowledgment**: We'll acknowledge receipt within 48 hours
- **Assessment**: We'll assess the vulnerability within 7 days
- **Updates**: We'll provide regular updates on the status
- **Resolution**: We'll work to resolve critical issues as quickly as possible
- **Disclosure**: We'll coordinate disclosure after a fix is available

---

## Security Best Practices

When using go2markdown:

- Keep dependencies updated: Run `go get -u` regularly
- Validate inputs: Always validate file inputs before processing
- Handle errors: Properly handle errors returned by the library
- Review code: Review the source code if using in sensitive environments
- Stay informed: Watch for security advisories and updates

---

## Known Security Considerations

- **File processing**: The library processes user-provided files. Ensure proper file validation and sanitization in your application
- **Memory usage**: Large files may consume significant memory. Consider file size limits in production
- **External dependencies**: We use well-maintained dependencies (MIT and Apache 2.0 licensed), but review their security practices

---

## Security Updates

Security updates will be:

- Released as patch versions (e.g., 1.0.0 → 1.0.1)
- Documented in release notes
- Published to [pkg.go.dev](https://pkg.go.dev/github.com/edamplified/go2markdown)
- Announced via GitHub releases

---

Thank you for helping keep go2markdown secure. Responsible disclosure helps protect all users of the library.
