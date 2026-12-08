#!/usr/bin/env python3
"""Collision-free task ids across worktrees (stdlib only).

The backlog CLI numbers a new card from its own checkout (plus branches it can see), so agents in parallel
worktrees collided. allocate() takes max over this checkout, origin/main, every other worktree and every id
already reserved, plus one, and reserves it with an atomic mkdir in `<git-common-dir>/didle-task-ids/<id>`.
A reservation is never released: the id of an abandoned branch is skipped, not reused (gaps are fine).

  python3 -I tools/backlog/taskids.py --ids-across-worktrees   # lists ids used by more than one card name; exit 1 if any
  python3 -I tools/backlog/taskids.py --next                    # reserves and prints the next free id

The check is an optional hygiene warning (CI has no sibling worktrees), not wired as a CI failure.
"""
import os
import re
import subprocess
import sys
from pathlib import Path

NAME = re.compile(r"task-(\d+) - (.*)\.md$")
DIRS = ("backlog/tasks", "backlog/archive/tasks", "backlog/completed")


def git(root, *args):
    r = subprocess.run(["git", "-C", str(root), *args], capture_output=True, text=True)
    return r.stdout if r.returncode == 0 else ""


def common_dir(root):
    out = git(root, "rev-parse", "--git-common-dir").strip()
    if not out:
        return None
    p = Path(out)
    return p if p.is_absolute() else (Path(root) / p).resolve()


def worktree_roots(root):
    """Every worktree of the repo plus the conventional agent worktree dirs (some may not be registered)."""
    roots = [Path(l[9:]) for l in git(root, "worktree", "list", "--porcelain").splitlines() if l.startswith("worktree ")]
    cd = common_dir(root)
    if cd:
        main = cd.parent
        for pat in (main / ".claude" / "worktrees", main.parent / "d2lod-wt"):
            if pat.is_dir():
                roots += [p for p in sorted(pat.iterdir()) if p.is_dir()]
    seen, out = set(), []
    for r in roots:
        k = str(r.resolve()) if r.exists() else str(r)
        if k not in seen:
            seen.add(k)
            out.append(r)
    return out


def cards_of(root):
    """-> [(id, slug)] of the card files under one worktree root."""
    out = []
    for d in DIRS:
        p = Path(root) / d
        if p.is_dir():
            for f in os.listdir(p):
                m = NAME.match(f)
                if m:
                    out.append((int(m.group(1)), m.group(2)))
    return out


def origin_cards(root, ref="origin/main"):
    out = []
    for d in DIRS:
        for l in git(root, "ls-tree", "--name-only", ref, d + "/").splitlines():
            m = NAME.match(l.rsplit("/", 1)[-1])
            if m:
                out.append((int(m.group(1)), m.group(2)))
    return out


def reserved(root):
    cd = common_dir(root)
    d = cd / "didle-task-ids" if cd else None
    return [int(x) for x in os.listdir(d) if x.isdigit()] if d and d.is_dir() else []


def all_cards(root):
    """-> {id: {slug,...}} over this checkout, origin/main and the other worktrees."""
    found = {}
    for i, s in origin_cards(root) + [c for r in [Path(root)] + worktree_roots(root) for c in cards_of(r)]:
        found.setdefault(i, set()).add(s)
    return found


def allocate(root, floor=1):
    """Reserve and return the next free id (>= floor), or None when root is not inside a git repo."""
    cd = common_dir(root)
    if cd is None:
        return None
    n = max(max(set(all_cards(root)) | set(reserved(root)), default=0) + 1, floor)
    base = cd / "didle-task-ids"
    base.mkdir(exist_ok=True)
    while True:
        try:
            (base / str(n)).mkdir()
            return n
        except FileExistsError:
            n += 1


def duplicates(root):
    """-> {id: sorted card names} for ids carried by more than one card name (first token of the slug)."""
    out = {}
    for i, slugs in all_cards(root).items():
        names = {s.split("-", 1)[0].lower() for s in slugs}
        if len(names) > 1:
            out[i] = sorted(names)
    return out


def main(argv):
    root = Path(__file__).resolve().parents[2]
    if "--next" in argv:
        print(allocate(root))
        return 0
    if "--ids-across-worktrees" in argv:
        dup = duplicates(root)
        for i, names in sorted(dup.items()):
            print(f"WARN task id {i} is used by {len(names)} cards: {', '.join(names)}")
        print(f"ids across worktrees: {len(dup)} id(s) used by more than one card")
        return 1 if dup else 0
    print(__doc__)
    return 2


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
