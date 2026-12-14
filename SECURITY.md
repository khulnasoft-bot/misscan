# Security Policy

## Reporting a Vulnerability

Please do **not** open a public issue for security vulnerabilities.

Report vulnerabilities privately through [GitHub Security Advisories](https://github.com/khulnasoft-lab/misscan/security/advisories/new).

Include:

- A description of the vulnerability and its potential impact
- Steps to reproduce or a proof of concept
- Affected versions (if known)

## Supported Versions

| Version | Supported          |
| ------- | ------------------ |
| latest  | :white_check_mark: |

Only the latest release receives security fixes.

## Scope

misscan is a library of provider schemas, type metadata, and rule-registry
utilities consumed by [Tunnel](https://github.com/khulnasoft/tunnel). Scan
results and policy checks themselves are maintained in
[tunnel-audit](https://github.com/khulnasoft-lab/tunnel-audit); report
rule-content issues there.
