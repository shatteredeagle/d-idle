#!/usr/bin/env python3
"""Numbers behind ADR 0045 (bot lane split into bot and hero). Read-only; standard library; needs `go` and `git` on PATH.

  python3 -I docs/research/lane-drafts/botsplit.py [--since 2026-11-20] [--until HEAD]

Uses the real manifest (tools/lanes/lanes.tsv) and prints, for the two lanes bot and hero:
  1. tracked files and Go packages (internal/ only) per lane
  2. production import edges between their internal/ packages, and every hero -> bot edge by name
  3. branches merged to main (first-parent merges) since --since: bot only, hero only, both
  4. cards under backlog/tasks/ whose owns: touch either lane: bot only, hero only, both; and open lane-bot cards
"""
import collections
import os
import shutil
import subprocess
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[3]
sys.path.insert(0, str(ROOT / "tools" / "lanes"))
sys.dont_write_bytecode = True
import check  # noqa: E402
import relabel_cards  # noqa: E402

MOD = "d2lod-bot/"
L = ("bot", "hero")


def sh(*a):
    return subprocess.run(a, cwd=ROOT, capture_output=True, text=True, check=True).stdout


def main(argv):
    since = argv[argv.index("--since") + 1] if "--since" in argv else "2026-11-20"
    until = argv[argv.index("--until") + 1] if "--until" in argv else "HEAD"
    rules, errs = check.load(check.DEFAULT)
    if errs:
        sys.exit("\n".join(errs))
    files = sh("git", "ls-files").splitlines()
    lane = lambda p: check.match(p, rules)[0]  # noqa: E731
    go = os.environ.get("GO") or shutil.which("go") or sys.exit("botsplit: no go on PATH (set GO=/path/to/go)")
    pk = {}
    for line in sh(go, "list", "-f", "{{.ImportPath}}|{{join .Imports \",\"}}", "./internal/...").splitlines():
        ip, imps = line.split("|")
        pk[ip[len(MOD):]] = {x[len(MOD):] for x in imps.split(",") if x.startswith(MOD + "internal/")}
    pl = {p: lane(p + "/x.go") for p in pk}
    fc = collections.Counter(lane(f) for f in files)
    pc = collections.Counter(pl.values())
    print(f"== 1. size (head {sh('git', 'rev-parse', '--short', until).strip()})")
    for x in L:
        print(f"  {x:5} files {fc[x]:5}  internal Go packages {pc[x]:3}")
    edges, up = collections.Counter(), []
    for p, imps in pk.items():
        for q in imps:
            if pl[p] in L and pl.get(q) in L:
                edges[(pl[p], pl[q])] += 1
                if (pl[p], pl[q]) == ("hero", "bot"):
                    up.append(f"{p} -> {q}")
    print("\n== 2. import edges between internal packages (importer -> imported)")
    for a in L:
        print("  " + "  ".join(f"{a}->{b} {edges[(a, b)]:3}" for b in L))
    print("  hero -> bot edges: " + "; ".join(sorted(up)))

    print(f"\n== 3. branches merged since {since} (first-parent merges, diff against the first parent)")
    shape = collections.Counter()
    for m in sh("git", "log", f"--since={since}", "--merges", "--first-parent", "--format=%H", until).split():
        ls = {lane(f) for f in sh("git", "diff", "--name-only", m + "^1", m).splitlines()} & set(L)
        if ls:
            shape["both" if len(ls) == 2 else ls.pop() + " only"] += 1
    tot = sum(shape.values())
    for k in ("bot only", "hero only", "both"):
        print(f"  {k:9} {shape[k]:5} ({100 * shape[k] // max(tot, 1)} %)")

    print("\n== 4. cards whose owns: touch bot or hero (all statuses), and open lane-bot cards")
    cards, open_bot = collections.Counter(), collections.Counter()
    tdir = ROOT / "backlog" / "tasks"
    for n in sorted(os.listdir(tdir)):
        text = (tdir / n).read_text()
        head = relabel_cards.front(text)
        if head is None:
            continue
        ls = set()
        for o in relabel_cards.items(head, "owns"):
            ls |= relabel_cards.lanes_of(o, rules, files)
        ls &= set(L)
        if ls:
            cards["both" if len(ls) == 2 else ls.pop() + " only"] += 1
        kind, _ = relabel_cards.classify(text, rules, files, "bot", "hero")
        if kind != "skip":
            open_bot[kind] += 1
    print("  " + "  ".join(f"{k} {cards[k]}" for k in ("bot only", "hero only", "both")))
    print("  open lane-bot cards: " + "  ".join(f"{k} {open_bot[k]}" for k in ("move", "stay", "mixed", "other")))


if __name__ == "__main__":
    main(sys.argv[1:])
