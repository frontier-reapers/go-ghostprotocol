## Summary
<!-- Describe what this PR changes and why. -->

- 

## Related Issue
<!-- Link any related issues (e.g., Closes #123) or write N/A. -->

- N/A

## Type of Change
<!-- Mark all that apply with [x]. -->

- [ ] Bug fix
- [ ] New feature
- [ ] Refactor / maintenance
- [ ] Documentation
- [ ] Build / CI

## Verification
<!-- Describe the tests and checks you ran to verify your changes. -->

- [ ] `go test -race -count=1 ./...`
- [ ] `go vet ./...`
- [ ] `pre-commit run --all-files`

## Checklist

- [ ] All packages remain testable without a live EVE Frontier client or network access
- [ ] No secrets, credentials, or operator-specific paths are included
- [ ] Tests and/or documentation are updated where appropriate
- [ ] Commits are signed and use Conventional Commits (`feat:`, `fix:`, `docs:`, `refactor:`, `chore:`)
