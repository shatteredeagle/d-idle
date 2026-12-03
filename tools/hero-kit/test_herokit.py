"""Unit tests of herokit.py. Run: python3 -I -m unittest discover -s tools/hero-kit"""
import copy
import json
import os
import struct
import subprocess
import sys
import tempfile
import unittest

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import herokit as hk  # noqa: E402

ROOT = hk.ROOT


def kit(name):
    return hk.load_json(os.path.join(ROOT, "data", "heroes", name + ".json"))


def make_save(size=800, fill=7):
    b = bytearray([fill]) * size
    struct.pack_into("<I", b, 0, hk.SIGNATURE)
    struct.pack_into("<I", b, 8, size)
    struct.pack_into("<I", b, 12, hk.checksum(bytes(b)))
    return bytes(b)


class SaveRule(unittest.TestCase):
    def test_valid_and_each_failure(self):
        good = make_save()
        self.assertIsNone(hk.save_invalid(good))
        self.assertIn("zero", hk.save_invalid(b""))
        self.assertIn("header", hk.save_invalid(good[:100]))
        bad = bytearray(good)
        bad[0] = 0
        self.assertIn("signature", hk.save_invalid(bytes(bad)))
        self.assertIn("size field", hk.save_invalid(good + b"\0"))
        bad = bytearray(good)
        bad[500] ^= 1
        self.assertIn("checksum", hk.save_invalid(bytes(bad)))

    def test_checksum_ignores_its_own_field(self):
        a = bytearray(make_save())
        b = bytearray(a)
        b[12:16] = b"\xff\xff\xff\xff"
        self.assertEqual(hk.checksum(bytes(a)), hk.checksum(bytes(b)))


