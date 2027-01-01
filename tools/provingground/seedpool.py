#!/usr/bin/env python3
"""Weekly seed pool allocator (card labpool): draw seeds for an experiment without a merge.

  seedpool.py draw EXPERIMENT MANIFEST_HASH --n N [--pool FILE ...] [--ledger FILE] [--tree DIR]
  seedpool.py status [--pool FILE ...] [--ledger FILE] [--tree DIR]
  seedpool.py release-unstarted EXPERIMENT --reason TEXT [--dry-run] [--ledger FILE] [--root DIR]

The pool is registered once on main (data/seeds/heldout.d/labpool-*.json, a `seeds` list, registered_before_any_run true).
A draw takes the first N seeds of the pool that the spent ledger does not name, in pool order, and appends one JSONL line per
seed (seed, experiment, manifest, pool, ts) under a file lock. The ledger lives outside the repo: --ledger, else env
SEEDPOOL_LEDGER, else ~/.cache/andyrecert/seed-ledger.jsonl. A seed is spent once; an unregistered pool is refused; an
experiment draws once (a second draw of the same experiment with the same manifest hash is refused too, so the manifest
hash is fixed before the first arm). recipecheck.py reads the same pool and ledger.

release-unstarted (card seedrelease): a launcher drew seeds and died before ANY arm started. The draw is released by
APPENDING one audit line {"released": true, "experiment", "seeds", "reason", "ts", "by"}; the ledger is never rewritten.
A release entry has no "seed" key, so readers that look up by seed ignore it (report.py, armsdb.py); this module replays
the ledger in order: a release frees the named seeds and the experiment, a later draw may take them again (the same
seeds come back first, pool order). Refused without --reason, when the experiment has no live draw, when any arm
file or directory of one of its seeds exists under ROOT/exp-EXPERIMENT (or ROOT/EXPERIMENT), or when a process command
line names the experiment (a running agentrun launcher). --dry-run checks and prints, writes nothing.
"""
import argparse
import glob
import json
import os
import re
import sys
import time

try:
    import fcntl
except ImportError:  # Windows: single writer assumed
    fcntl = None

HERE = os.path.dirname(os.path.abspath(__file__))
REPO = os.path.abspath(os.path.join(HERE, "..", ".."))
POOL_GLOB = "data/seeds/heldout.d/labpool-*.json"
HASH_RE = re.compile(r"[0-9a-f]{8,64}")


class Refused(Exception):
    pass


def default_ledger():
    return os.environ.get("SEEDPOOL_LEDGER") or os.path.expanduser("~/.cache/andyrecert/seed-ledger.jsonl")


def pool_files(tree=REPO):
    return sorted(glob.glob(os.path.join(tree, POOL_GLOB)))


def load_pools(files):
    """-> ordered list of (pool key, seed); raises Refused for an unregistered or malformed pool file."""
    out, seen = [], set()
    for f in files:
        try:
            doc = json.load(open(f))
        except (OSError, ValueError) as e:
            raise Refused("pool %s unreadable: %s" % (f, e))
        if not isinstance(doc, dict):
            raise Refused("pool %s: top level must be an object" % f)
        for key, reg in doc.items():
            if not isinstance(reg, dict) or not isinstance(reg.get("seeds"), list):
                raise Refused("pool %s: %s has no seeds list" % (f, key))
            if reg.get("registered_before_any_run") is not True:
                raise Refused("pool %s: %s is not registered_before_any_run (Unverified)" % (f, key))
            for s in reg["seeds"]:
                if not isinstance(s, int) or isinstance(s, bool):
                    raise Refused("pool %s: seed %r is not an integer" % (f, s))
                if s in seen:
                    raise Refused("pool %s: seed %d appears twice in the pools" % (f, s))
                seen.add(s)
                out.append((key, s))
    if not out:
        raise Refused("no pool seeds found")
    return out


def load_ledger(path):
    """-> {seed: record}; a seed on two lines is a corrupt ledger."""
    if not os.path.isfile(path):
        return {}
    with open(path, errors="replace") as fh:
        return load_ledger_fh(fh, path)


def draw(pool, ledger_path, experiment, manifest, n, now=None):
    """Append the draw; -> list of seeds. Raises Refused."""
    if not experiment or not re.fullmatch(r"[A-Za-z0-9._-]+", experiment):
        raise Refused("experiment id must be letters, digits, . _ -")
    if not HASH_RE.fullmatch(manifest):
        raise Refused("manifest hash must be 8 to 64 lowercase hex characters")
    if not isinstance(n, int) or n < 1:
        raise Refused("--n must be at least 1")
    d = os.path.dirname(ledger_path)
    if d:
        os.makedirs(d, exist_ok=True)
    with open(ledger_path, "a+") as fh:
        if fcntl:
            fcntl.flock(fh, fcntl.LOCK_EX)
        fh.seek(0)
        spent = load_ledger_fh(fh, ledger_path)
        for r in spent.values():
            if r["experiment"] == experiment:
                raise Refused("experiment %s already drew seeds (manifest %s); one draw per experiment" % (experiment, r["manifest"]))
        free = [(k, s) for k, s in pool if s not in spent]
        if n > len(free):
            raise Refused("pool has %d unspent seed(s), %d wanted" % (len(free), n))
        take = free[:n]
        ts = now or time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime())
        fh.seek(0, 2)
        fh.write("".join(json.dumps({"seed": s, "experiment": experiment, "manifest": manifest, "pool": k, "ts": ts}) + "\n" for k, s in take))
        fh.flush()
    return [s for _, s in take]


