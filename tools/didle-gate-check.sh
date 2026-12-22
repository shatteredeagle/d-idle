#!/usr/bin/env bash
# Pre-publish gate table of a d.idle tag (docs/process/didle-promote-rc-to-stable.md section 1), data-driven from
# release/gates.json. Reads files only; runs nothing, publishes nothing.
#   didle-gate-check.sh TAG [GATES_JSON] [RELEASE_JSON]     (run from the repo root; evidence paths are relative to it)
# Prints one line per gate: ID STATE title, STATE = MET | PARTIAL | MISSING. Exit 1 when channel is stable and any gate is
# MISSING (PARTIAL passes with a warning); an rc channel only warns. Exit 2 on bad usage or input.
# A gate is MET when every pattern matches a file and each matched file holds the gate's marker line. A gate with a null marker
# is PARTIAL even when its files exist (a file alone proves nothing) unless its row says "mode": "exists-ok".
# Also prints the ship digest line (report-only WARN on a mismatch with gates.json ship_digest).
# Test: tools/didle-gate-check_test.sh.
set -eu
die() { echo "didle-gate-check: $*" >&2; exit 2; }
tag=${1:-}; gates=${2:-release/gates.json}; rel=${3:-release/release.json}
[ -n "$tag" ] || die "usage: didle-gate-check.sh TAG [GATES_JSON] [RELEASE_JSON]"
printf '%s' "$tag" | grep -Eq '^didle-v[0-9]+\.[0-9]+\.[0-9]+$' || die "tag must look like didle-vX.Y.Z"
[ -f "$gates" ] || die "no $gates"; [ -f "$rel" ] || die "no $rel"
version=${tag#didle-v}
[ "$(jq -r .version "$rel")" = "$version" ] || die "release.json version differs from the tag"
channel=$(jq -r .channel "$rel")
case $channel in stable|rc) ;; *) die "channel must be stable or rc, got: $channel" ;; esac
soaked=$(jq -r '.soaked_version // empty' "$gates"); [ -n "$soaked" ] || die "gates.json lacks soaked_version"
n=$(jq '.gates | length' "$gates"); [ "$n" -gt 0 ] || die "gates.json has no gates"
missing=0; partial=0
echo "gate table for $tag (channel $channel)"
for i in $(seq 0 $((n - 1))); do
  id=$(jq -r ".gates[$i].id" "$gates"); title=$(jq -r ".gates[$i].title" "$gates")
  marker=$(jq -r ".gates[$i].marker // empty" "$gates"); mode=$(jq -r ".gates[$i].mode // empty" "$gates")
  found=0; bare=0; gap=0; npat=0
  while IFS= read -r pat; do
    [ -n "$pat" ] || continue
    npat=$((npat + 1)); pat=${pat//\{version\}/$version}; pat=${pat//\{soaked\}/$soaked}
    hits=0
    for f in $pat; do
      [ -f "$f" ] || continue
      hits=$((hits + 1))
      if { [ -z "$marker" ] && [ "$mode" = exists-ok ]; } || { [ -n "$marker" ] && grep -Eq -e "$marker" "$f"; }; then found=$((found + 1)); else bare=$((bare + 1)); fi
    done
    [ "$hits" -gt 0 ] || gap=$((gap + 1))
  done < <(jq -r ".gates[$i].files[]" "$gates")
  [ "$npat" -gt 0 ] || die "gate $id lists no files"
  if [ "$found" -eq 0 ] && [ "$bare" -eq 0 ]; then st=MISSING
  elif [ "$gap" -eq 0 ] && [ "$bare" -eq 0 ]; then st=MET
  else st=PARTIAL; fi
  case $st in MISSING) missing=$((missing + 1)) ;; PARTIAL) partial=$((partial + 1)) ;; esac
  printf '%-3s %-8s %s\n' "$id" "$st" "$title"
done
echo "missing=$missing partial=$partial"
# Shipped-closure digest (docs/process/ship-digest.md): report-only. A mismatch with gates.json ship_digest is a WARN
# line; it changes the exit code only when gates.json sets ship_digest_blocking to true (a later owner decision).
# SHIP_DIGEST overrides the computed value (tests); no go tool or no ship_digest recorded is reported, not an error.
ship=${SHIP_DIGEST:-}
[ -n "$ship" ] || ship=$(go run ./cmd/effcfg --digest --short 2>/dev/null) || ship=
want=$(jq -r '.ship_digest // empty' "$gates"); blocking=$(jq -r '.ship_digest_blocking // false' "$gates")
digest_block=0
if [ -z "$ship" ]; then echo "ship digest: unavailable (no go tool or not run from the repo root)"
elif [ -z "$want" ]; then echo "ship digest: $ship (no ship_digest recorded in gates.json)"
elif [ "$ship" = "$want" ]; then echo "ship digest: $ship matches gates.json"
else
  echo "WARN ship digest $ship differs from gates.json ship_digest $want (go run ./cmd/effcfg --digest-diff <evidence commit> HEAD lists the files)"
  [ "$blocking" = true ] && digest_block=1
fi
if [ "$digest_block" = 1 ] && [ "$channel" = stable ]; then
  echo "didle-gate-check: STABLE release blocked, ship digest mismatch (ship_digest_blocking is true)" >&2; exit 1
fi
if [ "$missing" -gt 0 ]; then
  if [ "$channel" = stable ]; then echo "didle-gate-check: STABLE release blocked, $missing gate(s) MISSING" >&2; exit 1; fi
  echo "didle-gate-check: warning, rc release with $missing gate(s) MISSING" >&2
fi
exit 0
