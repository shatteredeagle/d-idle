"""tsd4: the auralen calc (frames) game.exe's calc machine (FUN_00646ca0) gives the 11 curse and Taunt skills at skill
levels 1..30, as a Python dict literal (character level 30, no masteries, no synergy: the floor of what a character gets).
    tools/emu/run-on-worker.sh tsd4_lentab.py"""
import nec_calc
import skill_damage

SKILLS = (66, 71, 72, 76, 77, 82, 87, 91, 309, 310, 137)


def main():
    o = skill_damage.Oracle()
    print("LEN = {")
    for sid in SKILLS:
        row = [int(nec_calc.run(o, sid, lvl, 30, [0, 0, 0, 0], [])[12]) for lvl in range(1, 31)]
        print(f"    {sid}: {row},")
    print("}")


main()
