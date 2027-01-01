#!/usr/bin/env python3
"""armsdb: a derived, rebuildable SQLite index over the andyrecert corpus (spike, card armsdb).

  python3 -I tools/provingground/armsdb.py build [--root ~/.cache/andyrecert] [--out PATH] [--exp NAME ...] [--since YYYY-MM-DD]
  python3 -I tools/provingground/armsdb.py query NAME [--db PATH]     (canned: lever, g1, arms)
  python3 -I tools/provingground/armsdb.py sql "SELECT ..." [--db PATH]

The corpus is only READ (results.json, ledger.jsonl, ARM.txt, effcfg.json, seed-ledger.jsonl, .bot.log.zst); the
database is a derived file that `build` drops and recreates, so it can always be deleted. Every row carries its source
path. Minute rows come from one streaming pass over each bot log, using rowmetrics' log opener and message regex.
Definitions: a `minute` row is one `minute` log line (its `age` is the virtual minute); `deaths` is the log's own
cumulative counter; ammo is NULL when the line has no numeric `ammo`.

Default corpus (card armsdbfollow): every experiment dir under the root (a dir with an ARM.txt or a */out/results.json).
An arm that cannot be read is skipped and counted in `build_warnings`; the build never aborts on one bad arm.
`build --since DATE` is incremental: it keeps the existing file and (re)adds only experiments whose dir was modified on
or after DATE, plus any not yet in the file (`experiment_built`); without an existing file it is a full build. A full
build writes OUT.tmp and renames it, so readers never see a half file. tools/provingground/armsdb_refresh.sh calls it.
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

SCHEMA_VERSION = 2
DEFAULT_ROOT = os.path.expanduser("~/.cache/andyrecert")
DEFAULT_DB = os.path.join(DEFAULT_ROOT, "arms.sqlite")
SPIKE_EXPS = ["exp-g1-necro-2026-12-28", "exp-lever-amazon-ammoctl-2026-12-28", "exp-lever-amazon-amahold-2026-12-28",
              "exp-lever-amazon-amajab-r-2026-12-28", "exp-lever-amazon-ammoqty-2026-12-28"]

SCHEMA = """
CREATE TABLE schema_version(version INTEGER, built_at TEXT, root TEXT);
CREATE TABLE experiment_built(experiment TEXT PRIMARY KEY, built_at TEXT, dir_mtime TEXT, arms INTEGER, warnings INTEGER);
CREATE TABLE build_warnings(experiment TEXT, arm_dir TEXT, what TEXT, detail TEXT, source TEXT);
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
CREATE VIEW v_green_lever AS
  -- DEFINITION PENDING OWNER CONFIRMATION: still_gaining = kills at vmin 1000 > kills at vmin 500 (see view_doc)
  SELECT a.arm_id, a.experiment, a.seed,
    (SELECT kills FROM v_at WHERE arm_id=a.arm_id AND mark=500) AS kills500,
    (SELECT kills FROM v_at WHERE arm_id=a.arm_id AND mark=1000) AS kills1000,
    COALESCE((SELECT stretch FROM v_stretch WHERE arm_id=a.arm_id),0) AS stretch,
    (SELECT kills FROM v_at WHERE arm_id=a.arm_id AND mark=1000)/(a.minutes/60.0) AS kph,
    CASE WHEN (SELECT kills FROM v_at WHERE arm_id=a.arm_id AND mark=1000) > (SELECT kills FROM v_at WHERE arm_id=a.arm_id AND mark=500)
         THEN 1 ELSE 0 END AS still_gaining,
    CASE WHEN COALESCE((SELECT stretch FROM v_stretch WHERE arm_id=a.arm_id),0) <= 60
          AND (SELECT kills FROM v_at WHERE arm_id=a.arm_id AND mark=1000)/(a.minutes/60.0) > 300
          AND (SELECT kills FROM v_at WHERE arm_id=a.arm_id AND mark=1000) > (SELECT kills FROM v_at WHERE arm_id=a.arm_id AND mark=500)
         THEN 'yes' ELSE 'no' END AS green
  FROM arm a WHERE a.experiment LIKE 'exp-lever-%';
