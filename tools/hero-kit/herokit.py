#!/usr/bin/env python3
"""Test hero kits: validate templates, print plans, build played clones, check evidence lines.

Spec: docs/process/test-heroes.md. Templates: data/heroes/<kit>.json, rules: data/heroes/rules.json.

  herokit.py validate [FILE ...]          schema, provenance and plausibility; prints the evidence class per kit
  herokit.py plan KIT                     the exact steps and the resource check (read only)
  herokit.py build KIT --dry-run|--apply --date YYYYMMDD --port P
                                          apply: played-clone only (docker exec cat from the source, new.sh --seed-save/--seed-state)
  herokit.py rebuild KIT [--date YYYYMMDD] [--port P]
                                          dry run: every input of the spec checked, then the ordered steps with the legit check (never builds)
  herokit.py evidence-check [--root DIR]  card result/evidence lines and ledger rows naming a mechanics-only hero must say so
  herokit.py request KIT                  print the new_task.py command of a 'new hero request' card

Stdlib only. Exit 0 ok, 1 findings or refused, 2 usage.
"""
import argparse
import glob
import hashlib
import json
import os
import re
import shlex
import struct
import subprocess
import sys
import tempfile
import time

ROOT = os.path.abspath(os.path.join(os.path.dirname(__file__), "..", ".."))
PROVENANCE = ("played-clone", "lab-played", "created")
STATUS = ("ready", "blocked", "retired")
EFFECTS = ("close", "unblock")
CRITERIA = ("mechanics", "behaviour")
SAVE_EXTS = (".key", ".map", ".ma0", ".ma1", ".ma2", ".ma3")
NEVER_COPY = ("vaults", "state/currency")
SIGNATURE = 0xAA55AA55
MIN_SIZE = 765  # internal/savesafe MinSize
NAME_RE = re.compile(r"^d2play-[a-z0-9-]{3,40}$")
SHORT_RE = re.compile(r"^[a-z0-9]{2,12}$")
HERO_RE = re.compile(r"^[A-Za-z][A-Za-z_-]{1,14}$")
DATE_RE = re.compile(r"^\d{4}-\d{2}-\d{2}$")


# --- the savesafe validity rule (internal/savesafe.Valid), same four checks ---

def checksum(b):
    s = 0
    for i, c in enumerate(b):
        if 12 <= i < 16:
            c = 0
        s = ((s << 1) | (s >> 31)) & 0xFFFFFFFF
        s = (s + c) & 0xFFFFFFFF
    return s


def save_invalid(b):
    """None when b passes the savesafe rule, else the reason."""
    if len(b) == 0:
        return "zero length"
    if len(b) < MIN_SIZE:
        return f"{len(b)} bytes, the header alone is {MIN_SIZE}"
    sig, = struct.unpack_from("<I", b, 0)
    size, = struct.unpack_from("<I", b, 8)
    want, = struct.unpack_from("<I", b, 12)
    if sig != SIGNATURE:
        return "bad signature"
    if size != len(b):
        return f"size field {size}, file {len(b)}"
    if want != checksum(b):
        return "checksum mismatch"
    return None


# --- templates ---

def load_json(path):
    with open(path) as f:
        return json.load(f)


def rules(root=ROOT):
    return load_json(os.path.join(root, "data", "heroes", "rules.json"))


def kit_files(root=ROOT):
    return sorted(p for p in glob.glob(os.path.join(root, "data", "heroes", "*.json")) if os.path.basename(p) != "rules.json")


def find_kit(name, root=ROOT):
    for p in kit_files(root):
        if os.path.basename(p)[:-5] == name or load_json(p).get("kit") == name:
            return p
    raise SystemExit(f"herokit: no kit {name} in data/heroes")


def plan_rows(plan, root=ROOT):
    p = os.path.join(root, "internal", "plandata", f"build-{plan}.json")
    if not os.path.exists(p):
        p = os.path.join(root, "internal", "plandata", f"build-{plan.replace('_', '-')}.json")
    if not os.path.exists(p):
        return None
    return load_json(p)


def plan_spec(table, clvl):
    """Stats and skill points the plan table spends up to clvl (quest points not included)."""
    stats, skills = {}, {}
    for r in table.get("rows", []):
        if r.get("clvl", 99) > clvl:
            continue
        for k in ("strength", "dexterity", "vitality", "energy"):
            stats[k] = stats.get(k, 0) + r.get(k, 0)
        for s in r.get("skills", []):
            skills[s["skill"]] = skills.get(s["skill"], 0) + s.get("points", 1)
    return stats, skills


DIFFICULTIES = ("normal", "nightmare", "hell")


