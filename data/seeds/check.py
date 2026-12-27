#!/usr/bin/env python3
"""Validate the seed register: python3 -I data/seeds/check.py [--channel rc|stable] [heldout.json] (exit 1 on a finding).

A carried-forward release result (older pin, impact note) prints `G1 <build>: STALE` when the note's verdict is
`must be re-run` and `G1 <build>: MET` when it says `stays valid`; a note with neither prints nothing (owner, 2026-12-27). STALE is not a finding on the
default channel (rc, non-blocking) and exit 1 with `--channel stable`.

The register is data/seeds/heldout.json (the base, old keys) plus one file per branch or experiment in data/seeds/heldout.d/
(`<branch>.json`, an object of top-level register keys such as `foo_recert` or `results`), so two branches never edit the same
file. load() returns the merged register (base wins on a key both define; `results` lists concatenate); the checks below
run on the merge, and a key defined twice, a `seeds` key in heldout.d, or a file that is not an object is a finding.
"""
import glob
import json
import os
import re
import sys

HERE = os.path.dirname(os.path.abspath(__file__))
ROOT = os.path.dirname(os.path.dirname(HERE))


def load(p):
    """-> (merged register, findings) for the base file p and the files in heldout.d next to it."""
    d = json.load(open(p))
    bad, owner = [], {k: os.path.basename(p) for k in d}
    for f in sorted(glob.glob(os.path.join(os.path.dirname(p), "heldout.d", "*.json"))):
        name = os.path.basename(f)
        if not re.fullmatch(r"[A-Za-z0-9][A-Za-z0-9._-]*\.json", name):
            bad.append(f"heldout.d/{name}: file name must be <branch>.json of letters, digits, . _ -")
        try:
            part = json.load(open(f))
        except ValueError as e:
            bad.append(f"heldout.d/{name}: not valid JSON ({e})")
            continue
        if not isinstance(part, dict):
            bad.append(f"heldout.d/{name}: must be a JSON object of register keys")
            continue
        for k, v in part.items():
            if k == "seeds":
                bad.append(f"heldout.d/{name}: `seeds` belongs to heldout.json; register new held-out seeds in a `<name>_recert` block")
            elif k == "results" and isinstance(v, list) and isinstance(d.get("results", []), list):
                d["results"] = d.get("results", []) + v
            elif k in owner:
                bad.append(f"heldout.d/{name}: key `{k}` is already defined in {owner[k]}")
            else:
                d[k] = v
                owner[k] = name
    return d, bad


if __name__ == "__main__":
    args, channel = sys.argv[1:], "rc"
    if "--channel" in args:
        i = args.index("--channel")
        channel = args[i + 1] if i + 1 < len(args) else ""
        del args[i:i + 2]
    if channel not in ("rc", "stable"):
        print("heldout: --channel must be rc or stable")
        sys.exit(2)
    p = args[0] if args else os.path.join(HERE, "heldout.json")
    d, bad = load(p)
    stale = []
    seeds = d.get("seeds")
    if not (isinstance(seeds, list) and seeds and all(isinstance(s, int) for s in seeds) and len(set(seeds)) == len(seeds)):
        bad.append("seeds must be a non-empty list of distinct integers")
    elif 13 in seeds:
        bad.append("seed 13 is exploratory and must not be held out")
    rr = d.get("release_rule")
    if not (isinstance(rr, dict) and rr.get("seeds_per_class") == 10 and rr.get("min_kills") == 8 and rr.get("attempts") and rr.get("judge")):
        bad.append("release_rule must carry seeds_per_class 10, min_kills 8, attempts and judge")
        rr = {}
    seen = set()
    for r in d.get("results", []):
        if r.get("status") == "pending":
            continue
        tier, who = r.get("tier"), r.get("build")
        # tier: a 3-seed result is a smoke bar and a measured-nothing result is void; only a 10-seed result is a release result
        if tier not in ("smoke", "void", "release"):
            bad.append(f"{who}: tier must be smoke, void or release")
            continue
        if tier == "void":
            if r.get("outcome") != "void":
                bad.append(f"{who}: a void result must have outcome void, not a pass count")
            continue
        ps = r.get("per_seed", {})
        want = len(seeds or []) if tier == "smoke" else rr.get("seeds_per_class", 10)
        if tier == "smoke" and sorted(int(k) for k in ps) != sorted(seeds or []):
            bad.append(f"{who}: per_seed keys differ from seeds")
        if len(ps) != want:
            bad.append(f"{who}: a {tier} result needs {want} seeds, has {len(ps)}")
        won = sum(1 for v in ps.values() if v == "killed")
        if r.get("outcome") != f"{won} of {len(ps)}":
            bad.append(f"{who}: outcome does not match per_seed")
        if tier == "release":
            if r.get("attempts") != 1:
                bad.append(f"{who}: a release result is one attempt per class per pin per seed set (attempts: 1)")
            key = (who, r.get("pin"), tuple(sorted(ps)), bool(r.get("carried_forward")))
            if not r.get("carried_forward"):
                if key in seen:
                    bad.append(f"{who}: second attempt on pin {r.get('pin')} with the same seed set")
                seen.add(key)
            else:
                note = r.get("impact_note")
                if not (isinstance(note, str) and re.fullmatch(r"docs/probes/g1-impact-[a-z]+-\d{4}-\d{2}-\d{2}\.md", note) and os.path.isfile(os.path.join(ROOT, note))):
                    bad.append(f"{who}: carried_forward needs impact_note, an existing docs/probes/g1-impact-<class>-<date>.md (owner, 2026-12-27)")
                else:
                    text = open(os.path.join(ROOT, note), encoding="utf-8").read()
                    if re.search(r"verdict: *must be re-run", text, re.I):
                        print(f"G1 {who}: STALE (evidence pin {r.get('evidence_pin')}, impact note {note})")
                        stale.append(who)
                    elif re.search(r"verdict: *(stays valid|stands)", text, re.I):
                        print(f"G1 {who}: MET (carried forward, impact note {note})")
                if not r.get("evidence_pin") or r.get("evidence_pin") == r.get("pin"):
                    bad.append(f"{who}: carried_forward needs evidence_pin, an older pin than `pin`")
    if stale and channel == "stable":
        bad.append(f"STABLE release blocked, STALE class(es): {', '.join(stale)} (re-run them; rc only warns)")
    for b in bad:
        print("heldout:", b)
    sys.exit(1 if bad else 0)
