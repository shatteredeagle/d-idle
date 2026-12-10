#!/usr/bin/env python3
"""encode2.py: boss clip from clipstap frames with a highlight ring, a life graph and a slow-motion variant (card clips).

usage: encode2.py FRAMEDIR OUTBASE LABEL [--equip TEXT] [--lead 15] [--tail 25] [--scale 0.8]
Writes OUTBASE.mp4 (start LEAD frames before her first lost life, 5 fps = 1x), OUTBASE-slow.mp4 (same, the last 10 s before
the hero's or her death at half speed) and OUTBASE-full.mp4 (75 frames lead, normal speed). Her screen position is column 3,4 of
the monsters row; a row is valid inside 0..800 x 0..600 and within 120 px of the previous valid one (else interpolated from
the neighbours); with no valid position an edge arrow says she is off screen. The strip keeps the CHEATED/IMPOSSIBLE label.
Needs Pillow and ffmpeg. Deletes only its temp frames.
"""
import json, math, os, re, subprocess, sys, tempfile
from PIL import Image, ImageDraw, ImageFont

W, H = 800, 600
FONT = "/usr/share/fonts/TTF/DejaVuSansMono-Bold.ttf"

def load(d):
    out = []
    for l in open(os.path.join(d, "frames.jsonl")):
        r = json.loads(l)
        s = " ".join(r["state"] or [])
        m = re.search(r"\blife=(\d+)/(\d+) mana=(\d+)/(\d+)", s)
        life, mx = (int(m.group(1)), int(m.group(2))) if m else (None, None)
        bh = bm = bx = by = None
        f = (r["mon"] or [""])[0].split("\t")
        if len(f) > 5 and "/" in f[5]:
            bh, bm = map(int, f[5].split("/"))
            try:
                bx, by = float(f[3]), float(f[4])
            except ValueError:
                pass
        out.append(dict(f=r["f"], tick=r["tick"], life=life, maxlife=mx, bh=bh, bm=bm, x=bx, y=by))
    return out

def positions(R):
    """valid screen positions, interpolated over gaps; None where she was never validly seen"""
    ok = [None] * len(R)
    last = None
    for i, r in enumerate(R):
        x, y = r["x"], r["y"]
        if x is None or not (0 <= x < W and 0 <= y < H):
            continue
        if last is not None and math.hypot(x - R[last]["x"], y - R[last]["y"]) > 120 and i - last < 15:
            continue
        ok[i] = (x, y)
        last = i
    out = list(ok)
    idx = [i for i, p in enumerate(ok) if p]
    for a, b in zip(idx, idx[1:]):
        if b - a > 1 and b - a <= 15:
            for i in range(a + 1, b):
                t = (i - a) / (b - a)
                out[i] = (ok[a][0] + t * (ok[b][0] - ok[a][0]), ok[a][1] + t * (ok[b][1] - ok[a][1]))
    return out, ok

def graph(w, h, W_, i, font):
    g = Image.new("RGB", (w, h), (15, 15, 15))
    d = ImageDraw.Draw(g)
    n = len(W_)
    def pt(k, v):
        return (4 + (w - 8) * k / max(1, n - 1), h - 4 - (h - 8) * max(0, min(1, v)))
    hero = [(pt(k, r["life"] / r["maxlife"])) for k, r in enumerate(W_) if r["life"] is not None and r["maxlife"]]
    boss = [(pt(k, r["bh"] / r["bm"])) for k, r in enumerate(W_) if r["bh"] is not None and r["bm"]]
    if len(boss) > 1: d.line(boss, fill=(230, 70, 70), width=2)
    if len(hero) > 1: d.line(hero, fill=(80, 220, 90), width=2)
    cx = 4 + (w - 8) * i / max(1, n - 1)
    d.line([(cx, 0), (cx, h)], fill=(255, 255, 255), width=1)
    d.text((6, 1), "hero life %", font=font, fill=(80, 220, 90))
    d.text((w - 150, 1), "Andariel life %", font=font, fill=(230, 70, 70))
    return g

def stat_mean(im):
    from PIL import ImageStat
    return ImageStat.Stat(im.convert("L").crop((100, 300, 380, 420))).mean[0]

def panel_drawn(im, ref):
    """the stat panel drawn over the left half (the screenshot shows it while the state line says closed): its stat block area
    has the same mean brightness as frame 1 of the cell (ref)"""
    return ref is not None and abs(stat_mean(im) - ref) < 0.5

