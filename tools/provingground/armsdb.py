#!/usr/bin/env python3
"""armsdb: a derived, rebuildable SQLite index over the andyrecert corpus (spike, card armsdb).

  python3 -I tools/provingground/armsdb.py build [--root ~/.cache/andyrecert] [--out PATH] [--exp NAME ...]
  python3 -I tools/provingground/armsdb.py query NAME [--db PATH]     (canned: lever, g1, arms)
  python3 -I tools/provingground/armsdb.py sql "SELECT ..." [--db PATH]

The corpus is only READ (results.json, ledger.jsonl, ARM.txt, effcfg.json, seed-ledger.jsonl, .bot.log.zst); the
database is a derived file that `build` drops and recreates, so it can always be deleted. Every row carries its source
path. Minute rows come from one streaming pass over each bot log, using rowmetrics' log opener and message regex.
Definitions: a `minute` row is one `minute` log line (its `age` is the virtual minute); `deaths` is the log's own
cumulative counter; ammo is NULL when the line has no numeric `ammo`.
"""
import argparse
import glob
import hashlib
import importlib.util
import json
import os
import re
import sqlite3
import sys
import time

SCHEMA_VERSION = 1
DEFAULT_ROOT = os.path.expanduser("~/.cache/andyrecert")
DEFAULT_DB = os.path.join(DEFAULT_ROOT, "arms.sqlite")
SPIKE_EXPS = ["exp-g1-necro-2026-12-28", "exp-lever-amazon-ammoctl-2026-12-28", "exp-lever-amazon-amahold-2026-12-28",
              "exp-lever-amazon-amajab-r-2026-12-28", "exp-lever-amazon-ammoqty-2026-12-28"]

SCHEMA = """
CREATE TABLE schema_version(version INTEGER, built_at TEXT, root TEXT);
CREATE TABLE arm(arm_id TEXT PRIMARY KEY, experiment TEXT, arm_dir TEXT, row_id TEXT, class TEXT, seed INTEGER,
  status TEXT, reason TEXT, label TEXT, verdict TEXT, seed_spent INTEGER, code_on_main INTEGER, bot_commit TEXT,
  bot_sha256 TEXT, d2d_sha256 TEXT, row_sha256 TEXT, virtual_min REAL, wall_sec REAL, budget_min REAL,
  load_start REAL, load_end REAL, speedup REAL, stopped_on TEXT, tags TEXT,
  ledger_label TEXT, ledger_verdict TEXT, writes_after_start INTEGER, config_hash TEXT,
  minutes INTEGER, no_bound_attack INTEGER, no_bound_collapsed INTEGER, died_events INTEGER, botlog TEXT, source TEXT);
CREATE TABLE assertion(arm_id TEXT, kind TEXT, ok INTEGER, want TEXT, got TEXT, source TEXT);
CREATE TABLE seed_ledger(line INTEGER, seed INTEGER, experiment TEXT, manifest TEXT, pool TEXT, ts TEXT, source TEXT);
CREATE TABLE manifest(experiment TEXT, arm_name TEXT, row_id TEXT, class TEXT, seed INTEGER, knobs TEXT, cap_vmin INTEGER,
  sentinel TEXT, manifest_sha TEXT, pin TEXT, tree TEXT, claim TEXT, source TEXT);
CREATE TABLE effcfg(arm_id TEXT PRIMARY KEY, cfg_hash TEXT, file_sha256 TEXT, row_id TEXT, source TEXT);
CREATE TABLE effcfg_knob(arm_id TEXT, key TEXT, value TEXT, src TEXT, source TEXT);
CREATE TABLE minute(arm_id TEXT, idx INTEGER, age REAL, clvl INTEGER, area INTEGER, step TEXT, xp INTEGER, kills INTEGER,
  deaths INTEGER, gold INTEGER, ammo INTEGER, source TEXT, PRIMARY KEY(arm_id, idx));
CREATE TABLE event(arm_id TEXT, seq INTEGER, kind TEXT, detail TEXT, minute_idx INTEGER, source TEXT);
CREATE INDEX minute_age ON minute(arm_id, age);
CREATE INDEX arm_exp ON arm(experiment, seed);
"""

