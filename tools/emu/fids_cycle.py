"""fidstatic S1: Andariel's action cycle in ticks (25 a second) from the tables (D) and the rules read in game.exe 1.14d (V read):
FUN_005539b0 files an animation's event on tick F + frame index and its end on F + frames (at 256 per tick), FUN_005a73e0 files the next
think aidel ticks after the end. usage: fids_cycle.py MONSTATS.txt MONSEQ.txt ANIMDATA.d2  (mpq-table.sh / d9_animdata.sh output)."""
import csv, struct, sys

def table(path):
    rows = list(csv.reader(open(path, encoding="latin-1"), delimiter="\t"))
    return rows[0], rows[1:]

def anim(path):
    b = open(path, "rb").read(); o = 0; out = {}
    for _ in range(256):
        n = struct.unpack_from("<I", b, o)[0]; o += 4
        for _ in range(n):
            name = b[o:o+8].split(b"\0")[0].decode(); frames, speed = struct.unpack_from("<II", b, o+8)
            fl = b[o+16:o+160]; out[name] = (frames, speed, [i for i in range(min(frames, 144)) if fl[i]]); o += 160
    return out

h, rows = table(sys.argv[1]); andy = next(r for r in rows if r[0] == "andariel")
col = lambda n: andy[h.index(n)]
ad = anim(sys.argv[3])
a1 = ad["ANA1HTH"]; sc = ad["ANSCHTH"]
seq = [r for r in table(sys.argv[2])[1] if r[0] == "seq_andarielspray"]
print("A1 frames", a1[0], "speed", a1[1], "event frames", a1[2], "| SC frames", sc[0], "speed", sc[1], "event frames", sc[2], "| MonSeq rows", len(seq),
      "event-2 rows", [i for i, r in enumerate(seq) if r[4] == "2"])
for diff, suffix in (("Normal", ""), ("Nightmare", "(N)"), ("Hell", "(H)")):
    aidel = int(col("aidel" + suffix))
    end_a1 = a1[0] * 256 // a1[1]; end_sc = len(seq) * 256 // 256
    print(f"{diff:9s} aidel {aidel:2d}: A1 / bolt action tick +{a1[2][0]}, end +{end_a1}, next think +{end_a1 + aidel} ({(end_a1 + aidel) / 25:.2f} s); "
          f"spray events +{seq and [i for i, r in enumerate(seq) if r[4] == '2'][0]}..+{[i for i, r in enumerate(seq) if r[4] == '2'][-1]}, end +{end_sc}, next think +{end_sc + aidel} ({(end_sc + aidel) / 25:.2f} s)")
    p = [int(col(f"aip{k}{suffix}")) for k in (1, 2, 3, 4)]
    print(f"          aip1..4 {p}: in melee spray {p[0]} percent, A1 {100 - p[0]}; away: stand5 {p[1]}, cast {(100 - p[1]) * p[2] // 100} (spray {(100 - p[1]) * p[2] * p[3] // 10000}, bolt {(100 - p[1]) * p[2] * (100 - p[3]) // 10000}), walk {100 - p[1] - (100 - p[1]) * p[2] // 100} (percent, 1 d.p. rounded down)")
