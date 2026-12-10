#!/usr/bin/env python3
"""Validate docs/research/data/act1-fidelity-chart.json (card act1matrix).

Checks: 23 families, the 11 layers on every family, cell values and tags from the
closed sets, counts are integers or null, weights sum near 1 together with the
unattributed share, and the family verdicts tally with the audit (18 MATCH,
0 DEVIATES, 5 UNTESTED). Run: python3 -I tools/research/check_act1_chart.py [file]
"""
import json
import os
import sys

VALUES = {"MATCH", "DEVIATES", "UNTESTED", "NA"}
TAGS = {"V run", "V read", "S", "I", "U"}
VERDICTS = {"MATCH": 18, "DEVIATES": 0, "UNTESTED": 5}


def check(d):
    errs = []
    layers = d.get("layers", [])
    fams = d.get("families", [])
    if len(layers) != 11 or len(set(layers)) != 11:
        errs.append("need 11 distinct layers, got %d" % len(layers))
    if len(fams) != 23:
        errs.append("need 23 families, got %d" % len(fams))
    ids = [f.get("id") for f in fams]
    if len(set(ids)) != len(ids):
        errs.append("duplicate family id")
    total = 0.0
    tally = {}
    for f in fams:
        fid = f.get("id", "?")
        if not f.get("monster_ids"):
            errs.append("%s: no monster ids" % fid)
        w = f.get("weight")
        if w is not None:
            if not isinstance(w, (int, float)) or w < 0:
                errs.append("%s: bad weight %r" % (fid, w))
            else:
                total += w
        v = f.get("verdict")
        if v not in VERDICTS:
            errs.append("%s: unknown verdict %r" % (fid, v))
        tally[v] = tally.get(v, 0) + 1
        cells = f.get("layers", {})
        if set(cells) != set(layers):
            errs.append("%s: layer set differs" % fid)
        for name, c in cells.items():
            if c.get("value") not in VALUES:
                errs.append("%s.%s: unknown value %r" % (fid, name, c.get("value")))
            if c.get("tag") not in TAGS:
                errs.append("%s.%s: unknown tag %r" % (fid, name, c.get("tag")))
            n = c.get("count")
            if n is not None and (not isinstance(n, int) or isinstance(n, bool) or n < 0):
                errs.append("%s.%s: bad count %r" % (fid, name, n))
            if not c.get("note"):
                errs.append("%s.%s: empty note" % (fid, name))
            if c.get("value") in ("MATCH", "DEVIATES") and c.get("tag") == "U":
                errs.append("%s.%s: %s needs evidence, tag U" % (fid, name, c["value"]))
    rest = d.get("kill_mix", {}).get("unattributed_pct", 0) / 100.0
    if not 0.98 <= total + rest <= 1.02:
        errs.append("weights %.4f + unattributed %.4f not near 1" % (total, rest))
    tally = {k: tally.get(k, 0) for k in VERDICTS}
    if tally != VERDICTS:
        errs.append("verdict tally %r, audit says %r" % (tally, VERDICTS))
    return errs


def main():
    here = os.path.dirname(os.path.abspath(__file__))
    path = sys.argv[1] if len(sys.argv) > 1 else os.path.join(
        here, "..", "..", "docs", "research", "data", "act1-fidelity-chart.json")
    with open(path) as fh:
        d = json.load(fh)
    errs = check(d)
    for e in errs:
        print("FAIL", e)
    if errs:
        sys.exit(1)
    print("ok: %d families, %d layers" % (len(d["families"]), len(d["layers"])))


if __name__ == "__main__":
    main()
