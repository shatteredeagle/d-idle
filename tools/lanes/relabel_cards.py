#!/usr/bin/env python3
"""Relabel open lane-bot cards whose owns: now fall in the hero lane (ADR 0045, card lanesplit).

  relabel_cards.py [--root .] [--manifest tools/lanes/lanes.tsv] [--from bot] [--to hero] [--write] [--list]

For every card under backlog/tasks/ whose status is not Done and that carries the label lane-<from>, the lane of each
owns: path is recomputed with check.py (longest prefix; a directory counts every tracked file under it). Paths in
core, commons and board ride along and are ignored. When every remaining path is in <to>, the label lane-<from> is
replaced by lane-<to>. Cards with paths in both lanes stay on <from> and are listed as MIXED; cards whose paths are in
some other lane are listed as OTHER and left alone. Dry run by default: --write edits the files (only that label line).
"""
import argparse
import os
import re
import subprocess
import sys

sys.dont_write_bytecode = True
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import check  # noqa: E402

RIDE = {"core", "commons", "board"}
FM = re.compile(r"\A---\n(.*?)\n---", re.S)


def front(text):
    m = FM.match(text)
    return m.group(1) if m else None


def items(head, key):
    m = re.search(r"^%s:[ \t]*\n((?:[ \t]+- .*\n?)+)" % re.escape(key), head + "\n", re.M)
    if not m:
        return []
    return [re.sub(r"^\s+- ['\"]?|['\"]?\s*$", "", x) for x in m.group(1).splitlines()]


def scalar(head, key):
    m = re.search(r"^%s:[ \t]*(.*)$" % re.escape(key), head, re.M)
    return m.group(1).strip().strip("'\"") if m else ""


def lanes_of(path, rules, tracked):
    """The lanes of one owns: path. A directory (trailing slash, or a tracked tree) counts every tracked file under it
    plus the prefix itself, so internal/ spans bot, hero, core and the rest."""
    path = path.strip()
    tree = path.rstrip("/") + "/"
    under = [f for f in tracked if f.startswith(tree)] if path.endswith("/") or any(f.startswith(tree) for f in tracked) else []
    out = {check.match(f, rules)[0] for f in under}
    lane = check.match(path if not under else tree, rules)[0]
    out.add(lane)
    return out - {None}


def classify(text, rules, tracked, src, dst):
    """Returns (kind, lanes) with kind in skip, move, stay, mixed, other."""
    head = front(text)
    if head is None or scalar(head, "status") == "Done" or ("lane-" + src) not in items(head, "labels"):
        return "skip", set()
    lanes = set()
    for o in items(head, "owns"):
        lanes |= lanes_of(o, rules, tracked)
    code = lanes - RIDE
    if code == {dst}:
        return "move", code
    if dst in code and src in code:
        return "mixed", code
    if code - {src, dst}:
        return "other", code
    return "stay", code


def relabel(text, src, dst):
    head = front(text)
    new_head, n = re.subn(r"^([ \t]+- )['\"]?lane-%s['\"]?[ \t]*$" % re.escape(src), r"\g<1>lane-" + dst, head, count=1, flags=re.M)
    if n != 1:
        raise ValueError("label line lane-%s not found" % src)
    return text.replace(head, new_head, 1)


def main(argv):
    ap = argparse.ArgumentParser()
    ap.add_argument("--root", default=".")
    ap.add_argument("--manifest", default=check.DEFAULT)
    ap.add_argument("--from", dest="src", default="bot")
    ap.add_argument("--to", dest="dst", default="hero")
    ap.add_argument("--write", action="store_true")
    ap.add_argument("--list", action="store_true", help="print every card that moves, not only the mixed and other ones")
    a = ap.parse_args(argv)
    rules, errs = check.load(a.manifest)
    if errs:
        print("\n".join("FAIL lanes: " + e for e in errs))
        return 1
    tracked = subprocess.run(["git", "ls-files"], cwd=a.root, capture_output=True, text=True, check=True).stdout.splitlines()
    tdir = os.path.join(a.root, "backlog", "tasks")
    counts = {"move": 0, "stay": 0, "mixed": 0, "other": 0}
    for name in sorted(os.listdir(tdir)):
        if not name.endswith(".md"):
            continue
        p = os.path.join(tdir, name)
        with open(p) as fh:
            text = fh.read()
        kind, lanes = classify(text, rules, tracked, a.src, a.dst)
        if kind == "skip":
            continue
        counts[kind] += 1
        if kind == "move":
            if a.list or a.write:
                print("MOVE  %s" % name)
            if a.write:
                with open(p, "w") as fh:
                    fh.write(relabel(text, a.src, a.dst))
        elif kind in ("mixed", "other"):
            print("%-5s %s  (%s)" % (kind.upper(), name, " ".join(sorted(lanes))))
    verb = "relabelled" if a.write else "would relabel (dry run; --write to apply)"
    print("open lane-%s cards: %d %s to lane-%s, %d stay, %d mixed (stay on %s, split when worked), %d other lane" % (
        a.src, counts["move"], verb, a.dst, counts["stay"], counts["mixed"], a.src, counts["other"]))
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
