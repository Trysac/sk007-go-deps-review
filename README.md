# go-deps-review

Offline Go dependency reviewer for `go.mod`, `go.sum`, `go.work`, and `vendor/` metadata. Detects risky `replace` directives, pseudo-versions, missing checksums, unknown vanity imports, direct `v0.x` dependencies, disallowed vendor licenses, and `retract` or `Deprecated` notices without network calls.

## Install

```bash
go install github.com/Trysac/sk007-go-deps-review/cmd/go-deps-review@latest
```

## Usage

Run a scan against a directory containing `go.mod` or `go.work`:

```bash
go-deps-review scan . --format json --fail-on medium
```

Programmatic Go usage:

```go
import "github.com/Trysac/sk007-go-deps-review/godepsreview"

rep, err := godepsreview.Scan(".", godepsreview.Options{Format: "json"})
if err != nil {
	log.Fatal(err)
}
out, _ := godepsreview.FormatJSON(rep)
fmt.Println(string(out))
```

## Exit codes

| Code | Meaning |
| --- | --- |
| `0` | No findings at or above configured severity |
| `1` | One or more findings met or exceeded severity |
| `2` | Usage error (invalid flags, missing manifests) |

See [docs/SECURITY.md](docs/SECURITY.md) for the threat model.