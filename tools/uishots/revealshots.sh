#!/bin/sh
# Reveal animation pictures from the fixture viewer (card revealanim): tools/uishots/revealshots.sh [OUTDIR]
# Stages freeze, hang, card, fly (and card with reduced motion) at 1200 and 390 px wide; heavy (headless Chrome, long lane).
cd "$(dirname "$0")/../.." || exit 2
. tools/lib/heavy-guard.sh
heavy_guard revealshots || exit $?
bin=$(mktemp -d); trap 'kill $sp 2>/dev/null; rm -rf "$bin"' EXIT
chrome=$(command -v google-chrome-stable || command -v chromium) || exit 2
go build -o "$bin/uishots" ./tools/uishots || exit 2
timeout 120 "$bin/uishots" serve -addr 127.0.0.1:18978 >"$bin/s.log" 2>&1 &
sp=$!; sleep 3
out=${1:-docs/ui/reveal-anim}; mkdir -p "$out"
for sz in 1200x800 390x844; do
 for st in freeze hang card fly card-reduced; do
  q="stage=${st%-reduced}"; [ "$st" = card-reduced ] && q="$q&reduced=1"
  timeout 60 $chrome --headless=new --no-sandbox --disable-gpu --hide-scrollbars --user-data-dir=$bin/p$sz --window-size=${sz%x*},${sz#*x} --virtual-time-budget=4000 --screenshot=$out/reveal-$st-$sz.png "http://127.0.0.1:18978/__reveal?$q" >/dev/null 2>&1
 done
done
ls "$out"
