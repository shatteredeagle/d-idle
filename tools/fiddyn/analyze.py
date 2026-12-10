#!/usr/bin/env python3
"""Judge of the dynamic Andariel fidelity experiment (card fiddyn). Stdlib only.

  python3 -I tools/fiddyn/analyze.py --game DIR --d2d DIR [--criteria data/seeds/heldout.json] [--json OUT] [--md OUT]

DIR holds one JSONL per window written by cmd/fiddyn (header, samples, actions, footer). The criteria are the
pre-registered ones in data/seeds/heldout.json under `fidelity_dynamic`; the hand never decides a verdict.
A window is VOID (counted, never silently dropped) when its footer says so, the footer is missing, or the mean
frame rate of a game.exe window fell below criteria.min_fps.
"""
import argparse
import bisect
import json
import math
import os
import random
import sys

ATTACK = ("A1", "A2", "SC", "S1", "S2", "S3", "S4")
# game.exe reports her spray as mode 14 (SQ, sequence) where d2d prints SC; seen in the first valid game.exe window (g3, 2026-12-05)
ALIAS = {"SQ": "SC"}


def load_window(path):
    h = f = None
    samples, actions = [], []
    with open(path) as fh:
        for line in fh:
            line = line.strip()
            if not line:
                continue
            try:
                r = json.loads(line)
            except ValueError:
                continue
            k = r.get("k")
            if k == "h":
                h = r
            elif k == "e":
                f = r
            elif k == "a":
                actions.append(r)
            elif k == "s":
                samples.append(r)
    return {"path": path, "header": h or {}, "footer": f, "samples": samples, "actions": actions}


def void_reason(w, crit, engine):
    f = w["footer"]
    if f is None:
        return "no footer (run cut)"
    if f.get("void"):
        return f.get("void_reason") or "void"
    if engine == "game" and f.get("fps", 0) < crit.get("min_fps", 24):
        return "mean %.1f fps below %s" % (f.get("fps", 0), crit.get("min_fps", 24))
    if not w["samples"]:
        return "no samples"
    return ""


def dedupe(samples):
    """One sample per frame (the last), frames made relative to the first."""
    out, last = [], None
    for s in samples:
        if s.get("f", -1) < 0:
            continue
        if last is not None and s["f"] == last["f"]:
            out[-1] = s
        else:
            out.append(s)
        last = s
    if out:
        f0 = out[0]["f"]
        for s in out:
            s["rf"] = s["f"] - f0
    return out


