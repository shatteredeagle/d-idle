"""frontmatter() must not treat a folded-scalar continuation starting with a dash as a list item."""
import os, sys, unittest

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import status


class T(unittest.TestCase):
    def test_folded_title_dash_line(self):
        t = "---\nid: TASK-1\ntitle: >-\n  orphanfix: x\n  --data after the word\nowns:\n  - a/b\n  - c\n---\nbody\n"
        d, body = status.frontmatter(t)
        self.assertEqual(d["title"], ">-")
        self.assertEqual(d["owns"], ["a/b", "c"])
        self.assertEqual(body, "body\n")


if __name__ == "__main__":
    unittest.main()
