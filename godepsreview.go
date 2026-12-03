package godepsreview

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// MaxFileSize is the maximum allowed size in bytes for any parsed file (4 MiB).
const MaxFileSize = 4 * 1024 * 1024

// ErrorCode identifies the machine-readable category of an Error.
type ErrorCode string

const (
	// ErrCodeUsage indicates invalid CLI arguments, missing go.mod, or unreadable inputs.
	ErrCodeUsage ErrorCode = "ERR_USAGE"
	// ErrCodeSizeLimit indicates an input file exceeds MaxFileSize.
	ErrCodeSizeLimit ErrorCode = "ERR_SIZE_LIMIT"
	// ErrCodeParse indicates malformed syntax in a module file.
	ErrCodeParse ErrorCode = "ERR_PARSE"
)

// Error is the base structured error type for godepsreview.
type Error struct {
	Code    ErrorCode
	Message string
	Cause   error
}

// Error returns a formatted error message capped to avoid leaking large inputs.
func (e *Error) Error() string {
	msg := e.Message
	if len(msg) > 200 {
		msg = msg[:200]
	}
	if e.Cause != nil {
		causeMsg := e.Cause.Error()
		if len(causeMsg) > 120 {
			causeMsg = causeMsg[:120]
		}
		return fmt.Sprintf("%s: %s (%s)", e.Code, msg, causeMsg)
	}
	return fmt.Sprintf("%s: %s", e.Code, msg)
}

// Unwrap returns the underlying cause of the error, if any.
func (e *Error) Unwrap() error {
	return e.Cause
}

// ErrUsage is a sentinel error matched via errors.Is for usage errors.
var ErrUsage = &Error{Code: ErrCodeUsage, Message: "usage error"}

// ErrSizeLimit is a sentinel error matched via errors.Is when a file is too large.
var ErrSizeLimit = &Error{Code: ErrCodeSizeLimit, Message: "file exceeds size limit"}

// Is reports whether target matches the Error's code.
func (e *Error) Is(target error) bool {
	t, ok := target.(*Error)
	if !ok {
		return false
	}
	return e.Code == t.Code
}

// Severity represents the impact level of a finding.
type Severity string

const (
	// SeverityLow indicates informational or minor hygiene issues.
	SeverityLow Severity = "low"
	// SeverityMedium indicates moderate supply-chain or maintenance risk.
	SeverityMedium Severity = "medium"
	// SeverityHigh indicates high supply-chain or licensing risk.
	SeverityHigh Severity = "high"
)

// SeverityRank returns a numerical rank for comparing severities.
func SeverityRank(s Severity) (int, bool) {
	switch strings.ToLower(strings.TrimSpace(string(s))) {
	case "low":
		return 1, true
	case "medium":
		return 2, true
	case "high", "error":
		return 3, true
	default:
		return 0, false
	}
}

// RuleID constants for SK007.
const (
	RuleR01 = "SK007-R01"
	RuleR02 = "SK007-R02"
	RuleR03 = "SK007-R03"
	RuleR04 = "SK007-R04"
	RuleR05 = "SK007-R05"
	RuleR06 = "SK007-R06"
	RuleR07 = "SK007-R07"
)

// Finding represents a single detected issue in a Go dependency file.
type Finding struct {
	RuleID   string   `json:"rule_id"`
	Severity Severity `json:"severity"`
	File     string   `json:"file"`
	Line     int      `json:"line"`
	Module   string   `json:"module"`
	Message  string   `json:"message"`
}

// ModuleLicense records the resolved local license status for a module.
type ModuleLicense struct {
	Module  string `json:"module"`
	License string `json:"license"`
	Source  string `json:"source"`
}

// Summary aggregates counts from an analysis run.
type Summary struct {
	ModulesAnalyzed int      `json:"modules_analyzed"`
	TotalFindings   int      `json:"total_findings"`
	High            int      `json:"high"`
	Medium          int      `json:"medium"`
	Low             int      `json:"low"`
	Suggestions     []string `json:"suggestions"`
}

// Report is the complete deterministic output of Scan.
type Report struct {
	Target   string          `json:"target"`
	Findings []Finding       `json:"findings"`
	Licenses []ModuleLicense `json:"licenses"`
	Summary  Summary         `json:"summary"`
}

// Options configures a Scan invocation.
type Options struct {
	Format          string
	LicensesFile    string
	AllowedLicenses []string
	FailOn          Severity
}

