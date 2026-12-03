// Package godepsreview analyzes Go module files (go.mod, go.sum, go.work,
// and vendor metadata) offline to surface dependency supply-chain and
// licensing risks.
//
// It evaluates seven deterministic rules (SK007-R01 through SK007-R07) without
// network access or code execution, producing stable JSON or Markdown reports.
package godepsreview
