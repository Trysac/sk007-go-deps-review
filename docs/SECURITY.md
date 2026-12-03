# Security & Threat Model

## Threat Model

`go-deps-review` performs static analysis on local manifests. 

### Defended

- **Network Isolation**: The tool contains no network-capable code and cannot contact external registries.
- **Resource Exhaustion**: Analysis is constrained by a hardcoded 4 MiB limit per file, preventing memory exhaustion attacks.
- **Malicious Manifests**: The tool treats `go.mod` and `go.sum` as untrusted text, performing string parsing without invoking the Go toolchain or shell commands.

### Not Defended

- **Indirect Execution**: The tool does not execute the target code; it does not protect against vulnerabilities within the code itself (users should use `govulncheck` for that).
- **Filesystem Integrity**: The tool assumes read-only access to the target; it does not defend against concurrent filesystem modification during analysis.