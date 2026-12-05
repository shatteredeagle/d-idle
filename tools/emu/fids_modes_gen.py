"""fidstatic S2: cases for the existing monster mode-rate oracle (fork tools/emu/mode_rates.py, game.exe FUN_00623f50) for Andariel's
five modes. NOT RUN by the card that wrote it (emulator jobs only 23:00-07:00 EST, docs/research/boss-fidelity-static-2026-12-04.md).
  python3 fids_modes_gen.py > andy.cases
  (fork checkout) cd tools/emu && uv run python mode_rates.py game < andy.cases > andy.game      # game.exe, native FUN_00623f50
  build/tests/test_mode_rates --mode-rates < andy.cases | grep ' | ' > andy.d2d                  # d2d's rules::monster_mode_rate
  uv run python mode_rates.py compare andy.game andy.d2d                                         # `N cases, M differ`
Line: `class mode skill speed vel frw fhr fbr held ias rate68 rate69 flags` (mode_rates.py docstring). Class 156 = MonStats Id andariel (hcIdx),
Skills 164 AndrialSpray, 201 AndyPoisonBolt; AnimData speeds (D): ANNU 160, others 256; base stat 0x43 = 75 (FUN_00573cb0 0x573f16), stats 68 / 69 = 100.
Rows: default stats, then chill (stat 0x43 -50 / 68 and 69 at 50), a Slow Missiles-free speed sweep of other_animrate, FHR / IAS noise.
"""
import itertools

ANDY = 156
SPRAY, BOLT = 164, 201
MODES = {"NU": (1, 160, 0), "WL": (2, 256, 0), "GH": (3, 256, 0), "A1": (4, 256, BOLT), "A1melee": (4, 256, 0), "SC": (7, 256, SPRAY), "SQ": (14, 256, SPRAY)}
cases = []
for name, (mode, speed, skill) in MODES.items():
    for vel, r68, r69 in itertools.product((75, 25, 125), (100, 50, 150), (100, 50, 150)):
        for fhr, ias in ((0, 0), (50, 0), (0, 40)):
            cases.append((ANDY, mode, skill, speed, vel, 0, fhr, 0, 0, ias, r68, r69, 0))
for c in cases:
    print(*c)
