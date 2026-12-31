#!/usr/bin/env python3
"""Experiment manifest (card expmanifest, docs/research/lab-redesign-2026-12-26.md C.2 to C.4): schema, validation, plan.

  manifest.py check MANIFEST [--arms FILE] [--tree DIR] [--scenarios DIR] [--pool FILE ...] [--ledger FILE]
  manifest.py plan  MANIFEST --out DIR [--go] [--tree ...] [--pool ...] [--ledger ...]   (launch.sh calls this)

Schema didle.manifest/1 (JSON; unknown keys are refused, because a key the launcher cannot enforce is a promise it cannot keep):
  version     "didle.manifest/1"
  experiment  id, letters digits . _ -        claim  the question and the decision rule, text (recorded before arm 1)
  pin         commit hash the tree must be at (7..40 hex)        tree  optional checkout of the pin (HEAD and a clean tree are checked)
  start       {load_max (default 30, < 30 enforced), max_arms >= 1, hidden true, nice 19, ttl_s (default 60000)}
  stop        {read_min 600, enforce true}   stopread.sh enforce: every non-sentinel arm is stopped at the minute-600 read when it says STOP
  env         optional extra PG_*, ANDY_*, D2BOT_*, D2DCTL_*, D2SCEN_* settings (never the ones the launcher owns)
  arms        [{arm (arms.txt name), row, class, knobs {k: v}, seeds (a count drawn from the pool, or a list of registered seeds),
                cap_vmin (whole virtual minutes, < 6000: a fresh arm), sentinel (bool)}]
Exactly one arm carries `sentinel: true` (runs to the cap, stopread.sh SENTINEL file) when stop.enforce is on and there is more than one arm.
The manifest hash is sha256 of the canonical JSON (sorted keys, compact). `plan --go` records MANIFEST.json, MANIFEST.sha256 and ARM.txt
in the output dir and draws the pool seeds (seedpool.py draw EXPERIMENT HASH, one draw per experiment) before it prints the arm lines,
so the launcher starts nothing before the hash is on disk and in the spent ledger.
"""
import argparse
import glob
import hashlib
import json
import os
import re
import subprocess
import sys

HERE = os.path.dirname(os.path.abspath(__file__))
PG = os.path.dirname(HERE)
sys.path.insert(0, PG)
import recipecheck  # noqa: E402
import seedpool  # noqa: E402

VERSION = "didle.manifest/1"
TOP = {"version", "experiment", "claim", "pin", "tree", "start", "stop", "env", "stall", "arms"}
START = {"load_max", "max_arms", "hidden", "nice", "ttl_s"}
STOP = {"read_min", "enforce"}
ARM = {"arm", "row", "class", "knobs", "seeds", "cap_vmin", "sentinel"}
STALL = {"v2", "lines", "signals", "min_lines", "wait_lines", "silent_min"}
# block key -> env the runner reads (cmd/d2scenario stallBudgetEnv); the launcher owns them, manifest.env cannot set them
STALL_ENV = {"lines": "D2SCEN_STALL_LINES", "signals": "D2SCEN_STALL_SIGNALS", "min_lines": "D2SCEN_STALL_MIN_LINES",
             "wait_lines": "D2SCEN_STALL_WAIT_LINES", "silent_min": "D2SCEN_STALL_SILENT_MIN"}
STALL_SIGNALS = ("xp", "kills", "gold", "area")  # internal/scenario StallSignalNames
OWNED_ENV = {"ANDY_CAP_VMIN", "ANDY_OUT", "ANDY_SEEDS", "D2SCEN_KNOBS", "PG_JOB", "PG_DIR", "D2SCEN_STALL_V2"} | set(STALL_ENV.values())
ENV_KEY = re.compile(r"(PG|ANDY|D2BOT|D2DCTL|D2SCEN)_[A-Z0-9_]+")
READ_MIN = 600  # stopread.sh READ_MIN is fixed; another value cannot be enforced
LOAD_GATE = 30
FRESH_LIMIT = recipecheck.FRESH_LIMIT


