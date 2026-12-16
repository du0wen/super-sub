# Security Policy

## Supported Versions

| Version | Supported |
| :--- | :--- |
| `main` / latest release | :white_check_mark: |

## Built-in Security Controls

`super-sub` includes the following security controls by default:

- **SSRF Protection**: The HTTP fetcher blocks requests to private/loopback/link-local IP ranges unless explicitly disabled via `-allow-private-ip` or `fetcher.allow_private_ip: true`.
- **JS Sandbox Isolation**: User-defined scripts run inside an isolated `goja` runtime with configurable execution timeouts (`js.timeout`).
- **Management API Authentication**: Set `api_token` in your configuration to require Bearer/token authentication on `/api/v1/*` endpoints.

## Reporting a Vulnerability

Please **do not** open public GitHub issues for security vulnerabilities.

Instead, report vulnerabilities privately through **GitHub Security Advisories** on the `du0wen/super-sub` repository (`Security` -> `Advisories` -> `Report a vulnerability`).

When reporting, please include:
- A description of the vulnerability and potential impact
- Steps to reproduce or a minimal proof of concept
- Any suggested remediation or configuration context

We will acknowledge receipt and work with you on a fix and coordinated disclosure.
