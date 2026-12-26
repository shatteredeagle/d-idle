#!/usr/bin/env python3
"""Helper of tools/provingground/doorbench.sh (card doorbench): the job list, the per-run scenario row, the per-run record and the summary.

A variant may be written VARIANT@BLOCK (baseline@slot2): the variant unchanged, its seeds the registered BLOCK of the seeds file.
results.tsv keeps that spelling in the variant column; grouping by the part before @ pools the blocks of one variant.

  doorbench.py plan [--keys K[=Class],..] [--variants v,..] [--seeds N]    one `KEY CLASS VARIANT SEED` per line
  doorbench.py row KEY CLASS VARIANT SEED OUTDIR                           writes OUTDIR/doorbench.json (+ the id on stdout)
  doorbench.py record RUNDIR                                               one tab-separated result line of a finished run folder
  doorbench.py summary [--json] OUTDIR                                     per variant and per key x variant

Env (tests): DB_VARIANTS, DB_SEEDS, DB_ROWS override data/doorbench/variants.json, data/seeds/heldout.d/doorbench.json,
tools/provingground/scenarios/doorbench.json. Stdlib only.
"""
import glob
import gzip
import json
import os
import re
import subprocess
import sys

HERE = os.path.dirname(os.path.abspath(__file__))
REPO = os.path.dirname(os.path.dirname(HERE))
VARIANTS = os.environ.get("DB_VARIANTS", os.path.join(REPO, "data/doorbench/variants.json"))
SEEDS = os.environ.get("DB_SEEDS", os.path.join(REPO, "data/seeds/heldout.d/doorbench.json"))
ROWS = os.environ.get("DB_ROWS", os.path.join(HERE, "scenarios/doorbench.json"))
CONTROL_KEYS = "sorc-earned-before-andariel-2730,pal-earned-before-andariel-2628"
ANDARIEL_AREA = 37  # Catacombs level 4, where the boss run happens (U: from rowmetrics.AREAS, not re-read from levels.txt here)


def die(msg, code=2):
    print("doorbench: " + msg, file=sys.stderr)
    sys.exit(code)


def load(path):
    try:
        with open(path) as f:
            return json.load(f)
    except (OSError, ValueError) as e:
        die("cannot read %s: %s" % (path, e))


def variants():
    v = load(VARIANTS)
    if v.get("version") != "didle.doorbench.variants/1" or not isinstance(v.get("variants"), dict):
        die("%s: not a didle.doorbench.variants/1 file" % VARIANTS)
    return v["variants"]


def split_ref(ref):
    """VARIANT or VARIANT@BLOCK -> (variant, block or ""): the variant unchanged, only its seed block replaced."""
    base, at, block = ref.partition("@")
    if at and not re.fullmatch(r"[a-z0-9_]+", block):
        die("NO-GO: variant %r: block name %r is not a registered block name" % (ref, block))
    return base, block


def seed_block(ref):
    """The registered seeds of a variant (or of VARIANT@BLOCK: that block's), in order; NO-GO (exit 2) when the register does not hold them."""
    variant, block = split_ref(ref)
    vs = variants()
    if variant not in vs:
        die("NO-GO: variant %r is not in %s (known: %s)" % (variant, VARIANTS, ", ".join(sorted(vs))))
    reg = load(SEEDS).get("doorbench_andariel", {})
    block = block or vs[variant].get("seed_block", "")  # the loader of internal/scenario requires it; a missing one is NO-GO below
    seeds = reg.get("seeds", {}).get(block)
    if not reg.get("registered_before_any_run") or not seeds:
        die("NO-GO: variant %r names seed block %r that %s does not register" % (variant, block, SEEDS))
    return [int(s) for s in seeds]


def key_class(item):
    key, _, cls = item.partition("=")
    if not cls:
        low = key.lower()
        cls = "Sorceress" if low.startswith("sorc") else "Paladin" if low.startswith("pal") else "Barbarian" if low.startswith("bar") else ""
    if not cls:
        die("key %r: class unknown, write it KEY=Class (Sorceress or Paladin)" % key)
    if cls not in ("Sorceress", "Paladin", "Barbarian"):
        die("key %r: class %r has no door bench template row (only Sorceress, Paladin and Barbarian)" % (key, cls))
    if not re.fullmatch(r"[A-Za-z0-9._-]+", key):
        die("key %r is not a valid corpus key" % key)
    return key, cls


