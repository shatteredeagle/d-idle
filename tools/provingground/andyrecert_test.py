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
# card runsuffix: a run into a non-empty ROW-SEED dir moves the old dir aside (-r1, -r2), never overwrites it
sh = os.path.join(here, "andyrecert.sh")
pin = subprocess.run(["sed", "-n", 's/.*"commit": *"\\([0-9a-f]\\{8\\}\\).*/\\1/p', os.path.join(here, "..", "..", "release", "fork-pins.json")], capture_output=True, text=True).stdout.split()[0]


def shell_run(d, seed, tag):
    seeds = os.path.join(d, "seeds.json")
    json.dump({"andyrecert_g1": {"registered_before_any_run": True, "seeds": {"x": [seed]}}}, open(seeds, "w"))
    stub = os.path.join(d, "stub.sh")
    open(stub, "w").write('#!/bin/sh\nwhile [ $# -gt 0 ]; do [ "$1" = -out ] && o=$2; shift; done\necho %s > "$o/results.json"\necho %s > "$o/bot.log"\n' % (tag, tag))
    os.chmod(stub, 0o755)
    eng = os.path.join(d, "d2d-" + pin)
    open(eng, "w").write("#!/bin/sh\n"); os.chmod(eng, 0o755)
    env = dict(os.environ, ANDY_OUT=os.path.join(d, "sum"), ANDY_SEEDS=seeds, ANDY_RUN_CMD=stub, PG_D2D_BIN=eng, ANDY_END_EPOCH="1",
               ANDY_ZSTD="no-such-zstd", ANDY_SLOTS_DIR=os.path.join(d, "slots"), ANDY_STALL_POLL="1")
    return subprocess.run(["bash", sh, "run", "level.x", "Paladin", str(seed)], capture_output=True, text=True, env=env, cwd=os.path.join(here, "..", ".."))


def rd(p):
    return open(p).read().strip()


with tempfile.TemporaryDirectory() as d:
    sumd = os.path.join(d, "sum")
    r = shell_run(d, 6211, "first")                                   # first run into an absent dir: as before, no suffix
    assert r.returncode == 0, r.stderr
    assert rd(os.path.join(sumd, "level.x-6211", "out", "results.json")) == "first"
    assert sorted(x for x in os.listdir(sumd) if x[0] != ".") == ["level.x-6211"], os.listdir(sumd)
    r = shell_run(d, 6211, "second")                                  # rerun: the RED run's dir is kept, byte for byte
    assert r.returncode == 0, r.stderr
    assert rd(os.path.join(sumd, "level.x-6211-r1", "out", "results.json")) == "first"
    assert rd(os.path.join(sumd, "level.x-6211", "out", "results.json")) == "second"
    shell_run(d, 6211, "third")
    assert rd(os.path.join(sumd, "level.x-6211-r1", "out", "results.json")) == "first"
    assert rd(os.path.join(sumd, "level.x-6211-r2", "out", "results.json")) == "second"
    assert rd(os.path.join(sumd, "level.x-6211", "out", "results.json")) == "third"

# card g1report: report --exp DIR tallies the experiment's own row and seeds
XROW = "level.x-sorc"


def xmk(d, seed, killed=True, label="Earned", writes=0, eng="e882f88b", cause=""):
    p = os.path.join(d, "%s-%d" % (XROW, seed)); os.makedirs(os.path.join(p, "out"))
    open(os.path.join(p, "RUN.txt"), "w").write("engine %s\n" % eng)
    r = {"id": XROW, "class": "Sorceress", "seed": seed, "status": "GREEN" if killed else "RED", "virtual_min": 100,
         "asserts": [{"kind": "boss_killed", "ok": killed, "got": "x"}], "state": {"writes_after_start": writes}}
    if cause:
        r["cause"] = cause
    json.dump({"results": [r]}, open(os.path.join(p, "out", "results.json"), "w"))
    open(os.path.join(p, "out", "ledger.jsonl"), "w").write(json.dumps({"scenario": XROW, "class": "Sorceress", "seed": seed, "run_label": label}) + "\n")


def xexp(d, seeds, bad=None, skip=()):
    bad = bad or {}
    json.dump({"andyrecert_g1": {"seeds": {"manifest": seeds}}}, open(os.path.join(d, "seeds.json"), "w"))
    json.dump({"arms": [{"row": XROW, "class": "Sorceress"}], "claim": "need 8 of 10", "env": {"PG_D2D_BIN": "/b/d2d.line-e882f88b-linuxbuild"}},
              open(os.path.join(d, "MANIFEST.json"), "w"))
    for s in seeds:
        if s not in skip:
            xmk(d, s, **bad.get(s, {}))
    o = subprocess.run([sys.executable, "-I", tool, "report", "--exp", d], capture_output=True, text=True)
    return o.stdout


with tempfile.TemporaryDirectory() as d:                              # 8 Earned kills, one RED: PASS; the 10th seed still running
    out = xexp(d, list(range(500, 510)), skip=(509,), bad={503: {"killed": False}})
    assert "Sorceress: kills 8 of 10" in out and out.rstrip().endswith("GATE G1 (exp): PASS"), out
with tempfile.TemporaryDirectory() as d:                              # 7 kills, 2 RED, 1 running: PARTIAL; a third RED makes 8 unreachable: FAIL
    out = xexp(d, list(range(500, 510)), skip=(509,), bad={501: {"killed": False}, 502: {"killed": False}})
    assert "kills 7 of 10" in out and out.rstrip().endswith("GATE G1 (exp): PARTIAL"), out
with tempfile.TemporaryDirectory() as d:
    out = xexp(d, list(range(500, 510)), bad={i: {"killed": False} for i in (501, 502, 503)})
    assert out.rstrip().endswith("GATE G1 (exp): FAIL"), out
with tempfile.TemporaryDirectory() as d:                              # VOID is listed and replaced by the next manifest seed
    out = xexp(d, list(range(500, 512)), bad={505: {"cause": "wall_cap"}})
    assert "VOID 1 505" in out and "| 505 | VOID" in out and "| 510 | KILL" in out and out.rstrip().endswith("PASS"), out
with tempfile.TemporaryDirectory() as d:                              # Unverified label and writes>0 kills do not count
    out = xexp(d, list(range(500, 510)), bad={500: {"label": "Unverified"}, 501: {"writes": 3}})
    assert "kills 8 of 10" in out and "| 500 | MISS | killed but label Unverified" in out and "writes after start 3" in out, out
    assert out.rstrip().endswith("PASS"), out
with tempfile.TemporaryDirectory() as d:                              # wrong engine: all VOID
    out = xexp(d, list(range(500, 510)), bad={i: {"eng": "d7e6d776"} for i in range(500, 510)})
    assert "kills 0 of 10" in out and out.rstrip().endswith("PARTIAL"), out
print("ok")
