#!/usr/bin/env python3
"""Offline test of backfill.py with a fake slot table, fake load, fake clock and fake starter (no game, no sleeps)."""
import json
import os
import tempfile
import unittest

import backfill as bf


def row(i, tier="S1", kind="segment", mm=60):
    return {"id": i, "tier": tier, "kind": kind, "cmd": ["true", i], "max_min": mm}


class Fake:
    def __init__(self, free, load):
        self.free, self.load, self.t, self.launched = free, load, 0.0, []

    def slots(self):
        return self.free

    def load5(self):
        return self.load

    def start(self, r):
        self.launched.append(r["id"])
        self.free -= 1
        return r["id"]

    def clock(self):
        return self.t


def make(rows, free, load, gate=30.0):
    f = Fake(free, load)
    return f, bf.Backfiller(rows, gate, f.slots, f.load5, f.start, f.clock)


class T(unittest.TestCase):
    def test_free_slot_under_gate_starts_next_in_order(self):
        f, b = make([row("a"), row("b", "S2")], 1, 12.0)
        self.assertEqual(b.tick(), ("started", "a"))
        self.assertEqual(b.tick(), ("wait-slot", None))
        f.free = 1
        self.assertEqual(b.tick(), ("started", "b"))
        self.assertEqual(f.launched, ["a", "b"])
        self.assertEqual(b.tick(), ("empty", None))

    def test_over_gate_nothing_starts(self):
        f, b = make([row("a")], 3, 30.0)  # at the gate counts as over
        self.assertEqual(b.tick()[0], "wait-load")
        f.load = 45.5
        self.assertEqual(b.tick(), ("wait-load", 45.5))
        self.assertEqual(f.launched, [])
        f.load = 29.9
        self.assertEqual(b.tick(), ("started", "a"))

    def test_no_slot_nothing_starts_even_at_low_load(self):
        f, b = make([row("a")], 0, 1.0)
        self.assertEqual(b.tick(), ("wait-slot", None))
        self.assertEqual(f.launched, [])

    def test_deadline_uses_fake_clock(self):
        f, b = make([row("a", mm=45)], 1, 5.0)
        b.tick()
        f.t = 45 * 60 - 1
        self.assertEqual(b.overdue(), [])
        f.t = 45 * 60
        self.assertEqual(b.overdue(), ["a"])
        b.finish("a")
        self.assertEqual(b.overdue(), [])

    def test_validation(self):
        bf.validate_row(row("ok", "S2", mm=89))
        for bad in (row("x", "S3"), row("x", mm=90), row("x", mm=0), row("x", kind="go-race"),
                    row("x", kind="whole-repo race"), row("x", kind="queue preflight"), row("x", kind="docker build")):
            with self.assertRaises(bf.QueueError, msg=str(bad)):
                bf.validate_row(bad)
        r = row("x")
        r["cmd"] = []
        with self.assertRaises(bf.QueueError):
            bf.validate_row(r)

    def test_load_queue_file_and_shipped_queue(self):
        with tempfile.TemporaryDirectory() as d:
            p = os.path.join(d, "q.json")
            with open(p, "w") as fh:
                json.dump({"load_gate": 28, "rows": [row("a"), row("b", "S2")]}, fh)
            gate, rows = bf.load_queue(p)
            self.assertEqual((gate, len(rows)), (28.0, 2))
            with open(p, "w") as fh:
                json.dump({"rows": [row("a"), row("a")]}, fh)
            with self.assertRaises(bf.QueueError):
                bf.load_queue(p)
            with open(p, "w") as fh:
                json.dump({"rows": [row("h", kind="build")]}, fh)
            with self.assertRaises(bf.QueueError):
                bf.load_queue(p)
        here = os.path.dirname(os.path.abspath(__file__))
        bf.load_queue(os.path.join(here, "backfill", "queue.json"))


if __name__ == "__main__":
    unittest.main()