class Templates(unittest.TestCase):
    def test_repo_templates_validate(self):
        for p in hk.kit_files():
            errs, _ = hk.validate(hk.load_json(p))
            self.assertEqual(errs, [], p)

    def test_two_builds_evidence(self):
        # Paladin played clone and Sorceress created: the rule holds for both classes.
        self.assertEqual(hk.evidence_class(kit("k1-doofer-clone")), ("behaviour", "behaviour"))
        self.assertEqual(hk.evidence_class(kit("k2-act2-sorc")), ("mechanics-only", "mechanics-only"))
        _, tags = hk.validate(kit("k2-act2-sorc"))
        self.assertIn("CHEATED", tags)

    def test_clone_with_write_refused(self):
        t = kit("k1-doofer-clone")
        t["writes"] = [{"verb": "gold", "value": 1, "reason": "x"}]
        self.assertTrue(any("zero writes" in e for e in hk.validate(t)[0]))

    def test_labplayed_never_from_a_gear_run(self):
        t = kit("k2l-act2-sorc-labplayed")
        t["source"]["run"] = "job/sorceress.earned-act2/Sorceress/11"
        t["source"]["run_setup"] = "EARNED"
        self.assertFalse(any("gear" in e or "run_setup" in e for e in hk.validate(t)[0]))
        for setup, tags in (("SETUP-EQUIPPED", []), ("EARNED", ["gear_tier=Sorceress/T18"]), ("EARNED", ["GEAR-TIER"]), ("", [])):
            u = copy.deepcopy(t)
            u["source"]["run_setup"], u["source"]["run_setup_tags"] = setup, tags
            self.assertTrue(any("run_setup" in e or "gear" in e for e in hk.validate(u)[0]), (setup, tags))

    def test_clone_needs_backup_and_no_vault(self):
        t = kit("k1-doofer-clone")
        t["source"]["backup"] = "live"
        t["source"]["state_files"].append("vaults/Doofer/store.json")
        errs = hk.validate(t)[0]
        self.assertTrue(any("backup" in e for e in errs))
        self.assertTrue(any("never copied" in e for e in errs))

    def test_created_write_without_reason(self):
        t = kit("k2-act2-sorc")
        t["writes"][0]["reason"] = " "
        self.assertTrue(any("reason" in e for e in hk.validate(t)[0]))

    def test_created_cannot_close_behaviour(self):
        t = kit("k2-act2-sorc")
        t["serves"].append({"row": "x", "effect": "close", "criteria": "behaviour", "combat": True})
        self.assertTrue(any("cannot close" in e for e in hk.validate(t)[0]))

    def test_created_impossible_gold_and_level(self):
        t = kit("k2-act2-sorc")
        t["hero"]["gold"] = 10 ** 6
        t["hero"]["clvl"] = 60
        errs, tags = hk.validate(t)
        self.assertIn("IMPOSSIBLE", tags)
        self.assertEqual(errs, [])

    def test_impossible_stats_paladin_and_sorceress(self):
        for name, cls in (("k3-nm-gate", "paladin"), ("k2-act2-sorc", "sorceress")):
            t = kit(name)
            base = sum(hk.rules()["classes"][cls].values())
            t["build_spec"]["spec_snapshot"] = {"stats": {"strength": base + 5 * t["hero"]["clvl"] + 100}}
            self.assertIn("IMPOSSIBLE", hk.validate(t)[1], name)

    def test_quest_points_per_quest_and_difficulty(self):
        fx = hk.facts()
        # Act 2 hero: Den and Radament may both be taken (the old count gave Act 1 only).
        self.assertEqual(hk.quest_points({"difficulty": "normal", "act": 2}, fx)[:2], (0, 2))
        # Nightmare Act 1 hero: all of Normal (5 stat, 4 skill) plus the Nightmare Den.
        self.assertEqual(hk.quest_points({"difficulty": "nightmare", "act": 1}, fx)[:2], (5, 5))
        self.assertEqual(hk.quest_points({"quests_taken": {"normal": ["den_of_evil"], "hell": ["izual"]}}, fx)[:2], (0, 3))
        self.assertEqual(hk.quest_points({"quests_taken": {"normal": ["andariel"]}}, fx)[2], ["normal:andariel"])

    def test_no_false_impossible_from_quest_undercount(self):
        for cls, kitname in (("sorceress", "k2-act2-sorc"), ("paladin", "k3-nm-gate")):
            t = kit(kitname)
            t["hero"].update({"difficulty": "nightmare", "act": 2, "clvl": 40})
            # every point a legit NM Act 2 hero can hold: 39 levels + Normal 4 + NM Den and Radament 2
            t["build_spec"]["spec_snapshot"] = {"skills": {"x": 39 + 4 + 2}}
            self.assertNotIn("IMPOSSIBLE", hk.validate(t)[1], cls)
            t["build_spec"]["spec_snapshot"] = {"skills": {"x": 39 + 4 + 2 + 1}}
            self.assertIn("IMPOSSIBLE", hk.validate(t)[1], cls)
            t["hero"]["quests_taken"] = {"normal": ["den_of_evil"]}
            t["build_spec"]["spec_snapshot"] = {"skills": {"x": 39 + 2}}
            self.assertIn("IMPOSSIBLE", hk.validate(t)[1], cls)

    def test_k2_prose_matches_plan_budget(self):
        t = kit("k2-act2-sorc")
        _, skills = hk.plan_spec(hk.plan_rows(t["build_spec"]["plan"]), t["hero"]["clvl"])
        # the prose count comes from the plan table, not a hand-typed number
        self.assertIn("Charged Bolt x%d" % skills["Charged Bolt"], t["build_spec"]["skill_order"])
        self.assertNotIn("Warmth", skills)
        self.assertLessEqual(sum(skills.values()), t["hero"]["clvl"] - 1 + hk.quest_points(t["hero"], hk.facts())[1])

    def test_played_implausible_is_an_error(self):
        t = kit("k1-doofer-clone")
        t["hero"]["clvl"] = 70
        self.assertTrue(any("implausible" in e for e in hk.validate(t)[0]))

    def test_spec_differs_makes_combat_mechanics_only(self):
        t = kit("k1-doofer-clone")
        t["build_spec"]["spec_snapshot"] = {"stats": {"strength": 25, "dexterity": 20, "vitality": 25, "energy": 15}, "skills": {}}
        self.assertTrue(hk.spec_match(t).startswith("differs"))
        self.assertEqual(hk.evidence_class(t), ("behaviour", "mechanics-only"))

    def test_spec_matching_plan(self):
        t = kit("k1-doofer-clone")
        table = hk.plan_rows("paladin-normal30-v2")
        stats, skills = hk.plan_spec(table, 19)
        base = hk.rules()["classes"]["paladin"]
        t["build_spec"]["spec_snapshot"] = {"stats": {k: base[k] + stats.get(k, 0) for k in base}, "skills": skills}
        self.assertEqual(hk.spec_match(t), "match")

    def test_unknown_spec_beyond_act1_is_mechanics_for_combat(self):
        t = kit("k1-doofer-clone")
        t["hero"]["act"] = 2
        self.assertEqual(hk.evidence_class(t), ("behaviour", "mechanics-only"))

    def test_lab_played_needs_zero_writes_after_start(self):
        t = kit("k2l-act2-sorc-labplayed")
        t["source"]["writes_after_start"] = 3
        self.assertTrue(any("writes_after_start" in e for e in hk.validate(t)[0]))

    def test_plan_wrong_class(self):
        t = kit("k2-act2-sorc")
        t["build_spec"]["plan"] = "paladin-normal30-v2"
        self.assertTrue(any("is for paladin" in e for e in hk.validate(t)[0]))