def facts(root=ROOT):
    """data/legit/facts.json: quest rewards and gold caps (card legitfacts); a fixture root without it uses the repo's."""
    p = os.path.join(root, "data", "legit", "facts.json")
    return load_json(p if os.path.exists(p) else os.path.join(ROOT, "data", "legit", "facts.json"))


def quests_taken(h, fx):
    """Reward quest ids per difficulty: the template's hero.quests_taken, else every reward the hero could have taken
    (all acts of earlier difficulties, acts up to its own act in its difficulty: the generous bound, so a legit hero
    is never over budget)."""
    if "quests_taken" in h:
        return {d: list(h["quests_taken"].get(d, [])) for d in DIFFICULTIES}
    diff = h.get("difficulty", "normal")
    i = DIFFICULTIES.index(diff) if diff in DIFFICULTIES else 0
    act = int(h.get("act", 1))
    return {d: [q["id"] for q in fx["quests"] if j < i or (j == i and q["act"] <= act)] for j, d in enumerate(DIFFICULTIES)}


def quest_points(h, fx):
    """Stat and skill points the quests taken pay, once per quest and difficulty (facts.json), and unknown ids."""
    by = {q["id"]: q for q in fx["quests"]}
    stat = skill = 0
    unknown = []
    for d, ids in quests_taken(h, fx).items():
        for qid in ids:
            q = by.get(qid)
            if q is None:
                unknown.append(f"{d}:{qid}")
                continue
            stat += q.get("stat_points", 0)
            skill += q.get("skill_points", 0)
    return stat, skill, unknown


def plausibility(t, rl, fx=None):
    """Reasons the stated hero could not exist at its level, act and difficulty (empty: plausible)."""
    fx = fx or facts()
    h = t.get("hero", {})
    out = []
    cls, clvl, act, diff = h.get("class"), h.get("clvl", 0), str(h.get("act", 1)), h.get("difficulty", "normal")
    hi = rl["max_clvl"].get(diff, {}).get(act)
    lo = rl["min_clvl"].get(diff, {}).get(act)
    if hi is None:
        out.append(f"no level band for {diff} act {act}")
    elif not lo <= clvl <= hi:
        out.append(f"clvl {clvl} outside {lo}..{hi} for {diff} act {act} (rules.json max_clvl/min_clvl)")
    gold = {g["id"]: g["value"] for g in fx["gold"]}
    if h.get("gold", 0) > gold["purse_per_level"] * clvl:
        out.append(f"gold {h['gold']} above {gold['purse_per_level']} x clvl")
    if h.get("stash_gold", 0) > gold["stash_cap"]:
        out.append(f"stash gold {h['stash_gold']} above the cap {gold['stash_cap']}")
    qstat, qskill, unknown = quest_points(h, fx)
    if unknown:
        out.append(f"unknown quests_taken ids {unknown} (data/legit/facts.json)")
    spec = t.get("build_spec", {}).get("spec_snapshot") or {}
    base = rl["classes"].get(cls)
    if base and "stats" in spec:
        budget = sum(base.values()) + rl["stat_per_level"] * (clvl - 1) + qstat
        if sum(spec["stats"].values()) > budget:
            out.append(f"stats total {sum(spec['stats'].values())} above {budget} for clvl {clvl}")
    if "skills" in spec:
        budget = rl["skill_per_level"] * (clvl - 1) + qskill
        if sum(spec["skills"].values()) > budget:
            out.append(f"skill points {sum(spec['skills'].values())} above {budget} for clvl {clvl}")
    for it in t.get("build_spec", {}).get("gear_snapshot", {}).get("items", []):
        if it.get("worn") and it.get("req_level", 0) > clvl:
            out.append(f"worn {it.get('code', '?')} needs clvl {it['req_level']}")
    return out


def spec_match(t, root=ROOT):
    """'match', 'differs: why' or 'unknown' for the hero's spec against its plan table."""
    bs = t.get("build_spec", {})
    table = plan_rows(bs.get("plan", ""), root)
    if table is None:
        return "differs: plan table build-%s.json not found" % bs.get("plan")
    spec = bs.get("spec_snapshot")
    if not spec:
        return "unknown"
    if spec.get("from") == "plan":
        return "match"
    want_stats, want_skills = plan_spec(table, t["hero"]["clvl"])
    rl = rules(root)
    base = rl["classes"].get(t["hero"]["class"], {})
    got = spec.get("stats", {})
    for k, v in want_stats.items():
        if got.get(k, 0) - base.get(k, 0) < v:
            return f"differs: {k} {got.get(k, 0)} below plan {base.get(k, 0) + v}"
    for k, v in want_skills.items():
        if spec.get("skills", {}).get(k, 0) < v:
            return f"differs: skill {k} {spec.get('skills', {}).get(k, 0)} below plan {v}"
    return "match"


