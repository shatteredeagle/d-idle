#!/usr/bin/env python3
"""Path-scoped CI (card ciscope, Fable M1): which Go packages and which jobs a diff needs.

  python3 -I tools/ci/ciscope.py [--base REF] [--files F...] [--github-output] [--root DIR]
  python3 -I tools/ci/ciscope.py --filter PKG...   (check.sh and test.sh: drops build-tag-only packages such as tools/rigs/*, see filter_pkgs)

Go test packages are scoped by the IMPORT GRAPH, not by lane: lanes are ownership, not dependency. A changed Go file selects its package and every
package that imports it, directly or through others, test files included (a port of the ops repo's gate_scope.py). tools/lanes/lanes.tsv is used
only to recognise the non-Go classes (ui, board, decomp); prose (docs, markdown) is recognised by path. A non-Go file that a Go package reads by a
literal relative path ("../x.json", filepath.Join("..", ...)) selects that package like a changed import (go_reads.py of the ops repo).

Prints key=value lines (also appended to $GITHUB_OUTPUT with --github-output):
  go=none|pkgs|full   none: no Go gate needed; pkgs: only go_pkgs; full: ./... (anything unsure)
  go_pkgs=./a ./b     the packages for `go vet` and `go test` when go=pkgs (go list style, relative dirs)
  windows=true|false  the Windows tests (internal/didleupdate, cmd/didlebundle) are in the scope
  scripts=true|false  a file that is not Go-free class changed: shell/python tests and the script gate run
  code=true|false     go != none or scripts (the old "do code files differ" answer of the test job)
  reason=...          one line, for the log

Full when: FULL_CHECKS=1 or CISCOPE_FULL=1; no base or the diff cannot be read; go.mod/go.sum/go.work, .github/, tools/ci/, tools/lanes/,
packaging/ or a root-level .go file changed; a non-Go file outside every Go package that no package reads by a literal path and that is not
Go-free; no package could be derived. Everything below the build tags is over-approximated (tags are ignored). Standard library only.
U: a test that builds a path from a variable, or a repo root found by walking up to go.mod, is not seen; the nightly full run is the net.
"""
import argparse
import os
import re
import subprocess
import sys

# Paths that always mean "run everything": the workflow, the CI scripts, the lane manifest, the module, the release packaging.
FULL_PREFIXES = (".github/", "tools/ci/", "tools/lanes/", "packaging/")
FULL_FILES = ("go.mod", "go.sum", "go.work", "go.work.sum")
# Lanes (tools/lanes/lanes.tsv) whose non-Go files no Go test depends on, unless a package reads them by path.
GOFREE_LANES = ("ui", "board", "decomp")
# Prose and cards: docs, markdown, backlog, changelog; plus the tools dirs the old test job already skipped.
PROSE = re.compile(r"^(docs/|backlog/|openspec/)|\.(md|txt)$|^(CHANGELOG|LICENSE)|^\.github/ISSUE|^tools/(emu|spec|backlog|shims|floors)/")
WINDOWS_PKGS = ("internal/didleupdate", "cmd/didlebundle")
IMPORT = re.compile(r'^\s*(?:import\s+)?(?:[\w.]+\s+)?"([^"\s]+)"\s*(?://.*)?$')
LIT = re.compile(r'"((?:\.\./)+[^"\s]*)"')
JOIN = re.compile(r'\bJoin\(((?:\s*"[^"]*"\s*,?)+)')
SKIP_DIRS = (".git", "node_modules", "vendor")


def module(root):
    with open(os.path.join(root, "go.mod")) as fh:
        for line in fh:
            if line.startswith("module "):
                return line.split()[1]
    raise SystemExit("ciscope: no module line in go.mod")


