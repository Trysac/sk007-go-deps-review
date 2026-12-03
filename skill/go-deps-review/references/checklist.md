# Go Dependency Review Checklist (Lite)

## Core Offline Checks (Automated by `scripts/review.sh`)

- **SK007-R01 (`replace` directives)**:
  - Check whether any `replace` points to `./`, `../`, `/` or an external fork.
  - Local paths fail in CI and release builds; external forks bypass upstream review.
- **SK007-R02 (Pseudo-versions)**:
  - Identify dependencies matching `-YYYYMMDDhhmmss-abcdef123456`.
  - Prefer immutable semantic version tags (`vX.Y.Z`).
- **SK007-R03 (`go.sum` completeness)**:
  - Ensure every required module (not replaced by a local path) has an entry in `go.sum`.
  - Run `go mod tidy` if entries are missing.

## Recommended Follow-Up Commands

Suggest these commands to the developer (do not run network tools automatically):

```sh
govulncheck ./...
go mod why -m <module>
go mod verify
```