def is_int(x):
    return isinstance(x, int) and not isinstance(x, bool)


def stall_check(sb):
    """Refusals of the optional top-level stall block (stall v2 selection for every arm; absent = nothing set)."""
    if not isinstance(sb, dict):
        return ["stall must be an object"]
    bad = unknown(sb, STALL, "stall")
    if "v2" in sb and not isinstance(sb["v2"], bool):
        bad.append("stall.v2 must be true or false")
    if "lines" in sb and not (is_int(sb["lines"]) and 10 <= sb["lines"] <= 300):
        bad.append("stall.lines must be a whole number 10..300")
    for k in ("min_lines", "wait_lines", "silent_min"):
        if k in sb and not (is_int(sb[k]) and sb[k] >= 1):
            bad.append("stall.%s must be a whole number >= 1" % k)
    if "signals" in sb:
        sg = sb["signals"]
        parts = sg.split(",") if isinstance(sg, str) and sg else []
        if not parts or any(x not in STALL_SIGNALS for x in parts) or len(set(parts)) != len(parts):
            bad.append("stall.signals must be a comma list of %s" % ", ".join(STALL_SIGNALS))
    if sb and "lines" not in sb:
        bad.append("stall.lines is required (it is the window; without it the runner stop stays off)")
    return bad


def stall_env(m):
    """The (name, value) pairs the stall block turns into; empty without the block."""
    sb = m.get("stall")
    if not isinstance(sb, dict) or not sb:
        return []
    out = [("D2SCEN_STALL_V2", "1")] if sb.get("v2") else []
    out += [(STALL_ENV[k], str(sb[k])) for k in STALL_ENV if k in sb]
    return out


def canonical(m):
    return json.dumps(m, sort_keys=True, separators=(",", ":"))


def manifest_hash(m):
    return hashlib.sha256(canonical(m).encode()).hexdigest()


def knob_text(knobs):
    return ",".join("%s=%s" % (k, knobs[k]) for k in sorted(knobs))


def unknown(d, allowed, what):
    return ["%s: key %r is not part of %s and cannot be enforced" % (what, k, VERSION) for k in sorted(d) if k not in allowed]


