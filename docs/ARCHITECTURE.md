# Architecture

## Overview

`godepsreview` provides an offline Go library and CLI for dependency auditing. It parses manifests directly into an internal AST structure to enforce security rules.

## Components

- **Parser**: Resolves `go.mod`, `go.sum`, and `go.work` files with a 4 MiB file size limit.
- **Rule Engine**: Logic-based evaluator for rules SK007-R01 through SK007-R07.
- **Formatters**: Deterministic rendering engine for JSON and Markdown reports.