# Spike views: the definitions of docs/probes/amazon-lever-night1/2-2026-12-28.md and g1-necro-2026-12-28.md.
VIEWS = """
CREATE VIEW v_mark AS
  SELECT a.arm_id, m.mark,
    (SELECT idx FROM minute x WHERE x.arm_id=a.arm_id AND x.age<=m.mark ORDER BY idx DESC LIMIT 1) AS idx
  FROM arm a, (SELECT 250 AS mark UNION SELECT 500 UNION SELECT 1000) m;
CREATE VIEW v_at AS
  SELECT v.arm_id, v.mark, n.clvl, n.kills, n.deaths FROM v_mark v LEFT JOIN minute n ON n.arm_id=v.arm_id AND n.idx=v.idx;
CREATE VIEW v_stretch AS
  SELECT arm_id, MAX(n) AS stretch FROM (
    SELECT arm_id, COUNT(*) AS n FROM (
      SELECT arm_id, idx, idx - ROW_NUMBER() OVER (PARTITION BY arm_id ORDER BY idx) AS grp
      FROM minute WHERE ammo=0 AND gold<81) GROUP BY arm_id, grp) GROUP BY arm_id;
CREATE VIEW v_lever AS
  SELECT a.experiment, a.seed, a.minutes,
    (SELECT clvl||' / '||kills||' / '||deaths FROM v_at WHERE arm_id=a.arm_id AND mark=250) AS at250,
    (SELECT clvl||' / '||kills||' / '||deaths FROM v_at WHERE arm_id=a.arm_id AND mark=500) AS at500,
    (SELECT clvl||' / '||kills||' / '||deaths FROM v_at WHERE arm_id=a.arm_id AND mark=1000) AS at1000,
    (SELECT COUNT(*) FROM minute WHERE arm_id=a.arm_id AND ammo=0) AS ammo0,
    COALESCE((SELECT stretch FROM v_stretch WHERE arm_id=a.arm_id),0) AS stretch,
    CAST(ROUND((SELECT kills FROM v_at WHERE arm_id=a.arm_id AND mark=1000)/(a.minutes/60.0)) AS INTEGER) AS kph,
    a.no_bound_attack AS nobound,
    CASE WHEN COALESCE((SELECT stretch FROM v_stretch WHERE arm_id=a.arm_id),0) <= 60
          AND (SELECT kills FROM v_at WHERE arm_id=a.arm_id AND mark=1000)/(a.minutes/60.0) > 300
          AND (SELECT kills FROM v_at WHERE arm_id=a.arm_id AND mark=1000) > (SELECT kills FROM v_at WHERE arm_id=a.arm_id AND mark=500)
         THEN 'yes' ELSE 'no' END AS green,
    arm_id
  FROM arm a WHERE a.experiment LIKE 'exp-lever-%';
CREATE VIEW v_kill AS
  SELECT arm_id, MIN(seq) AS seq, MIN(minute_idx) AS minute_idx FROM event WHERE kind='andariel_killtime' GROUP BY arm_id;
CREATE VIEW v_g1 AS
  SELECT a.seed, a.ledger_label AS label, a.writes_after_start AS writes, a.status,
    (SELECT ok FROM assertion s WHERE s.arm_id=a.arm_id AND s.kind='boss_killed') AS boss_killed,
    ROUND(a.virtual_min,1) AS vmin, ROUND(a.wall_sec/60.0,1) AS wall_min,
    (SELECT clvl FROM minute m WHERE m.arm_id=a.arm_id AND m.idx=k.minute_idx) AS clvl_at_kill,
    (SELECT COUNT(*) FROM event e WHERE e.arm_id=a.arm_id AND e.kind='died' AND e.seq<k.seq) AS deaths,
    (SELECT cfg_hash FROM effcfg c WHERE c.arm_id=a.arm_id) AS effcfg
  FROM arm a LEFT JOIN v_kill k ON k.arm_id=a.arm_id WHERE a.experiment LIKE 'exp-g1-%';
"""

_rm = None


def rowmetrics():
    """rowmetrics.py by path (python -I has no script dir on sys.path); only its log opener and message regex are used."""
    global _rm
    if _rm is None:
        p = os.path.join(os.path.dirname(os.path.abspath(__file__)), "rowmetrics.py")
        spec = importlib.util.spec_from_file_location("rowmetrics", p)
        _rm = importlib.util.module_from_spec(spec)
        spec.loader.exec_module(_rm)
    return _rm


def _json(path):
    try:
        with open(path) as f:
            return json.load(f)
    except (OSError, ValueError):
        return None


def _jsonl(path):
    out = []
    try:
        with open(path, errors="replace") as f:
            for n, line in enumerate(f, 1):
                try:
                    out.append((n, json.loads(line)))
                except ValueError:
                    pass
    except OSError:
        pass
    return out


