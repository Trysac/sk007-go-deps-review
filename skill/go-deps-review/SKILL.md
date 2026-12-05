---
name: go-deps-review
description: "Review Go dependencies offline from go.mod and go.sum: replace directives, vanity imports, pseudo-versions, retracted or deprecated modules, licenses. Produces a risk report; govulncheck is suggested, not run."
metadata:
  version: "1.0.0"
---

# Go Dependencies Review (Lite)

Offline review skill for Go module manifests (`go.mod` and `go.sum`). This Lite edition runs anywhere with POSIX `sh` and `awk` without building the Go CLI, covering core rules `SK007-R01`, `SK007-R02`, and `SK007-R03`.

## When to Use

- "Review the dependencies in my `go.mod`"
- "Are there dangerous `replace` directives?"
- "Check if any dependencies use pseudo-versions or are missing from `go.sum`"
- "Prepare a quick offline check before merging a dependency PR"

## When NOT to use

- Known CVEs in Go modules: this review only suggests govulncheck; run `govulncheck ./...` yourself for vulnerability data.
- Maven, Gradle or NuGet manifests: use jvm-dotnet-deps-review.
- Checking whether an imported package exists at all or was hallucinated by an assistant: use hallucinated-dependency-check.
- Projects without go.mod and go.sum (GOPATH-era code or vendored copies only): the review reads those two files and nothing else.
- A legal license opinion: the license hints are heuristics for triage, not a compliance verdict.

## Agent Flow

1. Locate `go.mod` and `go.sum` in the user's target directory.
2. Run `sh skill/go-deps-review/scripts/review.sh <target-dir>`.
3. Inspect any `SK007-R01` (replace directives), `SK007-R02` (pseudo-versions), and `SK007-R03` (missing `go.sum` entries) findings.
4. Review the checklist in `skill/go-deps-review/references/checklist.md`.
5. Suggest running `govulncheck ./...` and `go mod why -m <module>` to the user.
6. Present a concise summary of findings.

## How to Run the Scripts

```sh
sh skill/go-deps-review/scripts/review.sh /path/to/project
```

### Output Format and Exit Codes

Findings are printed one per line as:

```text
file:line: RULE message
```

- Exit `0`: No findings detected.
- Exit `1`: One or more findings detected.
- Exit `2`: Usage error or missing `go.mod`.