def evidence_class(t, root=ROOT):
    """(general, combat): what the hero may prove. docs/process/test-heroes.md section 3."""
    if t["provenance"] == "created":
        return "mechanics-only", "mechanics-only"
    m = spec_match(t, root)
    if m.startswith("differs"):
        return "behaviour", "mechanics-only"
    if m == "unknown":
        # Act 1 combat by a played hero stays allowed until the snapshot is taken; beyond Act 1 the spec must be known.
        return "behaviour", ("behaviour" if t["hero"].get("act", 1) == 1 else "mechanics-only")
    return "behaviour", "behaviour"


def validate(t, root=ROOT):
    """Errors (list of str) and tags (list of str) of one template."""
    e, tags = [], []
    rl = rules(root)
    for k in ("schema", "kit", "title", "status", "provenance", "why", "serves", "hero", "build_spec", "source", "writes",
              "sandbox", "instances", "expires", "cost", "card"):
        if k not in t:
            e.append(f"missing key {k}")
    if e:
        return e, tags
    if t["provenance"] not in PROVENANCE:
        e.append(f"provenance {t['provenance']!r} not one of {PROVENANCE}")
        return e, tags
    if t["status"] not in STATUS:
        e.append(f"status {t['status']!r} not one of {STATUS}")
    if t["status"] == "blocked" and not t.get("blocked_on"):
        e.append("blocked kit needs blocked_on")
    if not DATE_RE.match(str(t["expires"])):
        e.append("expires must be YYYY-MM-DD")
    h = t["hero"]
    if not HERO_RE.match(str(h.get("name", ""))):
        e.append("hero.name must be 2 to 15 letters (d2s name rule)")
    if h.get("class") not in rl["classes"]:
        e.append(f"hero.class {h.get('class')!r} unknown (rules.json classes)")
        return e, tags
    for k in ("difficulty", "act", "clvl"):
        if k not in h:
            e.append(f"hero.{k} missing")
    bs = t["build_spec"]
    for k in ("plan", "skill_order", "stat_order", "gear_tier", "merc", "aura", "gear_snapshot"):
        if k not in bs:
            e.append(f"build_spec.{k} missing")
    gs = bs.get("gear_snapshot") or {}
    if "items" not in gs and not gs.get("pending"):
        e.append("build_spec.gear_snapshot needs items or a pending reason")
    if t["status"] == "ready" and t["instances"] and "pending" in gs and t["provenance"] != "played-clone":
        e.append("a built created or lab-played kit must carry its gear snapshot items")
    table = plan_rows(bs.get("plan", ""), root)
    if table is None:
        e.append(f"build_spec.plan {bs.get('plan')!r}: no internal/plandata/build-<plan>.json")
    elif table.get("class") != h["class"]:
        e.append(f"plan {bs['plan']} is for {table.get('class')}, hero is {h['class']}")
    sb = t["sandbox"]
    if not SHORT_RE.match(str(sb.get("short", ""))):
        e.append("sandbox.short must be 2 to 12 lowercase letters or digits (container d2play-<date>-<short>)")
    for s in t["serves"]:
        if s.get("effect") not in EFFECTS or s.get("criteria") not in CRITERIA or "row" not in s:
            e.append(f"serves row {s} needs row, effect {EFFECTS}, criteria {CRITERIA}")
    src, w = t["source"], t["writes"]
    p = t["provenance"]
    if p == "played-clone":
        if w:
            e.append("played-clone must have zero writes")
        for k in ("container", "char", "backup", "state_files"):
            if k not in src:
                e.append(f"source.{k} missing (played-clone)")
        b = src.get("backup")
        if not (b == "newest-valid" or isinstance(b, int)):
            e.append("source.backup must be 'newest-valid' or the <unix> of a valid savesafe backup set")
        if src.get("char") and src["char"] != h["name"]:
            e.append("a clone keeps the name inside the save: source.char must equal hero.name")
        for f in src.get("state_files", []):
            if any(n in f for n in NEVER_COPY) or f.endswith(".d2s"):
                e.append(f"state file {f}: vault, currency and saves are never copied as state")
    elif p == "lab-played":
        if w:
            e.append("lab-played must have zero setup writes")
        for k in ("scenario", "run", "writes_after_start"):
            if k not in src:
                e.append(f"source.{k} missing (lab-played)")
        if src.get("writes_after_start") != 0:
            e.append("lab-played needs writes_after_start 0 (d2cheat ledger --since-run)")
        if t["status"] == "ready" and not src.get("run"):
            e.append("a ready lab-played kit names its run id")
        # a save that went through a gear verb is setup-equipped, never lab-played (card gearsetup2, review F5)
        if src.get("run") and str(src.get("run_setup", "")).upper() != "EARNED":
            e.append("lab-played needs source.run_setup EARNED (the setup tag of the producing run's ledger line)")
        for tg in [src.get("run_setup", "")] + list(src.get("run_setup_tags", [])):
            lt = str(tg).strip().lower()
            if lt in ("setup-equipped", "gear-tier") or lt.startswith("gear_tier="):
                e.append(f"lab-played but the producing run carries {tg}: a gear-verb save is setup-equipped")
    else:
        tags.append("CHEATED")
        if not w:
            e.append("created hero without writes: it is played or lab-played, not created")
        for x in w:
            if not x.get("verb") or "value" not in x or not str(x.get("reason", "")).strip():
                e.append(f"setup write {x} needs verb, value and a reason")
        if "lab_recipe" not in src:
            e.append("created needs source.lab_recipe")
        for s in t["serves"]:
            if s["criteria"] == "behaviour" and s["effect"] == "close":
                e.append(f"created hero cannot close the behaviour criteria of {s['row']}")
    imp = plausibility(t, rl, facts(root))
    if imp:
        if p == "created":
            tags.append("IMPOSSIBLE")
        else:
            e.extend(f"played hero is implausible: {r}" for r in imp)
    gen, cmb = evidence_class(t, root)
    for s in t["serves"]:
        if s["effect"] == "close" and s["criteria"] == "behaviour" and (gen != "behaviour" or (s.get("combat") and cmb != "behaviour")):
            e.append(f"{s['row']}: evidence class {gen}/{cmb} cannot close behaviour criteria")
    if t.get("evidence") and t["evidence"] != {"general": gen, "combat": cmb}:
        e.append(f"evidence {t['evidence']} claims more or other than computed general={gen} combat={cmb}")
    for inst in t["instances"]:
        if not NAME_RE.match(str(inst.get("container", ""))):
            e.append(f"instance container {inst.get('container')!r} must match d2play-<date>-<short>")
        if inst.get("container") == src.get("container"):
            e.append("an instance cannot be its own source container")
    if p == "created" and not imp and not e:
        # Built by writes but nothing in the template fails the legit plausibility rules (the same rules `d2bot ops
        # save check --legit` applies to the built save): still CHEATED, mechanics only, never evidence for balance or parity.
        tags.append("CHEATED constrained")
    return e, tags


