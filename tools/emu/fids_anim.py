"""fidstatic: print AnimData.d2 rows (frames, speed, event frames) for COF names. usage: fids_anim.py animdata.d2 NAME..."""
import struct, sys
b = open(sys.argv[1], "rb").read()
want = {n.upper() for n in sys.argv[2:]}
o = 0
for _ in range(256):
    n = struct.unpack_from("<I", b, o)[0]; o += 4
    for _ in range(n):
        name = b[o:o+8].split(b"\0")[0].decode()
        frames, speed = struct.unpack_from("<II", b, o+8)
        fl = b[o+16:o+160]
        if name.upper() in want or any(name.upper().startswith(w) for w in want):
            ev = {i: fl[i] for i in range(min(frames, 144)) if fl[i]}
            print(f"{name:10s} frames={frames:3d} speed={speed:4d} events={ev}")
        o += 160
