#!/usr/bin/env python3
"""act3fid: mode_rates.py cases with the MonStats class drawn from a list of rows (the Act 3 classes) instead of all 734.
    python3 -I mf3_modegen.py N SEED ROWS_FILE < /dev/null   (needs tools/emu of the fork head on PYTHONPATH for mode_rates)
Everything but field 0 is mode_rates.py gen's own draw (same seed -> same other fields)."""
import io
import random
import sys
from contextlib import redirect_stdout

import mode_rates

n, seed, rows_file = int(sys.argv[1]), int(sys.argv[2]), sys.argv[3]
rows = [int(x) for x in open(rows_file).read().split()]
buf = io.StringIO()
with redirect_stdout(buf):
    mode_rates.gen(n, seed)
pick = random.Random(seed ^ 0xA3)
for line in buf.getvalue().splitlines():
    f = line.split()
    f[0] = str(pick.choice(rows))
    print(" ".join(f))