# --- evidence lines ---

CLAIM_RE = re.compile(r"(?<!no )(?<!not )\bbehaviou?r evidence\b", re.I)
MECH_RE = re.compile(r"mechanics[ -]only", re.I)
COMBAT_RE = re.compile(r"\bcombat\.|\bdodge|\bsurviv|\bdeath|\bkills?\b|\bfight", re.I)


def hero_tokens(t):
    toks = {t["kit"]}
    for inst in t.get("instances", []):
        toks.update(x for x in (inst.get("container"), inst.get("alias")) if x)
    if t["provenance"] != "played-clone":
        toks.add(t["hero"]["name"])  # a clone shares its source's name; never match on it
    return toks


def line_findings(line, heroes):
    """heroes: list of (tokens, general, combat, kit). Findings for one evidence line."""
    out = []
    for toks, gen, cmb, kit in heroes:
        if not any(re.search(r"(?<![\w-])" + re.escape(x) + r"(?![\w-])", line) for x in toks):
            continue
        combat = bool(COMBAT_RE.search(line))
        if gen == "mechanics-only" or (combat and cmb == "mechanics-only"):
            if CLAIM_RE.search(line):
                out.append(f"names {kit} (mechanics only{' for combat' if gen != cmb else ''}) and claims behaviour evidence")
            elif not MECH_RE.search(line):
                out.append(f"names {kit} (mechanics only{' for combat' if gen != cmb else ''}) without saying 'mechanics only'")
    return out


def evidence_lines(root):
    """(where, text) of every card result/evidence line and every string of a dark-launch ledger row."""
    for p in sorted(glob.glob(os.path.join(root, "backlog", "tasks", "*.md"))):
        with open(p) as f:
            for i, ln in enumerate(f, 1):
                if re.match(r"^(result|evidence):", ln):
                    yield f"{os.path.relpath(p, root)}:{i}", ln.strip()
    for p in sorted(glob.glob(os.path.join(root, "data", "darklaunch", "*.json"))):
        def walk(v):
            if isinstance(v, str):
                yield v
            elif isinstance(v, dict):
                for x in v.values():
                    yield from walk(x)
            elif isinstance(v, list):
                for x in v:
                    yield from walk(x)
        try:
            for s in walk(load_json(p)):
                yield os.path.relpath(p, root), s
        except ValueError:
            continue


