"""frontmatter() must not treat a folded-scalar continuation starting with a dash as a list item."""
import os, sys, unittest

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import status


class T(unittest.TestCase):
    def test_folded_title_dash_line(self):
        t = "---\nid: TASK-1\ntitle: >-\n  orphanfix: x\n  --data after the word\nowns:\n  - a/b\n  - c\n---\nbody\n"
        d, body = status.frontmatter(t)
        self.assertEqual(d["title"], "orphanfix: x --data after the word")
        self.assertEqual(d["_folded"], ["title"])
        self.assertEqual(d["owns"], ["a/b", "c"])
        self.assertEqual(body, "body\n")

    def test_check_parse_uses_it(self):
        import tempfile, check
        t = "---\nid: TASK-1\ntitle: >-\n  c: x\n  --y\nlabels:\n  - bot\nowns: []\nstatus: Done\n---\nbody\n"
        with tempfile.NamedTemporaryFile("w", suffix=".md") as f:
            f.write(t)
            f.flush()
            fm = check.parse(f.name)
        self.assertEqual((fm["title"], fm["status"], fm["_folded"]), ("c: x --y", "Done", ["title"]))
        self.assertEqual((fm["_lists"]["labels"], fm["_lists"]["owns"]), (["bot"], []))


if __name__ == "__main__":
    unittest.main()