-- v_arm_summary: one line per arm for any experiment: verdict, labels, the last minute row and the log counters.
-- no_bound / no_bound_collapsed are both kept: the first counts `msg` lines (what the lever docs publish), the second
-- the repeats the logger collapsed into `last line repeated` lines (see the spike doc, finding 2).
CREATE VIEW v_arm_summary AS
  -- one line per arm; no_bound = msg lines, no_bound_collapsed = repeats the logger folded away (see view_doc)
  SELECT a.arm_id, a.experiment, a.seed, a.class, a.status, a.ledger_label AS label, a.ledger_verdict, a.writes_after_start AS writes,
    ROUND(a.virtual_min,1) AS vmin, ROUND(a.wall_sec/60.0,1) AS wall_min, a.minutes,
    (SELECT clvl FROM minute m WHERE m.arm_id=a.arm_id ORDER BY idx DESC LIMIT 1) AS clvl_last,
    (SELECT kills FROM minute m WHERE m.arm_id=a.arm_id ORDER BY idx DESC LIMIT 1) AS kills_last,
    (SELECT deaths FROM minute m WHERE m.arm_id=a.arm_id ORDER BY idx DESC LIMIT 1) AS deaths_last,
    a.died_events, a.no_bound_attack AS no_bound, a.no_bound_collapsed
  FROM arm a;
CREATE TABLE view_doc(view TEXT, doc TEXT);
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

VIEW_DOCS = {
    "v_green_lever": "Lever-night green verdict per arm with its parts. DEFINITION PENDING OWNER CONFIRMATION: still_gaining = kills at "
                     "virtual minute 1000 greater than kills at 500 ('still gaining at 1000'). Reproduces the published green set of "
                     "night 1 and 2 (docs/probes/armsdb-spike-2026-12-28.md) but is a reading, not an approved definition: do not cite "
                     "a green count from it as a gate result until the owner confirms. Other parts: 0-arrow stretch (under 81 gold) "
                     "at most 60 minutes, more than 300 kills/h at 1000.",
    "v_arm_summary": "One line per arm for every experiment: verdict, labels, the last minute row, log counters. no_bound counts "
                     "`msg` lines (what the lever docs publish); no_bound_collapsed sums the repeats folded into `last line repeated` lines.",
    "v_lever": "Spike view of the lever docs: clvl / kills / deaths at vmin 250, 500, 1000, 0-arrow minutes, stretch, kills/h, green.",
    "v_g1": "Spike view of the G1 necro doc table (label, writes, boss killed, vmin, wall, clvl at kill, deaths, effcfg hash).",
}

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


def discover_exps(root):
    """Every experiment dir under root: has an ARM.txt or at least one */out/results.json."""
    out = []
    try:
        names = sorted(os.listdir(root))
    except OSError:
        return out
    for n in names:
        d = os.path.join(root, n)
        if os.path.isdir(d) and (os.path.isfile(os.path.join(d, "ARM.txt")) or glob.glob(os.path.join(d, "*", "out", "results.json"))):
            out.append(n)
    return out


def _warn(db, exp, arm_dir, what, detail, source):
    db.execute("INSERT INTO build_warnings VALUES (?,?,?,?,?)", (exp, arm_dir, what, str(detail)[:300], source))
    print("armsdb: warning: %s/%s: %s: %s" % (exp, arm_dir or "", what, detail), file=sys.stderr)


def _iso_mtime(path):
    return time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime(os.path.getmtime(path)))


def _drop_exp(db, exp):
    ids = [r[0] for r in db.execute("SELECT arm_id FROM arm WHERE experiment=?", (exp,))]
    for t in ("assertion", "effcfg", "effcfg_knob", "minute", "event"):
        db.executemany("DELETE FROM %s WHERE arm_id=?" % t, [(i,) for i in ids])
    for t in ("arm", "manifest", "build_warnings", "experiment_built"):
        db.execute("DELETE FROM %s WHERE experiment=?" % t, (exp,))


def add_experiment(db, root, exp):
    ed = os.path.join(root, exp)
    nwarn0 = db.execute("SELECT COUNT(*) FROM build_warnings").fetchone()[0]
    mp = os.path.join(ed, "ARM.txt")
    head, blocks = parse_arm_txt(mp)
    for b in blocks:
        seed = int(b["seed"]) if b.get("seed", "").isdigit() else None
        cap = b.get("ANDY_CAP_VMIN")
        db.execute("INSERT INTO manifest VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?)",
                   (exp, b.get("arm"), b.get("row"), b.get("class"), seed, b.get("knobs"),
                    int(cap) if cap and cap.isdigit() else None, b.get("sentinel"), b.get("manifest"),
                    head.get("pin"), head.get("tree"), head.get("claim"), mp))
    arms = 0
    for ad in sorted(glob.glob(os.path.join(ed, "*", "out"))):
        arm_dir = os.path.basename(os.path.dirname(ad))
        rp = os.path.join(ad, "results.json")
        if not os.path.isfile(rp):
            _warn(db, exp, arm_dir, "no results.json", "arm not finished or partial", ad)
            continue
        if _json(rp) is None:
            _warn(db, exp, arm_dir, "unreadable results.json", "not JSON or not readable", rp)
            continue
        db.execute("SAVEPOINT arm")
        try:
            add_arm(db, root, exp, rp)
            db.execute("RELEASE arm")
            arms += 1
        except Exception as e:  # a partial or corrupt log (truncated zstd, bad permissions): skip the arm, keep the build
            db.execute("ROLLBACK TO arm")
            db.execute("RELEASE arm")
            _warn(db, exp, arm_dir, "arm skipped", "%s: %s" % (type(e).__name__, e), rp)
    nwarn = db.execute("SELECT COUNT(*) FROM build_warnings").fetchone()[0] - nwarn0
    db.execute("INSERT INTO experiment_built VALUES (?,?,?,?,?)",
               (exp, time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime()), _iso_mtime(ed), arms, nwarn))