// DefaultAllowedLicenses returns the default permissive license allowlist.
func DefaultAllowedLicenses() []string {
	return []string{
		"MIT",
		"Apache-2.0",
		"BSD-2-Clause",
		"BSD-3-Clause",
		"ISC",
		"MPL-2.0",
		"0BSD",
		"Unlicense",
	}
}

var (
	pseudoVersionRe = regexp.MustCompile(`-\d{14}-[0-9a-f]{12}(\+incompatible)?$`)
	v0VersionRe     = regexp.MustCompile(`^v0\.\d+\.\d+`)
)

var knownHosts = map[string]bool{
	"github.com":        true,
	"gitlab.com":        true,
	"bitbucket.org":     true,
	"golang.org":        true,
	"google.golang.org": true,
	"gopkg.in":          true,
	"sr.ht":             true,
	"codeberg.org":      true,
}

// Scan analyzes the target directory or go.mod/go.work file and returns a deterministic Report.
func Scan(targetPath string, opts Options) (*Report, error) {
	if strings.TrimSpace(targetPath) == "" {
		return nil, &Error{Code: ErrCodeUsage, Message: "target path is required"}
	}

	cleanTarget := filepath.Clean(targetPath)
	info, err := os.Stat(cleanTarget)
	if err != nil {
		return nil, &Error{Code: ErrCodeUsage, Message: "cannot access target path", Cause: err}
	}

	allowed, err := resolveAllowedLicenses(opts)
	if err != nil {
		return nil, err
	}

	rootDir := cleanTarget
	var modDirs []string

	if !info.IsDir() {
		base := filepath.Base(cleanTarget)
		rootDir = filepath.Dir(cleanTarget)
		switch base {
		case "go.mod":
			modDirs = []string{rootDir}
		case "go.work":
			dirs, wFindings, wErr := parseGoWork(cleanTarget, rootDir)
			if wErr != nil {
				return nil, wErr
			}
			return analyzeModuleDirs(rootDir, dirs, wFindings, allowed)
		default:
			return nil, &Error{Code: ErrCodeUsage, Message: "target file must be go.mod or go.work"}
		}
	} else {
		workFile := filepath.Join(rootDir, "go.work")
		if _, err := os.Stat(workFile); err == nil {
			dirs, wFindings, wErr := parseGoWork(workFile, rootDir)
			if wErr != nil {
				return nil, wErr
			}
			modFile := filepath.Join(rootDir, "go.mod")
			if _, mErr := os.Stat(modFile); mErr == nil && !containsPath(dirs, rootDir) {
				dirs = append([]string{rootDir}, dirs...)
			}
			if len(dirs) == 0 {
				return nil, &Error{Code: ErrCodeUsage, Message: "no go.mod found in workspace"}
			}
			return analyzeModuleDirs(rootDir, dirs, wFindings, allowed)
		}
		modFile := filepath.Join(rootDir, "go.mod")
		if _, err := os.Stat(modFile); err != nil {
			return nil, &Error{Code: ErrCodeUsage, Message: "no go.mod or go.work found in target directory"}
		}
		modDirs = []string{rootDir}
	}

	return analyzeModuleDirs(rootDir, modDirs, nil, allowed)
}

func containsPath(list []string, target string) bool {
	for _, p := range list {
		if filepath.Clean(p) == filepath.Clean(target) {
			return true
		}
	}
	return false
}

func resolveAllowedLicenses(opts Options) (map[string]bool, error) {
	list := opts.AllowedLicenses
	if opts.LicensesFile != "" {
		data, err := readBoundedFile(opts.LicensesFile)
		if err != nil {
			return nil, err
		}
		list = nil
		for _, line := range strings.Split(string(data), "\n") {
			trimmed := strings.TrimSpace(line)
			if trimmed == "" || strings.HasPrefix(trimmed, "#") {
				continue
			}
			list = append(list, trimmed)
		}
	}
	if len(list) == 0 {
		list = DefaultAllowedLicenses()
	}
	allowed := make(map[string]bool, len(list))
	for _, item := range list {
		allowed[strings.ToUpper(strings.TrimSpace(item))] = true
	}
	return allowed, nil
}

func readBoundedFile(path string) ([]byte, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, &Error{Code: ErrCodeUsage, Message: "cannot stat file", Cause: err}
	}
	if info.Size() > MaxFileSize {
		return nil, &Error{Code: ErrCodeSizeLimit, Message: fmt.Sprintf("file %s exceeds %d bytes", filepath.Base(path), MaxFileSize)}
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, &Error{Code: ErrCodeUsage, Message: "cannot open file", Cause: err}
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, MaxFileSize+1))
	if err != nil {
		return nil, &Error{Code: ErrCodeUsage, Message: "cannot read file", Cause: err}
	}
	if len(data) > MaxFileSize {
		return nil, &Error{Code: ErrCodeSizeLimit, Message: fmt.Sprintf("file %s exceeds %d bytes", filepath.Base(path), MaxFileSize)}
	}
	return data, nil
}