def evidence_check(root=ROOT):
    heroes = []
    for p in kit_files(root):
        t = load_json(p)
        if t.get("provenance") not in PROVENANCE or "hero" not in t:
            continue
        gen, cmb = evidence_class(t, root)
        heroes.append((hero_tokens(t), gen, cmb, t["kit"]))
    return [f"{w}: {m}" for w, s in evidence_lines(root) for m in line_findings(s, heroes)]


# --- plan and build ---

def container_name(t, date):
    return f"d2play-{date}-{t['sandbox']['short']}"


def resource_check(root=ROOT, run=subprocess.run):
    rl = rules(root)
    lines, ok = [], True
    try:
        reg = load_json(os.path.join(root, "tools", "flip", "sandboxes.json"))["sandboxes"]
        lines.append(f"registered sandboxes: {len(reg)} (tools/flip/sandboxes.json)")
    except (OSError, ValueError, KeyError):
        reg = {}
    try:
        r = run(["docker", "ps", "--format", "{{.Names}}"], capture_output=True, text=True, timeout=20)
        names = [n for n in r.stdout.split() if n.startswith("d2play-")] if r.returncode == 0 else None
    except (OSError, subprocess.TimeoutExpired):
        names = None
    if names is None:
        lines.append("running sandboxes: unknown (no docker here: run plan on the worker host)")
        n = len(reg)
    else:
        n = len(names)
        lines.append(f"running sandboxes: {n}")
    if n + 1 > rl["sandbox_cap"]:
        ok = False
        lines.append(f"REFUSE: one more sandbox makes {n + 1}, the cap is {rl['sandbox_cap']}: retire one first")
    else:
        lines.append(f"cap {rl['sandbox_cap']}: room for {rl['sandbox_cap'] - n}")
    lines.append("also run on the worker host: top -bn2 -d1 (idle + nice >= 25 percent) and df -h / (keep 10 GB free)")
    return ok, lines


def plan_lines(t, date="<YYYYMMDD>", port="<port>"):
    name = container_name(t, date)
    sb, src, h = t["sandbox"], t["source"], t["hero"]
    common = (f"--name {name} --hero {h['name']} --class {h['class']} --port {port} --image {sb['image']} "
              f"--cpus {sb['cpus']} --mem {sb['mem']}" + (f" --tuning-from {sb['tuning_from']}" if sb.get("tuning_from") else "")
              + "".join(f" --drop {d}" for d in sb.get("drop", [])))
    out = [f"kit {t['kit']} ({t['provenance']}, status {t['status']}) -> container {name}, alias {sb['short']}"]
    if t["status"] != "ready":
        out.append("NOT READY: " + "; ".join(t.get("blocked_on", [t["status"]])))
    p = t["provenance"]
    if p == "played-clone":
        out += [
            f"1. read only from {src['container']}: list state/savebackups, take the backup set "
            f"{'with the newest valid .d2s' if src['backup'] == 'newest-valid' else src['backup']} (savesafe rule), never the live save",
            f"2. read each state file twice 2 s apart with docker exec cat, keep it only when both reads are equal: {', '.join(src['state_files'])}",
            "3. stage save set and state tree in a fresh temp dir (never the source volume)",
            f"4. ops repo tools/play-sandbox/new.sh {common} --seed-save <stage>/save --seed-state <stage>/state",
        ]
    elif p == "lab-played":
        out += [
            f"1. lab slot: run scenario {src['scenario']} (zero setup writes, no gear tier; GREEN with the no_writes assert); run id {src.get('run') or '<run>'}",
            f"2. d2cheat ledger --since-run <run> must print 0 writes; keep the line 'writes after start: 0'",
            f"3. take the exported earned save of milestone {src.get('milestone', '<milestone>')} with its manifest (didle.pg-earned/1)",
            f"4. d2bot ops save check on the export, then new.sh {common} --seed-save <export dir>",
        ]
    else:
        out += [f"1. lab slot recipe (not run by this tool): {src['lab_recipe']}"]
        out += [f"   write {w['verb']} = {w['value']}  (reason: {w['reason']})" for w in t["writes"]]
        out += ["2. every write through the logged lab verbs with the reason above; d2cheat ledger lists them before the start",
                "3. SaveExit, d2bot ops save check on the lab save, stage the set",
                f"4. new.sh {common} --seed-save <stage>/save (the sandbox image has no lab verbs: writes after start 0)"]
    out += [
        "5. verify: ops save check in the new container says valid; first 'zone entry' line shows the expected clvl; ops quest status matches",
        "6. capture: sha256 of the seeded .d2s, GET /api/inventory as the gear snapshot, stats and skill levels as spec_snapshot; add the instance record to the template",
        f"7. register: tools/flip/sandboxes.json row {sb['short']!r}, docs/probes/test-characters.md row ({t['provenance']}"
        + (", CHEATED" if p == "created" else ", 0 writes") + "), optional AD_FOLLOWERS (coordinator)",
    ]
    return out


