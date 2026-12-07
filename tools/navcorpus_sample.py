#!/usr/bin/env python3
"""The committed CI sample of the nav map corpus (card navcorpus, docs/nav-corpus.md).

  python3 -I tools/navcorpus_sample.py SRC OUT SEED...

SRC is a seed root (dirs <seed>/ as navinfer collect or tools/navcorpus.sh unpack leave them, files plain or .gz). For each
seed it writes OUT/<seed>.tar.gz: truth.json, MANIFEST.json (when present), L<n>.json cut to the fields the coverage gate
reads (Level, Err, UpLevel, Bot.Exits/Presets/Adjacent/Unproven/Pending, DoorsPost) and L<n>-grid-up.txt. Raw engine replies,
monster presets, arrival grids and edge probes stay out. Deterministic: sorted names, zero mtimes.
"""
import gzip
import io
import json
import os
import re
import sys
import tarfile

KEEP_BOT = ("Exits", "Presets", "Adjacent", "Unproven", "Pending")


def read(path):
    if os.path.exists(path):
        with open(path, "rb") as f:
            return f.read()
    if os.path.exists(path + ".gz"):
        with gzip.open(path + ".gz", "rb") as f:
            return f.read()
    return None


def cut(rec):
    out = {"Level": rec.get("Level"), "Err": rec.get("Err", ""), "UpLevel": rec.get("UpLevel", 0)}
    bot = rec.get("Bot") or {}
    out["Bot"] = {k: bot.get(k) for k in KEEP_BOT if bot.get(k) not in (None, [], 0)}
    doors = [{k: d.get(k) for k in ("Class", "Name", "Kind", "X", "Y")} for d in rec.get("DoorsPost") or []
             if d.get("Kind") == "door" or "barrel" in (d.get("Name") or "").lower()]
    if doors:
        out["DoorsPost"] = doors
    return json.dumps(out, separators=(",", ":"), sort_keys=True).encode()


def add(tf, name, data):
    ti = tarfile.TarInfo(name)
    ti.size, ti.mtime, ti.mode = len(data), 0, 0o644
    tf.addfile(ti, io.BytesIO(data))


def main(argv):
    if len(argv) < 3:
        print(__doc__, file=sys.stderr)
        return 2
    src, out, seeds = argv[0], argv[1], argv[2:]
    os.makedirs(out, exist_ok=True)
    for s in seeds:
        d = os.path.join(src, s)
        truth = read(os.path.join(d, "truth.json"))
        if truth is None:
            print("seed %s: no truth.json, skipped" % s, file=sys.stderr)
            continue
        names = sorted({re.sub(r"\.gz$", "", n) for n in os.listdir(d)})
        buf = io.BytesIO()
        with gzip.GzipFile(fileobj=buf, mode="wb", compresslevel=9, mtime=0) as gz:
            with tarfile.open(fileobj=gz, mode="w", format=tarfile.USTAR_FORMAT) as tf:
                add(tf, s + "/truth.json", truth)
                man = read(os.path.join(d, "MANIFEST.json"))
                if man is not None:
                    add(tf, s + "/MANIFEST.json", man)
                for n in names:
                    if re.fullmatch(r"L\d+\.json", n):
                        add(tf, "%s/%s" % (s, n), cut(json.loads(read(os.path.join(d, n)))))
                    elif re.fullmatch(r"L\d+-grid-up\.txt", n):
                        add(tf, "%s/%s" % (s, n), read(os.path.join(d, n)))
        with open(os.path.join(out, s + ".tar.gz"), "wb") as f:
            f.write(buf.getvalue())
        print("seed %s: %d bytes" % (s, len(buf.getvalue())))
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
