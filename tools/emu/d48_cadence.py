#!/usr/bin/env python3
"""decomp48: the attack cadence of Act 1 monster classes, game.exe's own code against d2d's rule (a port, line for line).

Run on the worker host at nice 19 through ms_run.sh (upstream's emulator, game.exe 1.14d from the MPQ folder):

    tools/emu/ms_run.sh d48_cadence.py run [STEPS] > d48.tsv     # one line a case, `#` lines are the legend
    tools/emu/ms_run.sh d48_cadence.py sum d48.tsv               # counts per family and verdict

Per (class, mode, stat grid) case, game.exe side (V run):
  1. the rate word FUN_00623f50 stores at unit +0x4c, from upstream's mode_rates rig (the class's own MonStats row, the
     mode record, the skill's UseAttackRate; stats 0x43 velocitypercent, 93 IAS, 0x44 attackrate, 0x45 other_animrate,
     99 FHR, FCR through FUN_00621740 as the rig hooks them);
  2. FUN_005539b0 on the REAL AnimData record of the class's mode (COF name = MonStats2 code + mode + BaseW), at that
     rate: every type-0 event (a marker byte 1..4 of the record) and the type-1 mode end, as ticks after the mode start.
d2d side (a Python port of the head's code, the C++ line given at each function; the head is the fork's `didle/line-ci-nosndio`
cbd04ef7b read only; no C++ was built):
  - action tick: `action_due_ms` (ai.cpp:437-440): rules::frame_tick(first nonzero marker frame, 0, max(rate, 1)) x 40 ms;
  - mode end: set_mode's `mode_until` (ai.cpp:346-348) = length_ms x 100 / (100 + anim_rate_pct) in ms, the monster's mode
    ends at the first 40 ms tick with now >= mode_until (ai.cpp:1973), and `mode_end_event` (ai.cpp:351-352) = frame +
    floor(that ms / 40) + 1 (the end event frame d2d files for the think).
d2d's own rate (rules::monster_mode_rate) is taken as game's rate: it is proven equal over 100,000 cases (mode_rates.py, S).
"""
import re
import struct
import sys

M_NAMES = ["DT", "NU", "WL", "GH", "A1", "A2", "BL", "SC", "S1", "S2", "S3", "S4", "DD", "KB", "SQ", "RN"]
MODES = ["A1", "A2", "SC", "S1", "SQ", "GH"]
ACT1 = re.compile(r"^(fallen[1-4]|fallenshaman[1-4]|zombie[1-3]|brute[1-3]|foulcrow[1-2]|corruptrogue[1-4]|skeleton[1-3]"
                  r"|sk_archer[1-3]|wraith[1-2]|arach\w*|cr_archer[1-4]|cr_lancer[1-3]|quillrat[1-4]|bighead[1-4]|goatman[1-5]"
                  r"|fetish[1-5]|skmage_\w+[1-4]|vampire[1-5]|vulture[1-5]|bloodraven|gargoyletrap|crownest[1-2])$")
# stat grid: (vel, ias, attackrate(68), other_animrate(69), fhr, fcr) ; Normal default first
GRID = [(75, 0, 100, 100, 0, 0), (75, 30, 100, 100, 0, 0), (75, 60, 100, 100, 0, 0), (75, 0, 130, 100, 0, 0), (75, 0, 100, 60, 0, 0),
        (75, 0, 100, 130, 0, 0), (75, 0, 100, 100, 40, 30), (100, 0, 100, 100, 0, 0), (50, 0, 100, 100, 0, 0),
        (25, 0, 50, 50, 0, 0), (50, 0, 75, 75, 0, 0), (25, 0, 20, 20, 0, 0)]   # last three: chill -50 / -25 / -80 (velocity, attackrate, other_animrate)


def eff(v, cap=120):                      # rules::effective_speed (combat.cpp), FUN_00621740
    return cap * v // (cap + v) if v > 0 else v


