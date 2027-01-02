#!/usr/bin/env python3
"""Tests for ownscheck.py on throwaway repos. Run: python3 -I tools/ci/test_ownscheck.py"""
import datetime
import os
import shutil
import subprocess
import sys
import tempfile
import unittest

sys.dont_write_bytecode = True
HERE = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, HERE)
import ownscheck  # noqa: E402

SG = os.path.join(HERE, "..", "sharedgen", "sharedgen.py")


def card(n, name, owns, extra=""):
    return "---\nid: TASK-%d\ntitle: '%s: x'\nstatus: In Progress\nassignee:\n  - credit-runner\ncard: \"%s\"\nowns:\n%s%s---\n\n## Description\n" % (
        n, name, name, "".join('  - "%s"\n' % o for o in owns), extra)


class T(unittest.TestCase):
    def setUp(self):
        self.d = tempfile.mkdtemp()
        self.addCleanup(shutil.rmtree, self.d)
        os.makedirs(os.path.join(self.d, "tools", "sharedgen"))
        shutil.copy(SG, os.path.join(self.d, "tools", "sharedgen", "sharedgen.py"))
        self.g("init", "-q", "-b", "main")
        self.g("add", "-A")
        self.g("commit", "-qm", "base")

    def g(self, *a):
        subprocess.run(["git", "-C", self.d, "-c", "user.name=t", "-c", "user.email=t@t", *a], check=True, capture_output=True)

    def put(self, rel, text="x\n"):
        p = os.path.join(self.d, rel)
        os.makedirs(os.path.dirname(p), exist_ok=True)
        open(p, "w").write(text)

    def branch(self, name, owns, files, extra="", with_card=True):
        self.g("checkout", "-q", "-b", "agent/" + name, "main")
        if with_card:
            self.put("backlog/tasks/task-1 - %s.md" % name, card(1, name, owns, extra))
        for f in files:
            self.put(f)
        self.g("add", "-A")
        self.g("commit", "-qm", "work")
        return ownscheck.check(self.d, "main", "HEAD", "agent/" + name)

    def test_inside_owns_and_generated(self):
        f, w = self.branch("a", ["internal/a/**", "docs/a.md"], ["internal/a/x.go", "docs/a.md", "CHANGELOG.md", "docs/plan/STATUS.md", "backlog/merge-lines/a.txt"])
        self.assertEqual((f, w), ([], []))

    def test_card_rename_is_own(self):
        self.put("backlog/tasks/task-1 - a.md", card(1, "a", ["internal/a/**"]))
        self.g("add", "-A")
        self.g("commit", "-qm", "card on main")
        self.g("checkout", "-q", "-b", "agent/a")
        os.remove(os.path.join(self.d, "backlog/tasks/task-1 - a.md"))
        self.put("backlog/tasks/task-7 - a.md", card(7, "a", ["internal/a/**"], "evidence: " + "".join("line %d of a long rewritten result\n" % i for i in range(60)).replace("\n", " ") + "\n"))
        self.put("backlog/tasks/task-7 - a.md", open(os.path.join(self.d, "backlog/tasks/task-7 - a.md")).read() + "".join("body %d\n" % i for i in range(80)))
        self.put("internal/a/x.go")
        self.g("add", "-A")
        self.g("commit", "-qm", "rename card")
        f, w = ownscheck.check(self.d, "main", "HEAD", "agent/a")
        self.assertEqual((f, w), ([], []))

    def test_other_card_removal_fails(self):
        self.put("backlog/tasks/task-2 - b.md", card(2, "b", ["internal/b/**"]))
        self.put("backlog/tasks/task-1 - a.md", card(1, "a", ["internal/a/**"]))
        self.g("add", "-A")
        self.g("commit", "-qm", "other card on main")
        self.g("checkout", "-q", "-b", "agent/a")
        os.remove(os.path.join(self.d, "backlog/tasks/task-2 - b.md"))
        self.g("add", "-A")
        self.g("commit", "-qm", "work")
        f, _ = ownscheck.check(self.d, "main", "HEAD", "agent/a")
        self.assertEqual(len(f), 1)
        self.assertIn("task-2", f[0])

    def test_outside_owns_fails(self):
        f, _ = self.branch("a", ["internal/a/**"], ["internal/a/x.go", "internal/b/y.go"])
        self.assertEqual(len(f), 1)
        self.assertIn("internal/b/y.go", f[0])

    def test_warn_window(self):
        self.branch("a", ["internal/a/**"], ["internal/b/y.go"])
        f, w = ownscheck.check(self.d, "main", "HEAD", "agent/a", "2026-12-01", datetime.date(2026, 11, 25))
        self.assertEqual((len(f), len(w)), (0, 1))
        f, w = ownscheck.check(self.d, "main", "HEAD", "agent/a", "2026-12-01", datetime.date(2026, 12, 2))
        self.assertEqual((len(f), len(w)), (1, 0))

    def test_adr_needs_allow_even_when_owned(self):
        f, _ = self.branch("a", ["docs/adr/**", "docs/decisions.md"], ["docs/adr/0030-x.md", "docs/decisions.md", "GLOSSARY.md"])
        self.assertEqual(len([x for x in f if "guarded path" in x]), 3)

    def test_adr_allowed_with_marker(self):
        f, _ = self.branch("a", ["docs/adr/**", "docs/decisions.md"], ["docs/adr/0030-x.md", "docs/decisions.md"], extra="allow-adr: true\n")
        self.assertEqual(f, [])

    DEC = "# Decisions\n\n## Current truth (x)\n\n- one\n- two\n\n## 2026-11-07 old\n\nline\n"

    def dec_branch(self, new_text, extra=""):
        self.g("checkout", "-q", "main")
        self.put("docs/decisions.md", self.DEC)
        self.g("add", "-A")
        self.g("commit", "-qm", "dec")
        self.g("checkout", "-q", "-b", "agent/d", "main")
        self.put("backlog/tasks/task-1 - d.md", card(1, "d", ["docs/decisions.md"], extra))
        self.put("docs/decisions.md", new_text)
        self.g("add", "-A")
        self.g("commit", "-qm", "work")
        f, _ = ownscheck.check(self.d, "main", "HEAD", "agent/d")
        return [x for x in f if "guarded path" in x]

    def test_decisions_append_passes(self):
        self.assertEqual(self.dec_branch(self.DEC + "\n## 2027-01-01 new\n\nmore\n"), [])

    def test_decisions_insert_before_truth_block_passes(self):
        self.assertEqual(self.dec_branch(self.DEC.replace("\n## 2026-11-07", "\n## 2027-01-01 new\n\nmore\n\n## 2026-11-07")), [])

    def test_decisions_edit_fails(self):
        self.assertEqual(len(self.dec_branch(self.DEC.replace("line", "changed"))), 1)

    def test_decisions_delete_fails(self):
        self.assertEqual(len(self.dec_branch(self.DEC.replace("\nline\n", ""))), 1)

    def test_decisions_truth_insert_fails(self):
        self.assertEqual(len(self.dec_branch(self.DEC.replace("- two\n", "- two\n- three\n"))), 1)

    def test_decisions_budget_exempt_line_appended_fails(self):
        # fails before the decappend hole was closed: a plain append outside the block was admitted for any card
        line = "\n## 2027-01-04 x\n\n- BUDGET-EXEMPT: card=d counter=K\n"
        self.assertEqual(len(self.dec_branch(self.DEC + line)), 1)

    def test_decisions_budget_exempt_line_inside_block_fails_without_allow_adr(self):
        self.assertEqual(len(self.dec_branch(self.DEC.replace("- two\n", "- two\n- budget-exempt: card=d counter=K\n"))), 1)

    def test_decisions_budget_exempt_line_with_allow_adr_passes(self):
        line = "- BUDGET-EXEMPT: card=d counter=K\n"
        self.assertEqual(self.dec_branch(self.DEC.replace("- two\n", "- two\n" + line), extra="allow-adr: true\n"), [])

    def test_decisions_allow_adr_passes_edit(self):
        self.assertEqual(self.dec_branch(self.DEC.replace("line", "changed"), extra="allow-adr: true\n"), [])

    def test_no_card_warns_but_guards(self):
        f, w = self.branch("a", [], ["docs/decisions.md", "internal/z.go"], with_card=False)
        self.assertEqual(len(f), 1)
        self.assertEqual(len(w), 1)

    def test_contracts_list_is_allowed(self):
        f, _ = self.branch("a", ["internal/a/**"], ["internal/a/x.go", "docs/contracts/c.md"], extra="contracts:\n  - docs/contracts/c.md\n")
        self.assertEqual(f, [])

    def group(self, files, third=None):
        """Branch agent/g with two cards (branch: agent/g) owning internal/a and internal/b; `third` adds a card of another branch."""
        self.g("checkout", "-q", "-b", "agent/g", "main")
        self.put("backlog/tasks/task-1 - g1.md", card(1, "g1", ["internal/a/**"], "branch: agent/g\n"))
        self.put("backlog/tasks/task-2 - g2.md", card(2, "g2", ["internal/b/"], "branch: \"agent/g\"\n"))
        if third:
            self.put("backlog/tasks/task-3 - g.md", card(3, "g", ["internal/c/"], "branch: agent/other\n"))
        for f in files:
            self.put(f)
        self.g("add", "-A")
        self.g("commit", "-qm", "work")
        return ownscheck.check(self.d, "main", "HEAD", "agent/g")

    def test_branch_group_union_of_owns(self):
        self.assertEqual(self.group(["internal/a/x.go", "internal/b/y.go"]), ([], []))

    def test_branch_group_outside_every_card_fails(self):
        f, _ = self.group(["internal/a/x.go", "internal/c/z.go"], third=True)
        # the other branch's card file is not part of the group either
        self.assertEqual(sorted(x.split(":")[0] for x in f), ["backlog/tasks/task-3 - g.md", "internal/c/z.go"])
        self.assertIn("g1+g2", f[0])

    def test_dir_without_slash_and_sibling_test(self):
        f, _ = self.branch("a", ["cmd/d2splits", "internal/a/x.go"], ["cmd/d2splits/main.go", "cmd/d2splits/sub/z.go", "internal/a/x_test.go"])
        self.assertEqual(f, [])
        f, _ = self.branch("b", ["cmd/d2splits"], ["cmd/d2splitsx/main.go", "internal/a/y_test.go"])
        self.assertEqual(sorted(x.split(":")[0] for x in f), ["cmd/d2splitsx/main.go", "internal/a/y_test.go"])

    def test_new_card_file_of_own_card(self):
        self.g("checkout", "-q", "-b", "agent/n", "main")
        self.put("backlog/tasks/task-1 - n.md", card(1, "n", ["internal/n/"], "branch: agent/n\n"))
        self.put("backlog/tasks/task-9 - n.md", card(9, "n", ["internal/n/"], "branch: agent/other\n"))
        self.put("backlog/tasks/task-8 - m.md", card(8, "m", ["internal/m/"], "branch: agent/other\n"))
        self.g("add", "-A")
        self.g("commit", "-qm", "work")
        f, _ = ownscheck.check(self.d, "main", "HEAD", "agent/n")
        self.assertEqual([x.split(":")[0] for x in f], ["backlog/tasks/task-8 - m.md"])

    def test_guard_unchanged_for_dir_without_slash(self):
        f, _ = self.branch("a", ["docs/adr", "docs"], ["docs/adr/0031-x.md"])
        self.assertEqual(len([x for x in f if "guarded path" in x]), 1)

    def test_main_is_skipped(self):
        self.assertEqual(ownscheck.main(["--root", self.d, "--base", "main", "--branch", "main"]), 0)


if __name__ == "__main__":
    unittest.main()