class Refused(Exception):
    pass


def docker_read(run, container, path):
    r = run(["docker", "exec", container, "cat", path], capture_output=True, timeout=60)
    if r.returncode != 0:
        raise Refused(f"cannot read {container}:{path}")
    return r.stdout


def build_clone(t, date, port, stage, run=subprocess.run, new_sh=None, sleep=time.sleep, root=ROOT):
    """Stage a played clone from the source's newest valid backup set and call new.sh. Returns the instance record."""
    src, h = t["source"], t["hero"]
    name = container_name(t, date)
    protected = os.environ.get("D2_SBX_NEVER", "d2play-20261108,d2play-20261125q").split(",")
    if name in protected or name == src["container"]:
        raise Refused(f"{name} is protected or the source")
    bdir = "/data/instances/main/state/savebackups"
    r = run(["docker", "exec", src["container"], "ls", bdir], capture_output=True, text=True, timeout=60)
    if r.returncode != 0:
        raise Refused(f"cannot list {src['container']}:{bdir}")
    char = src["char"]
    sets = {}
    for f in r.stdout.split():
        m = re.match(re.escape(char) + r"\.(\d+)(\.\w+)$", f)
        if m:
            sets.setdefault(int(m.group(1)), []).append(m.group(2))
    order = sorted((u for u in sets if ".d2s" in sets[u]), reverse=True)
    if src["backup"] != "newest-valid":
        order = [u for u in order if u == src["backup"]]
    chosen = None
    for u in order:
        b = docker_read(run, src["container"], f"{bdir}/{char}.{u}.d2s")
        if save_invalid(b) is None:
            chosen, d2s = u, b
            break
    if chosen is None:
        raise Refused(f"no valid backup set of {char} in {src['container']}")
    sdir, tdir = os.path.join(stage, "save"), os.path.join(stage, "state")
    os.makedirs(sdir)
    with open(os.path.join(sdir, f"{char}.d2s"), "wb") as f:
        f.write(d2s)
    for ext in sets[chosen]:
        if ext in SAVE_EXTS:
            with open(os.path.join(sdir, char + ext), "wb") as f:
                f.write(docker_read(run, src["container"], f"{bdir}/{char}.{chosen}{ext}"))
    for rel in src["state_files"]:
        a = docker_read(run, src["container"], "/data/" + rel)
        sleep(2)
        b = docker_read(run, src["container"], "/data/" + rel)
        if a != b:
            raise Refused(f"{rel} changed between two reads: retry when the source bot is in the field")
        if rel.endswith(".json"):
            json.loads(a)
        dst = os.path.join(tdir, rel)
        os.makedirs(os.path.dirname(dst), exist_ok=True)
        with open(dst, "wb") as f:
            f.write(a)
    sb = t["sandbox"]
    new_sh = new_sh or os.path.join(os.environ.get("D2_OPS_DIR", os.path.expanduser("~/code/d2lod-ops")), "tools", "play-sandbox", "new.sh")
    cmd = [new_sh, "--name", name, "--hero", h["name"], "--class", h["class"], "--port", str(port), "--image", sb["image"],
           "--cpus", str(sb["cpus"]), "--mem", sb["mem"]]
    if sb.get("tuning_from"):
        cmd += ["--tuning-from", sb["tuning_from"]]
    for d in sb.get("drop", []):
        cmd += ["--drop", d]
    cmd += ["--seed-save", sdir, "--seed-state", tdir]
    r = run(cmd, timeout=600)
    if r.returncode != 0:
        raise Refused(f"new.sh failed (exit {r.returncode})")
    return {"container": name, "alias": sb["short"], "built": f"{date[:4]}-{date[4:6]}-{date[6:]}", "backup": chosen,
            "save_sha256": hashlib.sha256(d2s).hexdigest(), "release": None}


# --- cli ---

def ops_new_sh():
    return os.path.join(os.environ.get("D2_OPS_DIR", os.path.expanduser("~/code/d2lod-ops")), "tools", "play-sandbox", "new.sh")


def scenario_exists(name, root=ROOT):
    """A Proving Ground row is named inside one of the scenario files (as an id or a key)."""
    for p in glob.glob(os.path.join(root, "tools", "provingground", "scenarios", "*.json")):
        with open(p) as f:
            if f'"{name}"' in f.read():
                return True
    return False


