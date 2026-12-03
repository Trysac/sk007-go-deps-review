#!/bin/sh
set -eu

if [ "$#" -lt 1 ]; then
  echo "usage: review.sh <path-to-dir-or-go.mod>" >&2
  exit 2
fi

target="$1"
if [ -d "$target" ]; then
  gomod="$target/go.mod"
  gosum="$target/go.sum"
elif [ -f "$target" ] && [ "$(basename "$target")" = "go.mod" ]; then
  gomod="$target"
  gosum="$(dirname "$target")/go.sum"
else
  echo "error: go.mod not found at $target" >&2
  exit 2
fi

if [ ! -f "$gomod" ]; then
  echo "error: go.mod not found at $gomod" >&2
  exit 2
fi

if [ ! -f "$gosum" ]; then
  gosum="/dev/null"
fi

gomod=$(printf '%s\n' "$gomod" | tr '\\' '/')
gosum=$(printf '%s\n' "$gosum" | tr '\\' '/')

awk -v gomod="$gomod" -v gosum="$gosum" '
BEGIN {
  findings = 0
  while ((getline line < gosum) > 0) {
    n = split(line, parts, /[ \t]+/)
    if (n >= 3) {
      sum_present[parts[1]] = 1
    }
  }
  close(gosum)
  block = ""
  root_org = ""
}
{
  raw = $0
  sub(/\/\/.*$/, "", raw)
  gsub(/^[ \t]+|[ \t]+$/, "", raw)
  if (raw == "") {
    next
  }
  if (raw == ")") {
    block = ""
    next
  }
  if (raw ~ /^module[ \t]+/) {
    sub(/^module[ \t]+/, "", raw)
    gsub(/"/, "", raw)
    m = split(raw, segs, "/")
    if (m >= 2) {
      root_org = segs[1] "/" segs[2]
    }
    next
  }
  if (raw ~ /^require[ \t]*\($/) {
    block = "require"
    next
  }
  if (raw ~ /^replace[ \t]*\($/) {
    block = "replace"
    next
  }
  if (raw ~ /^require[ \t]+/) {
    sub(/^require[ \t]+/, "", raw)
    handle_require(raw, FNR)
    next
  }
  if (raw ~ /^replace[ \t]+/) {
    sub(/^replace[ \t]+/, "", raw)
    handle_replace(raw, FNR)
    next
  }
  if (block == "require") {
    handle_require(raw, FNR)
    next
  }
  if (block == "replace") {
    handle_replace(raw, FNR)
    next
  }
}
function handle_replace(spec, line_no,   sides, left_n, left_p, right_n, right_p, src, dst, s_n, s_segs, d_n, d_segs, src_org, dst_org) {
  if ( split(spec, sides, "=>") != 2 ) {
    return
  }
  left_n = split(sides[1], left_p, /[ \t]+/)
  right_n = split(sides[2], right_p, /[ \t]+/)
  src = left_p[1]
  dst = right_p[1]
  if (src == "" && left_n >= 2) src = left_p[2]
  if (dst == "" && right_n >= 2) dst = right_p[2]
  if (dst ~ /^(\.\/|\.\.\/|\/|\.$|\.\.$)/) {
    local_replace[src] = 1
    printf "%s:%d: SK007-R01 replace directive points %s to local path %s\n", gomod, line_no, src, dst
    findings++
    return
  }
  s_n = split(src, s_segs, "/")
  d_n = split(dst, d_segs, "/")
  src_org = (s_n >= 2) ? s_segs[1] "/" s_segs[2] : ""
  dst_org = (d_n >= 2) ? d_segs[1] "/" d_segs[2] : ""
  if (dst_org != "" && dst_org != src_org && (root_org == "" || dst_org != root_org)) {
    printf "%s:%d: SK007-R01 replace directive points %s to external fork %s\n", gomod, line_no, src, dst
    findings++
  }
}
function handle_require(spec, line_no,   parts, mod, ver) {
  if (split(spec, parts, /[ \t]+/) < 2) {
    return
  }
  mod = parts[1]
  ver = parts[2]
  req_count++
  req_mod[req_count] = mod
  req_ver[req_count] = ver
  req_line[req_count] = line_no
  if (ver ~ /-[0-9]{14}-[0-9a-f]{12}/) {
    printf "%s:%d: SK007-R02 dependency %s uses pseudo-version %s\n", gomod, line_no, mod, ver
    findings++
  }
}
END {
  for (i = 1; i <= req_count; i++) {
    m = req_mod[i]
    v = req_ver[i]
    ln = req_line[i]
    if (!(m in local_replace) && !(m in sum_present)) {
      printf "%s:%d: SK007-R03 module %s (%s) missing from go.sum\n", gomod, ln, m, v
      findings++
    }
  }
  if (findings > 0) {
    exit 1
  }
  exit 0
}
' "$gomod"
