import os, subprocess, sys, tempfile, unittest, collections
HERE = os.path.dirname(os.path.abspath(__file__))
TOOL = os.path.join(HERE, "handoff_compact.py")

def run(*a):
    return subprocess.run([sys.executable, "-I", TOOL, *a], capture_output=True, text=True, check=True)

class T(unittest.TestCase):
    def test_compact(self):
        with tempfile.TemporaryDirectory() as d:
            lines = []
            for i in range(1000):
                if i in (100, 400):
                    lines.append(f"## HANDOFF {i}\n")
                elif i == 450:
                    lines.append("## other\n")
                else:
                    lines.append(f"line {i}\n")
            orig = "".join(lines)
            f = os.path.join(d, "h.md"); arch = os.path.join(d, "arch")
            open(f, "w").write(orig)
            run(f, "--keep-tail", "50", "--archive", arch)
            kept = open(f).read().splitlines(keepends=True)
            af = os.path.join(arch, os.listdir(arch)[0])
            moved = open(af).read().splitlines(keepends=True)
            self.assertEqual(collections.Counter(kept + moved), collections.Counter(lines))
            self.assertLess(len(kept), 400)
            self.assertIn("## HANDOFF 400\n", kept)
            self.assertNotIn("## HANDOFF 100\n", kept)
            self.assertIn("line 999\n", kept)
            self.assertIn("line 100\n".replace("100", "99"), moved)
            # idempotent
            run(f, "--keep-tail", "50", "--archive", arch)
            self.assertEqual(open(f).read().splitlines(keepends=True), kept)
            self.assertEqual(open(af).read().splitlines(keepends=True), moved)

    def test_small_file_untouched(self):
        with tempfile.TemporaryDirectory() as d:
            f = os.path.join(d, "h.md"); open(f, "w").write("a\nb")
            run(f, "--archive", os.path.join(d, "x"))
            self.assertEqual(open(f).read(), "a\nb")

if __name__ == "__main__":
    unittest.main()
