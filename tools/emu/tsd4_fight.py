# SPDX-License-Identifier: GPL-3.0-or-later
# tsd4pack: our copy of tools/emu/state_length.py of the private fork branch fid/timedstate-d4-r1 (same file, name there); run here as tools/emu/run-py.sh tsd4_fight.py ...
"""A monster's curse state put with length 0 (Taunt: Skills.txt has no auralencalc) has no end in game.exe: the
oracle for tests/game/test_state_length.cpp. game.exe's own FUN_0056e970 (the timed-state put) runs under the emulator on a
monster that gets sequences of puts of the 11 curse-bit skills (the 10 curses of do 30 and Taunt), their lengths
the ones game.exe's calc machine (FUN_00646ca0) gives at the skill's level (LEN, from nec_calc: character level 30, no
masteries); after every put the node on the unit is printed, `state:skill:level:frames` or `state:skill:level:perm` (end
0: no end event).

    export D2_MPQ_DIR=/path/to/data                                  # its bin/game.exe and the MPQs
    uv run python state_length.py gen 100000 1 > cases.tsv           # `index k skill level length ...` (`focus`: Taunt in 60% of the picks; `pairs`: every single put and every ordered pair, 109,230 cases, N and SEED unused)
    uv run python state_length.py game cases.tsv > game.tsv          # game.exe's answer: the case, then `|` and the node after each put
    ../../build/tests/test_state_length --state-length < cases.tsv > d2d.tsv
    uv run python state_length.py cmp game.tsv d2d.tsv               # `cases N, differing M`; exit 1 on a difference
    uv run python state_length.py inc 300 20261224 > ../../tests/state_length_cases.inc

Hooked, not the claim: the unit's state-node list (a Python model of FUN_006251f0 / 006252d0 / 006260d0 / 006260f0 /
00626e10 / 00625310 / 006256b0 / 00625760 / 006252f0 / 006260e0 / 00626100 / 006277e0 / 00626cd0), state on / off, has-state, the
stat getter, the event scheduler, the client update and FUN_0063a420 (the curse bit array, filled from States.txt's
`curse` column).
"""
import random
import sys

import emu as emu_module

FRAME = 2000
NSTATES = 185
# (skill id, srvdofunc, state id) from Skills.txt of the patched stack (D). d2d slot: the choice at
# fight.cpp:1223 (curse for do 30 / 61 / 59, else cry) and fight.cpp:2924, 2932 (Battle Cry cry, Howl terror in curse).
SKILLS = [
    (66, 30, 9), (71, 30, 23), (72, 30, 19), (76, 30, 55), (77, 30, 56), (82, 30, 58), (87, 30, 60), (91, 30, 61),
    (309, 30, 113), (310, 30, 114), (137, 71, 27),
]
BY_SKILL = {s[0]: s for s in SKILLS}
ATTRACT = 57


def states_table(e):
    text = e.mpq_file("data\\global\\excel\\States.txt").decode("latin-1").splitlines()
    head = text[0].split("\t")
    rows = []
    for line in text[1:]:
        f = line.split("\t")
        f += [""] * (len(head) - len(f))
        rows.append(dict(zip(head, f)))
    return rows


