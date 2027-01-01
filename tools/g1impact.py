#!/usr/bin/env python3
"""G1 impact notes: draft one per class and validate an existing one (card g1impactgen).

  g1impact.py draft --class Necromancer --pin d07a200e9c [--main origin/main] [--row ROW] [--repo .] [--date YYYY-MM-DD]
  g1impact.py check NOTE.md [NOTE.md ...] [--pin SHA]

draft prints a markdown note: touched-path classes between pin and main, files in the hot lanes (hero, bot; manifest
tools/lanes/lanes.tsv), the `go run ./cmd/effcfg` row hash at the pin and at main (each in a throwaway detached worktree under the
system temp dir, removed afterwards), and a proposed verdict line in the exact form the gate check parses
(tools/didle-gate-check.sh: 'verdict: *must be re-run' is STALE, 'verdict: *(stays valid|stands)' is MET, anything else PARTIAL).
Rule: row hash identical AND no gameplay-path change (non-test files) => "Verdict: stays valid". Hash moved or a gameplay path
touched => "Verdict: must be re-run", except a pure retirement of default-off knobs (the dump differs only by removed value-0
default knobs): then "Verdict: stays valid", tagged J (reasoned) for lane confirmation. Never a played run; the lanes confirm.
check fails a note whose verdict line the gate would not parse (or parses both ways), that does not name the pin, or lacks a
"## Confirmation" section. G1IMPACT_EFFCFG overrides the dump command (tests); {row} and {class} are substituted.
Stdlib only. Test: tools/g1impact_test.py.
"""
import argparse
import datetime
import importlib.util
import json
import os
import re
import shlex
import shutil
import subprocess
import sys
import tempfile

sys.dont_write_bytecode = True

# the scenario row each G1 class is judged on (tools/provingground/scenarios/*.json); --row overrides
ROWS = {
    "Amazon": "level.fresh-andariel-amazon-b",
    "Assassin": "level.fresh-andariel-assassin-b",
    "Barbarian": "level.fresh-andariel-bar-b",
    "Druid": "level.fresh-andariel-dru-b",
    "Necromancer": "level.fresh-andariel-necro-b",
    "Paladin": "level.fresh-andariel-b-recert",
    "Sorceress": "level.fresh-andariel-sorc-b",
}
# gameplay path classes (taken from the existing impact notes); a non-test change here gates the verdict
GAMEPLAY = [
    ("combat", ("internal/combat/", "internal/d2dcombat/")),
    ("town", ("internal/town/", "internal/d2dtown/")),
    ("resource", ("internal/resource/",)),
    ("plandata", ("internal/plandata/", "docs/plan/data/")),
    ("mem", ("internal/mem/", "internal/memfd/")),
    ("input", ("internal/input/", "internal/d2dinput/")),
    ("nav", ("internal/nav/",)),
    ("hero", ("internal/hero/",)),
    ("scenario", ("internal/scenario/",)),
    ("leveler", ("internal/leveler/", "internal/levelplan/")),
    ("loot", ("internal/loot/", "internal/lootrules/", "internal/d2dloot/")),
    ("gear", ("internal/gear/", "internal/gearscore/")),
    ("merc", ("internal/merc/", "internal/d2dmerc/")),
    ("tuning", ("internal/env/tuning_", "internal/env/retired_")),
]
# informational classes: listed, never flip the verdict alone (the row hash covers what reaches the row)
INFO = [
    ("data", ("data/",)),
    ("provingground", ("tools/provingground/",)),
]
HOT_LANES = ("hero", "bot")
MUST_RE = re.compile(r"verdict: *must be re-run", re.I)
VALID_RE = re.compile(r"verdict: *(stays valid|stands)", re.I)
HERE = os.path.dirname(os.path.abspath(__file__))


def run(cmd, cwd=None, timeout=600, check=True):
    r = subprocess.run(cmd, cwd=cwd, capture_output=True, text=True, timeout=timeout)
    if check and r.returncode != 0:
        raise RuntimeError("%s failed: %s" % (" ".join(cmd[:4]), (r.stderr or r.stdout).strip()[-300:]))
    return r.stdout


def is_test(path):
    return path.endswith("_test.go") or "/testdata/" in path or path.endswith("_test.py") or "/test/" in path


def classify(path, table):
    for name, prefixes in table:
        if any(path.startswith(p) for p in prefixes):
            return name
    return None


def load_lanes(repo):
    spec = importlib.util.spec_from_file_location("lanes_check", os.path.join(HERE, "lanes", "check.py"))
    mod = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(mod)
    manifest = os.path.join(repo, "tools", "lanes", "lanes.tsv")
    rules, errs = mod.load(manifest if os.path.exists(manifest) else mod.DEFAULT)
    if errs:
        raise RuntimeError("lane manifest: " + "; ".join(errs))
    return lambda p: mod.match(p, rules)[0]