def cmd_plan(args):
    keys, vs, n = CONTROL_KEYS, "baseline", 0
    it = iter(args)
    for a in it:
        if a == "--keys": keys = next(it, "")
        elif a == "--variants": vs = next(it, "")
        elif a == "--seeds": n = int(next(it, "0"))
        else: die("plan: unknown argument %s" % a)
    for item in [k for k in keys.split(",") if k]:
        key, cls = key_class(item)
        for v in [x for x in vs.split(",") if x]:
            block = seed_block(v)
            only = variants()[split_ref(v)[0]].get("classes")
            if only and cls not in only:
                print("doorbench: plan skips %s for %s (variant is only for %s)" % (v, key, ", ".join(only)), file=sys.stderr)
                continue
            for s in (block[:n] if n else block):
                print(key, cls, v, s)


def apply_variant(row, variant):  # variant may be VARIANT@BLOCK: door-apply validates the block against SEEDS
    """The one applier is Go (scenario.DoorVariants.Apply through `d2scenario door-apply`), so the driver and its tests cannot drift from it.
    DB_APPLY overrides the command (a prebuilt d2scenario on the worker host)."""
    cmd = os.environ.get("DB_APPLY", "go run ./cmd/d2scenario").split() + ["door-apply", "-variants", VARIANTS, "-seeds", SEEDS, variant]
    p = subprocess.run(cmd, input=json.dumps(row), capture_output=True, text=True, cwd=REPO)
    if p.returncode != 0:
        die("NO-GO: variant %s: %s" % (variant, p.stderr.strip() or "door-apply failed"))
    return json.loads(p.stdout)


def cmd_row(args):
    if len(args) != 5: die("usage: row KEY CLASS VARIANT SEED OUTDIR")
    key, cls, variant, seed, outdir = args[0], args[1], args[2], int(args[3]), args[4]
    key_class("%s=%s" % (key, cls))
    if seed not in seed_block(variant):
        die("NO-GO: seed %d is not in the registered block of variant %r" % (seed, variant))
    f = load(ROWS)
    rows = {s["id"]: s for s in f["scenarios"]}
    base = "doorbench.andariel." + cls.lower()
    row = rows.get(base + "." + split_ref(variant)[0]) or rows.get(base + ".baseline") or die("no template row for %s" % cls)
    row = json.loads(json.dumps(row))
    row["id"] = base
    row["pre"]["from_save"] = key  # before the applier: a stage write on a from_save row sets pre.bench_stage
    row["matrix"] = {"classes": [cls], "seeds": [seed]}
    row = apply_variant(row, variant)
    rid = row["id"]
    f["scenarios"] = [row]
    os.makedirs(outdir, exist_ok=True)
    with open(os.path.join(outdir, "doorbench.json"), "w") as o:
        json.dump(f, o, indent=1)
    # the runner loads a whole directory: the behaviour table is read by the validator
    for n in ("behaviours.json",):
        src = os.path.join(os.path.dirname(ROWS), n)
        if os.path.exists(src):
            with open(src) as i, open(os.path.join(outdir, n), "w") as o:
                o.write(i.read())
    print(rid)


def lines(path):
    op = gzip.open if path.endswith(".gz") else open
    if path.endswith(".zst"):
        try:
            p = subprocess.run(["zstd", "-dc", path], capture_output=True, check=True)
        except (OSError, subprocess.CalledProcessError):
            return
        yield from p.stdout.decode("utf8", "replace").splitlines()
        return
    with op(path, "rt", errors="replace") as f:
        yield from f


def parse_log(path):
    """killed, died, lowest life percent (0 on a death, -1 none) from the bot log: the same lines as cmd/d2scenario ParseAttempt (V by reading it)."""
    killed = died = False
    low = -1
    for l in lines(path):
        if not l.startswith("{"):
            continue
        try:
            m = json.loads(l)
        except ValueError:
            continue
        msg = m.get("msg")
        if msg == "character died":
            died = True
        elif msg == "boss run" and str(m.get("boss", "")).lower() == "andariel" and m.get("killed"):
            killed = True
            break
        elif msg == "minute" and m.get("area") == ANDARIEL_AREA:
            h = m.get("hpMinPct")
            if isinstance(h, (int, float)) and h < 100 and (low < 0 or h < low):
                low = int(h)
    return killed, died, 0 if died else low