def validate(m, arms_file, scenarios=None, tree=None):
    """-> list of refusals (empty = the launcher can enforce every line of this manifest)."""
    bad = []
    if not isinstance(m, dict):
        return ["manifest must be a JSON object"]
    bad += unknown(m, TOP, "manifest")
    if m.get("version") != VERSION:
        bad.append("version must be %s" % VERSION)
    exp = m.get("experiment")
    if not (isinstance(exp, str) and re.fullmatch(r"[A-Za-z0-9._-]+", exp)):
        bad.append("experiment must be an id of letters, digits, . _ -")
    if not (isinstance(m.get("claim"), str) and len(m["claim"].strip()) >= 20):
        bad.append("claim must be the question and decision rule in words (at least 20 characters)")
    if not (isinstance(m.get("pin"), str) and re.fullmatch(r"[0-9a-f]{7,40}", m["pin"])):
        bad.append("pin must be one commit hash (7 to 40 hex)")
    if "tree" in m and not (isinstance(m["tree"], str) and m["tree"]):
        bad.append("tree must be a path")

    st = m.get("start")
    if not isinstance(st, dict):
        bad.append("start rules are required (load_max, max_arms, hidden, nice)")
        st = {}
    bad += unknown(st, START, "start")
    lm = st.get("load_max", LOAD_GATE)
    if not (isinstance(lm, (int, float)) and not isinstance(lm, bool) and 0 < lm <= LOAD_GATE):
        bad.append("start.load_max must be a number in (0, %d]: the load gate is below %d" % (LOAD_GATE, LOAD_GATE))
    if not (is_int(st.get("max_arms")) and st["max_arms"] >= 1):
        bad.append("start.max_arms must be a whole number >= 1")
    if st.get("hidden") is not True:
        bad.append("start.hidden must be true: a visible instance cannot be started by the launcher")
    if st.get("nice") != 19:
        bad.append("start.nice must be 19 (the launcher starts arms at nice 19 and nothing else)")
    if "ttl_s" in st and not (is_int(st["ttl_s"]) and st["ttl_s"] > 0):
        bad.append("start.ttl_s must be a whole number of seconds")

    sp = m.get("stop")
    enforce = False
    if not isinstance(sp, dict):
        bad.append("stop rule is required (read_min 600, enforce true|false)")
    else:
        bad += unknown(sp, STOP, "stop")
        if sp.get("read_min") != READ_MIN:
            bad.append("stop.read_min must be %d: stopread.sh reads at game minute %d only" % (READ_MIN, READ_MIN))
        if not isinstance(sp.get("enforce"), bool):
            bad.append("stop.enforce must be true or false (stopread.sh enforce stops non-sentinel arms; false is stated, not silent)")
        enforce = sp.get("enforce") is True

    env = m.get("env", {})
    if not isinstance(env, dict):
        bad.append("env must be an object")
    else:
        for k, v in env.items():
            if not ENV_KEY.fullmatch(k) or k in OWNED_ENV:
                bad.append("env %s: not allowed (the launcher owns %s; only PG_, ANDY_, D2BOT_, D2DCTL_, D2SCEN_ names)" % (k, ", ".join(sorted(OWNED_ENV))))
            if not isinstance(v, (str, int)) or isinstance(v, bool) or "\n" in str(v):
                bad.append("env %s: value must be a one-line string or number" % k)

    if "stall" in m:
        bad += stall_check(m["stall"])

    arms = m.get("arms")
    if not isinstance(arms, list) or not arms:
        bad.append("arms must be a non-empty list")
        return bad
    decl = recipecheck.parse_arms(arms_file) if arms_file and os.path.isfile(arms_file) else None
    if decl is None:
        bad.append("arms.txt %s not found" % arms_file)
    sentinels = 0
    total = 0
    for i, a in enumerate(arms):
        w = "arm %d" % (i + 1)
        if not isinstance(a, dict):
            bad.append("%s: must be an object" % w)
            continue
        bad += unknown(a, ARM, w)
        for k in ("arm", "row", "class"):
            if not (isinstance(a.get(k), str) and a[k]):
                bad.append("%s: %s is required" % (w, k))
        w = "arm %s" % a.get("arm", i + 1)
        knobs = a.get("knobs", {})
        if not (isinstance(knobs, dict) and all(isinstance(k, str) and isinstance(v, (str, int, float)) and not isinstance(v, bool) and "," not in str(v) for k, v in knobs.items())):
            bad.append("%s: knobs must be an object of name to plain value" % w)
        elif decl is not None and a.get("arm") in decl:
            if {k: str(v) for k, v in knobs.items()} != decl[a["arm"]]:
                bad.append("%s: knobs %s differ from arms.txt (%s): the arm declaration is the one that ran under the knob check"
                           % (w, knob_text(knobs) or "none", knob_text(decl[a["arm"]]) or "none"))
        elif decl is not None:
            bad.append("%s: not declared in arms.txt (one knob, declared, control on the same pin)" % w)
        cap = a.get("cap_vmin")
        if not (is_int(cap) and cap >= 1):
            bad.append("%s: cap_vmin must be a whole number of virtual minutes (ANDY_CAP_VMIN); an arm without a cap is refused" % w)
        elif cap >= FRESH_LIMIT:
            bad.append("%s: cap_vmin %d >= %d: a fresh arm cannot finish; start from an earned save (not supported by this launcher)" % (w, cap, FRESH_LIMIT))
        elif enforce and cap <= READ_MIN and not a.get("sentinel"):
            bad.append("%s: cap_vmin %d is not beyond the minute-%d read" % (w, cap, READ_MIN))
        s = a.get("seeds")
        if is_int(s) and s >= 1:
            total += s
        elif isinstance(s, list) and s and all(is_int(x) for x in s):
            total += len(s)
        else:
            bad.append("%s: seeds must be a count >= 1 (drawn from the pool) or a list of registered seeds" % w)
        if not isinstance(a.get("sentinel", False), bool):
            bad.append("%s: sentinel must be true or false" % w)
        sentinels += 1 if a.get("sentinel") is True else 0
    if enforce and len(arms) > 1 and sentinels != 1:
        bad.append("stop.enforce needs exactly one sentinel arm (runs to the cap), %d declared" % sentinels)
    if not enforce and sentinels:
        bad.append("a sentinel arm without stop.enforce does nothing; set stop.enforce true or drop it")
    if is_int(st.get("max_arms")) and total and st["max_arms"] > total:
        pass  # a cap above the arm count is harmless
    if decl is not None and arms_file:
        bad += recipecheck.knobs3way_check(arms_file, scenarios)
    return bad