def _sha(path):
    h = hashlib.sha256()
    with open(path, "rb") as f:
        for b in iter(lambda: f.read(1 << 20), b""):
            h.update(b)
    return h.hexdigest()


def _b(v):
    return None if v is None else int(bool(v))


def parse_arm_txt(path):
    """ARM.txt: header lines `key value`, then blank-line separated per-seed blocks starting `arm <name>`."""
    try:
        text = open(path, errors="replace").read()
    except OSError:
        return {}, []
    head, blocks, cur = {}, [], None
    for line in text.splitlines():
        if not line.strip():
            cur = None
            continue
        k, _, v = line.partition(" ")
        if k == "arm":
            cur = {"arm": v.strip()}
            blocks.append(cur)
        elif cur is not None:
            cur[k] = v.strip()
        else:
            head[k] = v.strip() if k not in head else head[k] + " " + v.strip()
    return head, blocks


def minute_pass(botlog, arm_id, db):
    """One streaming pass: minute rows, died / Andariel-kill events, the no-bound-attack counter."""
    rm = rowmetrics()
    idx = nobound = collapsed = died = 0
    seq = 0
    with rm._open_log(botlog) as f:
        for line in f:
            seq += 1
            if "no bound attack skill" in line:
                if '"msg":"combat no bound attack skill' in line:
                    nobound += 1
                else:
                    # the logger collapses repeats into `last line repeated` lines carrying `times`
                    try:
                        o = json.loads(line)
                        collapsed += int(o.get("times") or 0)
                    except (ValueError, TypeError):
                        pass
                continue
            if '"msg":"minute"' in line:
                try:
                    o = json.loads(line)
                except ValueError:
                    continue
                idx += 1
                ammo = o.get("ammo")
                try:
                    ammo = int(ammo)
                except (TypeError, ValueError):
                    ammo = None
                db.execute("INSERT INTO minute VALUES (?,?,?,?,?,?,?,?,?,?,?,?)",
                           (arm_id, idx, o.get("age"), o.get("clvl"), o.get("area"), o.get("step"), o.get("xp"),
                            o.get("kills"), o.get("deaths"), o.get("gold"), ammo, botlog))
            elif '"msg":"character died"' in line:
                died += 1
                try:
                    o = json.loads(line)
                except ValueError:
                    continue
                db.execute("INSERT INTO event VALUES (?,?,?,?,?,?)",
                           (arm_id, seq, "died", o.get("killer"), idx, botlog))
            elif '"msg":"killtime"' in line and '"monster":"Andariel"' in line:
                db.execute("INSERT INTO event VALUES (?,?,?,?,?,?)", (arm_id, seq, "andariel_killtime", "Andariel", idx, botlog))
    return idx, nobound, collapsed, died


def build(root, out, exps):
    t0 = time.time()
    if os.path.exists(out):
        os.remove(out)
    os.makedirs(os.path.dirname(os.path.abspath(out)), exist_ok=True)
    db = sqlite3.connect(out)
    db.executescript(SCHEMA)
    db.execute("INSERT INTO schema_version VALUES (?,?,?)", (SCHEMA_VERSION, time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime()), root))
    sl = os.path.join(root, "seed-ledger.jsonl")
    for n, o in _jsonl(sl):
        db.execute("INSERT INTO seed_ledger VALUES (?,?,?,?,?,?,?)",
                   (n, o.get("seed"), o.get("experiment"), o.get("manifest"), o.get("pool"), o.get("ts"), sl))
    for exp in exps:
        ed = os.path.join(root, exp)
        mp = os.path.join(ed, "ARM.txt")
        head, blocks = parse_arm_txt(mp)
        for b in blocks:
            seed = int(b["seed"]) if b.get("seed", "").isdigit() else None
            cap = b.get("ANDY_CAP_VMIN")
            db.execute("INSERT INTO manifest VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?)",
                       (exp, b.get("arm"), b.get("row"), b.get("class"), seed, b.get("knobs"),
                        int(cap) if cap and cap.isdigit() else None, b.get("sentinel"), b.get("manifest"),
                        head.get("pin"), head.get("tree"), head.get("claim"), mp))
        for rp in sorted(glob.glob(os.path.join(ed, "*", "out", "results.json"))):
            add_arm(db, root, exp, rp)
    db.executescript(VIEWS)
    db.commit()
    db.execute("VACUUM")
    db.close()
    return time.time() - t0


