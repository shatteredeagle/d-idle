#!/usr/bin/env python3
"""monfid2b: compare the Act 2 think bodies of the fork head with the text the covmonai2 run measured (V read of source).

    git -C FORK show f8aab0e8:components/rules/monsters.hpp > old_monsters.hpp
    python3 -I tools/emu/mf2b_thinkdiff.py old_monsters.hpp FORK/components/rules/ai/thinks/act2.hpp FORK/components/rules/ai/thinks/act1.hpp

The old file holds each think as `if (ai_name == "X") { .. }`; the head holds `Think name() { .. }` methods. Both bodies are
stripped of comments and whitespace and compared as text. A difference is printed as the replaced fragments. Read only.
It proves that the head's think TEXT is the one game.exe's think was run against; it does not run anything (a replay does: mf2b_night.md)."""
import difflib
import re
import sys

PAIRS = {"Duriel": "duriel", "Swarm": "swarm", "PinHead": "pin_head", "Mummy": "mummy", "SandLeaper": "sand_leaper",
         "ClawViper": "claw_viper", "PantherWoman": "panther_woman", "PantherJavelin": "panther_javelin", "Scarab": "scarab",
         "BatDemon": "bat_demon", "Baboon": "baboon", "SandRaider": "sand_raider", "GreaterMummy": "greater_mummy",
         "SandMaggot": "sand_maggot", "Vulture": "vulture", "SandMaggotQueen": "sand_maggot_queen", "MaggotEgg": "maggot_egg",
         "MaggotLarva": "maggot_larva", "Skeleton": "skeleton", "SkeletonBow": "skeleton_bow", "SkeletonMage": "skeleton_mage"}


def block(src, start):
    i = src.index("{", start) + 1
    depth, begin = 1, i
    while depth:
        c = src[i]
        depth += (c == "{") - (c == "}")
        i += 1
    return re.sub(r"\s+", " ", re.sub(r"//[^\n]*", "", src[begin:i - 1])).strip()


def main(old_path, *new_paths):
    old = open(old_path).read()
    new = "\n".join(open(p).read() for p in new_paths)
    for ai, fn in PAIRS.items():
        m = re.search(r'if \(ai_name == "' + ai + r'"\) \{', old)
        n = re.search(r"Think " + fn + r"\(\) \{", new)
        if not m or not n:
            print(ai, "missing", bool(m), bool(n))
            continue
        a, b = block(old, m.start()), block(new, n.start())
        if a == b:
            print(ai, "SAME")
            continue
        print(ai, "DIFF")
        for op, i1, i2, j1, j2 in difflib.SequenceMatcher(None, a, b).get_opcodes():
            if op != "equal":
                print("   ", repr(a[i1:i2]), "->", repr(b[j1:j2]))


if __name__ == "__main__":
    if len(sys.argv) < 3:
        sys.exit(__doc__)
    main(*sys.argv[1:])