def derive(w, crit):
    ss = dedupe(w["samples"])
    d = {"cad": {}, "hits": [], "hit_src": [], "rates": {}, "missiles": {}, "clean": (w["footer"] or {}).get("near_max", 0) == 0}
    warm = crit.get("warmup_frames", 0)  # the first frames differ by construction (game.exe: she wakes while the hero walks in)
    # --- her mode entries
    entries, prev = [], None
    for s in ss:
        a = s.get("a")
        if not a:
            continue
        m = ALIAS.get(a.get("md"), a.get("md"))
        if m != prev:
            if s["rf"] >= warm:
                entries.append((s["rf"], m))
            prev = m
    att = [(f, m) for f, m in entries if m in ATTACK]
    gaps = [b[0] - a[0] for a, b in zip(att, att[1:])]
    d["cad"]["attack_gap"] = gaps
    last_by_mode = {}
    for f, m in att:
        if m in last_by_mode:
            d["cad"].setdefault("gap_" + m, []).append(f - last_by_mode[m])
        last_by_mode[m] = f
    for i, (f, m) in enumerate(entries):
        if m in ATTACK and i + 1 < len(entries):
            d["cad"].setdefault("dur_" + m, []).append(entries[i + 1][0] - f)
    # --- hits and the non-hit loss
    hit_min, pois_max = crit["hit_min_life"], crit["poison_max_per_frame"]
    acts = sorted(a["f"] - (ss[0]["f"] if ss else 0) for a in w["actions"] if not a.get("err"))
    a1 = acts[0] if len(acts) > 0 else None
    a2 = acts[1] if len(acts) > 1 else None
    if not d["clean"]:
        ss_hits = []
    seg_loss = {"A": 0.0, "B": 0.0, "C": 0.0}
    seg_fr = {"A": 0, "B": 0, "C": 0}
    att_f = [f for f, m in att]
    for p, c in zip(ss if d["clean"] else [], (ss[1:] if d["clean"] else [])):
        if c["rf"] < warm:
            continue
        k = c["rf"] - p["rf"]
        drop = (p["hl"] - c["hl"]) / 256.0
        if drop > hit_min + k * pois_max:
            d["hits"].append(drop)
            i = bisect.bisect_right(att_f, c["rf"]) - 1
            src = ""
            if i >= 0 and c["rf"] - att[i][0] <= crit["hit_attrib_frames"]:
                src = att[i][1]
            d["hit_src"].append(src)
            continue
        seg = "A" if (a1 is None or c["rf"] < a1) else ("B" if (a2 is None or c["rf"] < a2) else "C")
        seg_loss[seg] += drop  # net, a gain from a potion counts negative
        seg_fr[seg] += k
    for s in "ABC":
        if seg_fr[s] >= crit["min_segment_frames"]:
            d["rates"][s] = seg_loss[s] / (seg_fr[s] / 25.0)
    # --- missiles owned by her. game.exe has unit ids; d2d's listing index is not stable between frames, so d2d tracks are
    # made by matching each class frame to frame by distance (a launch is a track that starts; engine from the header).
    andy = {s["a"]["id"] for s in ss if s.get("a")}
    d["names"] = {m["c"]: m["n"] for s in ss for m in (s.get("ms") or []) if m.get("n")}  # class -> name over the whole window, warm-up included
    engine = w["header"].get("engine", "game")
    tracks = {}  # key -> dict(first, class, name, last=(x, y, hx, hy))
    prev = []    # d2d: [(key, class, x, y)] of the previous frame
    nxt = 0
    for s in ss:
        cur = [m for m in (s.get("ms") or []) if m.get("ot") == 1 and m.get("o") in andy]
        if engine == "game":
            for m in cur:
                t = tracks.setdefault(m["id"], {"first": s["rf"], "class": m["c"], "name": m.get("n", "")})
                t["last"] = (m["x"], m["y"], s["hx"], s["hy"])
            continue
        pairs = sorted(((math.hypot(m["x"] - p[2], m["y"] - p[3]), i, j) for i, m in enumerate(cur) for j, p in enumerate(prev) if m["c"] == p[1]), key=lambda z: z[0])
        used_c, used_p, keys = set(), set(), {}
        for dist, i, j in pairs:
            if dist <= crit["missile_match_subtiles"] and i not in used_c and j not in used_p:
                used_c.add(i)
                used_p.add(j)
                keys[i] = prev[j][0]
        now = []
        for i, m in enumerate(cur):
            if i not in keys:
                nxt += 1
                keys[i] = nxt
                tracks[nxt] = {"first": s["rf"], "class": m["c"], "name": m.get("n", "")}
            tracks[keys[i]]["last"] = (m["x"], m["y"], s["hx"], s["hy"])
            now.append((keys[i], m["c"], m["x"], m["y"]))
        prev = now
    d["missiles"] = {"ids": {i: {"class": t["class"], "name": t["name"],
                                 "reach": math.hypot(t["last"][0] - t["last"][2], t["last"][1] - t["last"][3]) <= crit["missile_reach_subtiles"]}
                             for i, t in tracks.items() if "last" in t and t["first"] >= warm},
                     "frames": max(1, (ss[-1]["rf"] if ss else 0) - warm)}
    return d


def mean(x):
    return sum(x) / len(x)


def boot_ratio(game, d2d, rng, n):
    """game, d2d: list of per-window lists. Resample windows, pool, ratio of means (d2d / game)."""
    out = []
    for _ in range(n):
        g = [v for i in (rng.randrange(len(game)) for _ in game) for v in game[i]]
        d = [v for i in (rng.randrange(len(d2d)) for _ in d2d) for v in d2d[i]]
        if g and d and mean(g) != 0:
            out.append(mean(d) / mean(g))
    out.sort()
    if not out:
        return None
    return out[int(0.025 * (len(out) - 1))], out[int(0.975 * (len(out) - 1))]