func parseGoWork(workPath, rootDir string) ([]string, []Finding, error) {
	data, err := readBoundedFile(workPath)
	if err != nil {
		return nil, nil, err
	}
	relWork := relPath(rootDir, workPath)
	lines := strings.Split(string(data), "\n")
	var dirs []string
	var findings []Finding
	inUse := false
	inReplace := false

	for idx, raw := range lines {
		lineNum := idx + 1
		line, _ := splitComment(raw)
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if line == ")" {
			inUse = false
			inReplace = false
			continue
		}
		if strings.HasPrefix(line, "use (") {
			inUse = true
			continue
		}
		if strings.HasPrefix(line, "replace (") {
			inReplace = true
			continue
		}
		if strings.HasPrefix(line, "use ") {
			u := strings.TrimSpace(strings.TrimPrefix(line, "use "))
			u = strings.Trim(u, `"`)
			if u != "" {
				dirs = append(dirs, filepath.Join(filepath.Dir(workPath), u))
			}
			continue
		}
		if strings.HasPrefix(line, "replace ") {
			rest := strings.TrimSpace(strings.TrimPrefix(line, "replace "))
			if f, ok := checkReplaceLine(relWork, lineNum, "", rest); ok {
				findings = append(findings, f)
			}
			continue
		}
		if inUse {
			u := strings.Trim(line, `"`)
			if u != "" {
				dirs = append(dirs, filepath.Join(filepath.Dir(workPath), u))
			}
			continue
		}
		if inReplace {
			if f, ok := checkReplaceLine(relWork, lineNum, "", line); ok {
				findings = append(findings, f)
			}
		}
	}

	var validDirs []string
	for _, d := range dirs {
		modFile := filepath.Join(d, "go.mod")
		if _, err := os.Stat(modFile); err == nil {
			validDirs = append(validDirs, d)
		}
	}
	return validDirs, findings, nil
}

func analyzeModuleDirs(rootDir string, modDirs []string, initialFindings []Finding, allowedLicenses map[string]bool) (*Report, error) {
	findings := append([]Finding(nil), initialFindings...)
	var allLicenses []ModuleLicense
	seenLicenses := make(map[string]bool)

	for _, modDir := range modDirs {
		modFindings, modLicenses, err := analyzeSingleModule(rootDir, modDir, allowedLicenses)
		if err != nil {
			return nil, err
		}
		findings = append(findings, modFindings...)
		for _, lic := range modLicenses {
			if !seenLicenses[lic.Module] {
				seenLicenses[lic.Module] = true
				allLicenses = append(allLicenses, lic)
			}
		}
	}

	sortFindings(findings)
	sort.Slice(allLicenses, func(i, j int) bool {
		return allLicenses[i].Module < allLicenses[j].Module
	})

	summary := Summary{
		ModulesAnalyzed: len(modDirs),
		TotalFindings:   len(findings),
		Suggestions: []string{
			"Run 'govulncheck ./...' to check against the Go vulnerability database.",
			"Run 'go mod why -m <module>' to inspect why a flagged module is in the dependency graph.",
		},
	}
	for _, f := range findings {
		switch f.Severity {
		case SeverityHigh:
			summary.High++
		case SeverityMedium:
			summary.Medium++
		case SeverityLow:
			summary.Low++
		}
	}

	return &Report{
		Target:   filepath.ToSlash(rootDir),
		Findings: findings,
		Licenses: allLicenses,
		Summary:  summary,
	}, nil
}

type reqEntry struct {
	module     string
	version    string
	line       int
	indirect   bool
	deprecated bool
}