def tables():
    from emu import mpq_cache
    c = mpq_cache()

    def tab(name):
        lines = c.read(f"data\\global\\excel\\{name}.txt").decode("latin1").split("\r\n")
        head = lines[0].split("\t")
        return [dict(zip(head, ln.split("\t"))) for ln in lines[1:] if ln]
    blob = c.read("data\\global\\animdata.d2")
    recs, o = {}, 0
    while o + 4 <= len(blob):
        n = struct.unpack_from("<I", blob, o)[0]
        o += 4
        for _ in range(n):
            recs[blob[o:o + 8].split(b"\0")[0].decode().upper()] = blob[o:o + 160]
            o += 160
    return tab("monstats"), tab("monstats2"), tab("skills"), recs


def classes(ms, ms2):
    by2 = {r["Id"]: r for r in ms2}
    out = []
    for cls, r in enumerate(ms):
        if ACT1.match(r["Id"]) and r["Id"] in by2 and r.get("Code"):
            out.append((cls, r, by2[r["Id"]]))
    return out


def d2d_pct(mode, rate, speed, use_attack_rate, low_class, npc, ias, attack_pct, fcr, anim_pct):
    """anim_rate_pct (ai.cpp:413-420, ai.hpp:106-111): % over the AnimData speed d2d divides the length by."""
    mi = M_NAMES.index(mode)
    skill_mode = 8 <= mi <= 11
    own = mi in (0, 2, 6, 12, 13, 15) or (skill_mode and low_class and not npc)       # own_rate_mode, ai.cpp:402-408
    if mode != "GH" and own:
        return (max(rate, 1) * 100 + speed - 1) // speed - 100
    if mode in ("A1", "A2") or (use_attack_rate and (skill_mode or mode == "SQ")):
        return min(max(100 + attack_pct + eff(ias), 15), 175) - 100
    if mode == "SC":
        return min(100 + eff(fcr), 175) - 100
    return min(max(100 + anim_pct, 15), 175) - 100