def add_arm(db, root, exp, rp):
    out_dir = os.path.dirname(rp)
    arm_dir = os.path.basename(os.path.dirname(out_dir))
    arm_id = exp + "/" + arm_dir
    r = _json(rp) or {}
    rows = [x for x in (r.get("results") or []) if isinstance(x, dict)]
    row = rows[0] if rows else {}
    off = row.get("official") or {}
    ledger = _jsonl(os.path.join(out_dir, "ledger.jsonl"))
    lg = ledger[-1][1] if ledger else {}
    botlogs = sorted(glob.glob(os.path.join(out_dir, "*.bot.log*")))
    botlog = botlogs[0] if botlogs else None
    minutes = nobound = collapsed = died = None
    if botlog:
        minutes, nobound, collapsed, died = minute_pass(botlog, arm_id, db)
    db.execute("INSERT INTO arm VALUES (" + ",".join("?" * 34) + ")",
               (arm_id, exp, arm_dir, row.get("id"), row.get("class"), row.get("seed"), row.get("status"), row.get("reason"),
                off.get("label"), off.get("verdict"), _b(off.get("seed_spent")), _b(off.get("code_on_main")),
                off.get("bot_commit"), off.get("bot_sha256"), off.get("d2d_sha256"), off.get("row_sha256"),
                row.get("virtual_min"), row.get("wall_sec"), row.get("budget_min"), off.get("load_start"),
                off.get("load_end"), off.get("speedup"), off.get("stopped_on"), ",".join(row.get("tags") or []),
                lg.get("run_label"), lg.get("verdict"), lg.get("writes_after_start"), row.get("config_hash"),
                minutes, nobound, collapsed, died, botlog, rp))
    for a in row.get("asserts") or []:
        db.execute("INSERT INTO assertion VALUES (?,?,?,?,?,?)",
                   (arm_id, a.get("kind"), _b(a.get("ok")), a.get("want"), a.get("got"), rp))
    for ep in glob.glob(os.path.join(out_dir, "*.effcfg.json")):
        e = _json(ep) or {}
        db.execute("INSERT INTO effcfg VALUES (?,?,?,?,?)", (arm_id, e.get("hash"), _sha(ep), e.get("row"), ep))
        for k, v in sorted((e.get("knobs") or {}).items()):
            val = v.get("value") if isinstance(v, dict) else v
            src = v.get("source") if isinstance(v, dict) else None
            db.execute("INSERT INTO effcfg_knob VALUES (?,?,?,?,?)", (arm_id, k, json.dumps(val), src, ep))


CANNED = {
    "lever": "SELECT experiment, seed, at250, at500, at1000, ammo0, stretch, kph, nobound, green FROM v_lever ORDER BY experiment, seed",
    "g1": "SELECT * FROM v_g1 ORDER BY seed",
    "arms": "SELECT arm_id, status, label, verdict, ledger_label, virtual_min, minutes FROM arm ORDER BY arm_id",
}


def run_sql(dbp, q):
    db = sqlite3.connect("file:%s?mode=ro" % dbp, uri=True)
    cur = db.execute(q)
    cols = [c[0] for c in cur.description or []]
    print("\t".join(cols))
    for row in cur:
        print("\t".join("" if v is None else str(v) for v in row))
    db.close()


def main(argv):
    ap = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    sub = ap.add_subparsers(dest="cmd", required=True)
    b = sub.add_parser("build")
    b.add_argument("--root", default=DEFAULT_ROOT)
    b.add_argument("--out", default=DEFAULT_DB)
    b.add_argument("--exp", nargs="*", default=None, help="experiment dirs (default: the spike set)")
    q = sub.add_parser("query")
    q.add_argument("name", choices=sorted(CANNED))
    q.add_argument("--db", default=DEFAULT_DB)
    s = sub.add_parser("sql")
    s.add_argument("query")
    s.add_argument("--db", default=DEFAULT_DB)
    a = ap.parse_args(argv)
    if a.cmd == "build":
        root = os.path.abspath(os.path.expanduser(a.root))
        secs = build(root, os.path.expanduser(a.out), a.exp or SPIKE_EXPS)
        print("built %s in %.1f s, %d bytes" % (a.out, secs, os.path.getsize(os.path.expanduser(a.out))))
    elif a.cmd == "query":
        run_sql(a.db, CANNED[a.name])
    else:
        run_sql(a.db, a.query)
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