def scan(root, mod):
    """(graph {pkgdir: {imported pkgdirs}}, reads {repo path: {pkgdirs}}) over every dir with a .go file, test files included."""
    g, rd = {}, {}
    for dp, dns, fns in os.walk(root):
        dns[:] = [d for d in dns if d not in SKIP_DIRS and not d.startswith("_")]
        gos = [f for f in fns if f.endswith(".go")]
        if not gos:
            continue
        rel = os.path.relpath(dp, root)
        edges = g.setdefault(rel, set())
        for f in gos:
            try:
                with open(os.path.join(dp, f), encoding="utf-8", errors="replace") as fh:
                    text = fh.read()
            except OSError:
                continue
            for line in text.splitlines():
                m = IMPORT.match(line)
                if m and m.group(1).startswith(mod + "/"):
                    edges.add(m.group(1)[len(mod) + 1:])
            lits = [m.group(1) for m in LIT.finditer(text)]
            for m in JOIN.finditer(text):
                parts = re.findall(r'"([^"]*)"', m.group(1))
                if parts and parts[0].startswith(".."):
                    lits.append("/".join(parts))
            for lit in lits:
                p = os.path.normpath(os.path.join(rel, lit))
                if p.startswith("..") or p in (".", "") or p == rel:
                    continue  # outside the repo, the repo root (no information) or the package itself
                rd.setdefault(p, set()).add(rel)
    return g, rd


def readers(rd, f):
    """Packages that read file f by its exact path, a directory above it, or a name prefix ("internal/plandata/build-")."""
    hit = set()
    for p, pkgs in rd.items():
        if f == p or f.startswith(p.rstrip("/") + "/") or (p[-1] in "-_" and f.startswith(p)):
            hit |= pkgs
    return hit


def lanes(root):
    out = []
    try:
        with open(os.path.join(root, "tools/lanes/lanes.tsv")) as fh:
            for line in fh:
                c = line.rstrip("\n").split("\t")
                if len(c) >= 2 and not line.startswith("#"):
                    out.append((c[0], c[1]))
    except OSError:
        pass
    return out


def lane_of(path, table):
    best, lane = "", ""
    for pre, l in table:
        if (path == pre or (pre.endswith("/") and path.startswith(pre))) and len(pre) > len(best):
            best, lane = pre, l
    return lane


def gofree(f, table):
    """True for a non-Go file of a Go-free class: prose, or a ui/board/decomp lane file."""
    if f.endswith(".go"):
        return False
    return bool(PROSE.search(f)) or lane_of(f, table) in GOFREE_LANES


def decide(changed, root=".", forced=False):
    """-> dict with go, go_pkgs, windows, scripts, code, reason."""
    def out(go, pkgs, reason, scripts):
        win = go == "full" or any(p in WINDOWS_PKGS for p in pkgs)
        return {"go": go, "go_pkgs": " ".join("./" + p for p in pkgs) if go == "pkgs" else "",
                "windows": str(win).lower(), "scripts": str(scripts).lower(), "code": str(go != "none" or scripts).lower(), "reason": reason}

    if forced:
        return out("full", [], "forced (FULL_CHECKS or CISCOPE_FULL)", True)
    if not changed:
        return out("full", [], "empty diff", True)
    table = lanes(root)
    scripts = any(not gofree(f, table) for f in changed)
    for f in changed:
        if f in FULL_FILES or f.startswith(FULL_PREFIXES):
            return out("full", [], "%s changed (module, workflow, CI scripts, lane manifest or packaging)" % f, True)
        if f.endswith(".go") and "/" not in f:
            return out("full", [], "root-level Go file %s" % f, True)
    mod = module(root)
    g, rd = scan(root, mod)
    hit = set()
    for f in changed:
        rs = {p for p in readers(rd, f) if p in g}
        hit |= rs  # a package that opens the file by path runs its own tests
        if gofree(f, table):
            continue  # prose or ui/board/decomp file: only the packages that read it by path (hit above) matter
        d = os.path.dirname(f)
        while d and d not in g:
            d = os.path.dirname(d)
        if f.endswith(".go") or d:
            if not d:
                if os.path.exists(os.path.join(root, f)):
                    return out("full", [], "%s has no Go package above it" % f, True)
                continue  # a deleted .go file outside every package
            hit.add(d)
            continue
        if rs:
            continue
        if f.endswith((".sh", ".py")) and f.startswith("tools/"):
            continue  # a tool script: the scripts job tests it, no Go package imports it
        if not os.path.exists(os.path.join(root, f)):
            continue  # deleted, nothing reads it
        return out("full", [], "%s is outside every Go package, read by none by a literal path, and not Go-free" % f, True)
    if not hit:
        return out("none", [], "no Go package in the scope (Go-free classes, tool scripts)", scripts)
    rev = {}
    for p, es in g.items():
        for e in es:
            rev.setdefault(e, set()).add(p)
    todo, seen = list(hit), set(hit)
    while todo:
        for r in rev.get(todo.pop(), ()):
            if r not in seen:
                seen.add(r)
                todo.append(r)
    pkgs = sorted(seen)
    return out("pkgs", pkgs, "%d package(s) of the diff plus reverse dependencies" % len(pkgs), scripts)


