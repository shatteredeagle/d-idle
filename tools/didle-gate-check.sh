#!/usr/bin/env bash
# Pre-publish gate table of a d.idle tag (docs/process/didle-promote-rc-to-stable.md section 1), data-driven from
# release/gates.json. Reads files only; runs nothing, publishes nothing.
#   didle-gate-check.sh TAG [GATES_JSON] [RELEASE_JSON]     (run from the repo root; evidence paths are relative to it)
# Prints one line per gate: ID STATE title, STATE = MET | PARTIAL | MISSING | STALE (per-class gates only). Exit 1 when channel is stable and any gate is
# MISSING (PARTIAL passes with a warning); an rc channel only warns. Exit 2 on bad usage or input.
# A gate is MET when every pattern matches a file and each matched file holds the gate's marker line. A gate with a null marker
# is PARTIAL even when its files exist (a file alone proves nothing) unless its row says "mode": "exists-ok".
# A gate with "classes" (G1) is per class: each class has files, an optional marker and an optional impact_note; a class whose
# evidence is MET and whose impact note has `verdict: must be re-run` is STALE (non-blocking on rc, blocking on stable);
# `verdict: stays valid` keeps it MET. The gate row shows the worst class, one indented line per class follows.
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
# eval_files MARKER MODE: reads file patterns on stdin, prints MET | PARTIAL | MISSING (NOFILES when empty).
eval_files() {
  local marker=$1 mode=$2 found=0 bare=0 gap=0 npat=0 pat hits f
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
  done
  if [ "$npat" -eq 0 ]; then echo NOFILES
  elif [ "$found" -eq 0 ] && [ "$bare" -eq 0 ]; then echo MISSING
  elif [ "$gap" -eq 0 ] && [ "$bare" -eq 0 ]; then echo MET
  else echo PARTIAL; fi
}
missing=0; partial=0; stale=0
echo "gate table for $tag (channel $channel)"
for i in $(seq 0 $((n - 1))); do
  id=$(jq -r ".gates[$i].id" "$gates"); title=$(jq -r ".gates[$i].title" "$gates")
  marker=$(jq -r ".gates[$i].marker // empty" "$gates"); mode=$(jq -r ".gates[$i].mode // empty" "$gates")
  if [ "$(jq ".gates[$i].classes | length" "$gates")" -gt 0 ]; then
    # per-class gate (G1): row = MISSING if any class is, else STALE, else PARTIAL, else MET
    st=MET; lines=""; nc=$(jq ".gates[$i].classes | length" "$gates")
    for c in $(seq 0 $((nc - 1))); do
      cname=$(jq -r ".gates[$i].classes[$c].class" "$gates")
      cmarker=$(jq -r ".gates[$i].classes[$c].marker // empty" "$gates"); [ -n "$cmarker" ] || cmarker=$marker
      cstate=$(jq -r ".gates[$i].classes[$c].files[]?" "$gates" | eval_files "$cmarker" "")
      [ "$cstate" != NOFILES ] || die "gate $id class $cname lists no files"
      note=$(jq -r ".gates[$i].classes[$c].impact_note // empty" "$gates")
      if [ "$cstate" = MET ] && [ -n "$note" ]; then
        # carry-forward (owner 2026-12-27): the impact note's verdict decides; a missing note or verdict is PARTIAL
        if [ -f "$note" ] && grep -Eiq 'verdict: *must be re-run' "$note"; then cstate=STALE
        elif [ -f "$note" ] && grep -Eiq 'verdict: *(stays valid|stands)' "$note"; then cstate=MET
        else cstate=PARTIAL; fi
      fi
      [ "$cstate" != STALE ] || stale=$((stale + 1))
      lines="$lines$(printf '    %-3s %-12s %s' "$id" "$cname" "$cstate")
"
      case "$st/$cstate" in */MISSING) st=MISSING ;; MISSING/*) ;; */STALE) st=STALE ;; STALE/*) ;; */PARTIAL) st=PARTIAL ;; esac
    done
    case $st in MISSING) missing=$((missing + 1)) ;; PARTIAL) partial=$((partial + 1)) ;; esac
    printf '%-3s %-8s %s\n' "$id" "$st" "$title"; printf '%s' "$lines"
    continue
  fi
  st=$(jq -r ".gates[$i].files[]" "$gates" | eval_files "$marker" "$mode")
  [ "$st" != NOFILES ] || die "gate $id lists no files"
  case $st in MISSING) missing=$((missing + 1)) ;; PARTIAL) partial=$((partial + 1)) ;; esac
  printf '%-3s %-8s %s\n' "$id" "$st" "$title"
done
if [ "$stale" -gt 0 ]; then echo "missing=$missing partial=$partial stale=$stale"; else echo "missing=$missing partial=$partial"; fi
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
if [ "$stale" -gt 0 ]; then
  if [ "$channel" = stable ]; then echo "didle-gate-check: STABLE release blocked, $stale class(es) STALE (re-run the class evidence, docs/process/cut-0.1.11-checklist.md section 0b)" >&2; exit 1; fi
  echo "didle-gate-check: warning, rc release with $stale class(es) STALE (non-blocking for rc)" >&2
fi
if [ "$missing" -gt 0 ]; then
  if [ "$channel" = stable ]; then echo "didle-gate-check: STABLE release blocked, $missing gate(s) MISSING" >&2; exit 1; fi
  echo "didle-gate-check: warning, rc release with $missing gate(s) MISSING" >&2
fi
exit 0