def engine_check(m, environ=None, pg=PG):
    """Refusals when the arms could not start: the environment andyrecert.sh needs, checked after manifest.env is merged over the
    process environment (a launch that died within seconds at arm 1 was the finding of the first manifest night)."""
    env = dict(os.environ if environ is None else environ)
    env.update({k: str(v) for k, v in (m.get("env") or {}).items()} if isinstance(m.get("env"), dict) else {})
    bad = []
    try:
        pins = open(os.path.join(pg, "..", "..", "release", "fork-pins.json")).read()
        pin = re.search(r'"commit": *"([0-9a-f]{8})', pins).group(1)
    except (OSError, AttributeError):
        return ["release/fork-pins.json: no engine pin found, cannot check PG_D2D_BIN"]
    eng = env.get("PG_D2D_BIN", "")
    if not eng and env.get("LABFORK"):  # as andyrecert.sh derives it
        found = sorted(glob.glob(os.path.join(env["LABFORK"], "bin", "d2d.*-%s-linuxbuild" % pin)))
        eng = found[0] if found else ""
    if not eng:
        bad.append("PG_D2D_BIN is not set (and LABFORK has no bin/d2d.*-%s-linuxbuild): set it in the manifest env or the environment" % pin)
    elif pin not in os.path.basename(eng) and pin not in eng:
        bad.append("PG_D2D_BIN %s is not a build of the shipped engine %s (release/fork-pins.json)" % (eng, pin))
    elif not (os.path.isfile(eng) and os.access(eng, os.X_OK)):
        bad.append("PG_D2D_BIN %s is not an existing executable file" % eng)
    data = env.get("PG_DATA") or "/data/d2d-lab/data"  # run.sh default
    if not os.path.isdir(data):
        bad.append("PG_DATA %s is not an existing directory%s" % (data, "" if env.get("PG_DATA") else " (unset, run.sh default)"))
    rows = {a.get("row") for a in m.get("arms", []) if isinstance(a, dict)}
    needs = False
    for f in glob.glob(os.path.join(pg, "scenarios", "**", "*.json"), recursive=True):
        try:
            t = open(f).read()
        except OSError:
            continue
        if ("from_save" in t or "hero_profile" in t) and any(r and r in t for r in rows):
            needs = True
            break
    if needs and not os.path.isdir(env.get("PG_HERO_CORPUS", "")):
        bad.append("PG_HERO_CORPUS is not set to an existing directory (an arm row uses from_save/hero_profile)")
    we = env.get("ANDY_WIN_END", "08:30")
    if not env.get("ANDY_END_EPOCH") and we > "08:30":
        for k in ("ANDY_LONG_RUN", "ANDY_I_HAVE_OWNER_GO"):
            if env.get(k) != "yes":
                bad.append("%s=yes is missing: ANDY_WIN_END=%s is past 08:30 EST and needs ANDY_LONG_RUN=yes and ANDY_I_HAVE_OWNER_GO=yes" % (k, we))
    return bad