class Evidence(unittest.TestCase):
    heroes = [({"act2sorc", "d2play-20261201-act2sorc", "Sorkit"}, "mechanics-only", "mechanics-only", "k2"),
              ({"pal19"}, "behaviour", "mechanics-only", "k1x")]

    def test_created_line_must_say_mechanics_only(self):
        self.assertTrue(hk.line_findings("result: cube upgrade seen on act2sorc", self.heroes))
        self.assertEqual(hk.line_findings("result: cube upgrade seen on act2sorc (mechanics only)", self.heroes), [])
        self.assertTrue(hk.line_findings("result: Sorkit mechanics only, behaviour evidence for dodge", self.heroes))
        self.assertEqual(hk.line_findings("result: Sorkit mechanics only, no behaviour evidence", self.heroes), [])

    def test_combat_only_rule(self):
        self.assertEqual(hk.line_findings("result: checkpoint set on pal19", self.heroes), [])
        self.assertTrue(hk.line_findings("result: combat.missileDodge fired on pal19", self.heroes))

    def test_token_boundaries(self):
        self.assertEqual(hk.line_findings("result: act2sorcery unrelated", self.heroes), [])

    def test_repo_is_clean_and_fixture_root(self):
        self.assertEqual(hk.evidence_check(), [])
        with tempfile.TemporaryDirectory() as d:
            os.makedirs(os.path.join(d, "data", "heroes"))
            os.makedirs(os.path.join(d, "backlog", "tasks"))
            os.makedirs(os.path.join(d, "internal", "plandata"))
            for f in ("rules.json", "k2-act2-sorc.json"):
                with open(os.path.join(ROOT, "data", "heroes", f)) as s, open(os.path.join(d, "data", "heroes", f), "w") as o:
                    o.write(s.read())
            with open(os.path.join(ROOT, "internal", "plandata", "build-sorceress_normal30.json")) as s, \
                    open(os.path.join(d, "internal", "plandata", "build-sorceress_normal30.json"), "w") as o:
                o.write(s.read())
            with open(os.path.join(d, "backlog", "tasks", "task-1 - x.md"), "w") as o:
                o.write("---\nresult: Sorkit ran clean 24 h, behaviour evidence\n---\n")
            self.assertEqual(len(hk.evidence_check(d)), 1)


