#!/usr/bin/env python3
"""Decision budget: the four counters, their baseline file and the failing ratchet. Stdlib only.

  decisionbudget.py [--root .] [--baseline tools/ci/decision-budget.json] [--base origin/main] [--branch agent/x]
                    [--write | --check | --strict | --credit | --outcome-cap]

  (default, --check)  count the tree, compare with the baseline file, print one line per counter that is above its
                      baseline, exit 0 (for reading by hand).
  --strict            the gate (tools/ci/check.sh): the same findings, exit 1. Also a finding: a number of the committed
                      baseline file that is above the same number at the merge base (a branch may not raise its own ceiling).
                      A finding whose counter is named by a line BUDGET-EXEMPT in the Current-truth block of docs/decisions.md
                      for one of this branch's cards is waived (rule 6; the line is read only inside that block).
  --credit            rule 2: rewrite the baseline file from the tree when no counter is above it (the merge step runs it,
                      tools/sharedgen regen); otherwise leave it and exit 1.
  --outcome-cap       is this branch exempt from the 2026-12-26 outcome cap? exit 0 = exempt (a deletion or merge card:
                      no counter up, at least one down against the merge base, and a card proof by oracle, scenario or drill).
  --write             regenerate the baseline file from the tree (deterministic: sorted keys, no timestamps).

The four counters (decision-tree review 2027-01-02, section 5.1). Every rule is stored in the JSON next to its number,
so two readers get one number. Counts come from the files of the tree at --root, never from git or the host.
  K  knob rows: rows between the knobdump markers of docs/knobs.md that match the KNOB_ROW pattern of knobbudget.py
     (duplicate keys count once: the set of keys, as knobbudget.py counts them).
  D  data leaves: numeric leaves (int or float) and boolean leaves, counted apart and summed, of the listed decision data
     files; keys source, note and evidence* (and their subtrees) are skipped. Numbers alone reproduce the review's
     680 / 188 / 310 / 245 for profiles, other classdata, boss and decide.
  S  decision sites: named regexes over non-test Go files (`//` comments stripped, lines that start a `func` skipped), count = matching occurrences; plus a
     per-package count of "name = number" lines in the same kind of file (an upper bound, as the review did).
  L  dark and by_design rows of data/darklaunch/*.json (the design status word in git), plus arm overrides: every scalar
     entry of a JSON object under tools/provingground, data/doorbench and data/stepgrounds whose key is a knob of
     docs/knobs.md; `arm_default_pins` are those whose value equals the knob default of docs/knobs.md.
Rule of the compare: a counter above its baseline is a finding; a lower counter is credit and is not a finding.
"""
import argparse
import glob
import json
import os
import re
import subprocess
import sys

BASELINE = "tools/ci/decision-budget.json"
KNOB_ROW = re.compile(r"^\|\s*([a-z][A-Za-z0-9]*\.[A-Za-z0-9_.]+)\s*\|")  # same text as tools/ci/knobbudget.py
KNOB_DEFAULT = re.compile(r"^\|\s*([a-z][A-Za-z0-9]*\.[A-Za-z0-9_.]+)\s*\|\s*([^|]*?)\s*\|")
KNOB_BLOCK = re.compile(r"<!-- knobdump:begin -->(.*?)<!-- knobdump:end -->", re.S)
SKIP_KEYS = ("source", "note")  # plus every key that starts with "evidence"

# D: group name -> file globs (relative to the root, sorted, non-recursive unless ** is written)
D_GROUPS = {
    "boss": ["internal/boss/encounters.json", "internal/boss/scriptlines.json"],
    "classdata_other": ["internal/combat/classdata/*.json"],
    "classdata_profiles": ["internal/combat/classdata/profiles.json"],
    "combat_bandhealth": ["internal/combat/bandhealth.json"],
    "decide": ["internal/decide/*.json"],
    "diffready": ["internal/diffready/*.json"],
    "loadout": ["data/loadout/*.json"],
    "modevars": ["data/modevars/*.json"],
    "plandata": ["internal/plandata/actgates.json", "internal/plandata/admission.json", "internal/plandata/farm-runs.json",
                 "internal/plandata/povertyfarm.json", "internal/plandata/runs.json"],
    "questboard": ["data/questboard/readiness.json", "data/questboard/refusal.json", "data/questboard/resume.json"],
    "survival": ["internal/survival/params.json"],
    "town_supplypolicy": ["internal/town/supplypolicy.json"],
}

