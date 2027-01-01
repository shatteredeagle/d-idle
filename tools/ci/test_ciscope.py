#!/usr/bin/env python3
"""Tests for ciscope.py on a synthetic module. Run: python3 -I tools/ci/test_ciscope.py"""
import os
import subprocess
import sys
import tempfile
import unittest
import unittest.mock
from pathlib import Path

HERE = Path(__file__).resolve().parent
sys.path.insert(0, str(HERE))
import ciscope  # noqa: E402

FILES = {
    "go.mod": "module m\n\ngo 1.22\n",
    "tools/lanes/lanes.tsv": "ui/\tui\nbacklog/\tboard\ndocs/upstream/\tdecomp\ndocs/\tcommons\ntools/\tops\ninternal/\tbot\ncmd/\tlab\ndata/\tbot\nrelease/\tship\n",
    "internal/low/low.go": "package low\n",
    "internal/mid/mid.go": 'package mid\n\nimport (\n\t"m/internal/low"\n)\n',
    "internal/top/top_test.go": 'package top\n\nimport _ "m/internal/mid"\n',
    "internal/alone/a.go": "package alone\n",
    "internal/alone/data.json": "{}",
    "internal/rd/rd_test.go": 'package rd\n\nvar _ = "../shared/table.json"\n',
    "internal/shared/table.json": "{}",
    "internal/didleupdate/u.go": 'package didleupdate\n\nimport _ "m/internal/low"\n',
    "cmd/didlebundle/main.go": "package main\n",
    "ui/lib/app.dart": "x",
    "docs/a.md": "x",
    "docs/upstream/b.txt": "x",
    "backlog/tasks/t.md": "x",
    "tools/x.sh": "#!/bin/sh\n",
    "data/stuff.json": "{}",
    "release/r.json": "{}",
    "main.go": "package main\n",
}


class T(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.tmp = tempfile.TemporaryDirectory()
        cls.root = cls.tmp.name
        for p, c in FILES.items():
            f = Path(cls.root, p)
            f.parent.mkdir(parents=True, exist_ok=True)
            f.write_text(c)

    @classmethod
    def tearDownClass(cls):
        cls.tmp.cleanup()

    def setUp(self):
        p = unittest.mock.patch.dict(os.environ)
        p.start()
        self.addCleanup(p.stop)
        for k in ("FULL_CHECKS", "CISCOPE_FULL", "CISCOPE_BASE"):
            os.environ.pop(k, None)

    def d(self, *files, forced=False):
        return ciscope.decide(list(files), self.root, forced)

    def test_import_graph_reverse_closure(self):
        r = self.d("internal/low/low.go")
        self.assertEqual(r["go"], "pkgs")
        self.assertEqual(set(r["go_pkgs"].split()), {"./internal/low", "./internal/mid", "./internal/top", "./internal/didleupdate"})
        self.assertEqual(r["windows"], "true")  # didleupdate imports low

    def test_leaf_only_itself(self):
        r = self.d("internal/alone/a.go")
        self.assertEqual((r["go"], r["go_pkgs"], r["windows"]), ("pkgs", "./internal/alone", "false"))

    def test_data_file_inside_package(self):
        self.assertEqual(self.d("internal/alone/data.json")["go_pkgs"], "./internal/alone")

    def test_prose_ui_board_decomp_need_no_go(self):
        for f in ("docs/a.md", "docs/upstream/b.txt", "backlog/tasks/t.md", "ui/lib/app.dart"):
            r = self.d(f)
            self.assertEqual((r["go"], r["code"]), ("none", "false"), f)

    def test_read_by_literal_path_selects_reader_only(self):
        r = self.d("internal/shared/table.json")
        self.assertEqual(set(r["go_pkgs"].split()), {"./internal/rd"})
        self.assertEqual(self.d("docs/a.md", "ui/lib/app.dart")["go"], "none")

    def test_tool_script_is_scripts_not_go(self):
        r = self.d("tools/x.sh")
        self.assertEqual((r["go"], r["scripts"], r["code"]), ("none", "true", "true"))

    def test_full_triggers(self):
        for f in ("go.mod", ".github/workflows/ci.yml", "tools/ci/test.sh", "tools/lanes/lanes.tsv", "packaging/release.sh", "main.go",
                  "data/stuff.json", "release/r.json"):
            self.assertEqual(self.d(f)["go"], "full", f)
        self.assertEqual(self.d("docs/a.md", forced=True)["go"], "full")
        self.assertEqual(ciscope.decide([], self.root)["go"], "full")

    def test_mixed_diff_unions_packages(self):
        r = self.d("internal/alone/a.go", "docs/a.md", "internal/low/low.go")
        self.assertIn("./internal/alone", r["go_pkgs"].split())
        self.assertIn("./internal/top", r["go_pkgs"].split())

    def test_deleted_go_file_outside_packages_is_not_full(self):
        self.assertEqual(self.d("gone/x.go")["go"], "none")

    def test_cli_unknown_base_is_full(self):
        out = subprocess.run([sys.executable, "-I", str(HERE / "ciscope.py"), "--root", self.root, "--base", "0" * 40],
                             capture_output=True, text=True, env=dict(os.environ)).stdout
        self.assertIn("go=full", out)

    def test_cli_files_and_github_output(self):
        go = Path(self.root, "gh_out")
        env = dict(os.environ, GITHUB_OUTPUT=str(go))
        subprocess.run([sys.executable, "-I", str(HERE / "ciscope.py"), "--root", self.root, "--files", "docs/a.md", "--github-output"],
                       capture_output=True, text=True, env=env)
        self.assertIn("go=none", go.read_text())

    def test_cli_full_checks_env_forces_full(self):
        go = Path(self.root, "gh_out_full")
        env = dict(os.environ, GITHUB_OUTPUT=str(go), FULL_CHECKS="1")
        subprocess.run([sys.executable, "-I", str(HERE / "ciscope.py"), "--root", self.root, "--files", "docs/a.md", "--github-output"],
                       capture_output=True, text=True, env=env)
        self.assertIn("go=full", go.read_text())

    def test_filter_drops_build_tag_only_packages(self):
        # real go in a tiny module: a //go:build rigs package has no GoFiles under the default tags and must not stay in a vet/test scope
        import shutil
        if not shutil.which("go"):
            self.skipTest("go is not on PATH")
        with tempfile.TemporaryDirectory() as d:
            Path(d, "go.mod").write_text("module m\n\ngo 1.21\n")
            for name, body in (("a", "package a\n"), ("rigs/r", "//go:build rigs\n\npackage r\n")):
                Path(d, name).mkdir(parents=True)
                Path(d, name, "x.go").write_text(body)
            self.assertEqual(ciscope.filter_pkgs(["./rigs/r", "./a"], d), ["./a"])
            self.assertEqual(ciscope.filter_pkgs(["./rigs/r"], d), [])
            r = subprocess.run([sys.executable, "-I", str(HERE / "ciscope.py"), "--root", d, "--filter", "./a", "./rigs/r"], capture_output=True, text=True)
            self.assertEqual(r.stdout.strip(), "./a")

    def test_filter_keeps_list_when_go_list_fails(self):
        with unittest.mock.patch("subprocess.run", side_effect=OSError):
            self.assertEqual(ciscope.filter_pkgs(["./x"]), ["./x"])


if __name__ == "__main__":
    unittest.main()
