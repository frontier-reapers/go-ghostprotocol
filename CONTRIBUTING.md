# Contributing to go-ghostprotocol

Thank you for helping maintain the shared EVE Frontier GhostProtocol Go library!

## Principles

- **Testable without live game client**: All packages must be testable via injected probes/mocks without invoking `ghostprotocol.exe` or external networks.
- **Minimal dependencies**: Keep the dependency footprint minimal (`golang.org/x/sys` only).
- **No secrets or operator data**: Never commit personal paths, character IDs, tokens, or credentials.

## Local Checks

```bash
go mod verify
go vet ./...
go test -race -count=1 ./...
```

Install the Git commit hook once per clone with [pre-commit](https://pre-commit.com/#install) and Go on your PATH:

```bash
pre-commit install
pre-commit run --all-files
```

The hooks run Gitleaks secret scanning, `go test -count=1 ./...`, `go vet ./...`, and a pinned `govulncheck` scan of the full Go module graph.

Sign commits and use Conventional Commits (`feat:`, `fix:`, `docs:`, `refactor:`, `chore:`).