D_EXCLUDE = {"classdata_other": ["internal/combat/classdata/profiles.json"]}

# S: decision sites. `count` is filled by the script; globs are Go files, tests excluded.
S_SITES = [
    {"name": "bot_decides_gear_calls", "regex": r"\.(?:BotDecidesGear|botGear)\(\)", "globs": ["internal/**/*.go", "cmd/**/*.go"],
     "note": "call sites of the gate and of its wrapper botGear() in internal/town (20 in review M5; "
             "the bare BotDecidesGear() call gives 9 because town wraps it); the dot and the skipped func lines exclude the definitions"},
    {"name": "board_legacy_calls", "regex": r"\bboardLegacy\(\)", "globs": ["internal/**/*.go", "cmd/**/*.go"], "note": ""},
    {"name": "combat_abandon_chicken_portal_returns",
     "regex": r"\breturn\s+(?:TownPortal|Chicken|CrowdAbandon|CrowdRetreat)\b", "globs": ["internal/combat/*.go"],
     "note": "emit sites of the leave verdicts"},
    {"name": "combat_drink_returns", "regex": r"\breturn\s+(?:DrinkLife|DrinkMana|DrinkRejuv)\b", "globs": ["internal/combat/*.go"],
     "note": "emit sites of the drink verdicts"},
    {"name": "drink_line_references", "regex": r"\bDrinkLifePct\b", "globs": ["internal/**/*.go", "cmd/**/*.go"],
     "note": "named threshold: the drink line"},
    {"name": "gold_basis_stashgold_refs", "regex": r"\bStashGold\b", "globs": ["internal/bot/*.go", "internal/resource/*.go"],
     "note": "where purse plus stash is derived (review M2 section 6, six bases)"},
    {"name": "healing_count_derivations", "regex": r"\bbeltAndInv\(|\.Healing\(\)|\bhealingOf\(", "globs": ["internal/**/*.go"],
     "note": "healing-count derivations (review M2: one counter wanted)"},
    {"name": "merc_revive_bar_refs", "regex": r"\b(?:ReviveReserve\w*|RevivePursePct)\b",
     "globs": ["internal/merc/*.go", "cmd/d2bot/*.go"], "note": "merc revive bars"},
    {"name": "select_build_calls", "regex": r"\bSelectBuild\(", "globs": ["internal/**/*.go", "cmd/**/*.go"], "note": ""},
    {"name": "to_town_calls_bot",
     "regex": r"\bTown\.ToTown\b", "globs": ["internal/bot/*.go"],
     "note": "Town.ToTown call sites incl. method values (29 in review M2). A regex with a paren after ToTown( finds only 17, "
             "because 12 sites pass the method as a value (r.do(..., r.d.Town.ToTown)); comments are stripped"},
]
FUNC_LINE = re.compile(r"^\s*func\b")  # a one-line function definition is never a decision site
LITERAL_PACKAGES = ["bot", "boss", "combat", "leveler", "loot", "nav", "resource", "town"]
LITERAL_REGEX = r"^\s*(?:const\s+)?[A-Za-z_]\w*\s*:?=\s*-?\d"


def strip_comment(line):
    """Drop a trailing // comment that is outside a string or rune literal; whole-line block comment markers too."""
    q = None
    i = 0
    while i < len(line):
        c = line[i]
        if q:
            if c == "\\" and q != "`":
                i += 1
            elif c == q:
                q = None
        elif c in "\"'`":
            q = c
        elif c == "/" and line[i:i + 2] == "//":
            return line[:i]
        i += 1
    s = line.lstrip()
    return "" if s.startswith("/*") or s.startswith("*") else line


def files(root, globs, go=False):
    out = set()
    for g in globs:
        for p in glob.glob(os.path.join(root, g), recursive=True):
            if os.path.isfile(p) and not (go and (not p.endswith(".go") or p.endswith("_test.go"))):
                out.add(os.path.relpath(p, root).replace(os.sep, "/"))
    return sorted(out)


def read(root, rel):
    with open(os.path.join(root, rel), encoding="utf-8", errors="replace") as f:
        return f.read()


