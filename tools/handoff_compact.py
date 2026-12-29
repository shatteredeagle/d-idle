#!/usr/bin/env python3
"""Compact a coordinator handoff file without losing a line.

usage: python3 -I tools/handoff_compact.py FILE [--keep-tail N=200] [--archive DIR]

Keeps the last N lines and the latest "## HANDOFF" heading block (from that
heading to the next "## " heading or end of file). Everything else moves to
DIR/<name>-<date>.md (default ~/.cache/tick/handoff-archive/), appended if the
archive exists. Kept + archived == original (as a multiset of lines, order
preserved inside each part). Idempotent: a compacted file is unchanged by a
second run.
"""
import argparse
import datetime
import os
import sys


def split(lines, keep_tail):
    n = len(lines)
    keep = [False] * n
    for i in range(max(0, n - keep_tail), n):
        keep[i] = True
    last = None
    for i, l in enumerate(lines):
        if l.startswith("## HANDOFF"):
            last = i
    if last is not None:
        j = last
        while True:
            keep[j] = True
            j += 1
            if j >= n or (lines[j].startswith("## ") and not lines[j].startswith("## HANDOFF")) or lines[j].startswith("## HANDOFF"):
                break
    kept = [l for l, k in zip(lines, keep) if k]
    moved = [l for l, k in zip(lines, keep) if not k]
    return kept, moved


def main(argv=None):
    ap = argparse.ArgumentParser()
    ap.add_argument("file")
    ap.add_argument("--keep-tail", type=int, default=200)
    ap.add_argument("--archive", default=os.path.expanduser("~/.cache/tick/handoff-archive"))
    a = ap.parse_args(argv)
    with open(a.file, encoding="utf-8", newline="") as f:
        lines = f.read().splitlines(keepends=True)
    kept, moved = split(lines, max(0, a.keep_tail))
    if not moved:
        print(f"{a.file}: {len(lines)} lines, nothing to archive")
        return 0
    os.makedirs(a.archive, exist_ok=True)
    name = os.path.splitext(os.path.basename(a.file))[0]
    dest = os.path.join(a.archive, f"{name}-{datetime.date.today().isoformat()}.md")
    # archive first: if this fails the original is untouched
    with open(dest, "a", encoding="utf-8", newline="") as f:
        f.write("".join(moved))
        if moved[-1][-1:] != "\n":
            f.write("\n")
    tmp = a.file + ".tmp"
    with open(tmp, "w", encoding="utf-8", newline="") as f:
        f.write("".join(kept))
    os.replace(tmp, a.file)
    print(f"{a.file}: kept {len(kept)}, archived {len(moved)} to {dest}")
    return 0


if __name__ == "__main__":
    sys.exit(main())