func analyzeSingleModule(rootDir, modDir string, allowedLicenses map[string]bool) ([]Finding, []ModuleLicense, error) {
	modPath := filepath.Join(modDir, "go.mod")
	data, err := readBoundedFile(modPath)
	if err != nil {
		return nil, nil, err
	}
	relMod := relPath(rootDir, modPath)

	lines := strings.Split(string(data), "\n")
	var findings []Finding
	var requires []reqEntry
	var modulePath string
	replacedLocal := make(map[string]bool)

	block := ""
	pendingDeprecated := false

	for idx, raw := range lines {
		lineNum := idx + 1
		code, comment := splitComment(raw)
		code = strings.TrimSpace(code)
		commentTrimmed := strings.TrimSpace(comment)

		hasDeprecatedComment := containsDeprecated(commentTrimmed)

		if code == "" {
			if hasDeprecatedComment {
				if block == "" {
					targetMod := modulePath
					if targetMod == "" {
						targetMod = "module"
					}
					findings = append(findings, Finding{
						RuleID:   RuleR07,
						Severity: SeverityLow,
						File:     relMod,
						Line:     lineNum,
						Module:   targetMod,
						Message:  fmt.Sprintf("module %s is marked Deprecated", targetMod),
					})
				} else {
					pendingDeprecated = true
				}
			}
			continue
		}

		if code == ")" {
			block = ""
			pendingDeprecated = false
			continue
		}

		if strings.HasPrefix(code, "module ") {
			rest := strings.TrimSpace(strings.TrimPrefix(code, "module "))
			modulePath = strings.Trim(rest, `"`)
			if hasDeprecatedComment || pendingDeprecated {
				findings = append(findings, Finding{
					RuleID:   RuleR07,
					Severity: SeverityLow,
					File:     relMod,
					Line:     lineNum,
					Module:   modulePath,
					Message:  fmt.Sprintf("module %s is marked Deprecated", modulePath),
				})
				pendingDeprecated = false
			}
			continue
		}

		switch {
		case strings.HasPrefix(code, "require ("):
			block = "require"
			continue
		case strings.HasPrefix(code, "replace ("):
			block = "replace"
			continue
		case strings.HasPrefix(code, "retract ("):
			block = "retract"
			continue
		case strings.HasPrefix(code, "exclude ("):
			block = "exclude"
			continue
		}

		if strings.HasPrefix(code, "require ") {
			rest := strings.TrimSpace(strings.TrimPrefix(code, "require "))
			if req, ok := parseRequireSpec(rest, lineNum, commentTrimmed, hasDeprecatedComment || pendingDeprecated); ok {
				requires = append(requires, req)
			}
			pendingDeprecated = false
			continue
		}

		if strings.HasPrefix(code, "replace ") {
			rest := strings.TrimSpace(strings.TrimPrefix(code, "replace "))
			if srcMod, isLocal := extractReplaceSourceAndLocal(rest); srcMod != "" && isLocal {
				replacedLocal[srcMod] = true
			}
			if f, ok := checkReplaceLine(relMod, lineNum, modulePath, rest); ok {
				findings = append(findings, f)
			}
			pendingDeprecated = false
			continue
		}

		if strings.HasPrefix(code, "retract ") {
			rest := strings.TrimSpace(strings.TrimPrefix(code, "retract "))
			targetMod := modulePath
			if targetMod == "" {
				targetMod = "module"
			}
			findings = append(findings, Finding{
				RuleID:   RuleR07,
				Severity: SeverityLow,
				File:     relMod,
				Line:     lineNum,
				Module:   targetMod,
				Message:  fmt.Sprintf("retract directive active for %s (%s)", targetMod, rest),
			})
			pendingDeprecated = false
			continue
		}

		switch block {
		case "require":
			if req, ok := parseRequireSpec(code, lineNum, commentTrimmed, hasDeprecatedComment || pendingDeprecated); ok {
				requires = append(requires, req)
			}
			pendingDeprecated = false
		case "replace":
			if srcMod, isLocal := extractReplaceSourceAndLocal(code); srcMod != "" && isLocal {
				replacedLocal[srcMod] = true
			}
			if f, ok := checkReplaceLine(relMod, lineNum, modulePath, code); ok {
				findings = append(findings, f)
			}
			pendingDeprecated = false
		case "retract":
			targetMod := modulePath
			if targetMod == "" {
				targetMod = "module"
			}
			findings = append(findings, Finding{
				RuleID:   RuleR07,
				Severity: SeverityLow,
				File:     relMod,
				Line:     lineNum,
				Module:   targetMod,
				Message:  fmt.Sprintf("retract directive active for %s (%s)", targetMod, code),
			})
			pendingDeprecated = false
		}
	}

	sumModules := parseGoSum(rootDir, modDir)

	for _, req := range requires {
		if pseudoVersionRe.MatchString(req.version) {
			findings = append(findings, Finding{
				RuleID:   RuleR02,
				Severity: SeverityMedium,
				File:     relMod,
				Line:     req.line,
				Module:   req.module,
				Message:  fmt.Sprintf("dependency %s uses pseudo-version %s", req.module, req.version),
			})
		}

		if !replacedLocal[req.module] && !sumModules[req.module] {
			findings = append(findings, Finding{
				RuleID:   RuleR03,
				Severity: SeverityHigh,
				File:     relMod,
				Line:     req.line,
				Module:   req.module,
				Message:  fmt.Sprintf("module %s (%s) has no checksum entry in go.sum", req.module, req.version),
			})
		}

		if isVanityDomain(req.module) {
			findings = append(findings, Finding{
				RuleID:   RuleR04,
				Severity: SeverityMedium,
				File:     relMod,
				Line:     req.line,
				Module:   req.module,
				Message:  fmt.Sprintf("dependency %s uses unrecognized vanity import domain %s", req.module, firstSegment(req.module)),
			})
		}

		if !req.indirect && v0VersionRe.MatchString(req.version) && !pseudoVersionRe.MatchString(req.version) {
			findings = append(findings, Finding{
				RuleID:   RuleR05,
				Severity: SeverityMedium,
				File:     relMod,
				Line:     req.line,
				Module:   req.module,
				Message:  fmt.Sprintf("direct dependency %s is pinned to unstable v0.x version %s", req.module, req.version),
			})
		}

		if req.deprecated {
			findings = append(findings, Finding{
				RuleID:   RuleR07,
				Severity: SeverityLow,
				File:     relMod,
				Line:     req.line,
				Module:   req.module,
				Message:  fmt.Sprintf("dependency %s is marked Deprecated", req.module),
			})
		}
	}

	licFindings, modLicenses, err := inspectLicenses(rootDir, modDir, requires, allowedLicenses)
	if err != nil {
		return nil, nil, err
	}
	findings = append(findings, licFindings...)

	return findings, modLicenses, nil
}