def frames(d, R, P, ok, sel, label, t0, outdir, scale, equip=""):
    p1 = os.path.join(d, "f%06d.png" % R[0]["f"])
    ref = stat_mean(Image.open(p1)) if os.path.exists(p1) else None
    font = ImageFont.truetype(FONT, 14)
    small = ImageFont.truetype(FONT, 11)
    Wn = [R[i] for i in sel]
    paths = []
    for n, i in enumerate(sel):
        r = R[i]
        p = os.path.join(d, "f%06d.png" % r["f"])
        if not os.path.exists(p):
            continue
        im = Image.open(p).convert("RGB")
        stale = panel_drawn(im, ref)
        dr = ImageDraw.Draw(im)
        pos = None if stale else P[i]  # a stale picture (panel drawn, state says closed) does not match the state coordinates
        gone = r["bh"] == 0
        if pos and not gone:
            x, y = pos[0], max(20, pos[1] - 45)
            col = (255, 40, 40) if ok[i] else (255, 160, 40)
            for rad, wd in ((60, 4), (66, 2)):
                dr.ellipse([x - rad, y - rad, x + rad, y + rad], outline=col, width=wd)
            dr.polygon([(x, y - 70), (x - 12, y - 92), (x + 12, y - 92)], fill=col)
            dr.text((x - 50, y - 112), "ANDARIEL" + ("" if ok[i] else " (est.)"), font=font, fill=col)
        elif stale:
            dr.rectangle([0, 0, W, 26], fill=(90, 60, 0))
            dr.text((8, 5), "picture lags the state (panel still drawn): ring off", font=font, fill=(255, 255, 255))
        elif r["bh"] is not None and not gone:
            dr.rectangle([0, 0, W, 26], fill=(120, 0, 0))
            dr.text((8, 5), "BOSS HERE: off screen / behind pillar", font=font, fill=(255, 255, 255))
            dr.polygon([(W // 2, 28), (W // 2 - 14, 46), (W // 2 + 14, 46)], fill=(255, 40, 40))
        c = Image.new("RGB", (W, H + 62 + 56), (0, 0, 0))
        c.paste(im, (0, 0))
        cd = ImageDraw.Draw(c)
        t = (r["tick"] - t0) * 0.04
        hp = "%s/%s" % (r["life"], r["maxlife"])
        bp = "%s/%s" % (r["bh"], r["bm"]) if r["bh"] is not None else "-"
        cd.text((6, H + 3), "%s  CHEATED/IMPOSSIBLE setup  t=%+.1fs" % (label, t), font=font, fill=(255, 220, 120))
        pn = "   [character panel open in picture]" if stale else ""
        cd.text((6, H + 22), "hero life %s   Andariel life %s%s" % (hp, bp, pn), font=font, fill=(200, 200, 200))
        if equip:
            cd.text((6, H + 41), "equipment (bot log, slot:item/id): " + equip, font=small, fill=(150, 200, 255))
        c.paste(graph(W, 56, Wn, n, small), (0, H + 62))
        sw, sh = int(W * scale) // 2 * 2, int((H + 118) * scale) // 2 * 2
        c = c.resize((sw, sh), Image.LANCZOS)
        fp = os.path.join(outdir, "g%06d.png" % (len(paths) + 1))
        c.save(fp)
        paths.append(fp)
    return paths

def enc(paths, out, fps, crf=30):
    subprocess.run(["ffmpeg", "-nostdin", "-y", "-loglevel", "error", "-framerate", str(fps), "-i",
                    os.path.join(os.path.dirname(paths[0]), "g%06d.png"), "-c:v", "libx264", "-crf", str(crf),
                    "-preset", "medium", "-pix_fmt", "yuv420p", out], check=True)

def main():
    a = sys.argv[1:]
    opt = {"--lead": 15, "--tail": 25, "--scale": 0.8}
    equip = ""
    if "--equip" in a:
        i = a.index("--equip"); equip = a[i + 1]; del a[i:i + 2]
    for k in list(opt):
        if k in a:
            i = a.index(k); opt[k] = float(a[i + 1]); del a[i:i + 2]
    d, base, label = a
    R = load(d)
    P, ok = positions(R)
    mx = next((r["bm"] for r in R if r["bm"]), None)
    start = next((i for i, r in enumerate(R) if r["bh"] is not None and mx and r["bh"] < mx), None)
    if start is None:
        sys.exit("no fight in " + d)
    end = len(R) - 1
    for i in range(start, len(R)):
        if R[i]["life"] == 0 or R[i]["bh"] in (0, None):
            end = i
            break
    t0 = R[start]["tick"]
    tmp = tempfile.mkdtemp(prefix="clip2-", dir=os.environ.get("CLIP_TMP", "/tmp"))
    def run(lead, out, slow):
        sel = list(range(max(0, start - lead), min(len(R), end + int(opt["--tail"]) + 1)))
        ps = frames(d, R, P, ok, sel, label, t0, tmp, opt["--scale"], equip)
        if slow:  # last 50 frames up to the end event at half speed: each shown twice
            cut = max(0, len(ps) - int(opt["--tail"]) - 50)
            ps2 = []
            for k, p in enumerate(ps):
                ps2.append(p)
                if cut <= k <= len(ps) - int(opt["--tail"]): ps2.append(p)
            d2 = tempfile.mkdtemp(prefix="seq-", dir=tmp)
            for k, p in enumerate(ps2):
                os.symlink(p, os.path.join(d2, "g%06d.png" % (k + 1)))
            enc([os.path.join(d2, "g000001.png")], out, 5)
        else:
            enc(ps, out, 5)
        print(out, os.path.getsize(out))
        for f in os.listdir(tmp):
            fp = os.path.join(tmp, f)
            if os.path.isfile(fp) or os.path.islink(fp): os.remove(fp)
            else:
                for g in os.listdir(fp): os.remove(os.path.join(fp, g))
                os.rmdir(fp)
    run(int(opt["--lead"]), base + ".mp4", False)
    run(int(opt["--lead"]), base + "-slow.mp4", True)
    run(75, base + "-full.mp4", False)
    os.rmdir(tmp)

main()