def ks(a, b):
    """Two-sample Kolmogorov-Smirnov: D and the asymptotic p."""
    if not a or not b:
        return None, None
    a, b = sorted(a), sorted(b)
    i = j = 0
    d = 0.0
    na, nb = len(a), len(b)
    while i < na and j < nb:
        x = min(a[i], b[j])
        while i < na and a[i] <= x:
            i += 1
        while j < nb and b[j] <= x:
            j += 1
        d = max(d, abs(i / na - j / nb))
    en = math.sqrt(na * nb / (na + nb))
    lam = (en + 0.12 + 0.11 / en) * d
    if lam < 1e-9:
        return d, 1.0
    p = 0.0
    for k in range(1, 101):
        p += 2 * (-1) ** (k - 1) * math.exp(-2 * k * k * lam * lam)
    return d, max(0.0, min(1.0, p))


def judge(name, gwin, dwin, crit, rng, win_level=False):
    """gwin, dwin: list of per-window value lists."""
    ng, nd = len(gwin), len(dwin)
    row = {"measure": name, "windows_game": ng, "windows_d2d": nd}
    g = [v for w in gwin for v in w]
    d = [v for w in dwin for v in w]
    row["n_game"], row["n_d2d"] = len(g), len(d)
    min_el = 0 if win_level else crit["min_elements"]
    if ng < crit["min_windows"] or nd < crit["min_windows"] or len(g) < min_el or len(d) < min_el:
        row["verdict"] = "not enough data (windows %d/%d, elements %d/%d)" % (ng, nd, len(g), len(d))
        return row
    mg, md = mean(g), mean(d)
    row["mean_game"], row["mean_d2d"] = round(mg, 4), round(md, 4)
    if abs(mg) < crit["min_abs_mean"] and abs(md) < crit["min_abs_mean"]:
        row["verdict"] = "equivalent (both means about zero: %.3f / %.3f)" % (mg, md)
        return row
    if mg == 0:
        row["verdict"] = "not enough data (game mean 0)"
        return row
    r = md / mg
    ci = boot_ratio(gwin, dwin, rng, crit["bootstrap_n"])
    D, p = ks(g, d)
    row.update(ratio=round(r, 4), ci=[round(ci[0], 4), round(ci[1], 4)] if ci else None, ks_d=None if D is None else round(D, 4),
               ks_p=None if p is None else round(p, 4))
    lo_ok, hi_ok = crit["ratio_pass"]
    ci_lo, ci_hi = crit["ci_pass"]
    if ci is None:
        row["verdict"] = "not enough data (no interval)"
    elif lo_ok <= r <= hi_ok and ci[0] >= ci_lo and ci[1] <= ci_hi and (p is None or p >= crit["ks_alpha"]):
        row["verdict"] = "equivalent"
    elif r < lo_ok or r > hi_ok:
        row["verdict"] = "deviates: d2d %s by %.0f percent (ratio %.2f, interval %.2f to %.2f)" % (
            "higher" if r > 1 else "lower", abs(r - 1) * 100, r, ci[0], ci[1])
    elif p is not None and p < crit["ks_alpha"]:
        row["verdict"] = "deviates: distribution differs (KS p %.3f), mean ratio %.2f inside the band" % (p, r)
    else:
        row["verdict"] = "not enough data (ratio %.2f inside the band, interval %.2f to %.2f wider than %.2f to %.2f)" % (r, ci[0], ci[1], ci_lo, ci_hi)
    return row


def collect(dirpath, crit, engine):
    wins, void = [], []
    for fn in sorted(os.listdir(dirpath)):
        if not fn.endswith(".jsonl"):
            continue
        w = load_window(os.path.join(dirpath, fn))
        why = void_reason(w, crit, engine)
        if why:
            void.append((fn, why))
            continue
        wins.append(derive(w, crit))
    return wins, void


def per_window(wins, getter):
    return [v for v in (getter(w) for w in wins) if v is not None]