func parseGoSum(rootDir, modDir string) map[string]bool {
	result := make(map[string]bool)
	candidates := []string{filepath.Join(modDir, "go.sum")}
	if filepath.Clean(rootDir) != filepath.Clean(modDir) {
		candidates = append(candidates, filepath.Join(rootDir, "go.sum"))
	}
	for _, p := range candidates {
		data, err := readBoundedFile(p)
		if err != nil {
			continue
		}
		for _, line := range strings.Split(string(data), "\n") {
			fields := strings.Fields(line)
			if len(fields) >= 3 {
				result[fields[0]] = true
			}
		}
	}
	return result
}

func inspectLicenses(rootDir, modDir string, requires []reqEntry, allowed map[string]bool) ([]Finding, []ModuleLicense, error) {
	var findings []Finding
	var licenses []ModuleLicense

	vendorDir := filepath.Join(modDir, "vendor")
	if _, err := os.Stat(vendorDir); err != nil {
		altVendor := filepath.Join(rootDir, "vendor")
		if _, altErr := os.Stat(altVendor); altErr == nil {
			vendorDir = altVendor
		} else {
			for _, req := range requires {
				licenses = append(licenses, ModuleLicense{
					Module:  req.module,
					License: "unknown",
					Source:  "none",
				})
			}
			return nil, licenses, nil
		}
	}

	modulesOrder := make([]string, 0, len(requires))
	seen := make(map[string]bool)
	for _, r := range requires {
		if !seen[r.module] {
			seen[r.module] = true
			modulesOrder = append(modulesOrder, r.module)
		}
	}

	modulesTxt := filepath.Join(vendorDir, "modules.txt")
	if data, err := readBoundedFile(modulesTxt); err == nil {
		for _, line := range strings.Split(string(data), "\n") {
			line = strings.TrimSpace(line)
			if strings.HasPrefix(line, "# ") {
				fields := strings.Fields(line)
				if len(fields) >= 2 {
					m := fields[1]
					if !seen[m] {
						seen[m] = true
						modulesOrder = append(modulesOrder, m)
					}
				}
			}
		}
	}

	for _, mod := range modulesOrder {
		licPath, licData := findVendorLicense(vendorDir, mod)
		if licPath == "" {
			licenses = append(licenses, ModuleLicense{
				Module:  mod,
				License: "unknown",
				Source:  "none",
			})
			continue
		}
		detected := classifyLicense(string(licData))
		relLic := relPath(rootDir, licPath)
		licenses = append(licenses, ModuleLicense{
			Module:  mod,
			License: detected,
			Source:  relLic,
		})
		if !allowed[strings.ToUpper(detected)] {
			findings = append(findings, Finding{
				RuleID:   RuleR06,
				Severity: SeverityHigh,
				File:     relLic,
				Line:     1,
				Module:   mod,
				Message:  fmt.Sprintf("module %s has disallowed or unrecognized license %s in %s", mod, detected, relLic),
			})
		}
	}

	return findings, licenses, nil
}

