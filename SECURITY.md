# Security Policy

## Supported Versions

Only the latest tagged release and `main` branch receive security fixes.

## Security Guarantees & Boundaries

- **Local-only process inspection:** `procwatch` inspects local process metadata (`CreateToolhelp32Snapshot` on Windows, `/proc` on Linux, bounded `ps` on macOS) without network calls or shell interpolation.
- **No credential storage:** `go-ghostprotocol` never asks for, stores, or logs game passwords, OAuth tokens, or private keys; pairing keys remain inside EVE Frontier's own local GhostProtocol registry.
- **Subprocess safety:** All CLI invocations pass explicit argument arrays via `os/exec` (never shell strings) and enforce bounded contexts.
- **Untrusted telemetry data:** Callers must treat player-authored strings (character names, ship names, system names) returned from GhostProtocol strictly as untrusted data.

## Reporting a Vulnerability

Please do **not** open public GitHub issues for security vulnerabilities. Report vulnerabilities privately via GitHub Security Advisories:

- **Report privately:** https://github.com/frontier-reapers/go-ghostprotocol/security/advisories/new

Please include reproduction steps, affected version or commit SHA, and potential impact.