def run(steps):
    import mode_rates
    from emu import RET_MAGIC
    from unicorn.x86_const import UC_X86_REG_EIP
    ms, ms2, skills, recs = tables()
    skill_row = {r["skill"]: r for r in skills}
    rig = mode_rates.Rig()
    m = rig.e
    extra = {}

    def stat(e):                       # the rig's getter plus FCR (stat 105), which the rig does not carry
        return extra.get(e.arg(1), 0) & 0xffffffff if e.arg(0) == rig.unit and e.arg(1) in extra else rig.stat(e)
    m.hook(0x625480, stat, 3)
    m.hook(0x625500, stat, 3)
    game, wheel = m.alloc(0x2000), m.alloc(0x1000)
    m.w32(game + 0xb8, wheel)
    events = []
    m.hook(0x623b10, lambda e: 0, 1)
    m.hook(0x5417d0, lambda e: events.append(tuple(e.arg(i) for i in range(4))) or 0, 4)
    print("# class id mode cof frames speed markers | grid(vel ias a68 a69 fhr fcr) | rate g_actions g_end | d2d_action d2d_end_tick d2d_end_event | verdict")
    for cls, r, r2 in classes(ms, ms2):
        for mode in MODES:
            if r2.get("m" + mode) != "1" and mode != "GH":
                continue
            cof = (r["Code"] + mode + r2["BaseW"]).upper()
            rec = recs.get(cof)
            if rec is None:
                print(f"# {cls} {r['Id']} {mode} {cof}: no AnimData record")
                continue
            frames, speed = struct.unpack_from("<II", rec, 8)
            marks = [(i, v) for i, v in enumerate(rec[16:160]) if v]
            skill, use_rate = 0, False
            for k in range(1, 9):
                if r.get(f"Skill{k}") and r.get(f"Sk{k}mode") == mode:
                    s = skill_row.get(r[f"Skill{k}"])
                    if s:
                        skill, use_rate = int(s["Id"]), s.get("UseAttackRate") == "1"
                    break
            low, npc = cls < 0x19a, r.get("npc", "0") == "1"
            for g in GRID[:steps]:
                vel, ias, a68, a69, fhr, fcr = g
                extra.clear()
                extra[105] = fcr
                rate = int(rig.run(cls, M_NAMES.index(mode), skill, speed, vel, 0, fhr, 0, 0, ias, a68, a69))
                unit = m.alloc(0x200)
                m.w32(unit, 1)
                m.w32(unit + 4, cls)
                m.w32(unit + 0x10, M_NAMES.index(mode))
                m.w32(unit + 0x30, 0)
                m.w32(unit + 0x44, 0)
                m.w32(unit + 0x48, frames << 8)
                m.mu.mem_write(unit + 0x4c, struct.pack("<h", rate))
                m.w32(unit + 0x50, m.put(rec))
                m.w32(game + 0xa8, 1000)
                events.clear()
                m.call(0x5539b0, ecx=game, edx=unit, limit=100000)
                assert m.mu.reg_read(UC_X86_REG_EIP) == RET_MAGIC
                acts = [e[1] - 1000 for e in events if e[0] == 0]
                ends = [e[1] - 1000 for e in events if e[0] == 1]
                g_end = ends[0] if ends else -1
                # d2d port
                if marks:
                    d_act = max(1, (256 * marks[0][0] + max(rate, 1) - 1) // max(rate, 1))
                else:
                    d_act = -1                                           # a mode with no marker: d2d strikes halfway
                if mode == "GH":
                    rt = max(speed * (50 + eff(fhr)) // 100, 0)          # get_hit_rate / get_hit_ticks (combat.cpp:533)
                    d_end = d_end_ev = 1 if rt <= 0 else max((frames * 256 - 1) // rt, 1) + 1
                else:
                    pct = d2d_pct(mode, rate, speed, use_rate, low, npc, ias, a68 - 100, fcr, a69 - 100)
                    mspf = 40 * 256 // max(speed, 1)
                    ms_total = mspf * max(frames, 1) * 100 // (100 + pct)
                    d_end = (ms_total + 39) // 40                         # the first tick with now >= mode_until
                    d_end_ev = ms_total // 40 + 1                         # mode_end_event
                bad = []
                if marks and (not acts or acts[0] != d_act):
                    bad.append("action")
                if len(acts) != (1 if marks else 0):
                    bad.append(f"n_actions={len(acts)}")
                if d_end != g_end:
                    bad.append(f"end(tick)")
                note = "" if d_end_ev == g_end else " [mode_end_event differs]"
                print(cls, r["Id"], mode, cof, frames, speed, ",".join(f"{i}:{v}" for i, v in marks), "|", *g, "|", rate,
                      ",".join(map(str, acts)) or "-", g_end, "|", d_act, d_end, d_end_ev, "|", ("ok" if not bad else "DIFF " + "+".join(bad)) + note)


def summarize(path):
    from collections import Counter
    c, by = Counter(), {}
    for line in open(path):
        if line.startswith("#") or "|" not in line:
            continue
        f = line.split("|")
        v = f[-1].strip().split(" [")[0]
        name = line.split()[1] + " " + line.split()[2]
        c["ok" if v == "ok" else v] += 1
        by.setdefault(name, Counter())["ok" if v == "ok" else "diff"] += 1
    for k, v in sorted(c.items()):
        print(v, k)
    for k, v in sorted(by.items()):
        if v["diff"]:
            print(k, dict(v))


def table(path):
    """Per class at the Normal default stats: the game's mode length and action tick, aidel, and the cycle in ms."""
    ms, _, _, _ = tables()
    aidel = {r["Id"]: int(r["aidel"] or 0) for r in ms}
    print("class mode cof frames speed | action_tick end_tick | aidel(N) | cycle_ticks (end + aidel, 0 -> 15) cycle_ms | vs bot 700 / 1500 ms")
    for line in open(path):
        if line.startswith("#") or "|" not in line:
            continue
        f = line.split("|")
        head, grid, res = f[0].split(), f[1].split(), f[2].split()
        if grid != ["75", "0", "100", "100", "0", "0"] or head[2] not in ("A1", "A2", "SC", "S1"):
            continue
        acts, end = res[1], int(res[2])
        a = aidel[head[1]] or 15
        print(head[1], head[2], head[3], head[4], head[5], "|", acts, end, "|", aidel[head[1]], "|", end + a, (end + a) * 40)


if __name__ == "__main__":
    if len(sys.argv) >= 2 and sys.argv[1] == "run":
        run(int(sys.argv[2]) if len(sys.argv) > 2 else len(GRID))
    elif len(sys.argv) == 3 and sys.argv[1] == "table":
        table(sys.argv[2])
    elif len(sys.argv) == 3 and sys.argv[1] == "sum":
        summarize(sys.argv[2])
    else:
        sys.exit(__doc__)