class Game:
    def __init__(self):
        e = self.e = emu_module.Emu()
        self.rows = states_table(e)
        assert len(self.rows) >= NSTATES, len(self.rows)
        self.curse_bit = [1 if r.get("curse") == "1" else 0 for r in self.rows[:NSTATES]]
        self.group = [int(r.get("group") or 0) for r in self.rows[:NSTATES]]
        self.game = e.alloc(0x200)
        e.w32(self.game + 0xA8, FRAME)
        tables = e.alloc(0x1000)
        self.nmon = 16
        self.mon = e.alloc(0x1A8 * self.nmon)
        self.mon2 = e.alloc(0x134 * self.nmon)
        self.strows = e.alloc(0x3C * NSTATES)
        e.w32(tables + 0xA78, self.mon)
        e.w32(tables + 0xA80, self.nmon)
        e.w32(tables + 0xA90, self.mon2)
        e.w32(tables + 0xA98, self.nmon)
        e.w32(tables + 0xBC, self.strows)
        e.w32(tables + 0xC4, NSTATES)
        e.w32(0x744304, tables)
        for i, g in enumerate(self.group):
            e.mu.mem_write(self.strows + 0x3C * i + 0x1E, (g & 0xFFFF).to_bytes(2, "little"))
        self.bit0 = e.r32(0x6CE268)          # mask for bit 0 of FUN_0063a420's table (MonStats +0xd gate)
        self.bit1 = e.r32(0x6CE26C)          # (MonStats2 +5 gate, States +0x10)
        assert self.bit0 == 1 and self.bit1 == 2, (self.bit0, self.bit1)
        self.unit = e.alloc(0x200)
        self.caster = e.alloc(0x200)
        e.w32(self.unit + 8, 77)
        e.w32(self.caster + 0xC, 5)
        self.setup_unit(1, 3, True)
        self.nodes = []                   # [node addr]
        self.info = {}                    # node addr -> dict(state, skill, level, end, flags)
        self.stat6d = 0
        self.log = []
        self.struct = e.alloc(0x40)
        self._hooks()

    def setup_unit(self, kind, cls, gate_ok):
        e = self.e
        e.w32(self.unit, kind)
        e.w32(self.unit + 4, cls)
        row = self.mon + 0x1A8 * cls
        e.mu.mem_write(row, b"\0" * 0x1A8)
        e.mu.mem_write(row + 0x18, (cls & 0xFFFF).to_bytes(2, "little"))       # MonStats2 index = the class
        m2 = self.mon2 + 0x134 * cls
        e.mu.mem_write(m2, b"\0" * 0x134)
        if gate_ok:
            e.mu.mem_write(m2 + 5, bytes([self.bit1]))

    def _hooks(self):
        e = self.e

        def new_node(h):                       # FUN_006251f0(unit id, flags, end, owner type, owner id)
            a = h.alloc(0x40)
            self.info[a] = dict(state=None, skill=None, level=None, end=h.arg(2), flags=h.arg(1))
            return a

        def attach(h):
            self.nodes.append(h.arg(1))
            return 0

        def remove(h):                         # FUN_006277e0(unit, node)
            if h.arg(1) in self.nodes:
                self.nodes.remove(h.arg(1))
            return 0

        def find_curse(h):                     # FUN_00625760(unit, 0x20): the first node whose flags carry 0x20
            for n in self.nodes:
                if self.info[n]["flags"] & 0x20:
                    return n
            return 0

        def find_state(h):                     # FUN_006256b0(unit, state)
            for n in self.nodes:
                if self.info[n]["state"] == h.arg(1):
                    return n
            return 0

        def has_state(h):
            st = h.arg(1)
            return 1 if any(self.info[n]["state"] == st for n in self.nodes) else 0

        def set_state(h):                      # FUN_00639db0(unit, state, on)
            self.log.append(("set", h.arg(1), h.arg(2)))
            return 0

        def set_field(key):
            def f(h):
                self.info[h.arg(0)][key] = h.arg(1)
                return 0
            return f

        def get_field(key):
            def f(h):
                return self.info[h.arg(0)][key] & 0xFFFFFFFF
            return f

        def stat(h):
            return (self.stat6d if h.arg(1) == 0x6D else 0) & 0xFFFFFFFF

        def is_curse(h):
            return self.curse_bit[h.arg(0)] * self.bit0 if 0 <= h.arg(0) < NSTATES else 0

        for addr, fn, n in (
            (0x554010, lambda h: self.game, 0), (0x625480, stat, 3), (0x63A420, is_curse, 1), (0x63A6B0, lambda h: 0, 1),
            (0x639DF0, has_state, 2), (0x639DB0, set_state, 3), (0x625760, find_curse, 2), (0x6256B0, find_state, 2),
            (0x6251F0, new_node, 5), (0x6252D0, set_field("state"), 2), (0x6260D0, set_field("skill"), 2),
            (0x6260F0, set_field("level"), 2), (0x626E10, attach, 3), (0x625310, set_field("end"), 2),
            (0x6252F0, get_field("state"), 1), (0x6260E0, get_field("skill"), 1), (0x626100, get_field("level"), 1),
            (0x6277E0, remove, 2), (0x626CD0, lambda h: 0, 1), (0x64C040, lambda h: 0, 1), (0x5417D0, lambda h: 0, 4),
            (0x627150, lambda h: 0, 4), (0x625CE0, lambda h: 0, 2),
        ):
            e.hook(addr, fn, n)

    def put(self, skill, level, length, state):
        """FUN_0056e970 on the unit; returns (accepted, node list as sorted tuples)."""
        e = self.e
        s = self.struct
        e.mu.mem_write(s, b"\0" * 0x40)
        e.w32(s, self.caster)
        e.w32(s + 4, self.unit)
        e.w32(s + 8, skill)
        e.w32(s + 0xC, level)
        e.w32(s + 0x10, length)
        e.w32(s + 0x14, 0xFFFFFFFF)
        e.w32(s + 0x1C, state)
        e.w32(s + 0x20, 0)
        r = e.call(0x56E970, ecx=s)
        return r != 0

    def snapshot(self):
        out = []
        for n in self.nodes:
            i = self.info[n]
            out.append((i["state"], i["skill"], i["level"], "perm" if i["end"] == 0 else i["end"] - FRAME))
        return sorted(out, key=lambda t: (t[0], t[1]))