def rebuild_inputs(t, root=ROOT):
    """(present, missing, remote): inputs of the spec found here, missing here, and ones only the worker host can check."""
    ok, bad, remote = [], [], []

    def need(cond, what, why):
        (ok if cond else bad).append(what if cond else f"{what}: {why}")

    bs, src, sb, p = t["build_spec"], t["source"], t["sandbox"], t["provenance"]
    need(plan_rows(bs.get("plan", ""), root) is not None, f"plan table {bs.get('plan')}",
         f"internal/plandata/build-{bs.get('plan')}.json not found")
    reg = {}
    try:
        reg = load_json(os.path.join(root, "tools", "flip", "sandboxes.json"))["sandboxes"]
        ok.append("tools/flip/sandboxes.json")
    except (OSError, ValueError, KeyError):
        bad.append("tools/flip/sandboxes.json: missing or unreadable")
    need(os.path.exists(os.path.join(root, "docs", "probes", "test-characters.md")), "docs/probes/test-characters.md",
         "provenance log not found")
    need(os.path.exists(ops_new_sh()), "ops tools/play-sandbox/new.sh",
         f"{ops_new_sh()} not found (set D2_OPS_DIR to the ops checkout)")
    known = {v.get("container") for v in reg.values()} | set(reg)
    tf = sb.get("tuning_from")
    if tf:
        need(tf in known, f"tuning source {tf}", "not a container or alias in tools/flip/sandboxes.json")
    if p == "played-clone":
        need(src.get("container") in known, f"source container {src.get('container')}", "not registered in tools/flip/sandboxes.json")
        need(bool(src.get("state_files")), "source.state_files", "empty list")
        remote += [f"source backup set of {src.get('char')} in {src.get('container')}: {src.get('backup')}"]
        remote += [f"state file {x}" for x in src.get("state_files", [])]
    elif p == "lab-played":
        need(scenario_exists(src.get("scenario", ""), root), f"scenario {src.get('scenario')}",
             "no tools/provingground/scenarios/*.json names it (no such earned row yet)")
        remote += ["earned save export of the run with its manifest (didle.pg-earned/1)"]
    else:
        need(bool(src.get("lab_recipe")), "source.lab_recipe", "missing")
        need(isinstance(src.get("seed"), int), "source.seed", "missing or not an integer")
        need(bool(t.get("writes")), "writes", "a created hero must list its setup writes")
        remote += ["a free lab slot for the recipe"]
    return ok, bad, remote


def rebuild_lines(t, date, port, root=ROOT):
    """Ordered, copy-pasteable rebuild: header, inputs, steps. Returns (ok, lines)."""
    ok, bad, remote = rebuild_inputs(t, root)
    h, sb = t["hero"], t["sandbox"]
    name = container_name(t, date)
    out = [f"rebuild {t['kit']}: {h['name']} ({h['class']}, clvl {h['clvl']}, {t['provenance']}), container {name}, dry run only"]
    if t["status"] != "ready":
        out.append("NOTE not ready: " + "; ".join(t.get("blocked_on", [t["status"]])))
    out += [f"input ok      {x}" for x in ok]
    out += [f"input MISSING {x}" for x in bad]
    out += [f"input remote  {x} (checked on the worker host at build time)" for x in remote]
    if bad:
        out.append(f"REFUSE: {len(bad)} input(s) missing, nothing to run")
        return False, out
    out += plan_lines(t, date, port)
    stage = f"<stage>/save/{h['name']}.d2s"
    out += [
        "8. legit audit of the seeded save (read only, never changes the file): "
        f"d2bot ops save check --char {h['name']} --save <save folder> --state <state folder> --legit",
        f"   and the savesafe rule on the stage before seeding: d2bot ops save check on {stage}",
        "9. provenance row to add to docs/probes/test-characters.md: "
        f"| <date> | {h['name']} (in {name}, alias {sb['short']}) | {h['class']} | {t['card']} | {t['provenance']}"
        + (", writes: " + "; ".join(w["verb"] for w in t["writes"]) if t["writes"] else ", 0 writes") + " |",
    ]
    return True, out


def cmd_rebuild(a, t):
    if a.date != "<YYYYMMDD>" and not re.match(r"^\d{8}$", a.date):
        print("herokit: --date must be YYYYMMDD", file=sys.stderr)
        return 2
    ok, lines = rebuild_lines(t, a.date, a.port, a.root)
    print("\n".join(lines))
    if ok:
        print("DRY-RUN nothing changed (use build --apply for a ready played clone)")
    return 0 if ok else 1