def _load_seed_ledger(db, root):
    db.execute("DELETE FROM seed_ledger")
    sl = os.path.join(root, "seed-ledger.jsonl")
    for n, o in _jsonl(sl):
        if not isinstance(o, dict) or o.get("released") or o.get("seed") is None:
            continue  # seedpool release audit lines carry no seed
        db.execute("INSERT INTO seed_ledger VALUES (?,?,?,?,?,?,?)",
                   (n, o.get("seed"), o.get("experiment"), o.get("manifest"), o.get("pool"), o.get("ts"), sl))


def build(root, out, exps, since=None):
    """exps None = every experiment dir under root. since (YYYY-MM-DD) = incremental on the existing file."""
    t0 = time.time()
    names = list(exps) if exps else discover_exps(root)
    os.makedirs(os.path.dirname(os.path.abspath(out)), exist_ok=True)
    incremental = False
    if since:
        try:
            cutoff = time.mktime(time.strptime(since, "%Y-%m-%d"))
        except ValueError:
            raise SystemExit("armsdb: --since wants YYYY-MM-DD, got %r" % since)
        if os.path.isfile(out):
            try:
                c = sqlite3.connect("file:%s?mode=ro" % out, uri=True)
                incremental = c.execute("SELECT version FROM schema_version").fetchone()[0] == SCHEMA_VERSION
                c.close()
            except sqlite3.Error:
                incremental = False
    if incremental:
        db = sqlite3.connect(out)
        have = {r[0] for r in db.execute("SELECT experiment FROM experiment_built")}
        todo = [e for e in names if e not in have or os.path.getmtime(os.path.join(root, e)) >= cutoff]
        for exp in todo:
            _drop_exp(db, exp)
        db.execute("UPDATE schema_version SET built_at=?", (time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime()),))
        target = out
    else:
        todo = names
        target = out + ".tmp"
        if os.path.exists(target):
            os.remove(target)
        db = sqlite3.connect(target)
        db.executescript(SCHEMA)
        db.execute("INSERT INTO schema_version VALUES (?,?,?)", (SCHEMA_VERSION, time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime()), root))
    _load_seed_ledger(db, root)
    for exp in todo:
        add_experiment(db, root, exp)
        db.commit()
    if not incremental:
        db.executescript(VIEWS)
        db.executemany("INSERT INTO view_doc VALUES (?,?)", sorted(VIEW_DOCS.items()))
    db.commit()
    db.execute("VACUUM")
    db.close()
    if target != out:
        os.replace(target, out)
    build.added = todo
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
    b.add_argument("--exp", nargs="*", default=None, help="experiment dirs (default: every experiment dir under --root)")
    b.add_argument("--since", default=None, metavar="DATE", help="incremental: add experiments modified on or after DATE (YYYY-MM-DD) or absent from the file")
    q = sub.add_parser("query")
    q.add_argument("name", choices=sorted(CANNED))
    q.add_argument("--db", default=DEFAULT_DB)
    s = sub.add_parser("sql")
    s.add_argument("query")
    s.add_argument("--db", default=DEFAULT_DB)
    a = ap.parse_args(argv)
    if a.cmd == "build":
        root = os.path.abspath(os.path.expanduser(a.root))
        out = os.path.expanduser(a.out)
        secs = build(root, out, a.exp, a.since)
        db = sqlite3.connect(out)
        nw = db.execute("SELECT COUNT(*) FROM build_warnings").fetchone()[0]
        na = db.execute("SELECT COUNT(*) FROM arm").fetchone()[0]
        db.close()
        print("built %s in %.1f s, %d bytes, %d experiment(s) added, %d arm(s), %d warning(s)" % (a.out, secs, os.path.getsize(out), len(build.added), na, nw))
    elif a.cmd == "query":
        run_sql(a.db, CANNED[a.name])
    else:
        run_sql(a.db, a.query)
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
