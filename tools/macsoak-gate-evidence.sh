#!/usr/bin/env bash
# Turns the two bound macOS soaks of the 0.1.6 draft into the body of gate G3 evidence (release/gates.json, G3 matches
# docs/probes/mac-soak-{soaked}-*.md and the marker line `^GATE G3: MET`). Reads files only; judges with tools/macsoak.sh --verdict-only.
#   tools/macsoak-gate-evidence.sh --fetch [DEST]      copy the two out/ folders from the M4 (read-only, via `labrun $MAC_LABRUN_HOST`, no default: name the Mac worker) into DEST
#                                                      (default ~/.cache/g3prep/final; must be under $HOME). Never touches the game folders.
#   tools/macsoak-gate-evidence.sh RUN_C_OUT RUN_D_OUT  print the draft probe body on stdout (verdict lines, BINDING check, GATE G3 line)
# C = the shipped config soak (TRIP_SHIPPED=1): passes when parked cleanly (playcap parked=true seen, ADR 0036), h4 floor record-only,
#     verdict criteria 1-6, 8, 9 PASS and 7 not FAIL. D = the stand-in soak: counts only as a full 8 h run (planned samples x interval
#     >= 8 h, all samples taken, clean stop) with no hard tripwire (no TRIPWIRE line, criterion 8 not FAIL).
# The GATE G3: MET line is printed ONLY when both hold and both binding checks pass; otherwise `GATE G3: PARTIAL (reason)`.
# Env: STANDIN_RUN=E fetches run-E in place of run-D (run-D was aborted by the old h4 floor; for the judge pass the dirs, any letter works).
#      BIND_SHA, BIND_BOT, BIND_CFG override the expected binding (defaults: the 0.1.6 draft); RUN_DATE names the file hint.
set -eu
here=$(cd "$(dirname "$0")" && pwd)
BIND_SHA=${BIND_SHA:-9860ced38cffd8a9781777bede1fcdaad470b29ae0765015be9a67ffaa5b89fc}
BIND_BOT=${BIND_BOT:-1767faa24}
BIND_CFG=${BIND_CFG:-bfaf8094fdc6}
RUN_DATE=${RUN_DATE:-$(date +%F)}

if [ "${1:-}" = --fetch ]; then
  dest=${2:-$HOME/.cache/g3prep/final}
  case $dest in "$HOME"/*) ;; *) echo "fetch: DEST must be under \$HOME (labrun mirrors paths under it)" >&2; exit 2 ;; esac
  [ -n "${MAC_LABRUN_HOST:-}" ] || { echo "fetch: set MAC_LABRUN_HOST to the labrun name of the Mac worker" >&2; exit 2; }
  stand=${STANDIN_RUN:-D}; case $stand in [A-Z]) ;; *) echo "fetch: STANDIN_RUN must be one letter" >&2; exit 2 ;; esac
  for r in C "$stand"; do
    mkdir -p "$dest/run-$r"; cd "$dest/run-$r"
    # the out/ folder only (samples.log, d2bot.log copies, verdict.txt, BINDING.md); base64 keeps labrun's header lines out of the data
    labrun "$MAC_LABRUN_HOST" -- sh -c "cd ~/macsoak-0.1.6/run-$r/out && tar cf - . | base64" 2>/dev/null | grep -v '^labrun:' | base64 -d | tar xf - 
    chmod 700 .; chmod 600 samples.log 2>/dev/null || true
    echo "fetched run-$r: $(ls | wc -l) files in $dest/run-$r"
  done
  exit 0
fi

[ $# -eq 2 ] || { echo "usage: macsoak-gate-evidence.sh RUN_C_OUT RUN_D_OUT | --fetch [DEST]" >&2; exit 2; }
cdir=$1 ddir=$2
for d in "$cdir" "$ddir"; do [ -f "$d/samples.log" ] || { echo "no $d/samples.log" >&2; exit 2; }; done

reasons=""
why() { reasons="${reasons:+$reasons; }$1"; }

# verdict_of DIR SHIPPED: the verdict line (stdout)
verdict_of() { TRIP_SHIPPED=$2 "$here/macsoak.sh" --verdict-only "$1"; }
crit() { printf '%s' "$1" | sed -n "s/.* $2=\([^ ]*\).*/\1/p" | head -n 1; }
# criterion 8 can hold spaces inside FAIL(...): take it up to " 9-config="
crit8() { printf '%s' "$1" | sed -n 's/.* 8-tripwires=\(.*\) 9-config=.*/\1/p'; }

# runinfo DIR: finished flag, samples taken/planned, hours planned
planned_of() { sed -n 's/.*planned \([0-9]*\) samples x \([0-9]*\)s.*/\1 \2/p' "$1/samples.log" | head -n 1; }
taken_of() { grep -o ' sample [0-9]* of [0-9]*$' "$1/samples.log" | tail -n 1 | sed 's/^ sample //; s/ of / /'; }
finished() { grep -q 'stop exit' "$1/samples.log"; }

binding_check() { # DIR LABEL -> echoes OK or reasons
  b=$(grep ' binding at=' "$1/samples.log" || true)
  [ -n "$b" ] || { echo "no binding line"; return; }
  bad=""
  printf '%s\n' "$b" | grep -q "bundle_sha256=$BIND_SHA" || bad="$bad bundle sha differs;"
  [ "$(printf '%s\n' "$b" | grep -vc "bundle_sha256=$BIND_SHA")" = 0 ] || bad="$bad a binding line has another sha;"
  [ "$(printf '%s\n' "$b" | grep -vc " bot=$BIND_BOT")" = 0 ] || bad="$bad bot commit is not $BIND_BOT;"
  [ "$(printf '%s\n' "$b" | grep -vc " cfg=$BIND_CFG expected=$BIND_CFG features=ok")" = 0 ] || bad="$bad cfg is not $BIND_CFG or features check not ok;"
  [ -z "$bad" ] && echo OK || echo "${bad# }"
}