class FakeRun:
    """Records commands; serves docker exec reads from a dict."""

    def __init__(self, files, ls):
        self.files, self.ls, self.calls = files, ls, []

    def __call__(self, cmd, **kw):
        self.calls.append(cmd)
        text = kw.get("text")
        if cmd[:2] == ["docker", "exec"] and cmd[3] == "ls":
            return subprocess.CompletedProcess(cmd, 0, "\n".join(self.ls), "")
        if cmd[:2] == ["docker", "exec"] and cmd[3] == "cat":
            if cmd[4] not in self.files:
                return subprocess.CompletedProcess(cmd, 1, b"", b"")
            v = self.files[cmd[4]]
            return subprocess.CompletedProcess(cmd, 0, v.decode() if text else v, "")
        return subprocess.CompletedProcess(cmd, 0, "" if text else b"", "")


class Build(unittest.TestCase):
    def setUp(self):
        self.t = kit("k1-doofer-clone")
        self.t["source"]["state_files"] = ["instances/main/goals.json"]
        bd = "/data/instances/main/state/savebackups/"
        good, older = make_save(fill=3), make_save(fill=4)
        broken = bytearray(make_save(fill=5))
        broken[600] ^= 1
        self.files = {bd + "Doofer.300.d2s": bytes(broken), bd + "Doofer.200.d2s": good, bd + "Doofer.200.key": b"k",
                      bd + "Doofer.100.d2s": older, "/data/instances/main/goals.json": b"{}"}
        self.ls = ["Doofer.300.d2s", "Doofer.200.d2s", "Doofer.200.key", "Doofer.100.d2s", "last-repair.json"]
        self.good = good

    def test_newest_valid_set_skips_broken(self):
        run = FakeRun(self.files, self.ls)
        with tempfile.TemporaryDirectory() as d:
            rec = hk.build_clone(self.t, "20261201", 8971, os.path.join(d, "s"), run=run, new_sh="new.sh", sleep=lambda s: None)
            with open(os.path.join(d, "s", "save", "Doofer.d2s"), "rb") as f:
                self.assertEqual(f.read(), self.good)
            self.assertTrue(os.path.exists(os.path.join(d, "s", "save", "Doofer.key")))
            self.assertTrue(os.path.exists(os.path.join(d, "s", "state", "instances", "main", "goals.json")))
        self.assertEqual(rec["backup"], 200)
        self.assertEqual(rec["container"], "d2play-20261201-dooferb")
        last = run.calls[-1]
        self.assertEqual(last[0], "new.sh")
        self.assertIn("--seed-save", last)
        # the source is only ever read
        for c in run.calls[:-1]:
            self.assertEqual(c[:3], ["docker", "exec", "d2play-20261108"])
            self.assertIn(c[3], ("ls", "cat"))

    def test_changing_state_file_refused(self):
        seq = iter([b"{}", b'{"a":1}'])

        class Flaky(FakeRun):
            def __call__(s, cmd, **kw):
                if cmd[-1].endswith("goals.json"):
                    return subprocess.CompletedProcess(cmd, 0, next(seq), "")
                return FakeRun.__call__(s, cmd, **kw)
        with tempfile.TemporaryDirectory() as d, self.assertRaises(hk.Refused):
            hk.build_clone(self.t, "20261201", 8971, os.path.join(d, "s"), run=Flaky(self.files, self.ls), new_sh="new.sh", sleep=lambda s: None)

    def test_no_valid_set_refused(self):
        ls = ["Doofer.300.d2s"]
        with tempfile.TemporaryDirectory() as d, self.assertRaises(hk.Refused):
            hk.build_clone(self.t, "20261201", 8971, os.path.join(d, "s"), run=FakeRun(self.files, ls), new_sh="new.sh", sleep=lambda s: None)

    def test_protected_target_refused(self):
        t = copy.deepcopy(self.t)
        t["sandbox"]["short"] = "x"
        with tempfile.TemporaryDirectory() as d, self.assertRaises(hk.Refused):
            os.environ["D2_SBX_NEVER"] = "d2play-20261201-x"
            try:
                hk.build_clone(t, "20261201", 8971, os.path.join(d, "s"), run=FakeRun(self.files, self.ls), new_sh="new.sh")
            finally:
                del os.environ["D2_SBX_NEVER"]

    def test_constrained_tag(self):
        t = kit("k2-act2-sorc")
        errs, tags = hk.validate(t)
        self.assertEqual(errs, [])
        self.assertIn("CHEATED", tags)
        self.assertIn("CHEATED constrained", tags)
        self.assertNotIn("IMPOSSIBLE", tags)

    def test_impossible_is_not_constrained(self):
        t = kit("k2-act2-sorc")
        t["hero"]["gold"] = 10 ** 6
        tags = hk.validate(t)[1]
        self.assertIn("IMPOSSIBLE", tags)
        self.assertNotIn("CHEATED constrained", tags)

    def test_played_never_constrained(self):
        for name in ("k1-doofer-clone", "k2l-act2-sorc-labplayed"):
            self.assertNotIn("CHEATED constrained", hk.validate(kit(name))[1], name)

    def test_constrained_second_build(self):
        t = kit("k3-nm-gate")  # created paladin
        errs, tags = hk.validate(t)
        if t["provenance"] == "created" and not errs:
            self.assertIn("CHEATED constrained", tags)

    def test_plan_lines_per_provenance(self):
        self.assertTrue(any("--seed-save" in x for x in hk.plan_lines(kit("k1-doofer-clone"))))
        self.assertTrue(any("reason:" in x for x in hk.plan_lines(kit("k2-act2-sorc"))))
        self.assertTrue(any("writes after start: 0" in x for x in hk.plan_lines(kit("k2l-act2-sorc-labplayed"))))

    def test_cli_apply_refuses_created(self):
        self.assertEqual(hk.main(["build", "k2-act2-sorc", "--apply", "--date", "20261201", "--port", "8971"]), 1)


