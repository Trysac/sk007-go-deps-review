# Usage Guide

`go-deps-review` inspects Go dependency definitions (`go.mod`, `go.sum`, `go.work`, `vendor/modules.txt`, and `vendor/**/LICENSE*`) completely offline.

## Command Syntax

```bash
go-deps-review scan <path> [--format json|md] [--licenses allow.txt] [--fail-on low|medium|high]
```

`go-deps-review <path>` is also accepted as a shorthand for `go-deps-review scan <path>`.

## Flags

| Flag | Default | Description |
| --- | --- | --- |
| `--format`, `-f` | `md` | Output format: `md` (Markdown report) or `json` (indented JSON). |
| `--licenses` | Built-in permissive list | Path to a newline-delimited file of allowed SPDX license identifiers (`#` comments ignored). |
| `--fail-on` | `low` | Minimum finding severity that causes exit code `1` (`low`, `medium`, or `high`). |
| `--help`, `-h` | - | Print command usage and exit `0`. |

## Default Allowed Licenses

When `--licenses` is not provided, `go-deps-review` allows:

- `MIT`
- `Apache-2.0`
- `BSD-2-Clause`
- `BSD-3-Clause`
- `ISC`
- `MPL-2.0`
- `0BSD`
- `Unlicense`

If `vendor/` is absent or a module has no local license file, its license is reported as `unknown` without raising `SK007-R06`.

## Multi-Module Workspaces (`go.work`)

When `<path>` points to a directory containing `go.work` (or directly to a `go.work` file), `go-deps-review` evaluates workspace-level `replace` directives and scans every module listed in `use` directives in deterministic order.

## Exit Codes

- `0`: Analysis succeeded and no findings met or exceeded `--fail-on`.
- `1`: Analysis succeeded and at least one finding met or exceeded `--fail-on`.
- `2`: Invalid CLI arguments, missing `go.mod`/`go.work`, or file size limit exceeded.