vc=$(verdict_of "$cdir" 1); vd=$(verdict_of "$ddir" 0)
bc=$(binding_check "$cdir"); bd=$(binding_check "$ddir")

# ---- C: shipped soak, parked cleanly
c_ok=1
if ! finished "$cdir"; then c_ok=0; why "run C not finished (no stop line; $(taken_of "$cdir" | sed 's/ / of /') samples)"; fi
for k in 1-no-crash 3-memory 4-deaths 5-clean-stop 6-disk 9-config; do
  [ "$(crit "$vc" "$k")" = PASS ] || { c_ok=0; why "C $k=$(crit "$vc" "$k")"; }
done
# a hero parked from the start leaves under two judged samples: UNKNOWN is fine there, FAIL never (checked with the park line below)
case $(crit "$vc" 2-no-stall) in PASS) ;; UNKNOWN) grep -q 'playcap .*parked=true' "$cdir/samples.log" || { c_ok=0; why "C 2-no-stall=UNKNOWN"; } ;; *) c_ok=0; why "C 2-no-stall=$(crit "$vc" 2-no-stall)" ;; esac
[ "$(crit "$vc" 7-points-spent)" != FAIL ] || { c_ok=0; why "C 7-points-spent=FAIL"; }
c8=$(crit8 "$vc"); [ "$c8" = PASS ] || { c_ok=0; why "C 8-tripwires=$c8"; }
grep -q 'playcap .*parked=true' "$cdir/samples.log" || { c_ok=0; why "C never parked (no playcap parked=true)"; }
[ "$bc" = OK ] || { c_ok=0; why "C binding: $bc"; }

# ---- D: stand-in soak, full 8 h, no hard tripwire
d_ok=1
read -r pn pi <<EOF2 || true
$(planned_of "$ddir")
EOF2
if [ -z "${pn:-}" ]; then d_ok=0; why "D planned duration unknown"
elif [ $((pn * pi)) -lt 28800 ]; then d_ok=0; why "D planned only $((pn * pi / 60)) min, not 8 h"; fi
if ! finished "$ddir"; then d_ok=0; why "D run not finished (no stop line; $(taken_of "$ddir" | sed 's/ / of /') samples)"
else
  read -r tk tn <<EOF3 || true
$(taken_of "$ddir")
EOF3
  [ "${tk:-0}" = "${tn:-1}" ] || { d_ok=0; why "D ended at sample $tk of $tn"; }
  [ "$(crit "$vd" 5-clean-stop)" = PASS ] || { d_ok=0; why "D 5-clean-stop=$(crit "$vd" 5-clean-stop)"; }
fi
if grep -q ' TRIPWIRE: ' "$ddir/samples.log"; then d_ok=0; why "D hard tripwire fired"; fi
d8=$(crit8 "$vd"); case $d8 in FAIL*) d_ok=0; why "D 8-tripwires=$d8" ;; esac
for k in 1-no-crash 2-no-stall 3-memory 4-deaths 9-config; do
  case $(crit "$vd" "$k") in FAIL*) d_ok=0; why "D $k=FAIL" ;; esac
done
[ "$bd" = OK ] || { d_ok=0; why "D binding: $bd"; }

running=""; : "${running}"
if ! finished "$cdir" || ! finished "$ddir"; then running="run not finished"; fi

# ---- output
echo "# Mac 8 h soak of the bound 0.1.6 release candidate bundle (M4, $RUN_DATE)"
echo
echo "> status: DRAFT body from tools/macsoak-gate-evidence.sh; check the numbers, add the Things to know, then commit as docs/probes/mac-soak-0.1.6-rc-bound-$RUN_DATE.md. Tags: V = verified (how), U = unverified."
echo
echo "## Binding"
echo
echo "- expected: bundle sha256 \`$BIND_SHA\`, bot commit \`$BIND_BOT\`, effective config hash \`$BIND_CFG\` (features check ok)."
echo "- C: $bc. D: $bd. (V: the \`binding\` lines of each samples.log, at start and end.)"
echo
echo "## Runs"
echo
echo "- C, shipped config (TRIP_SHIPPED=1, no player; the play-time cap parks the hero): $(taken_of "$cdir" | sed 's/ / of /') samples, $(finished "$cdir" && echo stopped || echo "$running")."
echo "- D, stand-in player (DIDLE_DEV=1, SOAK_TAP_S=1200): $(taken_of "$ddir" | sed 's/ / of /') samples, planned ${pn:-?} x ${pi:-?} s, $(finished "$ddir" && echo stopped || echo "$running")."
echo
echo "## Verdict lines (macsoak.sh --verdict-only, V)"
echo
echo '```'
echo "C: $vc"
echo "D: $vd"
echo '```'
echo
echo "Owner rule applied to C: the shipped soak passes when the hero parks cleanly; the h4 clvl floor is record-only."
echo
echo "## Gate"
echo
if [ "$c_ok" = 1 ] && [ "$d_ok" = 1 ]; then
  echo "GATE G3: MET (shipped soak C parked cleanly, stand-in soak D ran the full 8 h without a hard tripwire, both bound to $BIND_BOT / $BIND_CFG)"
else
  echo "GATE G3: PARTIAL (${reasons:-unknown})"
fi
