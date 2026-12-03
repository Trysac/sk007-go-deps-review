# Stack

## Used

- **Go >= 1.23**: Toolchain for building and testing.
- **Standard Library**: Ensures zero-dependency footprint.
- **gofmt/go vet**: Static analysis and formatting.
- **GitHub Actions**: Automated CI gates.

## Discarded

- **golangci-lint**: Complexity overhead for a single-library repository.
- **testify**: Standard `testing` package is sufficient to keep dependencies at zero.