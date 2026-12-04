#!/usr/bin/env python3
"""Encode one clipstap frame directory into an mp4 with a text strip (card clips).

usage: encode.py FRAMEDIR OUT.mp4 LABEL [--fps 10] [--maxfine 900]
Frames: the coarse ones (stride 100 ticks) are kept 5 before the first fine frame, then every fine frame (stride 5 ticks =
0.2 s virtual; at 10 fps the fight plays at 2x). The strip shows LABEL, the virtual fight time and the raw hero state.
Needs Pillow and ffmpeg (both on the worker host). Deletes nothing.
"""
import json, os, re, subprocess, sys, tempfile
from PIL import Image, ImageDraw, ImageFont

def main():
    a = sys.argv[1:]
    fps = 10
    maxfine = 900
    if "--fps" in a:
        i = a.index("--fps"); fps = int(a[i + 1]); del a[i:i + 2]
    if "--maxfine" in a:
        i = a.index("--maxfine"); maxfine = int(a[i + 1]); del a[i:i + 2]
    d, out, label = a
    rows = [json.loads(l) for l in open(os.path.join(d, "frames.jsonl"))]
    fine = [r for r in rows if r["fine"]]
    if fine:
        first = rows.index(fine[0])
        sel = rows[max(0, first - 5):first] + fine[:maxfine]
        t0 = fine[0]["tick"]
    else:
        sel, t0 = rows[-300:], rows[0]["tick"]
    font = ImageFont.truetype("/usr/share/fonts/TTF/DejaVuSansMono-Bold.ttf", 14)
    tmp = tempfile.mkdtemp(prefix="clip-", dir=os.environ.get("CLIP_TMP", "/tmp"))
    n = 0
    for r in sel:
        p = os.path.join(d, "f%06d.png" % r["f"])
        if not os.path.exists(p):
            continue
        im = Image.open(p).convert("RGB")
        w, h = im.size
        canvas = Image.new("RGB", (w, h + 44), (0, 0, 0))
        canvas.paste(im, (0, 0))
        dr = ImageDraw.Draw(canvas)
        t = (r["tick"] - t0) * 0.04
        st = " ".join(r["state"])[:110]
        mon = " ".join(r["mon"])[:110]
        dr.text((6, h + 3), "%s  CHEATED/IMPOSSIBLE setup  fight t=%+.1fs" % (label, t), font=font, fill=(255, 220, 120))
        dr.text((6, h + 22), (st or mon)[:100], font=font, fill=(200, 200, 200))
        n += 1
        canvas.save(os.path.join(tmp, "g%06d.png" % n))
    subprocess.run(["ffmpeg", "-nostdin", "-y", "-loglevel", "error", "-framerate", str(fps), "-i", os.path.join(tmp, "g%06d.png"),
                    "-pix_fmt", "yuv420p", "-vf", "scale=trunc(iw/2)*2:trunc(ih/2)*2", out], check=True)
    for f in os.listdir(tmp):
        os.remove(os.path.join(tmp, f))
    os.rmdir(tmp)
    print(out, n, "frames")

main()
