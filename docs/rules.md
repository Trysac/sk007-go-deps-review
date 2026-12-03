# Rules Reference

Every rule is evaluated deterministically from local files without network requests.

## SK007-R01 — Replace Directive to Local Path or External Fork

- **Severity**: `high`
- **What**: Flags `replace` directives in `go.mod` or `go.work` that point to a local filesystem path (`./`, `../`, `/`) or to a module under a different organization than both the original dependency and the root module.
- **Why**: Local paths break builds outside the author's machine, and external forks bypass upstream review and version tagging.
- **Fix**: Upstream the patch and require an immutable tagged release from the canonical module path.
- **Heuristic caveat**: Organization comparison uses the first two path segments (`host/owner`); legitimate migrations to a new organization should be updated in `require` directly instead of `replace`.

## SK007-R02 — Dependency Pinned to a Pseudo-Version

- **Severity**: `medium`
- **What**: Flags `require` entries using a Go pseudo-version (`-YYYYMMDDhhmmss-abcdef123456`).
- **Why**: Pseudo-versions reference arbitrary commits without semantic stability guarantees or release notes.
- **Fix**: Pin the dependency to a tagged semantic version (`vX.Y.Z`).
- **Heuristic caveat**: Projects without upstream tags must use pseudo-versions until upstream publishes a tag.

## SK007-R03 — Module Missing from `go.sum`

- **Severity**: `high`
- **What**: Flags required modules that have no checksum entry in `go.sum` (unless replaced by a local path).
- **Why**: Missing checksums indicate an incomplete or tampered module state that will fail `go build -mod=readonly`.
- **Fix**: Run `go mod tidy` and commit the updated `go.sum`.
- **Heuristic caveat**: Checks module presence in `go.sum` offline without re-computing cryptographic directory hashes.

## SK007-R04 — Vanity Import Domain Not in Known Hosting List

- **Severity**: `medium`
- **What**: Flags dependencies whose domain is not in the standard hosting set (`github.com`, `gitlab.com`, `bitbucket.org`, `golang.org`, `google.golang.org`, `gopkg.in`, `sr.ht`, `codeberg.org`).
- **Why**: Custom vanity domains rely on DNS and HTTPS meta-tag redirects controlled by a single domain owner; domain expiration can lead to dependency hijacking.
- **Fix**: Verify ownership and SLA of the vanity domain or vendor the dependency.
- **Heuristic caveat**: Well-known community vanity domains (`k8s.io`, `go.uber.org`) are surfaced for explicit review unless vendored and audited.

## SK007-R05 — Direct Dependency on `v0.x`

- **Severity**: `medium`
- **What**: Flags direct (`// indirect` absent) dependencies pinned to a `v0.x.y` semantic version.
- **Why**: In Go SemVer, `v0.x` allows breaking API and behavioral changes in minor or patch upgrades.
- **Fix**: Upgrade to a `v1+` release where available or isolate the dependency behind an internal adapter.
- **Heuristic caveat**: Only direct dependencies are flagged; transitive `// indirect` `v0.x` modules are ignored to reduce noise.

## SK007-R06 — Vendor License Outside Allowed List

- **Severity**: `high`
- **What**: Inspects `vendor/<module>/LICENSE*` and `COPYING*` files and flags licenses not present in the allowed list.
- **Why**: Copyleft (`GPL`, `AGPL`) or unrecognized licenses in vendored dependencies can impose incompatible distribution obligations.
- **Fix**: Replace the dependency or add approved exceptions via `--licenses allow.txt`.
- **Heuristic caveat**: Only inspects local `vendor/` files. When a module has no local license file, its license is recorded as `unknown` without raising `SK007-R06`.

## SK007-R07 — `retract` Directive or `Deprecated` Comment

- **Severity**: `low`
- **What**: Flags `retract` directives and `// Deprecated:` comments in `go.mod`.
- **Why**: Retracted versions and deprecated modules signal known defects or abandoned maintenance.
- **Fix**: Migrate away from deprecated modules and avoid publishing or consuming retracted versions.
- **Heuristic caveat**:Offline analysis only sees `retract` and `Deprecated` annotations present in the local `go.mod` files.
