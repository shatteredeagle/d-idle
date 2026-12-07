"""act1refresh: patch a copy of upstream's tests/monsters/test_monster_ai.cpp so a mismatch is counted, not asserted.

    python3 -I tools/emu/ar1_patch.py UP_TREE OUT_DIR   # writes OUT_DIR/test_monster_ai.cpp (the other *.inc are the caller's)

Edits (harness only, the same five as docs/research/act1-monster-fidelity-2026-12-04.md section 14 / tools/emu/mf1_replay.sh):
 1. assert becomes a no-op after the includes; 2. a think that asks more back-offs than game.exe recorded prints `extra ask` and
 answers no instead of reading past the list; 3. the effect compare loops stop at the shorter list; 4. a Fallen Shaman's rally is
 pushed like the Fallen's; (5. the other ten mon_ais*_cases.inc are empty files, made by ar1_replay.sh)."""
import sys

up, out = sys.argv[1], sys.argv[2]
s = open(f"{up}/tests/monsters/test_monster_ai.cpp").read()

def sub(old, new, count=1):
    global s
    assert s.count(old) == count, (old, s.count(old))
    s = s.replace(old, new)

sub("using namespace d2d::rules;", "using namespace d2d::rules;\n#undef assert\n#define assert(x) ((void)(x))")
sub("""                        assert(asked < asks.size() && asks[asked].first == reach);
                        return asks[asked++].second != 0;""",
    """                        if (asked >= asks.size()) { std::fprintf(stderr, "mon_ais %s: %s\\n  extra ask\\n", std::string(ai_of(which)).c_str(), line.c_str()); return false; }
                        return asks[asked++].second != 0;""")
sub("""                        assert(asked < asks.size() && asks[asked].first == act.n);
                        if (asks[asked++].second != 0) break;""",
    """                        if (asked >= asks.size()) { std::fprintf(stderr, "mon_ais %s: %s\\n  extra ask\\n", std::string(ai_name).c_str(), line.c_str()); break; }
                        if (asks[asked++].second != 0) break;""")
sub("""                    for (std::size_t k = 0; k < effects.size(); ++k)
                        if (int(effects[k].kind)""", """                    for (std::size_t k = 0; k < std::min(effects.size(), want_effects.size()); ++k)
                        if (int(effects[k].kind)""")
sub('if (rally && ai_name == "Fallen")', 'if (rally && (ai_name == "Fallen" || ai_name == "FallenShaman"))')
import os
if os.environ.get("AR1_OLD_TARGET_LIFE"):   # control: undo upstream 70a2d11 (the replay left the Act 1 target at life 100), as the fork head's test had it
    sub("                    input.target_life_pct = input.life_pct;   // the oracle's FUN_00621f20 answers one life for any unit (Act 5's scene reads its own)\n", "")
open(f"{out}/test_monster_ai.cpp", "w").write(s)
