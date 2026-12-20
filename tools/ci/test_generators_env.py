"""Generated-block generators must be byte-identical across environments (red main 2026-12-20, docs/probes/red-main-statusgen-2026-12-20.md).

Part 1 (lint): generator sources may not use environment-dependent constructs (short git hashes, clocks, locale sorting)
unless the line, or the line above it, carries `# env-ok: <reason>`.
Part 2 (matrix): in a throwaway clone, run every generator the hygiene check compares (status.py status, cards_md.py,
sharedgen.py regen = OWNERS + STATUS block + INDEX) under git core.abbrev 7/9/12, TZ UTC/New_York, LC_ALL C/C.UTF-8 and
PYTHONHASHSEED 0/1, and require identical output. Stdlib only:  python3 -I tools/ci/test_generators_env.py
"""
import os
import re
import shutil
import subprocess
import sys
import tempfile
import unittest

REPO = os.path.abspath(os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", ".."))

# Everything that produces a generated block or file that CI compares against the committed one.
GENERATORS = ["tools/backlog/status.py", "tools/backlog/cards_md.py", "tools/cleanup/build_index.py", "tools/sharedgen/sharedgen.py"]
FORBIDDEN = [
    (re.compile(r"%h"), "git short hash (%h): length depends on repo size"),
    (re.compile(r"--abbrev"), "git --abbrev: length depends on repo size"),
    (re.compile(r"--short"), "git --short: length depends on repo size"),
    (re.compile(r"date\.today\("), "date.today(): wall clock"),
    (re.compile(r"\.now\("), "datetime.now(): wall clock"),
    (re.compile(r"\b(strxfrm|strcoll|setlocale)\b"), "locale-dependent comparison"),
    (re.compile(r"\blocale\.\w+"), "locale module"),
    (re.compile(r"\bsort\s+(-\w+\s+)*[^|]*\|"), "shell sort (locale-dependent)"),
]
# Exceptions that cannot carry the marker because the generator is outside this card's owns. Remove once status.py carries `# env-ok:`.
ALLOW = {("tools/backlog/status.py", r"\.now\("): "as_json 'generated' timestamp: json subcommand only, never in the STATUS block"}
MARK = re.compile(r"#\s*env-ok:\s*\S")

MATRIX = {
    "abbrev": ["7", "9", "12"],
    "TZ": ["UTC", "America/New_York"],
    "LC_ALL": ["C", "C.UTF-8"],
    "PYTHONHASHSEED": ["0", "1"],
}
CMDS = [
    ("status", ["tools/backlog/status.py", "status"]),
    ("cards", ["tools/backlog/cards_md.py"]),
    ("regen", ["tools/sharedgen/sharedgen.py", "regen"]),
]


def combos():
    """Baseline, each factor flipped alone, and everything flipped at once (7 runs; the full product is 24 and takes minutes)."""
    keys = list(MATRIX)
    base = [MATRIX[k][0] for k in keys]
    out = [tuple(base)]
    for i, k in enumerate(keys):
        for v in MATRIX[k][1:]:
            c = list(base)
            c[i] = v
            out.append(tuple(c))
    out.append(tuple(MATRIX[k][-1] for k in keys))
    return out


def lint(root):
    bad = []
    for rel in GENERATORS:
        with open(os.path.join(root, rel), encoding="utf-8") as fh:
            lines = fh.read().splitlines()
        for i, ln in enumerate(lines):
            code = ln
            for pat, why in FORBIDDEN:
                if pat.search(code) and (rel, pat.pattern) not in ALLOW and not (MARK.search(ln) or (i > 0 and MARK.search(lines[i - 1]))):
                    bad.append("%s:%d: %s: %s" % (rel, i + 1, why, ln.strip()))
    return bad


def git(cwd, *a, env=None):
    return subprocess.run(["git", "-C", cwd] + list(a), capture_output=True, text=True, env=env)


def run_env(clone, abbrev, tz, lc, seed):
    env = {k: v for k, v in os.environ.items() if k not in ("LANG", "LANGUAGE") and not k.startswith("LC_") and not k.startswith("GIT_")}
    env.update({"TZ": tz, "LC_ALL": lc, "PYTHONHASHSEED": seed, "GIT_CONFIG_COUNT": "1", "GIT_CONFIG_KEY_0": "core.abbrev", "GIT_CONFIG_VALUE_0": abbrev})
    git(clone, "checkout", "-q", "--", ".")
    git(clone, "clean", "-fdq")
    out = {}
    for name, argv in CMDS:
        r = subprocess.run([sys.executable, "-I"] + argv, cwd=clone, capture_output=True, text=True, env=env)
        out[name] = (r.returncode, r.stdout, r.stderr if r.returncode else "")
    files = git(clone, "status", "--porcelain", "--untracked-files=all", env=env).stdout.splitlines()
    for ln in sorted(files):
        p = ln[3:]
        with open(os.path.join(clone, p), "rb") as fh:
            out["file:" + p] = fh.read()
    return out


class T(unittest.TestCase):
    def test_lint_clean(self):
        self.assertEqual(lint(REPO), [])

    def test_lint_catches(self):
        with tempfile.TemporaryDirectory() as d:
            for rel in GENERATORS:
                os.makedirs(os.path.join(d, os.path.dirname(rel)), exist_ok=True)
                open(os.path.join(d, rel), "w").write("x = 1\n")
            open(os.path.join(d, GENERATORS[1]), "w").write('a = "git log --format=%h"\nb = date.today()  # env-ok: test\n# env-ok: why\nc = datetime.now()\nd = x.now()\n')
            bad = lint(d)
            self.assertEqual(len(bad), 2, bad)

    def test_matrix_identical(self):
        with tempfile.TemporaryDirectory() as d:
            clone = os.path.join(d, "clone")
            r = subprocess.run(["git", "clone", "-q", "--no-hardlinks", REPO, clone], capture_output=True, text=True)
            if r.returncode:
                self.skipTest("clone failed: " + r.stderr)
            base = None
            for combo in combos():
                res = run_env(clone, *combo)
                for k, v in res.items():
                    if k in dict(CMDS):
                        self.assertEqual(v[0], 0, "%s failed under %s: %s" % (k, combo, v[2][-300:]))
                if base is None:
                    base, base_combo = res, combo
                    continue
                self.assertEqual(sorted(res), sorted(base), "files written differ: %s vs %s" % (combo, base_combo))
                for k in base:
                    self.assertEqual(res[k], base[k], "generator output %r differs between %s and %s (see docs/probes/red-main-statusgen-2026-12-20.md)" % (k, base_combo, combo))


if __name__ == "__main__":
    unittest.main()