class Rebuild(unittest.TestCase):
    def setUp(self):
        self.ops = tempfile.mkdtemp()
        os.makedirs(os.path.join(self.ops, "tools", "play-sandbox"))
        open(os.path.join(self.ops, "tools", "play-sandbox", "new.sh"), "w").close()
        self.old = os.environ.get("D2_OPS_DIR")
        os.environ["D2_OPS_DIR"] = self.ops

    def tearDown(self):
        if self.old is None:
            os.environ.pop("D2_OPS_DIR", None)
        else:
            os.environ["D2_OPS_DIR"] = self.old

    def test_two_classes_print_ordered_steps_with_legit(self):
        for name, cls in (("k1-doofer-clone", "paladin"), ("k2-act2-sorc", "sorceress")):
            ok, lines = hk.rebuild_lines(kit(name), "20261201", "8123")
            self.assertTrue(ok, lines)
            txt = "\n".join(lines)
            self.assertIn(f"--class {cls}", txt)
            self.assertIn("--legit", txt)
            self.assertIn("provenance row", txt)
            self.assertIn("new.sh --name d2play-20261201-", txt.replace("ops repo tools/play-sandbox/", ""))
            nums = [int(x.split(".")[0]) for x in lines if x[:1].isdigit()]
            self.assertEqual(nums, sorted(nums))

    def test_missing_scenario_is_named(self):
        ok, lines = hk.rebuild_lines(kit("k2l-act2-sorc-labplayed"), "20261201", "8123")
        self.assertFalse(ok)
        self.assertTrue(any("MISSING scenario sorceress.earned-act2" in x for x in lines))

    def test_missing_plan_and_ops_script_are_named(self):
        t = kit("k1-doofer-clone")
        t["build_spec"]["plan"] = "no-such-plan"
        os.environ["D2_OPS_DIR"] = os.path.join(self.ops, "absent")
        ok, bad, _ = hk.rebuild_inputs(t)
        self.assertEqual(len(bad), 2)
        self.assertTrue(any("no-such-plan" in x for x in bad) and any("new.sh" in x for x in bad))

    def test_cli_exit_codes_and_no_side_effects(self):
        self.assertEqual(hk.main(["rebuild", "k1-doofer-clone"]), 0)
        self.assertEqual(hk.main(["rebuild", "k2l-act2-sorc-labplayed"]), 1)
        self.assertEqual(hk.main(["rebuild", "k1-doofer-clone", "--date", "bad"]), 2)


if __name__ == "__main__":
    unittest.main()
