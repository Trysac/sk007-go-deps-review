# Testing Strategy

## Test Tiers

1. **Unit & End-to-End Tests (`godepsreview_test.go`)**:
   - Tests use fixtures located in `testdata/fixtures/`.
   - Each rule (SK007-R01 through SK007-R07) is covered by at least one positive and one negative test case.
   - Tests verify exit codes (0, 1, 2) and deterministic output format.
   - Workspace mode is validated against multi-module `go.work` fixtures.
2. **Lite Skill Verification**:
   - Verifies that `skill/go-deps-review/scripts/review.sh` and corresponding `awk` scripts execute without the CLI binary, using the same fixture set to ensure consistency in reporting.