def load_ledger_fh(fh, path):
    """Replay the ledger in order -> {seed: record} of live draws. A `released` entry frees its seeds (audit line, no seed key)."""
    tmp = {}
    for n, line in enumerate(fh, 1):
        if not line.strip():
            continue
        try:
            r = json.loads(line)
        except ValueError:
            raise Refused("ledger %s line %d is not JSON" % (path, n))
        if isinstance(r, dict) and r.get("released"):
            if not (r.get("experiment") and isinstance(r.get("seeds"), list)):
                raise Refused("ledger %s line %d: release lacks experiment or seeds" % (path, n))
            for sd in r["seeds"]:
                if sd not in tmp or tmp[sd]["experiment"] != r["experiment"]:
                    raise Refused("ledger %s line %d: release of seed %r that experiment %s does not hold" % (path, n, sd, r["experiment"]))
                del tmp[sd]
            continue
        if not (isinstance(r, dict) and isinstance(r.get("seed"), int) and r.get("experiment") and r.get("manifest")):
            raise Refused("ledger %s line %d lacks seed, experiment or manifest" % (path, n))
        if r["seed"] in tmp:
            raise Refused("ledger %s line %d: seed %d is spent twice" % (path, n, r["seed"]))
        tmp[r["seed"]] = r
    return tmp


def default_root():
    return os.environ.get("ANDYRECERT_ROOT") or os.path.expanduser("~/.cache/andyrecert")


def arm_traces(root, experiment, seeds):
    """-> names under the experiment dir(s) that carry one of the seeds as a number (arm dir, start log, ...)."""
    hits = []
    pats = [re.compile(r"(?<!\d)%d(?!\d)" % sd) for sd in seeds]
    for d in (os.path.join(root, "exp-" + experiment), os.path.join(root, experiment)):
        if not os.path.isdir(d):
            continue
        for name in sorted(os.listdir(d)):
            if any(p.search(name) for p in pats):
                hits.append(os.path.join(d, name))
    return hits


def running_launchers(experiment, proc="/proc"):
    """-> pids whose command line names the experiment (agentrun launcher or an arm); this process excluded."""
    out = []
    try:
        pids = [p for p in os.listdir(proc) if p.isdigit() and int(p) != os.getpid()]
    except OSError:
        return out
    for p in pids:
        try:
            cmd = open(os.path.join(proc, p, "cmdline"), "rb").read().replace(b"\0", b" ").decode(errors="replace")
        except OSError:
            continue
        if experiment in cmd and "seedpool" not in cmd:
            out.append(p)
    return out


def release_unstarted(ledger_path, root, experiment, reason, dry_run=False, now=None, procs=running_launchers, by=None):
    """Append the audit line that returns an experiment's draw; -> list of seeds released. Raises Refused."""
    if not reason or not reason.strip():
        raise Refused("--reason is required")
    if not experiment or not re.fullmatch(r"[A-Za-z0-9._-]+", experiment):
        raise Refused("experiment id must be letters, digits, . _ -")
    if not os.path.isfile(ledger_path):
        raise Refused("no ledger %s" % ledger_path)
    with open(ledger_path, "a+") as fh:
        if fcntl:
            fcntl.flock(fh, fcntl.LOCK_EX)
        fh.seek(0)
        spent = load_ledger_fh(fh, ledger_path)
        seeds = sorted(sd for sd, r in spent.items() if r["experiment"] == experiment)
        if not seeds:
            raise Refused("experiment %s holds no live draw in the ledger" % experiment)
        hits = arm_traces(root, experiment, seeds)
        if hits:
            raise Refused("an arm of %s started (%d trace(s), first %s); not released" % (experiment, len(hits), hits[0]))
        pids = procs(experiment)
        if pids:
            raise Refused("process(es) %s name experiment %s; not released" % (",".join(pids), experiment))
        if dry_run:
            return seeds
        entry = {"released": True, "experiment": experiment, "seeds": seeds, "reason": reason.strip(),
                 "ts": now or time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime()), "by": by or os.environ.get("USER", "unknown")}
        fh.seek(0, 2)
        fh.write(json.dumps(entry) + "\n")
        fh.flush()
    return seeds


def main():
    p = argparse.ArgumentParser()
    sub = p.add_subparsers(dest="cmd", required=True)
    for name in ("draw", "status"):
        s = sub.add_parser(name)
        s.add_argument("--pool", action="append", default=[])
        s.add_argument("--ledger", default=None)
        s.add_argument("--tree", default=REPO)
        if name == "draw":
            s.add_argument("experiment")
            s.add_argument("manifest")
            s.add_argument("--n", type=int, required=True)
    rel = sub.add_parser("release-unstarted")
    rel.add_argument("experiment")
    rel.add_argument("--reason", default="")
    rel.add_argument("--dry-run", action="store_true")
    rel.add_argument("--ledger", default=None)
    rel.add_argument("--root", default=None)
    a = p.parse_args()
    ledger = a.ledger or default_ledger()
    if a.cmd == "release-unstarted":
        try:
            seeds = release_unstarted(ledger, a.root or default_root(), a.experiment, a.reason, a.dry_run)
        except Refused as e:
            print("seedpool: REFUSED: %s" % e, file=sys.stderr)
            return 1
        print(("would release " if a.dry_run else "released ") + " ".join(map(str, seeds)))
        return 0
    try:
        pool = load_pools(a.pool or pool_files(a.tree))
        if a.cmd == "status":
            spent = load_ledger(ledger)
            print("pool %d seed(s), spent %d, unspent %d (ledger %s)" % (len(pool), sum(1 for _, s in pool if s in spent), sum(1 for _, s in pool if s not in spent), ledger))
            return 0
        seeds = draw(pool, ledger, a.experiment, a.manifest, a.n)
    except Refused as e:
        print("seedpool: REFUSED: %s" % e, file=sys.stderr)
        return 1
    print(" ".join(map(str, seeds)))
    return 0


if __name__ == "__main__":
    sys.exit(main())