def diff_facts(repo, pin, main):
    rng = "%s..%s" % (pin, main)
    commits = len(run(["git", "log", "--no-merges", "--format=%h", rng], repo).split())
    files = {}
    add = dele = 0
    for line in run(["git", "diff", "--numstat", pin, main], repo).splitlines():
        a, d, f = line.split("\t", 2)
        if "=>" in f:  # rename: take the new path
            f = re.sub(r"\{.*? => (.*?)\}", r"\1", f).replace("//", "/")
        files[f] = (a, d)
        add += int(a) if a.isdigit() else 0
        dele += int(d) if d.isdigit() else 0
    return commits, files, add, dele


def area(path):
    parts = path.split("/")
    if parts[0] in ("internal", "cmd") and len(parts) > 2:
        return "/".join(parts[:2])
    if parts[0] in ("ui", "data", "docs", "tools") and len(parts) > 2:
        return parts[0] if parts[0] in ("docs", "tools") else "/".join(parts[:2])
    return parts[0]


def dump_row(repo, rev, row, cls):
    """effcfg JSON of the row at rev, in a throwaway detached worktree under the temp dir; None plus a reason on failure."""
    d = tempfile.mkdtemp(prefix="g1impact-")
    wt = os.path.join(d, "wt")
    try:
        run(["git", "worktree", "add", "--detach", wt, rev], repo)
        tmpl = os.environ.get("G1IMPACT_EFFCFG", "go run ./cmd/effcfg --scenario {row} --class {class}")
        cmd = shlex.split(tmpl.format(row=row, **{"class": cls}))
        if cmd[0] == "go" and not shutil.which("go"):
            home_go = os.path.expanduser("~/.local/bin/go")
            if os.path.exists(home_go):
                cmd[0] = home_go
        r = subprocess.run(cmd, cwd=wt, capture_output=True, text=True, timeout=300)
        if r.returncode != 0:
            return None, "effcfg failed at %s: %s" % (rev, (r.stderr or r.stdout).strip()[-200:])
        try:
            return json.loads(r.stdout), len(r.stdout)
        except ValueError as e:
            return None, "effcfg output at %s is not JSON: %s" % (rev, e)
    except (RuntimeError, subprocess.TimeoutExpired) as e:
        return None, str(e)
    finally:
        subprocess.run(["git", "worktree", "remove", "--force", wt], cwd=repo, capture_output=True)
        shutil.rmtree(d, ignore_errors=True)
        subprocess.run(["git", "worktree", "prune"], cwd=repo, capture_output=True)


def knob_diff(a, b):
    ka, kb = a.get("knobs", {}), b.get("knobs", {})
    removed = sorted(set(ka) - set(kb))
    added = sorted(set(kb) - set(ka))
    changed = sorted(k for k in set(ka) & set(kb) if ka[k] != kb[k])
    return removed, added, changed


def pure_default_retirement(pin_dump, main_dump):
    """True when the dumps differ only by removed knobs whose pin value was 0 with source default."""
    removed, added, changed = knob_diff(pin_dump, main_dump)
    if not removed or added or changed:
        return False
    if any(pin_dump["knobs"][k].get("value") not in (0, False) or pin_dump["knobs"][k].get("source") != "default" for k in removed):
        return False
    rest = lambda d: {k: v for k, v in d.items() if k not in ("knobs", "hash")}
    return rest(pin_dump) == rest(main_dump)


