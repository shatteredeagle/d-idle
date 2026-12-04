#!/usr/bin/env python3
"""Encode one clipstap frame directory into an mp4 with a text strip (card clips).

usage: encode.py FRAMEDIR OUT.mp4 LABEL [--fps 10] [--lead 75]
Window: LEAD frames before the boss first loses life up to 35 frames after the hero or the boss reaches 0 life (stride 5 ticks =
0.2 s virtual; at 10 fps it plays at 2x). The strip shows LABEL, the virtual fight time and the raw hero state.
Needs Pillow and ffmpeg (both on the worker host). Deletes nothing.
"""
import json, os, re, subprocess, sys, tempfile
from PIL import Image, ImageDraw, ImageFont

def main():
    a = sys.argv[1:]
    fps = 10
    lead, tail = 75, 35
    if "--fps" in a:
        i = a.index("--fps"); fps = int(a[i + 1]); del a[i:i + 2]
    if "--lead" in a:
        i = a.index("--lead"); lead = int(a[i + 1]); del a[i:i + 2]
    d, out, label = a
    rows = [json.loads(l) for l in open(os.path.join(d, "frames.jsonl"))]
    def life(r):
        m = re.search(r"\blife=(\d+)/", " ".join(r["state"] or []))
        return int(m.group(1)) if m else None
    def bhp(r):
        f = (r["mon"] or [""])[0].split("\t")
        return int(f[5].split("/")[0]) if len(f) > 5 and "/" in f[5] else None
    mx = None
    start = None
    for i, r in enumerate(rows):
        b = bhp(r)
        if b is not None and mx is None:
            mx = int(((r["mon"] or [""])[0].split("\t"))[5].split("/")[1])
        if b is not None and mx and b < mx and start is None:
            start = i
    if start is None:
        sel, t0 = rows[-300:], rows[0]["tick"]
    else:
        end = len(rows) - 1
        for i in range(start, len(rows)):
            if life(rows[i]) == 0 or bhp(rows[i]) in (0, None):
                end = i
                break
        sel = rows[max(0, start - lead):min(len(rows), end + tail + 1)]
        t0 = rows[start]["tick"]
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
        raw = " ".join(r["state"] or [])
        m = re.search(r"\blife=(\d+)/(\d+) mana=(\d+)/(\d+)", raw)
        st = "hero life %s/%s mana %s/%s" % m.groups() if m else ""
        bm = (r["mon"] or [""])[0].split("\t")
        mon = "boss life %s" % bm[5] if len(bm) > 5 else ""
        st = (st + "   " + mon).strip()
        dr.text((6, h + 3), "%s  CHEATED/IMPOSSIBLE setup  fight t=%+.1fs" % (label, t), font=font, fill=(255, 220, 120))
        dr.text((6, h + 22), st[:100], font=font, fill=(200, 200, 200))
        n += 1
        canvas.save(os.path.join(tmp, "g%06d.png" % n))
    subprocess.run(["ffmpeg", "-nostdin", "-y", "-loglevel", "error", "-framerate", str(fps), "-i", os.path.join(tmp, "g%06d.png"),
                    "-pix_fmt", "yuv420p", "-vf", "scale=trunc(iw/2)*2:trunc(ih/2)*2", out], check=True)
    for f in os.listdir(tmp):
        os.remove(os.path.join(tmp, f))
    os.rmdir(tmp)
    print(out, n, "frames")

main()