def cmd_validate(files, root):
    bad = 0
    for p in files or kit_files(root):
        t = load_json(p)
        errs, tags = validate(t, root)
        gen, cmb = evidence_class(t, root) if not errs else ("?", "?")
        print(f"{'FAIL' if errs else 'ok  '} {t.get('kit', p)}: {t.get('provenance')} {t.get('status')}"
              f"{' ' + ','.join(tags) if tags else ''}; evidence general={gen} combat={cmb}; spec {spec_match(t, root) if not errs else '?'}")
        for x in errs:
            print(f"     - {x}")
        bad += bool(errs)
    return 1 if bad else 0


def main(argv=None):
    ap = argparse.ArgumentParser(prog="herokit.py", description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    ap.add_argument("--root", default=ROOT)
    sub = ap.add_subparsers(dest="cmd", required=True)
    v = sub.add_parser("validate")
    v.add_argument("files", nargs="*")
    pl = sub.add_parser("plan")
    pl.add_argument("kit")
    b = sub.add_parser("build")
    b.add_argument("kit")
    g = b.add_mutually_exclusive_group(required=True)
    g.add_argument("--dry-run", action="store_true")
    g.add_argument("--apply", action="store_true")
    b.add_argument("--date", default=time.strftime("%Y%m%d"))
    b.add_argument("--port", default="<port>")
    rb = sub.add_parser("rebuild")
    rb.add_argument("kit")
    rb.add_argument("--date", default="<YYYYMMDD>")
    rb.add_argument("--port", default="<port>")
    sub.add_parser("evidence-check")
    rq = sub.add_parser("request")
    rq.add_argument("kit")
    a = ap.parse_args(argv)
    root = a.root
    if a.cmd == "validate":
        return cmd_validate(a.files, root)
    if a.cmd == "evidence-check":
        f = evidence_check(root)
        for x in f:
            print(x)
        print(f"hero evidence check: {len(f)} finding(s)")
        return 1 if f else 0
    t = load_json(find_kit(a.kit, root))
    errs, _ = validate(t, root)
    if errs:
        print(f"herokit: {t['kit']} does not validate; run herokit.py validate", file=sys.stderr)
        return 1
    if a.cmd == "request":
        print("python3 -I tools/backlog/new_task.py " + shlex.join([
            f"hero-{t['sandbox']['short']}: build test hero {t['kit']}", "--card", f"hero-{t['sandbox']['short']}",
            "--owns", f"data/heroes/{t['kit']}.json", "--owns", "docs/probes/test-characters.md", "--owns", "tools/flip/sandboxes.json",
            "--component", "ops", "--kind", "chore", "--lane", "next",
            "-d", f"Consumer rows: {', '.join(s['row'] for s in t['serves'])}. Provenance {t['provenance']}. Spec docs/process/test-heroes.md. "
                  "Done when the hero runs in its sandbox, the instance record and both registrations are in, and expiry is set.",
            "--ac", "herokit.py plan and build --dry-run reviewed (resource check yes)",
            "--ac", "built; ops save check valid; instance record (backup, sha256, gear snapshot) in the template",
            "--ac", "registered: sandboxes.json row and test-characters.md row with the provenance class",
            "--ac", "review checklist of docs/process/test-heroes.md section 10 ticked",
        ]))
        return 0
    if a.cmd == "rebuild":
        return cmd_rebuild(a, t)
    if a.cmd == "plan":
        for ln in plan_lines(t):
            print(ln)
        ok, lines = resource_check(root)
        for ln in lines:
            print("resource: " + ln)
        return 0 if ok else 1
    if t["status"] != "ready":
        print(f"herokit: {t['kit']} is {t['status']}: " + "; ".join(t.get("blocked_on", [])), file=sys.stderr)
        return 1
    if not re.match(r"^\d{8}$", a.date) or (a.apply and not re.match(r"^\d{4,5}$", str(a.port))):
        print("herokit: --date YYYYMMDD and --port P are required for --apply", file=sys.stderr)
        return 2
    for ln in plan_lines(t, a.date, a.port):
        print(ln)
    if a.dry_run:
        print("DRY-RUN nothing changed")
        return 0
    if t["provenance"] != "played-clone":
        print("herokit: --apply builds played clones only; follow the printed recipe on a lab slot", file=sys.stderr)
        return 1
    ok, lines = resource_check(root)
    print("\n".join("resource: " + x for x in lines))
    if not ok:
        return 1
    stage = tempfile.mkdtemp(prefix=f"herokit-{t['kit']}-")
    try:
        rec = build_clone(t, a.date, a.port, stage, root=root)
    except Refused as e:
        print(f"herokit: REFUSED {e} (stage kept at {stage})", file=sys.stderr)
        return 1
    print("INSTANCE " + json.dumps(rec))
    print(f"stage kept at {stage} (the seed; delete after the record is committed)")
    return 0


if __name__ == "__main__":
    sys.exit(main())