def draft(a):
    repo = os.path.abspath(a.repo)
    cls = a.cls
    row = a.row or ROWS.get(cls)
    if not row:
        sys.exit("g1impact: no default row for class %r (known: %s); pass --row" % (cls, ", ".join(sorted(ROWS))))
    pin_full = run(["git", "rev-parse", "--verify", a.pin + "^{commit}"], repo).strip()
    main_full = run(["git", "rev-parse", "--verify", a.main + "^{commit}"], repo).strip()
    pin, main = pin_full[:10], main_full[:10]
    lane_of = load_lanes(repo)
    commits, files, add, dele = diff_facts(repo, pin_full, main_full)

    cls_files = {}
    for f in sorted(files):
        name = classify(f, GAMEPLAY)
        if name:
            cls_files.setdefault(name, []).append(f)
    gating = {n: [f for f in fs if not is_test(f)] for n, fs in cls_files.items()}
    gating = {n: fs for n, fs in gating.items() if fs}
    info = {}
    for f in sorted(files):
        name = classify(f, INFO)
        if name:
            info.setdefault(name, []).append(f)
    hot = {}
    for f in sorted(files):
        lane = lane_of(f)
        if lane in HOT_LANES and not f.startswith("docs/") and not is_test(f):
            hot.setdefault(lane, []).append(f)

    d_pin, how_pin = dump_row(repo, pin_full, row, cls)
    d_main, how_main = dump_row(repo, main_full, row, cls)
    reasons = []
    hash_pin = d_pin.get("hash") if d_pin else None
    hash_main = d_main.get("hash") if d_main else None
    tag = "V"
    if not d_pin or not d_main:
        verdict = "must be re-run"
        reasons.append("the row hash could not be computed at both revisions (%s)" % (how_pin if not d_pin else how_main))
    else:
        same = hash_pin == hash_main
        plan_same = d_pin.get("plan", {}).get("tables_hash") == d_main.get("plan", {}).get("tables_hash")
        if same and not gating:
            verdict = "stays valid"
            reasons.append("the row hash is identical at the pin and at main and no non-test gameplay path changed")
        elif not same and pure_default_retirement(d_pin, d_main):
            verdict = "stays valid"
            tag = "J"
            removed, _, _ = knob_diff(d_pin, d_main)
            reasons.append(
                "the row hash moved (%s to %s) only because default-off knob(s) of value 0 left the dump: %s; "
                "plan tables hash %s. Pure retirement of a default-off knob: J (reasoned), lane confirmation required"
                % (hash_pin, hash_main, ", ".join("`%s`" % k for k in removed), "identical" if plan_same else "MOVED"))
        else:
            verdict = "must be re-run"
            if not same:
                reasons.append("the row hash moved (%s to %s)" % (hash_pin, hash_main))
            if gating:
                reasons.append("non-test gameplay paths changed: %s" % ", ".join("%s %d" % (n, len(fs)) for n, fs in sorted(gating.items())))
    today = a.date or datetime.date.today().isoformat()
    short = lambda s: s[:10]
    o = []
    p = o.append
    p("# G1 impact note: %s carry-forward from pin %s, %s" % (cls, short(pin_full), today))
    p("")
    p("> status: DRAFT by `tools/g1impact.py` (J on code paths); confirmation by lane-hero and lane-bot pending. Fill the TODO(g1impact) lines, read the files listed under Hot-lane files, then record the lanes' answers under Confirmation.")
    p("")
    p("Card TODO(g1impact: card and task id). The owner's principle: earlier evidence carries forward unless there are signs it may be cleared. Tags: V = measured (git, `go run ./cmd/effcfg`), J = reasoned from reading code, U = unverified. Read-only work; nothing was run on the game.")
    p("")
    p("Evidence: TODO(g1impact: kills of judged arms, seeds, source doc), row `%s`, pin `%s`, row effective-config hash `%s`." % (row, pin_full, hash_pin or "unavailable"))
    p("")
    p("## Touched paths since the pin")
    p("")
    p("Range `%s..%s`, main at `%s`. V: `git log --no-merges`, `git diff --numstat`." % (pin, main, main))
    p("")
    p("- %d non-merge commits, %d files, +%d/-%d lines (whole repo)." % (commits, len(files), add, dele))
    areas = {}
    for f in files:
        areas[area(f)] = areas.get(area(f), 0) + 1
    p("- Files per area (tests and docs included): " + ", ".join("%s %d" % (k, v) for k, v in sorted(areas.items(), key=lambda kv: (-kv[1], kv[0]))) + ".")
    p("")
    p("Gameplay path classes (non-test files; test files are counted apart):")
    p("")
    for name, _ in GAMEPLAY:
        allf = cls_files.get(name, [])
        nt = gating.get(name, [])
        if allf:
            p("- %s: %d changed, %d non-test: %s" % (name, len(allf), len(nt), ", ".join("`%s`" % f for f in (nt or allf)[:12]) + (" ..." if len(nt or allf) > 12 else "")))
        else:
            p("- %s: zero changed files" % name)
    for name, _ in INFO:
        fs = info.get(name, [])
        p("- %s (informational): %d changed%s" % (name, len(fs), (": " + ", ".join("`%s`" % f for f in fs[:10]) + (" ..." if len(fs) > 10 else "")) if fs else ""))
    p("")
    p("## Hot-lane files")
    p("")
    p("Non-test, non-doc files changed in the lanes that confirm (V: `tools/lanes/lanes.tsv`, lane of each path).")
    p("")
    for lane in HOT_LANES:
        fs = hot.get(lane, [])
        p("- lane-%s: %d files%s" % (lane, len(fs), (": " + ", ".join("`%s`" % f for f in fs[:25]) + (" ..." if len(fs) > 25 else "")) if fs else ""))
    p("")
    p("## Effective-config diff of the %s row" % cls)
    p("")
    p("Method (V): `go run ./cmd/effcfg --scenario %s --class %s` in a detached throwaway worktree at the pin and one at `%s`; both removed afterwards." % (row, cls, main))
    p("")
    p("| section | pin `%s` | main `%s` |" % (pin, main))
    p("|---|---|---|")
    p("| %s row hash | `%s` | `%s`%s |" % (cls, hash_pin or "unavailable", hash_main or "unavailable", " (MOVED)" if hash_pin != hash_main else ""))
    if d_pin and d_main:
        p("| plan `tables_hash` | `%s` | `%s` |" % (d_pin.get("plan", {}).get("tables_hash"), d_main.get("plan", {}).get("tables_hash")))
        p("| knobs in dump | %d | %d |" % (len(d_pin.get("knobs", {})), len(d_main.get("knobs", {}))))
        removed, added, changed = knob_diff(d_pin, d_main)
        p("")
        p("Knob diff (V): removed %d%s, added %d%s, value or source changed %d%s." % (
            len(removed), (" (" + ", ".join("`%s`" % k for k in removed) + ")") if removed else "",
            len(added), (" (" + ", ".join("`%s`" % k for k in added) + ")") if added else "",
            len(changed), (" (" + ", ".join("`%s`" % k for k in changed) + ")") if changed else ""))
    else:
        p("")
        p("Not computed (U): %s" % (how_pin if not d_pin else how_main))
    p("")
    p("## Verdict")
    p("")
    p("Verdict: %s" % verdict)
    p("")
    p("Basis (%s): %s." % (tag, "; ".join(reasons)))
    p("")
    p("## Caveat")
    p("")
    p("This note says the code on the Andariel path did or did not move; it does not say the gate is met beyond the source doc. No run was made (U). TODO(g1impact: pending arms, open findings).")
    p("")
    p("## Confirmation")
    p("")
    p("Pending: lane-hero (combat and hero paths) and lane-bot (`internal/bot`) have not yet confirmed the path-level read.")
    print("\n".join(o))
    return 0