def pin_check(tree, pin):
    """Refusals when the tree is not at the pin or has changes (an Earned run needs a clean checkout of a main commit)."""
    def git(*a):
        return subprocess.run(["git", "-C", tree] + list(a), capture_output=True, text=True)
    h = git("rev-parse", "HEAD")
    if h.returncode:
        return ["tree %s is not a git checkout" % tree]
    out = []
    if not h.stdout.strip().startswith(pin):
        out.append("tree %s is at %s, not at the pin %s" % (tree, h.stdout.strip()[:12], pin))
    if git("status", "--porcelain", "--untracked-files=no").stdout.strip():
        out.append("tree %s has uncommitted changes (the run would read Unverified)" % tree)
    return out


def seed_demand(m):
    """-> (pool count wanted, explicit seeds)."""
    n, explicit = 0, []
    for a in m["arms"]:
        s = a["seeds"]
        if isinstance(s, list):
            explicit += s
        else:
            n += s
    return n, explicit


def assign(m, drawn):
    """-> list of (arm dict, seed) in arm order; the drawn seeds are handed out in pool order."""
    it = iter(drawn)
    rows = []
    for a in m["arms"]:
        s = a["seeds"]
        for x in (s if isinstance(s, list) else [next(it) for _ in range(s)]):
            rows.append((a, x))
    return rows


def preview(pool, ledger_path, n):
    spent = seedpool.load_ledger(ledger_path)
    free = [s for _, s in pool if s not in spent]
    return free[:n], len(free)


def plan(m, a):
    """-> (refusals, lines, notes). With a.go the draw and the on-disk record happen here, before any arm."""
    bad = validate(m, a.arms, a.scenarios)
    if not bad:
        bad += engine_check(m)
    tree = m.get("tree") or a.tree
    if m.get("tree") or a.check_tree:
        bad += pin_check(tree, m.get("pin", ""))
    n, explicit = seed_demand(m)
    registered, err = recipecheck.load_register(tree)
    if err:
        bad.append("UNVERIFIED: " + err)
    for x in explicit:
        if x not in registered:
            bad.append("seed %s is not registered (Unverified)" % x)
    if len(set(explicit)) != len(explicit):
        bad.append("an explicit seed is listed twice")
    h = manifest_hash(m) if not bad else None
    drawn, notes = [], []
    if not bad and n:
        try:
            pool = seedpool.load_pools(a.pool or seedpool.pool_files(tree))
            ledger = a.ledger or seedpool.default_ledger()
            if explicit and set(explicit) & {s for _, s in pool}:
                bad.append("explicit seeds overlap the pool: draw them with a count so the ledger names them")
            elif a.go:
                drawn = seedpool.draw(pool, ledger, m["experiment"], h, n)
            else:
                drawn, free = preview(pool, ledger, n)
                if len(drawn) < n:
                    bad.append("pool has %d unspent seed(s), %d wanted" % (free, n))
                notes.append("dry run: seeds %s are the next unspent of the pool (not drawn, ledger untouched)" % drawn)
        except seedpool.Refused as e:
            bad.append("seed pool: %s" % e)
    if bad:
        return bad, [], notes, h
    rows = assign(m, drawn)
    lines = []
    seen = set()  # exactly one sentinel RUN: the first seed of the sentinel arm entry (the SENTINEL file names one folder)
    for arm, seed in rows:
        first = arm.get("sentinel") and arm["arm"] not in seen
        seen.add(arm["arm"])
        lines.append("\t".join([arm["arm"], arm["row"], arm["class"], str(seed), str(arm["cap_vmin"]),
                                "1" if first else "0", knob_text(arm.get("knobs", {})) or "-"]))
    return [], lines, notes, h


