#!/usr/bin/env python3
"""Validate data/seeds/heldout.json: python3 -I data/seeds/check.py (exit 1 on a finding)."""
import json
import os
import sys

p = sys.argv[1] if len(sys.argv) > 1 else os.path.join(os.path.dirname(os.path.abspath(__file__)), "heldout.json")
d = json.load(open(p))
bad = []
seeds = d.get("seeds")
if not (isinstance(seeds, list) and seeds and all(isinstance(s, int) for s in seeds) and len(set(seeds)) == len(seeds)):
    bad.append("seeds must be a non-empty list of distinct integers")
elif 13 in seeds:
    bad.append("seed 13 is exploratory and must not be held out")
rr = d.get("release_rule")
if not (isinstance(rr, dict) and rr.get("seeds_per_class") == 10 and rr.get("min_kills") == 8 and rr.get("attempts") and rr.get("judge")):
    bad.append("release_rule must carry seeds_per_class 10, min_kills 8, attempts and judge")
    rr = {}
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
    if tier == "release" and r.get("attempts") != 1:
        bad.append(f"{who}: a release result is one attempt per code version (attempts: 1)")
for b in bad:
    print("heldout:", b)
sys.exit(1 if bad else 0)