def parse_verdict(text):
    """What tools/didle-gate-check.sh makes of a note: STALE, MET or PARTIAL (it tests must-be-re-run first)."""
    if MUST_RE.search(text):
        return "STALE"
    if VALID_RE.search(text):
        return "MET"
    return "PARTIAL"


def check_note(path, want_pin=None):
    errs, warns = [], []
    try:
        text = open(path, encoding="utf-8").read()
    except OSError as e:
        return ["cannot read: %s" % e], warns
    if parse_verdict(text) == "PARTIAL":
        errs.append("no verdict line the gate check parses: write 'Verdict: stays valid' or 'Verdict: must be re-run' (regex 'verdict: *must be re-run' / 'verdict: *(stays valid|stands)', case-insensitive)")
    elif MUST_RE.search(text) and VALID_RE.search(text):
        errs.append("both 'verdict: must be re-run' and 'verdict: stays valid' match; the gate reads the note as must be re-run (STALE): keep one")
    pins = set(re.findall(r"-([0-9a-f]{7,40})-", os.path.basename(path)))
    for m in re.finditer(r"\bpin\b[^\n]{0,60}?\b([0-9a-f]{7,40})\b", text, re.I):
        pins.add(m.group(1).lower())
    if want_pin:
        if not any(p.startswith(want_pin.lower()) or want_pin.lower().startswith(p) for p in pins):
            errs.append("does not name the pin %s" % want_pin)
    elif not pins:
        errs.append("does not name a pin (a hex commit after the word 'pin', or in the file name)")
    if not re.search(r"^#{1,3} *Confirmation\b", text, re.M):
        errs.append("no '## Confirmation' section")
    if "TODO(g1impact" in text:
        warns.append("still holds TODO(g1impact...) placeholders")
    return errs, warns


def check(a):
    bad = 0
    for path in a.notes:
        errs, warns = check_note(path, a.pin)
        for w in warns:
            print("WARN  %s: %s" % (path, w))
        for e in errs:
            print("FAIL  %s: %s" % (path, e))
            bad = 1
        if not errs:
            print("ok    %s (gate reads it as %s)" % (path, parse_verdict(open(path, encoding="utf-8").read())))
    return bad


def main(argv):
    ap = argparse.ArgumentParser(description=__doc__.split("\n")[0])
    sub = ap.add_subparsers(dest="cmd", required=True)
    d = sub.add_parser("draft")
    d.add_argument("--class", dest="cls", required=True)
    d.add_argument("--pin", required=True)
    d.add_argument("--main", default="origin/main")
    d.add_argument("--row")
    d.add_argument("--repo", default=".")
    d.add_argument("--date")
    c = sub.add_parser("check")
    c.add_argument("notes", nargs="+")
    c.add_argument("--pin")
    a = ap.parse_args(argv)
    return draft(a) if a.cmd == "draft" else check(a)


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
