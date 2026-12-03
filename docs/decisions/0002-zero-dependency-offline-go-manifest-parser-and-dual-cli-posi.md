# Zero-Dependency Offline Go Manifest Parser and Dual CLI/POSIX Skill Architecture

Status: accepted (generated, pending human review)

## Context

Developers and coding agents need a fast, deterministic, offline review of Go module manifests (go.mod, go.sum, go.work, and vendor licenses) that runs without network access, environment reads, or executing untrusted code, while supporting both a compiled Go CLI and a zero-build POSIX awk skill.

## Decision

Implement a bounded line-oriented parser in pure standard-library Go enforcing a 4 MiB file limit, evaluating rules SK007-R01 through SK007-R07 with stable sorting, and pair it with POSIX sh/awk scripts under skill/ (Lite R01-R03) and pro/ (Pro R01-R07).

## Consequences

The tool runs deterministically with zero external dependencies, guarantees byte-identical JSON and Markdown output across runs, avoids network or environment side effects, and supports agent workflows with or without a Go toolchain.