LEN = {
    66: [200, 275, 350, 425, 500, 575, 650, 725, 800, 875, 950, 1025, 1100, 1175, 1250, 1325, 1400, 1475, 1550, 1625, 1700, 1775, 1850, 1925, 2000, 2075, 2150, 2225, 2300, 2375],
    71: [175, 225, 275, 325, 375, 425, 475, 525, 575, 625, 675, 725, 775, 825, 875, 925, 975, 1025, 1075, 1125, 1175, 1225, 1275, 1325, 1375, 1425, 1475, 1525, 1575, 1625],
    72: [350, 410, 470, 530, 590, 650, 710, 770, 830, 890, 950, 1010, 1070, 1130, 1190, 1250, 1310, 1370, 1430, 1490, 1550, 1610, 1670, 1730, 1790, 1850, 1910, 1970, 2030, 2090],
    76: [300, 360, 420, 480, 540, 600, 660, 720, 780, 840, 900, 960, 1020, 1080, 1140, 1200, 1260, 1320, 1380, 1440, 1500, 1560, 1620, 1680, 1740, 1800, 1860, 1920, 1980, 2040],
    77: [200, 225, 250, 275, 300, 325, 350, 375, 400, 425, 450, 475, 500, 525, 550, 575, 600, 625, 650, 675, 700, 725, 750, 775, 800, 825, 850, 875, 900, 925],
    82: [400, 460, 520, 580, 640, 700, 760, 820, 880, 940, 1000, 1060, 1120, 1180, 1240, 1300, 1360, 1420, 1480, 1540, 1600, 1660, 1720, 1780, 1840, 1900, 1960, 2020, 2080, 2140],
    87: [100, 115, 130, 145, 160, 175, 190, 205, 220, 235, 250, 265, 280, 295, 310, 325, 340, 355, 370, 385, 400, 415, 430, 445, 460, 475, 490, 505, 520, 535],
    91: [500, 550, 600, 650, 700, 750, 800, 850, 900, 950, 1000, 1050, 1100, 1150, 1200, 1250, 1300, 1350, 1400, 1450, 1500, 1550, 1600, 1650, 1700, 1750, 1800, 1850, 1900, 1950],
    309: [200, 275, 350, 425, 500, 575, 650, 725, 800, 875, 950, 1025, 1100, 1175, 1250, 1325, 1400, 1475, 1550, 1625, 1700, 1775, 1850, 1925, 2000, 2075, 2150, 2225, 2300, 2375],
    310: [200, 275, 350, 425, 500, 575, 650, 725, 800, 875, 950, 1025, 1100, 1175, 1250, 1325, 1400, 1475, 1550, 1625, 1700, 1775, 1850, 1925, 2000, 2075, 2150, 2225, 2300, 2375],
    137: [0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0],
}


