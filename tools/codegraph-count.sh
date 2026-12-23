#!/bin/bash
# Count codegraph usage lines ("codegraph: Q -> A -> matched grep? y|n") in cards and probe docs.
# Usage: tools/codegraph-count.sh [ROOT] (default: the repo root). Exit 0.
root=${1:-$(cd "$(dirname "$0")/.." && pwd)}
pat='codegraph: .* -> .* -> matched grep\? [yn]'
files=$(grep -rEl "$pat" "$root/backlog/tasks" "$root/docs/probes" 2>/dev/null | sort)
lines=$(grep -rhEo "$pat" "$root/backlog/tasks" "$root/docs/probes" 2>/dev/null)
total=$(printf '%s' "$lines" | grep -c .)
y=$(printf '%s' "$lines" | grep -c 'matched grep? y')
n=$(printf '%s' "$lines" | grep -c 'matched grep? n')
echo "codegraph usage lines: total $total, matched y $y, matched n $n"
[ -n "$files" ] && printf '%s\n' "$files" | head -20 | sed "s|^$root/||"
exit 0