def knob_table(root):
    """{key: default text} of the knobdump block; the key set is what knobbudget.py counts."""
    p = os.path.join(root, "docs", "knobs.md")
    if not os.path.exists(p):
        return {}
    text = read(root, "docs/knobs.md")
    m = KNOB_BLOCK.search(text)
    body = m.group(1) if m else text
    out = {}
    for line in body.splitlines():
        if KNOB_ROW.match(line):
            out[KNOB_ROW.match(line).group(1)] = KNOB_DEFAULT.match(line).group(2) if KNOB_DEFAULT.match(line) else ""
    return out


def leaves(node):
    """(numeric, boolean) leaf counts; skipped keys drop their subtree."""
    if isinstance(node, dict):
        n = b = 0
        for k, v in node.items():
            if k in SKIP_KEYS or k.startswith("evidence"):
                continue
            a, c = leaves(v)
            n, b = n + a, b + c
        return n, b
    if isinstance(node, list):
        n = b = 0
        for v in node:
            a, c = leaves(v)
            n, b = n + a, b + c
        return n, b
    if isinstance(node, bool):
        return 0, 1
    return (1, 0) if isinstance(node, (int, float)) else (0, 0)


def count_d(root):
    groups = {}
    for name in sorted(D_GROUPS):
        fs = [f for f in files(root, D_GROUPS[name]) if f not in D_EXCLUDE.get(name, [])]
        n = b = 0
        for rel in fs:
            a, c = leaves(json.loads(read(root, rel)))
            n, b = n + a, b + c
        groups[name] = {"globs": D_GROUPS[name], "exclude": D_EXCLUDE.get(name, []), "files": len(fs), "numeric": n, "boolean": b, "leaves": n + b}
    return {"groups": groups, "total": sum(g["leaves"] for g in groups.values()),
            "rule": "numeric plus boolean leaves of the listed files, keys source/note/evidence* skipped"}


def code_lines(root, rel):
    return [strip_comment(l) for l in read(root, rel).splitlines()]


def count_s(root):
    sites = []
    for s in S_SITES:
        rx = re.compile(s["regex"])
        n = sum(len(rx.findall(l)) for rel in files(root, s["globs"], go=True) for l in code_lines(root, rel)
                if not FUNC_LINE.match(l))
        sites.append({"name": s["name"], "regex": s["regex"], "globs": s["globs"], "count": n, "note": s["note"]})
    rx = re.compile(LITERAL_REGEX)
    lits = {}
    for p in LITERAL_PACKAGES:
        lits[p] = sum(1 for rel in files(root, ["internal/%s/*.go" % p], go=True) for l in code_lines(root, rel) if rx.match(l))
    return {"sites": sites, "literals": {"regex": LITERAL_REGEX, "globs": "internal/<package>/*.go, tests excluded",
                                         "packages": lits, "total": sum(lits.values())}}


def arm_overrides(root, knobs):
    """(overrides, pins): scalar entries keyed by a knob inside any JSON object of the arm roots; pins equal the default."""
    tot = pins = 0

    def same(v, d):
        try:
            return float(v) == float(d)
        except (TypeError, ValueError):
            return str(v) == d

    def walk(n):
        nonlocal tot, pins
        if isinstance(n, dict):
            for k, v in n.items():
                if isinstance(v, (dict, list)):
                    walk(v)
                elif k in knobs and not isinstance(v, type(None)):
                    tot += 1
                    pins += same(v, knobs[k])
        elif isinstance(n, list):
            for v in n:
                walk(v)

    for rel in files(root, ["tools/provingground/**/*.json", "data/doorbench/**/*.json", "data/stepgrounds/**/*.json"]):
        try:
            walk(json.loads(read(root, rel)))
        except ValueError:
            pass
    return tot, pins


def count_l(root, knobs):
    ledger = {}
    for rel in files(root, ["data/darklaunch/*.json"]):
        try:
            st = json.loads(read(root, rel)).get("status", "")
        except (ValueError, AttributeError):
            continue
        ledger[st] = ledger.get(st, 0) + 1
    dark, by = ledger.get("dark", 0), ledger.get("by_design", 0)
    tot, pins = arm_overrides(root, knobs)
    return {"dark": dark, "by_design": by, "ledger_rows": dark + by, "arm_overrides": tot, "arm_default_pins": pins,
            "total": dark + by + pins,
            "rule": "status dark or by_design in data/darklaunch/*.json; arm_default_pins = scalar knob overrides in arm "
                    "and scenario JSON whose value equals the docs/knobs.md default (arm_overrides is all of them, info only)"}


