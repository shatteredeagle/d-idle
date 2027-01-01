#!/bin/bash
# Tests for tools/provingground/nightly.sh: --exec runs at midday (no window gate since 2027-01-01). No game, nothing real started.
set -u
here=$(cd "$(dirname "$0")" && pwd); T=$(mktemp -d); trap 'rm -rf "$T"' EXIT; fail=0
ok() { echo "ok   $*"; }; bad() { echo "FAIL $*"; fail=1; }
mkdir "$T/bin"
# a date that always says 12:00 EST, the hour the old gate refused
printf '#!/bin/sh\ncase "$*" in *%%H%%M*) echo 1200 ;; *) /bin/date "$@" ;; esac\n' > "$T/bin/date"
printf '#!/bin/sh\ncase "$1 $2" in "nightly check") exit 0 ;; "nightly plan") echo "tiers T2 x"; echo "pairs P y" ;; esac\n' > "$T/ds"
printf '#!/bin/sh\necho "ran $*" >> "%s/log"\n' "$T" > "$T/run"
chmod +x "$T/bin/date" "$T/ds" "$T/run"
out=$(PATH="$T/bin:$PATH" D2SCENARIO=$T/ds PG_RUN=$T/run PG_NIGHTLY_DAY=2027-01-04 "$here/nightly.sh" --exec 2>&1); rc=$?
[ $rc = 0 ] && [ "$(grep -c '^ran ' "$T/log")" = 2 ] && ok "--exec runs both jobs at 12:00 EST (rc 0)" || bad "midday exec rc=$rc: $out $(cat "$T/log" 2>&1)"
echo "$out" | grep -q 'outside\|window over' && bad "window text still printed: $out" || ok "no window refusal text"
exit $fail