def git(*a):
    r = subprocess.run(["git"] + list(a), capture_output=True, text=True)
    return r.stdout.strip() if r.returncode == 0 else None


def changed_from(base):
    if not base or re.fullmatch("0+", base) or git("rev-parse", "--verify", "-q", base + "^{commit}") is None:
        return None
    d = git("diff", "--no-renames", "--name-only", base, "HEAD")
    return None if d is None else sorted(x for x in d.splitlines() if x)


def filter_pkgs(pkgs, root="."):
    """Drop build-tag-only packages (no Go file under the default tags, e.g. tools/rigs/* carrying //go:build rigs): `go vet` and `go test` on
    one fail with 'build constraints exclude all Go files', which the old `go vet ./...` skipped silently. A changed file in such a package
    therefore selects nothing here: it cannot be vetted or tested by default tags (the rigs build only with -tags rigs, run by hand).
    Returns pkgs unchanged when go is absent or `go list` fails, so the gate never gets weaker by accident. Order is kept."""
    if not pkgs:
        return []
    try:
        r = subprocess.run(["go", "list", "-e", "-f", "{{if or .GoFiles .TestGoFiles .XTestGoFiles}}{{.Dir}}{{end}}"] + list(pkgs),
                           cwd=root, capture_output=True, text=True)
    except OSError:
        return list(pkgs)
    if r.returncode != 0:
        return list(pkgs)
    keep = {os.path.realpath(d) for d in r.stdout.split("\n") if d.strip()}
    return [p for p in pkgs if os.path.realpath(os.path.join(root, p)) in keep]


def main(argv):
    ap = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    ap.add_argument("--base")
    ap.add_argument("--files", nargs="*", help="decide on this list instead of a git diff (tests)")
    ap.add_argument("--root", default=".")
    ap.add_argument("--github-output", action="store_true")
    ap.add_argument("--filter", nargs="*", metavar="PKG", help="print PKGS without the build-tag-only packages (space separated, may be empty) and exit")
    a = ap.parse_args(argv)
    if a.filter is not None:
        print(" ".join(filter_pkgs(a.filter, a.root)))
        return 0
    forced = os.environ.get("FULL_CHECKS") == "1" or os.environ.get("CISCOPE_FULL") == "1"
    files = a.files if a.files is not None else changed_from(a.base or os.environ.get("CISCOPE_BASE"))
    if files is None:
        res = {"go": "full", "go_pkgs": "", "windows": "true", "scripts": "true", "code": "true", "reason": "no base or the diff cannot be read"}
    else:
        res = decide(files, a.root, forced)
    lines = ["%s=%s" % (k, res[k]) for k in ("go", "go_pkgs", "windows", "scripts", "code", "reason")]
    print("\n".join(lines))
    if a.github_output and os.environ.get("GITHUB_OUTPUT"):
        with open(os.environ["GITHUB_OUTPUT"], "a") as fh:
            fh.write("\n".join(lines) + "\n")
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