func findVendorLicense(vendorDir, mod string) (string, []byte) {
	candidateNames := []string{"LICENSE", "LICENSE.md", "LICENSE.txt", "COPYING", "COPYING.txt"}
	modVendorPath := filepath.Join(vendorDir, filepath.FromSlash(mod))
	for _, name := range candidateNames {
		p := filepath.Join(modVendorPath, name)
		if data, err := readBoundedFile(p); err == nil {
			return p, data
		}
	}
	return "", nil
}

func classifyLicense(text string) string {
	upper := strings.ToUpper(text)
	switch {
	case strings.Contains(upper, "GNU AFFERO GENERAL PUBLIC LICENSE") || strings.Contains(upper, "AGPL-3.0") || strings.Contains(upper, "AGPLV3"):
		return "AGPL-3.0"
	case strings.Contains(upper, "GNU GENERAL PUBLIC LICENSE"):
		if strings.Contains(upper, "VERSION 2") {
			return "GPL-2.0"
		}
		return "GPL-3.0"
	case strings.Contains(upper, "GPL-3.0"):
		return "GPL-3.0"
	case strings.Contains(upper, "GPL-2.0"):
		return "GPL-2.0"
	case strings.Contains(upper, "GNU LESSER GENERAL PUBLIC LICENSE") || strings.Contains(upper, "LGPL-3.0") || strings.Contains(upper, "LGPL-2.1"):
		return "LGPL-3.0"
	case strings.Contains(upper, "MOZILLA PUBLIC LICENSE") || strings.Contains(upper, "MPL-2.0"):
		return "MPL-2.0"
	case strings.Contains(upper, "APACHE LICENSE") && strings.Contains(upper, "VERSION 2.0"), strings.Contains(upper, "APACHE-2.0"):
		return "Apache-2.0"
	case strings.Contains(upper, "MIT LICENSE"), strings.Contains(upper, "PERMISSION IS HEREBY GRANTED, FREE OF CHARGE"):
		return "MIT"
	case strings.Contains(upper, "ISC LICENSE"):
		return "ISC"
	case strings.Contains(upper, "REDISTRIBUTION AND USE IN SOURCE AND BINARY FORMS"):
		if strings.Contains(upper, "NEITHER THE NAME OF") || strings.Contains(upper, "3.") {
			return "BSD-3-Clause"
		}
		return "BSD-2-Clause"
	case strings.Contains(upper, "BSD-3-CLAUSE"):
		return "BSD-3-Clause"
	case strings.Contains(upper, "BSD-2-CLAUSE"):
		return "BSD-2-Clause"
	case strings.Contains(upper, "UNLICENSE"):
		return "Unlicense"
	default:
		return "unknown"
	}
}

func splitComment(raw string) (string, string) {
	idx := strings.Index(raw, "//")
	if idx < 0 {
		return raw, ""
	}
	return raw[:idx], raw[idx+2:]
}

func containsDeprecated(comment string) bool {
	lower := strings.ToLower(comment)
	return strings.Contains(lower, "deprecated")
}

func parseRequireSpec(spec string, lineNum int, comment string, isDeprecated bool) (reqEntry, bool) {
	fields := strings.Fields(spec)
	if len(fields) < 2 {
		return reqEntry{}, false
	}
	indirect := strings.Contains(strings.ToLower(comment), "indirect")
	return reqEntry{
		module:     strings.Trim(fields[0], `"`),
		version:    strings.Trim(fields[1], `"`),
		line:       lineNum,
		indirect:   indirect,
		deprecated: isDeprecated,
	}, true
}

func extractReplaceSourceAndLocal(spec string) (string, bool) {
	parts := strings.Split(spec, "=>")
	if len(parts) != 2 {
		return "", false
	}
	leftFields := strings.Fields(parts[0])
	rightFields := strings.Fields(parts[1])
	if len(leftFields) == 0 || len(rightFields) == 0 {
		return "", false
	}
	src := strings.Trim(leftFields[0], `"`)
	dst := strings.Trim(rightFields[0], `"`)
	return src, isLocalPath(dst)
}

