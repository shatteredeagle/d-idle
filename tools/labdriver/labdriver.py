#!/usr/bin/env python3
"""labdriver: queue-driven lab runs with a progress watchdog (docs/process/lab-driver.md).

  labdriver.py run     --state DIR --queue FILE [--config F] [--arms F] [--once] [--interval S]
  labdriver.py status  --state DIR
  labdriver.py pause   --state DIR        SIGSTOP every running job, start nothing new
  labdriver.py resume  --state DIR
  labdriver.py migrate --old-state DIR --old-sum DIR --state DIR --arms F   read-only on the old dir; see the doc
  labdriver.py compare --state DIR [--state DIR2 ...]    tables from results.json (compare.py)
"""
import argparse
import json
import os
import sys
import time

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import core  # noqa: E402


def load_json(p, default):
    try:
        return json.load(open(p))
    except OSError:
        return default


def save_state(d, s):
    tmp = os.path.join(d, "state.json.tmp")
    json.dump(s, open(tmp, "w"), indent=1, sort_keys=True)
    os.replace(tmp, os.path.join(d, "state.json"))


def build(a):
    import hosts
    cfg = load_json(a.config, {}) if a.config else {}
    os.makedirs(a.state, exist_ok=True)
    state = load_json(os.path.join(a.state, "state.json"), {})
    logf = open(os.path.join(a.state, "driver.log"), "a")

    def log(msg):
        logf.write(f"{time.strftime('%F %T')} [labdriver] {msg}\n")
        logf.flush()
    rows = core.parse_queue(open(a.queue).read()) if getattr(a, "queue", None) else []
    hs = [hosts.WorkerHost(cfg), hosts.M4Host(cfg)]
    arms = load_json(a.arms, {}) if getattr(a, "arms", None) else {}
    dcfg = dict(cfg.get("driver", {}))
    if dcfg.get("ledger"):
        dcfg["ledger"] = os.path.expanduser(dcfg["ledger"])
    return core.Driver(hs, rows, state, time.time, log, arms, dcfg), state


def main(argv=None):
    p = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    p.add_argument("verb", choices=["run", "status", "pause", "resume", "compare", "migrate"])
    p.add_argument("--state", action="append", required=True)
    p.add_argument("--queue")
    p.add_argument("--config")
    p.add_argument("--arms")
    p.add_argument("--old-state")
    p.add_argument("--old-sum")
    p.add_argument("--once", action="store_true")
    p.add_argument("--interval", type=int, default=60)
    a = p.parse_args(argv)
    if a.verb == "compare":
        import compare
        return compare.main(a.state)
    a.state = a.state[0]
    if a.verb == "migrate":
        import migrate
        return migrate.main(a)
    if a.verb == "status":
        s = load_json(os.path.join(a.state, "state.json"), {})
        print("paused" if s.get("paused") else "active", f"results={len(s.get('results', []))}")
        for k, j in sorted(s.get("jobs", {}).items()):
            print(f"{k:55} {j['state']:8} host={j.get('host', '-')} tries={j['tries']} ttl_kills={j['ttl_kills']} progress={j.get('progress')}")
        return 0
    d, state = build(a)
    if a.verb in ("pause", "resume"):
        (d.pause if a.verb == "pause" else d.resume)()
        save_state(a.state, state)
        return 0
    mtime = os.path.getmtime(a.queue) if a.queue else 0
    while True:
        if a.queue and os.path.getmtime(a.queue) != mtime:   # queue edited while running: pick it up, keep the old on a parse error
            mtime = os.path.getmtime(a.queue)
            try:
                d.set_rows(core.parse_queue(open(a.queue).read()))
            except core.QueueError as e:
                d.log(f"queue.txt reload rejected, keeping the old queue: {e}")
        finished = d.tick()
        save_state(a.state, state)
        json.dump(state["results"], open(os.path.join(a.state, "results.json"), "w"), indent=1)
        if finished or a.once:
            return 0
        time.sleep(a.interval)


if __name__ == "__main__":
    sys.exit(main())