def record(m, h, a, rows, tree):
    """MANIFEST.json, MANIFEST.sha256, ARM.txt, SENTINEL and the seeds file: all of it exists before the first arm is started."""
    out = a.out
    os.makedirs(out, exist_ok=True)
    with open(os.path.join(out, "MANIFEST.json"), "w") as f:
        f.write(canonical(m) + "\n")
    with open(os.path.join(out, "MANIFEST.sha256"), "w") as f:
        f.write(h + "\n")
    seeds = sorted({int(r.split("\t")[3]) for r in rows})
    with open(os.path.join(out, "seeds.json"), "w") as f:
        json.dump({"andyrecert_g1": {"registered_before_any_run": True, "seeds": {"manifest": seeds}}}, f, indent=1)
    sent = [r.split("\t") for r in rows if r.split("\t")[5] == "1"]
    if sent:
        with open(os.path.join(out, "SENTINEL"), "w") as f:
            f.write("%s-%s\n" % (sent[0][1], sent[0][3]))
    st = m["start"]
    lines = ["experiment %s" % m["experiment"], "manifest sha256 %s" % h, "claim %s" % m["claim"].strip(), "pin %s" % m["pin"],
             "tree %s" % tree, "start load<%s max_arms %s hidden %s nice %s" % (st.get("load_max", LOAD_GATE), st["max_arms"], st["hidden"], st["nice"]),
             "stop read_min %s enforce %s" % (m["stop"]["read_min"], str(m["stop"]["enforce"]).lower()), ""]
    for r in rows:
        arm, row, cls, seed, cap, sentinel, knobs = r.split("\t")
        lines += ["arm %s" % arm, "row %s" % row, "class %s" % cls, "seed %s" % seed, "knobs %s" % knobs, "ANDY_CAP_VMIN %s" % cap,
                  "sentinel %s" % ("yes" if sentinel == "1" else "no"), "manifest %s" % h, ""]
    with open(os.path.join(out, "ARM.txt"), "w") as f:
        f.write("\n".join(lines))


def load(path):
    try:
        return json.load(open(path))
    except (OSError, ValueError) as e:
        sys.exit("manifest: %s: %s" % (path, e))


def main():
    p = argparse.ArgumentParser()
    p.add_argument("mode", choices=["check", "plan"])
    p.add_argument("manifest")
    p.add_argument("--arms", default=os.path.join(PG, "arms.txt"))
    p.add_argument("--scenarios", default=None)
    p.add_argument("--tree", default=recipecheck.REPO)
    p.add_argument("--check-tree", action="store_true", help="check the pin of --tree even when the manifest names none")
    p.add_argument("--pool", action="append", default=[])
    p.add_argument("--ledger", default=None)
    p.add_argument("--out", default=None)
    p.add_argument("--go", action="store_true")
    a = p.parse_args()
    m = load(a.manifest)
    if a.mode == "check":
        bad = validate(m, a.arms, a.scenarios)
        if not bad:
            bad += engine_check(m)
        for b in bad:
            print("REFUSED: " + b)
        print("manifest: %s: %s (%d refusal(s))" % (m.get("experiment", "?") if isinstance(m, dict) else "?", "REFUSED" if bad else "ok", len(bad)))
        return 1 if bad else 0
    if not a.out:
        sys.exit("manifest plan: --out DIR is required")
    bad, lines, notes, h = plan(m, a)
    if bad:
        for b in bad:
            print("REFUSED: " + b, file=sys.stderr)
        return 1
    if a.go:
        record(m, h, a, lines, m.get("tree") or a.tree)
    for n in notes:
        print("# " + n, file=sys.stderr)
    print("HASH\t%s" % h)
    st = m["start"]
    print("RULES\t%s\t%s\t%s\t%s\t%s" % (st.get("load_max", LOAD_GATE), st["max_arms"], st.get("ttl_s", 60000), str(m["stop"]["enforce"]).lower(), m.get("tree") or a.tree))
    for k, v in sorted(m.get("env", {}).items()):
        print("ENV\t%s\t%s" % (k, v))
    for k, v in stall_env(m):
        print("ENV\t%s\t%s" % (k, v))
    for l in lines:
        print("ARM\t" + l)
    return 0


if __name__ == "__main__":
    sys.exit(main())