func checkReplaceLine(relFile string, lineNum int, rootModule, spec string) (Finding, bool) {
	parts := strings.Split(spec, "=>")
	if len(parts) != 2 {
		return Finding{}, false
	}
	leftFields := strings.Fields(parts[0])
	rightFields := strings.Fields(parts[1])
	if len(leftFields) == 0 || len(rightFields) == 0 {
		return Finding{}, false
	}
	srcMod := strings.Trim(leftFields[0], `"`)
	dstTarget := strings.Trim(rightFields[0], `"`)

	if isLocalPath(dstTarget) {
		return Finding{
			RuleID:   RuleR01,
			Severity: SeverityHigh,
			File:     relFile,
			Line:     lineNum,
			Module:   srcMod,
			Message:  fmt.Sprintf("replace directive points %s to local filesystem path %s", srcMod, dstTarget),
		}, true
	}

	srcOrg := orgPrefix(srcMod)
	dstOrg := orgPrefix(dstTarget)
	rootOrg := orgPrefix(rootModule)

	if dstOrg != "" && dstOrg != srcOrg && (rootOrg == "" || dstOrg != rootOrg) {
		return Finding{
			RuleID:   RuleR01,
			Severity: SeverityHigh,
			File:     relFile,
			Line:     lineNum,
			Module:   srcMod,
			Message:  fmt.Sprintf("replace directive points %s to external fork %s", srcMod, dstTarget),
		}, true
	}
	return Finding{}, false
}

func isLocalPath(p string) bool {
	return strings.HasPrefix(p, "./") ||
		strings.HasPrefix(p, "../") ||
		strings.HasPrefix(p, "/") ||
		p == "." ||
		p == ".."
}

func orgPrefix(modPath string) string {
	segs := strings.Split(modPath, "/")
	if len(segs) >= 2 {
		return segs[0] + "/" + segs[1]
	}
	return ""
}

func firstSegment(modPath string) string {
	segs := strings.Split(modPath, "/")
	if len(segs) > 0 {
		return segs[0]
	}
	return modPath
}

func isVanityDomain(modPath string) bool {
	host := firstSegment(modPath)
	if !strings.Contains(host, ".") {
		return false
	}
	return !knownHosts[strings.ToLower(host)]
}

func relPath(rootDir, target string) string {
	rel, err := filepath.Rel(rootDir, target)
	if err != nil || rel == "." {
		return filepath.ToSlash(filepath.Base(target))
	}
	return filepath.ToSlash(rel)
}

func sortFindings(findings []Finding) {
	sort.Slice(findings, func(i, j int) bool {
		if findings[i].File != findings[j].File {
			return findings[i].File < findings[j].File
		}
		if findings[i].Line != findings[j].Line {
			return findings[i].Line < findings[j].Line
		}
		if findings[i].RuleID != findings[j].RuleID {
			return findings[i].RuleID < findings[j].RuleID
		}
		return findings[i].Module < findings[j].Module
	})
}