def snap_text(g):
    s = g.snapshot()
    return "-" if not s else ",".join(f"{a}:{b}:{c}:{d}" for a, b, c, d in s)


def read_cases(path):
    for line in open(path):
        f = list(map(int, line.split()))
        if f:
            yield f[0], [tuple(f[2 + 3 * j: 5 + 3 * j]) for j in range(f[1])]


def make_cases(n, seed, focus=False):
    rng = random.Random(seed)
    ids = sorted(BY_SKILL)
    for i in range(n):
        seq, prev = [], None
        for _ in range(rng.choice((1, 2, 2, 3, 3, 4))):
            if prev and rng.random() < 0.35:       # the same skill again: a refresh, a lower or a higher level
                sid = prev[0]
                lvl = rng.choice((prev[1], prev[1], max(prev[1] - rng.randint(1, 5), 1), min(prev[1] + rng.randint(1, 5), 30)))
            else:
                sid, lvl = (137 if focus and rng.random() < 0.6 else rng.choice(ids)), rng.randint(1, 30)
            seq.append((sid, lvl, LEN[sid][lvl - 1]))
            prev = (sid, lvl)
        yield i, seq


def main():
    mode = sys.argv[1]
    if mode in ("gen", "focus"):
        for i, seq in make_cases(int(sys.argv[2]), int(sys.argv[3]), mode == "focus"):
            print(i, len(seq), *[v for t in seq for v in t])
    elif mode == "pairs":                     # the whole space of one put and of two puts in a row: 330 + 330 * 330 cases
        every = [(sid, lvl, LEN[sid][lvl - 1]) for sid in sorted(BY_SKILL) for lvl in range(1, 31)]
        cases = [[a] for a in every] + [[a, b] for a in every for b in every]
        for i, seq in enumerate(cases):
            print(i, len(seq), *[v for t in seq for v in t])
    elif mode == "inc":                       # the frozen cases of tests/state_length_cases.inc: N SEED, game.exe's answers
        g = Game()
        for i, seq in make_cases(int(sys.argv[2]), int(sys.argv[3]), True):
            g.nodes.clear(); g.info.clear(); g.stat6d = 0
            outs = []
            for sid, lvl, ln in seq:
                g.put(sid, lvl, ln, BY_SKILL[sid][2])
                outs.append(snap_text(g))
            print("    { { " + ", ".join("{ %d, %d, %d }" % t for t in seq) + " }, { " + ", ".join('"%s"' % o for o in outs) + " } },")
    elif mode == "game":
        g = Game()
        assert all(g.curse_bit[s[2]] for s in SKILLS), "every skill's state must carry the curse bit"
        for i, seq in read_cases(sys.argv[2]):
            g.nodes.clear(); g.info.clear(); g.stat6d = 0
            outs = []
            for sid, lvl, ln in seq:
                g.put(sid, lvl, ln, BY_SKILL[sid][2])
                outs.append(snap_text(g))
            print(i, len(seq), *[v for t in seq for v in t], "|", *outs)
    elif mode == "cmp":
        a = open(sys.argv[2]).read().splitlines()
        b = open(sys.argv[3]).read().splitlines()
        assert len(a) == len(b), (len(a), len(b))
        bad = [(x, y) for x, y in zip(a, b) if x != y]
        print(f"cases {len(a)}, differing {len(bad)}")
        for x, y in bad[:3]:
            print("  game:", x, "\n  d2d: ", y)
        sys.exit(1 if bad else 0)


main()
