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
for r in d.get("results", []):
    if r.get("status") == "pending":
        continue
    ps = r.get("per_seed", {})
    if sorted(int(k) for k in ps) != sorted(seeds or []):
        bad.append(f"{r.get('build')}: per_seed keys differ from seeds")
    won = sum(1 for v in ps.values() if v == "killed")
    if r.get("outcome") != f"{won} of {len(seeds or [])}":
        bad.append(f"{r.get('build')}: outcome does not match per_seed")
for b in bad:
    print("heldout:", b)
sys.exit(1 if bad else 0)
