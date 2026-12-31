#!/usr/bin/env python3
"""Backfill queue for the Proving Ground launcher (plan docs/research/test-scope-plan-2026-12-25.md, 3.4 and 8 row 7).

When a slot frees and the 5-minute load is under the gate, start the next queue row (S1 or S2, under 90 minutes).
Slot table, load, clock and starter are injected, so the logic is tested with fakes and no game. UNVERIFIED live:
the real slot and load sources are thin adapters (`--slots-cmd`, `--load-file`) not exercised here."""
import argparse
import json
import os
import subprocess
import sys
import time

MAX_MIN = 90
TIERS = ("S1", "S2")
HEAVY_KINDS = ("race", "build", "preflight", "go-whole", "go-race", "mergeq")
DEFAULT_GATE = 30.0


class QueueError(ValueError):
    pass


def validate_row(row):
    for k in ("id", "tier", "kind", "cmd", "max_min"):
        if k not in row:
            raise QueueError("row %r: missing %s" % (row.get("id"), k))
    rid = row["id"]
    if row["tier"] not in TIERS:
        raise QueueError("row %s: tier must be S1 or S2, got %r" % (rid, row["tier"]))
    kind = str(row["kind"]).lower()
    if any(h in kind for h in HEAVY_KINDS):
        raise QueueError("row %s: heavy kind %r never enters the queue" % (rid, row["kind"]))
    if not isinstance(row["max_min"], int) or not 0 < row["max_min"] < MAX_MIN:
        raise QueueError("row %s: max_min must be an integer 1..%d" % (rid, MAX_MIN - 1))
    if not isinstance(row["cmd"], list) or not row["cmd"] or not all(isinstance(c, str) for c in row["cmd"]):
        raise QueueError("row %s: cmd must be a non-empty list of strings" % rid)


def load_queue(path):
    with open(path) as f:
        doc = json.load(f)
    rows = doc.get("rows", [])
    seen = set()
    for r in rows:
        validate_row(r)
        if r["id"] in seen:
            raise QueueError("duplicate row id %s" % r["id"])
        seen.add(r["id"])
    return float(doc.get("load_gate", DEFAULT_GATE)), rows


class Backfiller:
    """slots(): number of free slots now. load5(): 5-minute load. start(row): launches, returns a handle.
    clock(): seconds. Rows are started in file order, at most one per tick, each only if a slot is free and load < gate."""

    def __init__(self, rows, gate, slots, load5, start, clock, done=()):
        self.pending = [r for r in rows if r["id"] not in set(done)]
        self.gate = gate
        self.slots, self.load5, self.start, self.clock = slots, load5, start, clock
        self.running = {}  # id -> (handle, deadline)
        self.started = []

    def tick(self):
        """One decision. Returns ('started', id), ('wait-load', load), ('wait-slot', None) or ('empty', None)."""
        if not self.pending:
            return ("empty", None)
        if self.slots() < 1:
            return ("wait-slot", None)
        load = self.load5()
        if load >= self.gate:
            return ("wait-load", load)
        row = self.pending.pop(0)
        handle = self.start(row)
        self.running[row["id"]] = (handle, self.clock() + row["max_min"] * 60)
        self.started.append(row["id"])
        return ("started", row["id"])

    def overdue(self):
        now = self.clock()
        return [i for i, (_, dl) in self.running.items() if now >= dl]

    def finish(self, rid):
        self.running.pop(rid, None)


def main(argv=None):
    ap = argparse.ArgumentParser(description=__doc__)
    ap.add_argument("--queue", default=os.path.join(os.path.dirname(os.path.abspath(__file__)), "backfill", "queue.json"))
    ap.add_argument("--check", action="store_true", help="validate the queue file and exit")
    ap.add_argument("--slots-cmd", help="command printing the number of free slots")
    ap.add_argument("--load-file", default="/proc/loadavg")
    ap.add_argument("--once", action="store_true", help="make one decision and exit")
    a = ap.parse_args(argv)
    gate, rows = load_queue(a.queue)
    if a.check:
        print("ok: %d rows, gate %g" % (len(rows), gate))
        return 0

    def slots():
        out = subprocess.run(a.slots_cmd, shell=True, capture_output=True, text=True, timeout=30).stdout.strip()
        return int(out or 0)

    def load5():
        with open(a.load_file) as f:
            return float(f.read().split()[1])

    def start(row):
        return subprocess.Popen(row["cmd"])

    if not a.slots_cmd:
        print("--slots-cmd is required to run", file=sys.stderr)
        return 2
    b = Backfiller(rows, gate, slots, load5, start, time.time)
    res = b.tick()
    print(res[0], res[1] if res[1] is not None else "")
    return 0


if __name__ == "__main__":
    sys.exit(main())