def build_rows(G, D, crit):
    rng = random.Random(crit["bootstrap_seed"])
    rows = []
    # cadence
    names = ["attack_gap"] + ["dur_" + m for m in ("A1", "SC")] + ["gap_" + m for m in ("A1", "SC")]
    for n in names:
        rows.append(judge("cadence: " + n + " (frames)", per_window(G, lambda w: w["cad"].get(n)), per_window(D, lambda w: w["cad"].get(n)), crit, rng))
    # damage per hit and poison need windows with no other monster near the hero (clean); cadence and missiles use every valid window
    Gall, Dall = G, D
    G = [w for w in G if w["clean"]]
    D = [w for w in D if w["clean"]]
    rows.append(judge("damage per hit, all (life points)", per_window(G, lambda w: w["hits"] or None), per_window(D, lambda w: w["hits"] or None), crit, rng))
    for src in ("A1", "SC"):
        f = lambda w, s=src: [h for h, x in zip(w["hits"], w["hit_src"]) if x == s] or None
        rows.append(judge("damage per hit after her %s (life points)" % src, per_window(G, f), per_window(D, f), crit, rng))
    rows.append(judge("hits per window", [[len(w["hits"])] for w in G], [[len(w["hits"])] for w in D], crit, rng, True))
    # poison dps (net life loss rate between hits)
    for seg, label in (("A", "no potion"), ("B", "after the healing potion"), ("C", "after the antidote")):
        f = lambda w, s=seg: [w["rates"][s]] if s in w["rates"] else None
        rows.append(judge("net life loss per second between hits, %s (life/s)" % label, per_window(G, f), per_window(D, f), crit, rng, True))
    # missiles
    G, D = Gall, Dall
    names_by_class = {}
    for w in D:
        names_by_class.update(w["names"])
    def kind_of(m):
        nm = names_by_class.get(m["class"], m["name"] or "")
        return "bolt" if any(s in nm.lower() for s in crit["bolt_name_substr"]) else "other"
    for kind in ("bolt", "other"):
        f = lambda w, k=kind: [sum(1 for m in w["missiles"]["ids"].values() if kind_of(m) == k) * 1000.0 / max(1, w["missiles"]["frames"])]
        rows.append(judge("missiles launched per 1000 frames, %s" % kind, per_window(G, f), per_window(D, f), crit, rng, True))
    for kind in ("bolt", "other"):
        f = lambda w, k=kind: [1.0 if m["reach"] else 0.0 for m in w["missiles"]["ids"].values() if kind_of(m) == k] or None
        rows.append(judge("share of %s missiles that end within %d subtiles of the hero" % (kind, crit["missile_reach_subtiles"]), per_window(G, f), per_window(D, f), crit, rng))
    return rows


def render(rows, ng, nd, voidg, voidd):
    out = ["| measure | windows game/d2d | n game/d2d | mean game | mean d2d | ratio d2d/game | 95% interval | KS p | verdict |", "|---|---|---|---|---|---|---|---|---|"]
    for r in rows:
        ci = r.get("ci")
        out.append("| %s | %d/%d | %s/%s | %s | %s | %s | %s | %s | %s |" % (
            r["measure"], r["windows_game"], r["windows_d2d"], r.get("n_game", ""), r.get("n_d2d", ""), r.get("mean_game", ""), r.get("mean_d2d", ""),
            r.get("ratio", ""), "%.2f to %.2f" % tuple(ci) if ci else "", r.get("ks_p", ""), r["verdict"]))
    out.append("")
    out.append("Valid windows: game.exe %d, d2d %d. VOID windows: game.exe %d, d2d %d." % (ng, nd, len(voidg), len(voidd)))
    for who, v in (("game.exe", voidg), ("d2d", voidd)):
        for fn, why in v:
            out.append("- VOID %s %s: %s" % (who, fn, why))
    return "\n".join(out) + "\n"


def main(argv):
    ap = argparse.ArgumentParser()
    ap.add_argument("--game", required=True)
    ap.add_argument("--d2d", required=True)
    ap.add_argument("--criteria", default=os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "..", "data", "seeds", "heldout.json"))
    ap.add_argument("--json")
    ap.add_argument("--md")
    a = ap.parse_args(argv)
    sys.path.insert(0, os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "..", "data", "seeds"))
    import check as seeds_register  # the base file plus data/seeds/heldout.d/*.json
    crit = seeds_register.load(a.criteria)[0]["fidelity_dynamic"]["criteria"]
    G, vg = collect(a.game, crit, "game")
    D, vd = collect(a.d2d, crit, "d2d")
    rows = build_rows(G, D, crit)
    md = render(rows, len(G), len(D), vg, vd)
    print(md)
    if a.json:
        json.dump({"rows": rows, "void_game": vg, "void_d2d": vd, "valid_game": len(G), "valid_d2d": len(D)}, open(a.json, "w"), indent=1)
    if a.md:
        open(a.md, "w").write(md)
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
