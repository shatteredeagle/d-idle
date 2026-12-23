#!/usr/bin/env python3
"""CI check (card cfg3waychk): no checked-in arm carries a knob outside its scenario row, its declared list or the allow list.

Runs tools/provingground/knobs3way.sh check over every arms file (tools/provingground/arms*.txt) and also asserts that
the three knobs still dropped after the 2026-12-22 amendment of owner decision A3 (2026-12-20) are still on a `dropped` line, so deleting the line cannot
silence the check. Exit 0 clean, 1 on a violation. Test seams: argv[1] = repo root, KNOBS3WAY_SH.
"""
import glob
import os
import subprocess
import sys

A3 = {"bot.castGuardMode", "route.brokeWaiveMin", "quests.autoRetryNoCap"}  # bot.deathPauseResumeMin is allowed since 2026-12-22


def main(argv):
    repo = argv[1] if len(argv) > 1 else os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
    sh = os.environ.get("KNOBS3WAY_SH") or os.path.join(repo, "tools/provingground/knobs3way.sh")
    files = sorted(glob.glob(os.path.join(repo, "tools/provingground/arms*.txt")))
    if not files:
        print("FAIL: knobs3way_check: no tools/provingground/arms*.txt")
        return 1
    rc = 0
    dropped = set()
    for f in files:
        for line in open(f):
            w = line.split("#", 1)[0].split()
            if len(w) == 2 and w[0] == "dropped":
                dropped.add(w[1])
        r = subprocess.run(["bash", sh, "check", "--arms", f, "--scenarios",
                            os.path.join(repo, "tools/provingground/scenarios")],
                           capture_output=True, text=True)
        sys.stdout.write(r.stdout + r.stderr)
        rc |= r.returncode != 0
    for k in sorted(A3 - dropped):
        print("FAIL: knobs3way_check: %s is missing from the `dropped` lines (owner decision A3, 2026-12-20)" % k)
        rc = 1
    if not rc:
        print("knobs3way_check: ok (%d arms file(s))" % len(files))
    return rc


if __name__ == "__main__":
    sys.exit(main(sys.argv))
