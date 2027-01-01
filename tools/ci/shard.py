#!/usr/bin/env python3
"""Deterministic shard selector for the CI Go tests (card citestsplit).

Usage: python3 -I tools/ci/shard.py I N [--only DIR...]  (1 <= I <= N) prints the import paths of shard I, one per line.
       --only restricts the split to those packages (./dir, go list style: the scope of tools/ci/ciscope.py); the rest are not split.
       python3 -I tools/ci/shard.py --check N  checks that the N shards are disjoint and cover `go list ./...`.

Packages are weighed, then placed largest first on the lightest shard (LPT), ties by name, so every run of the same tree
gives the same split. Weight = seconds from tools/ci/shard-weights.tsv (`import path<TAB>seconds`, optional, measured on a
hosted runner) when the package is listed there, else the bytes of its *_test.go files scaled to seconds (U: a proxy for
test time, not a measurement). Packages with no tests weigh a floor value: they still build under `go test`.
"""
import os
import subprocess
import sys

FLOOR = 0.5            # seconds: a package with no tests still compiles
BYTES_PER_SECOND = 2000.0  # proxy scale for packages without a measured weight (U)


def packages():
    out = subprocess.run(["go", "list", "-f", "{{.ImportPath}}\t{{.Dir}}", "./..."],
                         capture_output=True, text=True, check=True).stdout
    return [tuple(l.split("\t", 1)) for l in out.splitlines() if l.strip()]


def measured(path):
    w = {}
    if os.path.exists(path):
        for l in open(path):
            if l.strip() and not l.startswith("#"):
                p = l.rstrip("\n").split("\t")
                if len(p) >= 2:
                    w[p[0]] = float(p[1])
    return w


def weight(pkg, d, known):
    if pkg in known:
        return max(known[pkg], FLOOR)
    size = sum(os.path.getsize(os.path.join(d, f)) for f in os.listdir(d) if f.endswith("_test.go"))
    return max(size / BYTES_PER_SECOND, FLOOR)


def split(pkgs, n, known):
    ws = sorted(((weight(p, d, known), p) for p, d in pkgs), key=lambda x: (-x[0], x[1]))
    load = [0.0] * n
    shards = [[] for _ in range(n)]
    for w, p in ws:
        i = min(range(n), key=lambda k: (load[k], k))
        shards[i].append(p)
        load[i] += w
    return shards, load


def main(argv):
    here = os.path.dirname(os.path.abspath(__file__))
    os.chdir(os.path.join(here, "..", ".."))
    known = measured(os.path.join(here, "shard-weights.tsv"))
    if len(argv) == 3 and argv[1] == "--check":
        n = int(argv[2])
        pkgs = packages()
        shards, load = split(pkgs, n, known)
        flat = [p for s in shards for p in s]
        ok = sorted(flat) == sorted(p for p, _ in pkgs) and len(set(flat)) == len(flat)
        print("shards %s packages %d weights %s ok=%s" % (n, len(flat), ["%.0f" % x for x in load], ok))
        return 0 if ok else 1
    only = None
    if len(argv) > 4 and argv[3] == "--only":
        only = {os.path.normpath(d) for d in argv[4:]}
        argv = argv[:3]
    if len(argv) != 3:
        print(__doc__, file=sys.stderr)
        return 2
    i, n = int(argv[1]), int(argv[2])
    if not 1 <= i <= n:
        print("shard index must be 1..N", file=sys.stderr)
        return 2
    pkgs = packages()
    if only is not None:
        pkgs = [(p, d) for p, d in pkgs if os.path.relpath(d) in only]
    shards, _ = split(pkgs, n, known)
    print("\n".join(shards[i - 1]))
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv))
