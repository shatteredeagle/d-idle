#!/usr/bin/env python3
"""Decide how much of tools/ci/check.sh runs: prints `full` or `light` (R1 #4b, docs/process/backlog-hygiene.md "Check scope").

`light` skips only the checker self-tests and the env matrix of test_generators_env.py (they are pure functions of the checkers,
the generators and their fixtures, so a diff that touches none of those cannot change their result). Everything that judges the
branch's own content still runs. `full` is the default: it is printed whenever the answer is not certain.

  python3 -I tools/ci/checkscope.py [--base REF] [--files F...]   exit 0 always; stdout is the verdict

Full when: FULL_CHECKS=1 (the nightly run sets it); main CI without a base (GITHUB_REF is refs/heads/main and PG_BASE is unset: a
push to main that names the head before the push in PG_BASE is judged by its diff like a branch, card cifast H3), or HEAD is the base; the base or the diff cannot be read; the
diff is empty; or any changed path starts with a SCOPE_PREFIXES entry (see SCOPE_PREFIXES) or is one
of SCOPE_FILES. Standard library only.
"""
import argparse
import os
import subprocess
import sys

# tools/ covers the checkers, their self-tests and every generator (status.py, cards_md.py, build_index.py, sharedgen.py).
SCOPE_PREFIXES = ("tools/", "data/seeds/", "data/heroes/", "data/darklaunch", "internal/plandata/", "ui/tools/", ".github/", "lanes/")
# data/heroes + internal/plandata: hero-kit self-test reads real kits; data/darklaunch*, docs/knobs.md: darklaunch self-test reads the real ledger and cap.
SCOPE_FILES = ("go.mod", "backlog/config.yml", "docs/knobs.md")


def touches_scope(files):
    return any(f.startswith(SCOPE_PREFIXES) or f in SCOPE_FILES for f in files)


def verdict(files, forced=False, on_main=False):
    if forced or on_main or not files:
        return "full"
    return "full" if touches_scope(files) else "light"


def git(*a):
    r = subprocess.run(["git"] + list(a), capture_output=True, text=True)
    return r.stdout.strip() if r.returncode == 0 else None


def changed_files(base):
    d = git("diff", "--name-only", base, "HEAD")
    st = git("status", "--porcelain")
    if d is None or st is None:
        return None
    return sorted({x for x in d.splitlines() if x} | {ln[3:].split(" -> ")[-1].strip('"') for ln in st.splitlines() if len(ln) > 3})


def find_base(explicit):
    for ref in ([explicit] if explicit else []) + [os.environ.get("PG_BASE"), "origin/main", "main"]:
        if ref and git("rev-parse", "--verify", "-q", ref + "^{commit}"):
            mb = git("merge-base", "HEAD", ref)
            if mb:
                return mb
    return None


def main(argv):
    ap = argparse.ArgumentParser(description=__doc__)
    ap.add_argument("--base")
    ap.add_argument("--files", nargs="*", help="decide on this list instead of a git diff (tests)")
    a = ap.parse_args(argv)
    forced = os.environ.get("FULL_CHECKS") == "1"
    # A push to main whose CI passes PG_BASE (the pre-push head) is scoped by that diff; main without one stays full.
    on_main = os.environ.get("GITHUB_REF") == "refs/heads/main" and not os.environ.get("PG_BASE")
    if a.files is not None:
        print(verdict(a.files, forced, on_main))
        return 0
    base = find_base(a.base)
    if base is None or base == git("rev-parse", "HEAD"):
        print("full")  # no base to diff against, or this IS main
        return 0
    files = changed_files(base)
    print("full" if files is None else verdict(files, forced, on_main))
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
