#!/bin/bash
# Two jobs.
#
# 1. Arm baseline view and check (cards cfg3way, cfg3waychk; R3 section 5.1 card 13):
#      tools/provingground/knobs3way.sh diff [ARM | --knobs "k=v,k=v" [--row ROW]]
#      tools/provingground/knobs3way.sh check [--arms FILE] [--scenarios DIR]
#    diff prints, for every knob where any of three layers differs, the code default (effcfg --lab), the app preset
#    (effcfg --app) and the arm (effcfg --lab, or --scenario ROW, with D2SCEN_KNOBS set), then runs the check for that arm.
#    check fails (exit 1) when an arm in the arms file carries a knob that is not in its scenario row's trigger.knobs, not in
#    the arm's own declared= list and not on an `allow` line, or carries a `dropped` knob without being marked legacy.
#    The arms file is tools/provingground/arms.txt (format in its header). Test seam: KNOBS3WAY_EFFCFG (a command that
#    takes --lab, --app or --scenario ROW and prints the effcfg JSON).
# 2. A/B/C runs of one scenario with knob sets (env D2SCEN_KNOBS), serial, on the builder long lane (card mapverify).
#      tools/provingground/knobs3way.sh <scenario-id> <class> "<seeds>" [<label>=<knobs> ...]
set -u
case ${1:-} in
diff | check)
  repo=$(cd "$(dirname "$0")/../.." && pwd)
  exec python3 -I - "$repo" "$@" <<'PY'
import json, os, subprocess, sys

repo, mode, args = sys.argv[1], sys.argv[2], sys.argv[3:]
arms_file = os.path.join(repo, "tools/provingground/arms.txt")
scen_dir = os.path.join(repo, "tools/provingground/scenarios")
adhoc = None
row = "-"
names = []
it = iter(args)
for a in it:
    if a == "--arms":
        arms_file = next(it)
    elif a == "--scenarios":
        scen_dir = next(it)
    elif a == "--knobs":
        adhoc = next(it)
    elif a == "--row":
        row = next(it)
    else:
        names.append(a)


def parse_knobs(spec):
    out = {}
    for part in spec.split(","):
        if part.strip():
            k, _, v = part.partition("=")
            out[k.strip()] = v.strip()
    return out


def load_arms(path):
    allow, dropped, arms = set(), set(), []
    for n, line in enumerate(open(path), 1):
        f = line.split("#", 1)[0].split()
        if not f:
            continue
        if f[0] == "allow" and len(f) == 2:
            allow.add(f[1])
        elif f[0] == "dropped" and len(f) == 2:
            dropped.add(f[1])
        elif f[0] == "arm" and len(f) >= 4:
            opt = dict(x.partition("=")[::2] for x in f[4:])
            arms.append({"name": f[1], "row": f[2], "knobs": parse_knobs(f[3]),
                         "declared": set(filter(None, opt.get("declared", "").split(","))),
                         "legacy": opt.get("legacy") == "1"})
        else:
            sys.exit("knobs3way: %s:%d: cannot parse %r" % (path, n, line.strip()))
    return allow, dropped, arms


def row_knobs(row):
    if row == "-":
        return set()
    for fn in sorted(os.listdir(scen_dir)):
        if not fn.endswith(".json"):
            continue
        try:
            doc = json.load(open(os.path.join(scen_dir, fn)))
        except ValueError:
            continue
        for s in doc.get("scenarios", []) if isinstance(doc, dict) else []:
            if s.get("id") == row:
                return set((s.get("trigger") or {}).get("knobs") or {})
    sys.exit("knobs3way: scenario row %s not found under %s" % (row, scen_dir))


def violations(arm, allow, dropped):
    ok = row_knobs(arm["row"]) | arm["declared"] | allow
    bad = []
    for k in sorted(arm["knobs"]):
        if k in dropped and not arm["legacy"]:
            bad.append("%s: knob %s is dropped from new arms (owner A3, 2026-12-20); mark the arm legacy=1 only for an old arm" % (arm["name"], k))
        elif k not in ok:
            bad.append("%s: knob %s is not in row %s trigger.knobs, the arm's declared= list or an allow line" % (arm["name"], k, arm["row"]))
    return bad


allow, dropped, arms = load_arms(arms_file)
if adhoc is not None:
    arms = [{"name": "adhoc", "row": row, "knobs": parse_knobs(adhoc), "declared": set(), "legacy": False}]
elif names:
    arms = [a for a in arms if a["name"] in names] or sys.exit("knobs3way: no arm named %s" % names)

fails = []
for arm in arms:
    fails += violations(arm, allow, dropped)
if mode == "check":
    for f in fails:
        print("FAIL: knobs3way: " + f)
    print("knobs3way check: %d arm(s), %d violation(s)" % (len(arms), len(fails)))
    sys.exit(1 if fails else 0)


def effcfg(flag, knobs):
    env = dict(os.environ, D2SCEN_KNOBS=knobs)
    cmd = os.environ.get("KNOBS3WAY_EFFCFG") or "go run ./cmd/effcfg"
    r = subprocess.run(cmd + " " + flag, shell=True, cwd=repo, env=env, capture_output=True, text=True)
    if r.returncode != 0:
        sys.exit("knobs3way: effcfg %s failed: %s" % (flag, r.stderr.strip()[:300]))
    return {k: v["value"] for k, v in json.loads(r.stdout)["knobs"].items()}


arm = arms[0] if arms else sys.exit("knobs3way: no arm to show")
spec = ",".join("%s=%s" % kv for kv in arm["knobs"].items())
code, app = effcfg("--lab", ""), effcfg("--app", "")
armv = effcfg("--lab" if arm["row"] == "-" else "--scenario " + arm["row"], spec)
rows = []
for k in sorted(set(code) | set(app) | set(armv)):
    c, a, r = code.get(k, "-"), app.get(k, "-"), armv.get(k, "-")
    if not (c == a == r):
        rows.append((k, c, a, r))
w = max([len(r[0]) for r in rows] + [4])
print("%-*s  %10s  %10s  %10s   (arm %s, row %s)" % (w, "knob", "code", "app", "arm", arm["name"], arm["row"]))
for k, c, a, r in rows:
    print("%-*s  %10s  %10s  %10s" % (w, k, c, a, r))
print("knobs3way diff: %d knob(s) differ" % len(rows))
for f in fails:
    print("FAIL: knobs3way: " + f)
sys.exit(1 if fails else 0)
PY
  ;;
esac
id=$1 cls=$2 seeds=$3; shift 3
[ $# -gt 0 ] || set -- off= grid=nav.fullGrid=1
tag=$(date +%H%M%S)
for seed in $seeds; do for c in "$@"; do
  lab=${c%%=*} knobs=${c#*=}
  echo "=== $id $cls $seed $lab [$knobs]"
  D2SCEN_KNOBS=$knobs tools/provingground/run.sh -id "$id" -class "$cls" -seed "$seed" -parallel 1 -out "provingground-out/k3-$tag/$lab-$cls-$seed" 2>&1 | tail -3
done; done
