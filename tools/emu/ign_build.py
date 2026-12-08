#!/usr/bin/env python3
"""ign_build: derive the candidate ignore list for d2decomped from its committed TSVs.

Usage: ign_build.py RE_DIR [--emit-tsv OUT]
RE_DIR holds the upstream docs/research/re files (game-functions.tsv, game-calls.tsv,
win32.tsv, crt.md, stubs.md, names.tsv). Pure data, no game, no Ghidra.
Tiers: A = CRT FUN_ in [0x681a48, 0x6b00b4); C = thin wrappers of a CRT routine outside it.
"""
import csv, re, sys, collections, os

def tsv(p):
    return list(csv.reader(open(p, encoding="utf-8"), delimiter="\t"))[1:]

def main():
    d = sys.argv[1]
    f = {r[0]: r for r in tsv(d + "/game-functions.tsv")}
    win = {r[0] for r in tsv(d + "/win32.tsv")}
    names = {r[0]: r for r in tsv(d + "/names.tsv")}
    crt = open(d + "/crt.md", encoding="utf-8").read()
    stubs = open(d + "/stubs.md", encoding="utf-8").read()
    crt_rows = {}
    for line in crt.splitlines():
        m = re.match(r"\| `FUN_00([0-9a-f]{6})` \| (.*?) \| (.*) \|$", line)
        if m:
            crt_rows[m.group(1)] = (m.group(2), m.group(3))
    crt_addrs = set(crt_rows) | set(re.findall(r"FUN_00([0-9a-f]{6})", crt))
    stub_addrs = set()  # only a row's own Address cell, as tools/gaps.py reads it
    for line in stubs.splitlines():
        if line.startswith("| `FUN_"):
            stub_addrs |= set(re.findall(r"FUN_00([0-9a-f]{6})", line.split(" | ")[0]))
    callees = collections.defaultdict(set); callers = collections.defaultdict(set)
    for a, b, k in tsv(d + "/game-calls.tsv"):
        if k == "data" or not re.fullmatch(r"[0-9a-f]{8}", a): continue
        callees[a].add(b); callers[b].add(a)
    LO, HI = 0x681a48, 0x6b00b4
    isfun = lambda a: f[a][1].startswith(("FUN_", "thunk_FUN_"))
    inrange = lambda a: LO <= int(a, 16) < HI
    def lib(a): return not isfun(a)
    A = []
    for a in sorted(f):
        if not (inrange(a) and isfun(a)): continue
        if a in win or a[2:] in stub_addrs: continue
        out_game = sorted(b for b in callees[a] if b in f and not inrange(b) and isfun(b))
        in_crt = a[2:] in crt_addrs
        name = crt_rows.get(a[2:], ("", ""))[0] or names.get(a, ["", "", ""])[1]
        ext_callers = sorted(c for c in callers[a] if c in f and not inrange(c))
        A.append(dict(a=a, size=int(f[a][2]), in_crt=in_crt, name=name, out_game=out_game, ext=len(ext_callers)))
    # tier C: small FUN_ outside the CRT whose every callee is CRT (range or library-named CRT)
    C = []
    for a in sorted(f):
        if inrange(a) or not isfun(a) or a in win or a[2:] in stub_addrs: continue
        if int(f[a][2]) > 48 or not callees[a]: continue
        if all(b in f and (inrange(b) or lib(b)) and (not lib(b) or 0x681a48 <= int(b, 16) < HI or b in ("0041c0d0",)) for b in callees[a]):
            C.append(dict(a=a, size=int(f[a][2]), callees=sorted(callees[a]), name=names.get(a, ["", "", ""])[1]))
    print("A", len(A), sum(x["size"] for x in A), "in crt.md", sum(x["in_crt"] for x in A),
          "bytes", sum(x["size"] for x in A if x["in_crt"]))
    print("A not in crt.md", [(x["a"], x["size"], x["name"]) for x in A if not x["in_crt"]])
    print("A calling game FUN outside", [(x["a"], x["out_game"]) for x in A if x["out_game"]])
    print("C", len(C), sum(x["size"] for x in C))
    for x in C: print("  C", x["a"], x["size"], x["name"], x["callees"])
    if "--emit-tsv" in sys.argv:
        out = sys.argv[sys.argv.index("--emit-tsv") + 1]
        with open(out, "w") as o:
            o.write("address\tsize\tname\tevidence\n")
            for x in A:
                if x["in_crt"]:  # held back: the six in range but not in crt.md (see the draft doc)
                    o.write(f"{x['a']}\t{x['size']}\t{x['name']}\tcrt.md\n")
main()