def cmd_record(args):
    d = args[0]
    run = open(os.path.join(d, "RUN.txt")).read() if os.path.exists(os.path.join(d, "RUN.txt")) else ""
    m = re.search(r"^row \S+ class (\S+) seed (\d+) key (\S+) variant (\S+)", run, re.M)
    if not m: die("%s: RUN.txt has no row line" % d)
    cls, seed, key, variant = m.groups()
    rc = re.search(r"^rc (\d+)", run, re.M)
    res = glob.glob(os.path.join(d, "out", "**", "results.json"), recursive=True)
    status, vmin, boss, lost = "VOID", 0.0, None, False
    if res:
        r = (load(res[0]).get("results") or [{}])[0]
        # stop_on boss_killed_or_death: the runner ended the run after the first death or park (internal/scenario FirstFightLoss)
        lost = str((r.get("official") or {}).get("stopped_on", "")).startswith("first_fight_loss")
        status, vmin = r.get("status", "VOID"), float(r.get("virtual_min") or 0)
        for a in r.get("asserts") or []:
            if a.get("kind") == "boss_killed":
                boss = a.get("ok")
    logs = sorted(glob.glob(os.path.join(d, "out", "**", "*bot.log*"), recursive=True))
    killed, died, low = parse_log(logs[0]) if logs else (False, False, -1)
    if boss is not None:
        killed = bool(boss)  # the runner's verdict wins over the log read
    if lost:
        killed, died = False, True  # a first-fight loss is a death for the bench, whatever the log read or a kill in the grace says
    end = "killed" if killed else "died" if died else "void" if status in ("VOID", "BLOCKED") or not res else "timeout"
    lost_pct = (100 - low) if low >= 0 else ""
    print("\t".join(map(str, [key, cls, variant, seed, end, int(killed), int(died), 100 if lost else lost_pct, "%.1f" % vmin, status, rc.group(1) if rc else "-"])))


COLS = ["key", "class", "variant", "seed", "end", "kill", "death", "life_lost", "virtual_min", "status", "rc"]


def read_results(out):
    rows = []
    for rd in sorted(glob.glob(os.path.join(out, "*", "RUN.txt"))):
        run = open(rd).read()
        if not re.search(r"^(rc |VOID |ttl |INVALID-STALLED|STALLED)", run, re.M):
            continue  # in flight
        p = subprocess.run([sys.executable, "-I", os.path.abspath(__file__), "record", os.path.dirname(rd)], capture_output=True, text=True, env=os.environ)
        if p.returncode == 0:
            rows.append(dict(zip(COLS, p.stdout.rstrip("\n").split("\t"))))
    return rows


def agg(rows):
    n = len(rows)
    voids = sum(r["end"] == "void" for r in rows)
    ok = [r for r in rows if r["end"] != "void"]
    lost = [float(r["life_lost"]) for r in ok if r["life_lost"] != ""]
    return {"runs": n, "void": voids, "n": len(ok), "kills": sum(int(r["kill"]) for r in ok),
            "deaths": sum(int(r["death"]) for r in ok),
            "life_lost_mean": round(sum(lost) / len(lost), 1) if lost else None,
            "virtual_min_mean": round(sum(float(r["virtual_min"]) for r in ok) / len(ok), 1) if ok else None}


def cmd_summary(args):
    js = "--json" in args
    args = [a for a in args if a != "--json"]
    if len(args) != 1: die("usage: summary [--json] OUTDIR")
    rows = read_results(args[0])
    groups = {}
    for r in rows:
        groups.setdefault((r["variant"], "*"), []).append(r)
        groups.setdefault((r["variant"], r["key"]), []).append(r)
    res = [dict(variant=v, key=k, **agg(g)) for (v, k), g in sorted(groups.items(), key=lambda kv: (kv[0][0], kv[0][1] != "*", kv[0][1]))]
    if js:
        print(json.dumps(res, indent=1)); return
    print("%-12s %-36s %4s %4s %5s %6s %9s %12s" % ("variant", "key", "runs", "void", "kills", "deaths", "life_lost", "virtual_min"))
    for a in res:
        print("%-12s %-36s %4d %4d %2d/%-2d %6d %9s %12s" % (a["variant"], "ALL KEYS" if a["key"] == "*" else a["key"], a["runs"], a["void"], a["kills"], a["n"], a["deaths"],
              "-" if a["life_lost_mean"] is None else a["life_lost_mean"], "-" if a["virtual_min_mean"] is None else a["virtual_min_mean"]))


def main():
    cmds = {"plan": cmd_plan, "row": cmd_row, "record": cmd_record, "summary": cmd_summary}
    if len(sys.argv) < 2 or sys.argv[1] not in cmds:
        print(__doc__); sys.exit(2)
    cmds[sys.argv[1]](sys.argv[2:])


main()
