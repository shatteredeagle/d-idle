#!/usr/bin/env python3
"""Offline test of analyze.py with synthetic windows: python3 -I tools/fiddyn/test_analyze.py"""
import json
import os
import random
import subprocess
import sys
import tempfile
import unittest

HERE = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, HERE)
import analyze  # noqa: E402

CRIT = json.load(open(os.path.join(HERE, "..", "..", "data", "seeds", "heldout.json")))["fidelity_dynamic"]["criteria"]


def make_window(path, engine, rng, scale=1.0, hit=10.0, fps=25.0, poison=0.1, died=False, bolt_reach=True):
    """3000 frames, one sample per frame: her cycle NU 10, A1 12, NU 18, SC 16 (scaled), a hit when A1 ends, a bolt at each SC."""
    cyc = [("NU", 10), ("A1", 12), ("NU", 18), ("SC", 16)]
    life = 8000 * 256.0
    rows = [{"k": "h", "engine": engine, "window": os.path.basename(path), "frames": 3000}]
    f = 1000
    mode_i, left = 0, int(cyc[0][1] * scale)
    mid = 0
    for i in range(3000):
        md = cyc[mode_i][0]
        if i >= 1800:
            rate = 0.0
        elif i >= 900:
            rate = poison * 0.5
        else:
            rate = poison
        life -= rate * 256
        ms = []
        if md == "SC" and left == int(16 * scale) - 1:
            mid += 1
        if md == "SC":
            ms.append({"id": mid, "c": 300, "o": 77, "ot": 1, "x": 100 + (0 if bolt_reach else 200), "y": 100, "n": "andypoisonbolt" if engine == "d2d" else ""})
        rows.append({"k": "s", "w": i * 40, "f": f + i, "hl": int(life), "hm": 8000 * 256, "hx": 100, "hy": 100, "ps": 1, "nb": 0,
                     "a": {"id": 77, "md": md, "x": 130, "y": 100, "l": 1024, "m": 1024}, "ms": ms})
        left -= 1
        if left <= 0:
            if md == "A1":
                life -= (hit + rng.uniform(-1, 1)) * 256
            mode_i = (mode_i + 1) % len(cyc)
            left = max(1, int(cyc[mode_i][1] * scale + rng.choice((-1, 0, 1))))
        if i in (900, 1800):
            rows.append({"k": "a", "f": f + i, "w": i * 40, "do": "belt1"})
    wall = 3000 / fps
    rows.append({"k": "e", "frames": 2999, "wall_s": wall, "fps": 2999 / wall, "samples": 3000, "void": died, "void_reason": "hero died" if died else ""})
    with open(path, "w") as fh:
        for r in rows:
            fh.write(json.dumps(r) + "\n")


def build(td, engine, n, **kw):
    d = os.path.join(td, engine)
    os.makedirs(d)
    rng = random.Random(7 if engine == "game" else 8)
    for i in range(n):
        make_window(os.path.join(d, "w%02d.jsonl" % i), engine, rng, **kw)
    return d


class AnalyzeTest(unittest.TestCase):
    def verdicts(self, game_kw, d2d_kw, ng=10, nd=10):
        with tempfile.TemporaryDirectory() as td:
            g = build(td, "game", ng, **game_kw)
            d = build(td, "d2d", nd, **d2d_kw)
            G, vg = analyze.collect(g, CRIT, "game")
            D, vd = analyze.collect(d, CRIT, "d2d")
            rows = analyze.build_rows(G, D, CRIT)
            return {r["measure"]: r["verdict"] for r in rows}, vg, vd

    def test_equal_engines_are_equivalent(self):
        v, vg, vd = self.verdicts({}, {})
        self.assertEqual(vg, [])
        for k in ("cadence: attack_gap (frames)", "damage per hit, all (life points)", "share of bolt missiles that end within 12 subtiles of the hero"):
            self.assertTrue(v[k].startswith("equivalent"), (k, v[k]))

    def test_slower_cadence_deviates_with_direction(self):
        v, _, _ = self.verdicts({}, {"scale": 1.3})
        k = "cadence: attack_gap (frames)"
        self.assertTrue(v[k].startswith("deviates: d2d higher"), v[k])

    def test_double_damage_deviates(self):
        v, _, _ = self.verdicts({}, {"hit": 20.0})
        self.assertTrue(v["damage per hit, all (life points)"].startswith("deviates: d2d higher"))

    def test_slow_game_window_is_void_and_counted(self):
        with tempfile.TemporaryDirectory() as td:
            d = os.path.join(td, "game")
            os.makedirs(d)
            rng = random.Random(1)
            make_window(os.path.join(d, "a.jsonl"), "game", rng, fps=20.0)
            make_window(os.path.join(d, "b.jsonl"), "game", rng, died=True)
            make_window(os.path.join(d, "c.jsonl"), "game", rng)
            G, vg = analyze.collect(d, CRIT, "game")
            self.assertEqual(len(G), 1)
            self.assertEqual(len(vg), 2)
            self.assertIn("fps", dict(vg)["a.jsonl"])

    def test_too_few_windows_is_not_enough_data(self):
        v, _, _ = self.verdicts({}, {}, ng=3, nd=10)
        self.assertTrue(v["cadence: attack_gap (frames)"].startswith("not enough data"))

    def test_bolts_missing_the_hero_deviate(self):
        v, _, _ = self.verdicts({}, {"bolt_reach": False})
        self.assertTrue(v["share of bolt missiles that end within 12 subtiles of the hero"].startswith("deviates: d2d lower"))

    def test_ks_identical_and_shifted(self):
        d, p = analyze.ks([1, 2, 3, 4, 5] * 10, [1, 2, 3, 4, 5] * 10)
        self.assertEqual(d, 0.0)
        self.assertEqual(p, 1.0)
        d, p = analyze.ks(list(range(50)), list(range(30, 80)))
        self.assertLess(p, 0.01)

    def test_cli_runs(self):
        with tempfile.TemporaryDirectory() as td:
            g = build(td, "game", 7)
            d = build(td, "d2d", 7)
            out = os.path.join(td, "o.json")
            r = subprocess.run([sys.executable, "-I", os.path.join(HERE, "analyze.py"), "--game", g, "--d2d", d, "--json", out], capture_output=True, text=True)
            self.assertEqual(r.returncode, 0, r.stderr)
            self.assertIn("Valid windows: game.exe 7, d2d 7", r.stdout)
            self.assertTrue(json.load(open(out))["rows"])


if __name__ == "__main__":
    unittest.main()