def count_all(root):
    knobs = knob_table(root)
    return {
        "K": {"count": len(knobs), "rule": "distinct keys of KNOB_ROW rows between the knobdump markers of docs/knobs.md",
              "pattern": KNOB_ROW.pattern},
        "D": count_d(root),
        "S": count_s(root),
        "L": count_l(root, knobs),
        "version": 1,
    }


def gated(doc):
    """The numbers a ratchet compares: name -> value (lower or equal is fine)."""
    out = {"K": doc["K"]["count"], "D.total": doc["D"]["total"], "L.total": doc["L"]["total"],
           "S.literals.total": doc["S"]["literals"]["total"]}
    for n, g in doc["D"]["groups"].items():
        out["D.%s" % n] = g["leaves"]
    for s in doc["S"]["sites"]:
        out["S.%s" % s["name"]] = s["count"]
    for p, v in doc["S"]["literals"]["packages"].items():
        out["S.literals.%s" % p] = v
    return out


def compare(base, cur):
    """Findings for every number of cur above its baseline; a name missing from the baseline is new and counts from 0."""
    b, c = gated(base), gated(cur)
    return ["%s %d > baseline %d" % (k, c[k], b.get(k, 0)) for k in sorted(c) if c[k] > b.get(k, 0)]


def dumps(doc):
    return json.dumps(doc, indent=1, sort_keys=True) + "\n"


EXEMPT_LINE = re.compile(r"^\s*-\s*BUDGET-EXEMPT:\s*card=(\S+)\s+counter=(\S+)")
TRUTH_HEAD = re.compile(r"^## Current truth\b")
PROOF_VERIFY_BY = re.compile(r"^(oracle|scenario|drill):")  # verify-methods.md: differential, scenario (goldens), drill


def git(root, *args):
    r = subprocess.run(["git", "-C", root, *args], capture_output=True, text=True)
    return r.stdout if r.returncode == 0 else None


def exemptions(text):
    """[(card, counter)] of BUDGET-EXEMPT lines inside the Current-truth block (its heading to the next `## `); a line anywhere
    else in docs/decisions.md is ignored, because only an allow-adr card may change that block (ownscheck.py)."""
    lines = text.splitlines()
    start = next((i + 1 for i, l in enumerate(lines) if TRUTH_HEAD.match(l)), None)
    if start is None:
        return []
    end = next((i for i in range(start, len(lines)) if lines[i].startswith("## ")), len(lines))
    return [m.groups() for m in (EXEMPT_LINE.match(l) for l in lines[start:end]) if m]


def covered(name, token):
    return name == token or name.startswith(token + ".")


def branch_cards(root, branch):
    """Card keys of the branch: its name after agent/, plus every card whose branch: key equals it (best effort)."""
    names = {branch.split("/", 1)[-1]}
    try:
        sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
        import ownscheck
        sg = ownscheck.load_sharedgen(root)
        names |= {t["card"] for t in sg.load_tasks(root) if t["branch"] == branch and t["card"]}
    except Exception:
        pass
    return names


def base_gated(root, base, rel):
    """gated() of the baseline file at the merge base with `base`, or None when there is none (no git, new file)."""
    mb = git(root, "merge-base", base, "HEAD")
    txt = git(root, "show", "%s:%s" % (mb.strip(), rel)) if mb else None
    try:
        return gated(json.loads(txt)) if txt else None
    except (ValueError, KeyError):
        return None


def raised_ceilings(root, base, rel, head_doc):
    old = base_gated(root, base, rel)
    if old is None:
        return []
    new = gated(head_doc)
    return ["baseline file raises %s: %d > %d at the merge base" % (k, new[k], old.get(k, 0)) for k in sorted(new) if new[k] > old.get(k, 0)]