// FormatJSON renders the Report as deterministic indented JSON.
func FormatJSON(r *Report) ([]byte, error) {
	if r == nil {
		return nil, &Error{Code: ErrCodeUsage, Message: "report is nil"}
	}
	if r.Findings == nil {
		r.Findings = []Finding{}
	}
	if r.Licenses == nil {
		r.Licenses = []ModuleLicense{}
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(r); err != nil {
		return nil, &Error{Code: ErrCodeParse, Message: "failed to encode JSON", Cause: err}
	}
	return buf.Bytes(), nil
}

// FormatMarkdown renders the Report as a deterministic Markdown document.
func FormatMarkdown(r *Report) string {
	if r == nil {
		return ""
	}
	var sb strings.Builder
	sb.WriteString("# Go Dependencies Review Report\n\n")
	sb.WriteString(fmt.Sprintf("- **Target**: `%s`\n", r.Target))
	sb.WriteString(fmt.Sprintf("- **Modules analyzed**: %d\n", r.Summary.ModulesAnalyzed))
	sb.WriteString(fmt.Sprintf("- **Total findings**: %d (high: %d, medium: %d, low: %d)\n\n", r.Summary.TotalFindings, r.Summary.High, r.Summary.Medium, r.Summary.Low))

	sb.WriteString("## Findings\n\n")
	if len(r.Findings) == 0 {
		sb.WriteString("No findings detected.\n\n")
	} else {
		sb.WriteString("| Rule | Severity | Location | Module | Message |\n")
		sb.WriteString("| --- | --- | --- | --- | --- |\n")
		for _, f := range r.Findings {
			sb.WriteString(fmt.Sprintf("| `%s` | %s | `%s:%d` | `%s` | %s |\n", f.RuleID, f.Severity, f.File, f.Line, f.Module, f.Message))
		}
		sb.WriteString("\n")
	}

	sb.WriteString("## Licenses\n\n")
	if len(r.Licenses) == 0 {
		sb.WriteString("No dependencies recorded.\n\n")
	} else {
		sb.WriteString("| Module | License | Source |\n")
		sb.WriteString("| --- | --- | --- |\n")
		for _, lic := range r.Licenses {
			sb.WriteString(fmt.Sprintf("| `%s` | `%s` | `%s` |\n", lic.Module, lic.License, lic.Source))
		}
		sb.WriteString("\n")
	}

	sb.WriteString("## Next Steps\n\n")
	for _, s := range r.Summary.Suggestions {
		sb.WriteString(fmt.Sprintf("- %s\n", s))
	}
	return sb.String()
}

// RunCLI executes the command-line interface with args and writes output to stdout/stderr.
// Returns exit code 0 (clean), 1 (findings matching threshold), or 2 (usage error).
func RunCLI(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintln(stderr, "usage: go-deps-review scan <path> [--format json|md] [--licenses allow.txt] [--fail-on low|medium|high]")
		return 2
	}

	cmd := args[0]
	if cmd == "-h" || cmd == "--help" || cmd == "help" {
		fmt.Fprintln(stdout, "usage: go-deps-review scan <path> [--format json|md] [--licenses allow.txt] [--fail-on low|medium|high]")
		return 0
	}

	var rest []string
	if cmd == "scan" {
		rest = args[1:]
	} else if !strings.HasPrefix(cmd, "-") {
		rest = args
	} else {
		fmt.Fprintf(stderr, "error: unknown command or flag %q\n", cmd)
		return 2
	}

	format := "md"
	licensesFile := ""
	failOn := SeverityLow
	target := ""

	for i := 0; i < len(rest); i++ {
		arg := rest[i]
		switch arg {
		case "--format", "-f":
			if i+1 >= len(rest) {
				fmt.Fprintln(stderr, "error: --format requires a value (json|md)")
				return 2
			}
			i++
			format = rest[i]
		case "--licenses":
			if i+1 >= len(rest) {
				fmt.Fprintln(stderr, "error: --licenses requires a file path")
				return 2
			}
			i++
			licensesFile = rest[i]
		case "--fail-on":
			if i+1 >= len(rest) {
				fmt.Fprintln(stderr, "error: --fail-on requires a severity (low|medium|high)")
				return 2
			}
			i++
			failOn = Severity(strings.ToLower(rest[i]))
		default:
			if strings.HasPrefix(arg, "--format=") {
				format = strings.TrimPrefix(arg, "--format=")
			} else if strings.HasPrefix(arg, "--licenses=") {
				licensesFile = strings.TrimPrefix(arg, "--licenses=")
			} else if strings.HasPrefix(arg, "--fail-on=") {
				failOn = Severity(strings.ToLower(strings.TrimPrefix(arg, "--fail-on=")))
			} else if strings.HasPrefix(arg, "-") {
				fmt.Fprintf(stderr, "error: unknown flag %q\n", arg)
				return 2
			} else if target == "" {
				target = arg
			} else {
				fmt.Fprintf(stderr, "error: unexpected argument %q\n", arg)
				return 2
			}
		}
	}

	if target == "" {
		fmt.Fprintln(stderr, "error: target path is required")
		return 2
	}
	if format != "json" && format != "md" {
		fmt.Fprintf(stderr, "error: unsupported --format %q (want json or md)\n", format)
		return 2
	}
	threshold, ok := SeverityRank(failOn)
	if !ok {
		fmt.Fprintf(stderr, "error: invalid --fail-on severity %q (want low, medium, or high)\n", failOn)
		return 2
	}

	report, err := Scan(target, Options{
		Format:       format,
		LicensesFile: licensesFile,
		FailOn:       failOn,
	})
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 2
	}

	if format == "json" {
		out, err := FormatJSON(report)
		if err != nil {
			fmt.Fprintf(stderr, "error: %v\n", err)
			return 2
		}
		_, _ = stdout.Write(out)
	} else {
		_, _ = io.WriteString(stdout, FormatMarkdown(report))
	}

	for _, f := range report.Findings {
		rank, _ := SeverityRank(f.Severity)
		if rank >= threshold {
			return 1
		}
	}
	return 0
}
