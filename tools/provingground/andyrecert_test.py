#!/usr/bin/env python3
"""Offline test of andyrecert.py report with synthetic run directories (no game)."""
import json, os, subprocess, sys, tempfile

here = os.path.dirname(os.path.abspath(__file__))
tool = os.path.join(here, "andyrecert.py")
ROW = {"Paladin": ("level.fresh-andariel-b-recert", 6100), "Sorceress": ("level.fresh-andariel-sorc-b-recert", 6110)}


def mk(d, cls, i, killed, eng="e882f88b", cause="", writes=0):
    row, base = ROW[cls]
    p = os.path.join(d, "%s-%d" % (cls, i)); os.makedirs(p)
    open(os.path.join(p, "RUN.txt"), "w").write("engine %s\n" % eng)
    r = {"id": row, "class": cls, "seed": base + i, "status": "GREEN" if killed else "RED", "virtual_min": 400,
         "asserts": [{"kind": "boss_killed", "ok": killed, "got": "x"}], "state": {"writes_after_start": writes}}
    if cause:
        r["cause"] = cause
    json.dump(r, open(os.path.join(p, "results.json"), "w"))
    return {"scenario": row, "class": cls, "seed": base + i, "run_label": "Earned"}


def run(d, led, *extra):
    lf = os.path.join(d, "ledger.jsonl")
    open(lf, "w").write("\n".join(json.dumps(x) for x in led))
    o = subprocess.run([sys.executable, "-I", tool, "report", "--out", d, "--ledger", lf, "--date", "2026-12-11", *extra], capture_output=True, text=True)
    return o.stdout


with tempfile.TemporaryDirectory() as d:
    led = [mk(d, "Paladin", i, i != 3) for i in range(10)]            # 9 of 10
    led += [mk(d, "Sorceress", i, i < 8) for i in range(10)]          # exactly 8 of 10
    out = run(d, led)
    assert "Paladin: kills 9 of 10" in out and "Sorceress: kills 8 of 10" in out and out.rstrip().endswith("GATE G1: MET"), out

with tempfile.TemporaryDirectory() as d:
    led = [mk(d, "Paladin", i, True) for i in range(10)]
    led += [mk(d, "Sorceress", i, i < 7) for i in range(10)]          # 7 of 10 fails
    assert run(d, led).rstrip().endswith("GATE G1: PARTIAL")

with tempfile.TemporaryDirectory() as d:
    led = [mk(d, "Paladin", i, True, eng="d7e6d776") for i in range(10)]   # old engine: all VOID
    led += [mk(d, "Sorceress", i, True) for i in range(10)]
    out = run(d, led)
    assert "Paladin: kills 0 of 10" in out and out.rstrip().endswith("GATE G1: PARTIAL"), out

with tempfile.TemporaryDirectory() as d:
    led = [mk(d, "Paladin", i, True) for i in range(9)] + [mk(d, "Paladin", 9, False, cause="wall_cap")]
    led += [mk(d, "Sorceress", i, True) for i in range(10)]
    w = os.path.join(d, "t.md")
    out = run(d, led, "--write", w)                                   # a VOID run is not a miss, but only 9 valid
    assert out.rstrip().endswith("GATE G1: PARTIAL") and "INCOMPLETE" in out
    assert "GATE G1: PARTIAL" in open(w).read()
with tempfile.TemporaryDirectory() as d:                              # the runner wraps the row in {"results": [row]}
    led = [mk(d, "Paladin", i, True) for i in range(10)] + [mk(d, "Sorceress", i, True) for i in range(10)]
    for f in [os.path.join(a, "results.json") for a, _, fs in os.walk(d) if "results.json" in fs]:
        json.dump({"version": "x", "results": [json.load(open(f))]}, open(f, "w"))
    assert "Paladin: kills 10 of 10" in run(d, led)
with tempfile.TemporaryDirectory() as d:                              # --write: MET line only on 8+ Earned kills of 10 per class
    led = [mk(d, "Paladin", i, True) for i in range(10)] + [mk(d, "Sorceress", i, i < 8) for i in range(10)]
    w = os.path.join(d, "met.md")
    run(d, led, "--write", w)
    assert "GATE G1: MET" in open(w).read()
    for x in led:
        if x["class"] == "Paladin":
            x["run_label"] = "Unverified"                              # killed but not Earned: no kill counts
    w2 = os.path.join(d, "no.md")
    out = run(d, led, "--write", w2)
    assert "Paladin: kills 0 of 10" in out and "GATE G1: MET" not in open(w2).read()
print("ok")