def outcome_cap_exempt(before, cur, verify_by):
    """(exempt, why): the test the outcome cap names. before is gated() at the merge base (or None)."""
    c = gated(cur)
    if before is None:
        return False, "no merge-base counters to compare"
    up = sorted(k for k in c if c[k] > before.get(k, 0))
    down = sorted(k for k in before if c.get(k, 0) < before[k])
    if up:
        return False, "counter up: " + ", ".join(up)
    if not down:
        return False, "no counter lowered: not a deletion or merge card"
    if not any(PROOF_VERIFY_BY.match(v) for v in verify_by):
        return False, "no verify_by proof of kind oracle:, scenario: or drill: on the card"
    return True, "no counter up, lowered: " + ", ".join(down[:6]) + (" ..." if len(down) > 6 else "")


def card_verify_by(root, branch):
    try:
        sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
        import ownscheck
        sg = ownscheck.load_sharedgen(root)
        out = []
        for t in sg.load_tasks(root):
            if t["branch"] == branch:
                out += ownscheck.list_key(ownscheck.front_matter(t["path"]), "verify_by")
        return out
    except Exception:
        return []


def main(argv=None):
    ap = argparse.ArgumentParser(description=__doc__.split("\n")[0])
    ap.add_argument("--root", default=".")
    ap.add_argument("--baseline", default=BASELINE)
    ap.add_argument("--write", action="store_true")
    ap.add_argument("--check", action="store_true")
    ap.add_argument("--strict", action="store_true")
    ap.add_argument("--credit", action="store_true")
    ap.add_argument("--outcome-cap", action="store_true")
    ap.add_argument("--base", default="origin/main")
    ap.add_argument("--branch", default="")
    a = ap.parse_args(argv)
    root = os.path.abspath(a.root)
    path = a.baseline if os.path.isabs(a.baseline) else os.path.join(root, a.baseline)
    cur = count_all(root)
    if a.write:
        os.makedirs(os.path.dirname(path), exist_ok=True)
        with open(path, "w", encoding="utf-8") as f:
            f.write(dumps(cur))
        g = gated(cur)
        print("decisionbudget: wrote %s (K %d, D %d, S sites %d, L %d)" % (
            os.path.relpath(path, root), g["K"], g["D.total"], len(cur["S"]["sites"]), g["L.total"]))
        return 0
    try:
        with open(path, encoding="utf-8") as f:
            base = json.load(f)
    except (OSError, ValueError) as e:
        print("decisionbudget: no usable baseline (%s)" % e)
        return 1 if a.strict else 0
    findings = compare(base, cur)
    branch = a.branch or (git(root, "rev-parse", "--abbrev-ref", "HEAD") or "").strip()
    if a.outcome_cap:
        ok, why = outcome_cap_exempt(base_gated(root, a.base, os.path.relpath(path, root).replace(os.sep, "/")), cur,
                                     card_verify_by(root, branch))
        print("decisionbudget outcome-cap: %s (%s)" % ("EXEMPT" if ok else "COUNTS", why))
        return 0 if ok else 1
    if a.credit:
        if findings:
            print("decisionbudget credit: not written, %d counter(s) above the baseline" % len(findings))
            return 1
        if dumps(cur) != dumps(base):
            with open(path, "w", encoding="utf-8") as f:
                f.write(dumps(cur))
            print("decisionbudget credit: baseline lowered to the tree (%s)" % os.path.relpath(path, root))
        return 0
    if a.strict:
        findings += raised_ceilings(root, a.base, os.path.relpath(path, root).replace(os.sep, "/"), base)
        dec = read(root, "docs/decisions.md") if os.path.exists(os.path.join(root, "docs", "decisions.md")) else ""
        waive = [c for card, c in exemptions(dec) if card in branch_cards(root, branch)] if branch.startswith("agent/") else []
        kept = []
        for f in findings:
            name = f.split(" ")[0] if not f.startswith("baseline file raises") else f.split(" ")[3].rstrip(":")
            if any(covered(name, t) for t in waive):
                print("WAIVED decisionbudget: %s (BUDGET-EXEMPT line in docs/decisions.md)" % f)
            else:
                kept.append(f)
        findings = kept
    for f in findings:
        print("%s decisionbudget: %s" % ("FAIL" if a.strict else "REPORT", f))
    if not findings:
        print("decisionbudget ok (K %d, D %d, L %d)" % (cur["K"]["count"], cur["D"]["total"], cur["L"]["total"]))
    return 1 if findings and a.strict else 0


if __name__ == "__main__":
    sys.exit(main())
