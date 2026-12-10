#!/usr/bin/env python3
"""Validate docs/research/data/fidelity-chart-act1-2.json (card act2matrix).

Checks: unique family ids; every family has the 11 canonical layers (part B may add the
declared extra layers); cell values and tags from the closed sets; counts are integers or
null; a MATCH or DEVIATES cell never carries tag U; verdict from the closed set; weights are
checked PER weight_group (Act 1 kill share and the Act 2 spawn-model weights are never
summed together); the verdict tally in the file equals the recount. The old
tools/research/check_act1_chart.py still validates the Act 1 source file on its own.
Run: python3 -I tools/research/check_fidelity_chart.py [file]
"""
import json
import os
import sys

VALUES = {"MATCH", "DEVIATES", "UNTESTED", "NA"}
TAGS = {"V run", "V read", "S", "I", "U", "D"}
VERDICTS = {"MATCH", "DEVIATES", "UNTESTED"}
SUM_LOW, SUM_HIGH = 0.97, 1.03


def check(d):
    errs = []
    layers = d.get("layers", [])
    extra = set(d.get("extra_layers", []))
    fams = d.get("families", [])
    if len(layers) != 11 or len(set(layers)) != 11:
        errs.append("need 11 distinct canonical layers, got %d" % len(layers))
    groups = {g["id"]: g for g in d.get("weight_groups", [])}
    if not d.get("weight_basis"):
        errs.append("missing weight_basis")
    for g in groups.values():
        if not g.get("basis") or g.get("weight_tag") not in TAGS:
            errs.append("weight group %s: need basis and a weight_tag" % g.get("id"))
    ids = [f.get("id") for f in fams]
    if len(set(ids)) != len(ids):
        errs.append("duplicate family id")
    sums = {}
    tally = {}
    for f in fams:
        fid = f.get("id", "?")
        if f.get("act") not in (1, 2, 4):
            errs.append("%s: act must be 1, 2 or 4" % fid)
        if f.get("act") == 2 and f.get("part") not in ("desert", "dungeons", "late", "bosses"):
            errs.append("%s: Act 2 family needs a part" % fid)
        if f.get("act") == 4 and f.get("part") not in ("levels", "bosses"):
            errs.append("%s: Act 4 family needs a part (levels or bosses)" % fid)
        if f.get("act") == 1 and f.get("part") is not None:
            errs.append("%s: Act 1 family has no part" % fid)
        if not f.get("monster_ids"):
            errs.append("%s: no monster ids" % fid)
        g = f.get("weight_group")
        if g not in groups:
            errs.append("%s: unknown weight_group %r" % (fid, g))
        w = f.get("weight")
        if w is not None:
            if not isinstance(w, (int, float)) or w < 0 or w > 1:
                errs.append("%s: bad weight %r" % (fid, w))
            else:
                sums[g] = sums.get(g, 0.0) + w
            if f.get("weight_tag") not in TAGS:
                errs.append("%s: weight needs a weight_tag" % fid)
        v = f.get("verdict")
        if v not in VERDICTS:
            errs.append("%s: unknown verdict %r" % (fid, v))
        key = "act%d%s" % (f.get("act", 0), "" if f.get("part") is None else "-" + str(f["part"]))
        t = tally.setdefault(key, {"MATCH": 0, "DEVIATES": 0, "UNTESTED": 0})
        if v in t:
            t[v] += 1
        cells = f.get("layers", {})
        have = set(cells)
        if not set(layers) <= have or not have - set(layers) <= extra:
            errs.append("%s: layer set differs (missing %s, unexpected %s)" % (
                fid, sorted(set(layers) - have), sorted(have - set(layers) - extra)))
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
    for gid, s in sums.items():
        rest = 0.0
        if gid == "act1":
            rest = d["acts"][0]["kill_mix"].get("unattributed_pct", 0) / 100.0
        if not SUM_LOW <= s + rest <= SUM_HIGH:
            errs.append("weight group %s sums to %.4f (+ unattributed %.4f), expected about 1" % (gid, s, rest))
    stated = d.get("verdict_tally", {})
    if stated.get("by_group") != tally:
        errs.append("verdict tally by group differs from the recount: %r" % tally)
    total = {"MATCH": 0, "DEVIATES": 0, "UNTESTED": 0}
    for t in tally.values():
        for k, n in t.items():
            total[k] += n
    if stated.get("total") != total or stated.get("families") != len(fams):
        errs.append("verdict total differs from the recount: %r" % total)
    return errs


def main():
    here = os.path.dirname(os.path.abspath(__file__))
    path = sys.argv[1] if len(sys.argv) > 1 else os.path.join(
        here, "..", "..", "docs", "research", "data", "fidelity-chart-act1-2.json")
    with open(path) as fh:
        d = json.load(fh)
    errs = check(d)
    for e in errs:
        print("FAIL", e)
    if errs:
        sys.exit(1)
    print("ok: %d families, %d layers, tally %r" % (len(d["families"]), len(d["layers"]), d["verdict_tally"]["total"]))


if __name__ == "__main__":
    main()
