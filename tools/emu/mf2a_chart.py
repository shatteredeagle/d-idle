#!/usr/bin/env python3
"""monfid2a: writes docs/research/data/act2-a-fidelity-chart.json (the Act 2 part A chart data) from the table below.

    python3 -I tools/emu/mf2a_chart.py > docs/research/data/act2-a-fidelity-chart.json

Schema (the Act 1 chart schema from its description): families x layers, one cell each {v, tag, n, note}; v is MATCH / DEVIATES /
UNTESTED / NA, tag is V run / V read / S / I / U (D for table-derived), n a count or null, note one line; each family also carries
killShare (percent of the desert-class kills in the bot logs, I) and spawnShare (percent of the Rocky Waste .. Canyon units by a
Rarity x group-size model, I; Valley of Snakes has no usable population row, so it is not in the denominator). Only data."""
import json

LAYERS = ["stats", "think", "wake", "melee", "cadence", "missiles", "status", "regen", "velocity", "special", "uniques"]


def c(v, tag, n=None, note=""):
    return {"v": v, "tag": tag, "n": n, "note": note}


STATS = c("MATCH", "V run", 85213, "monster-stats-trace R3: Act 1 and 2 Normal units, 242,220 row cases, 0 differ")
WAKE = c("MATCH", "V run", 141088, "mon-wake-trace: wake radius and aidel cadence, 0 differ (55,268 more for the think cadence)")
CAD = c("UNTESTED", "S", 100000, "mode rate 100,000 and get-hit length 110,836 cases 0 differ (V run, Act 1 night run); action frame D, fight loop U")
REGEN = c("MATCH", "V read", None, "head sets monster_regen at spawn and applies it each frame (fight/strike.cpp:1031); row DamageRegen 2 to 5")
VEL = c("MATCH", "V run", 122646, "fid-monster-move: velocity 122,646 cases x 2 seeds, 0 mismatches (S); head base 75 percent")
STAT = c("UNTESTED", "S", None, "freeze, chill, Static Field equal (V run, MA11); poison and stun not re-run; curse put rule differs (54,685 of 100,000)")
UNIQ = c("UNTESTED", "S", 157618, "mod inits 157,618 cases 0 differ (S); runtime effects (death explosion, spark per hit, teleport, volley) never compared")
NAM = c("NA", "D", None, "no missile slot")


def thinkold(ai, n=1500, note=""):
    return c("MATCH", "V run", n, f"{ai}: game.exe think vs upstream f8aab0e82 mon_think, 0 differ (covmonai2); head by I (no commit since names it; CI corpus S)" + note)


F = [
 dict(id="D1", ids="zombie5", name="Plague Bearer (Lost City; Dark Elder row)", ai="Zombie", killShare=6.8, spawnShare=7.3, verdict="UNTESTED",
  cells=dict(stats=STATS, think=c("MATCH", "V run", 3000, "Zombie at the fork head, night run 2026-12-04: 649 before, 0 after"), wake=WAKE,
   melee=c("UNTESTED", "D", None, "physical roll V run 100,000 0 differ; the poison side part (El A1, chance 50) roll unit and length not run (monsterhit D5)"),
   cadence=CAD, missiles=NAM, status=STAT, regen=REGEN, velocity=VEL,
   special=c("NA", "D", None, "no skill; runs when aware inside aip2 (Vel 1, Run 5)"), uniques=UNIQ)),
 dict(id="D2", ids="brute4", name="Crusher (Canyon of the Magi)", ai="Brute", killShare=0.0, spawnShare=6.0, verdict="MATCH",
  cells=dict(stats=STATS, think=c("MATCH", "V run", 3000, "Brute at the fork head: 1,820 before, 0 after"), wake=WAKE,
   melee=c("MATCH", "V run", 100000, "no side part; A1 and A2 rows"), cadence=CAD, missiles=NAM, status=STAT, regen=REGEN, velocity=VEL,
   special=c("NA", "D", None, "runs with a pace, circle 4 in melee"), uniques=UNIQ)),
 dict(id="D3", ids="crownest3 (+ foulcrow3 laid)", name="Black Vulture Nest and Black Raptor (Far Oasis)", ai="FoulCrowNest / BloodHawk", killShare=3.0, spawnShare=3.3, verdict="DEVIATES",
  cells=dict(stats=STATS, think=c("DEVIATES", "V run", 3000, "nest end label gone vs die: 1,018 of 3,000 at head (521 of 1,500 before); Raptor (BloodHawk) 0 of 3,000"), wake=WAKE,
   melee=c("MATCH", "V run", 100000, "Raptor A1 poison side part: U (D5)"), cadence=CAD, missiles=NAM, status=STAT, regen=REGEN, velocity=VEL,
   special=c("DEVIATES", "V run", 1018, "nest ends with mode 0 + flag 0x20000 in game.exe, die in d2d; effect I (equal if 0x20000 means no loot or exp)"), uniques=UNIQ)),
 dict(id="D4", ids="sandraider2", name="Marauder (Lost City)", ai="SandRaider", killShare=2.1, spawnShare=3.1, verdict="UNTESTED",
  cells=dict(stats=STATS, think=thinkold("SandRaider", note="; CI corpus 133 cases"), wake=WAKE,
   melee=c("UNTESTED", "D", None, "S1 side part (cold, chance 100) of Fire Hit not run"), cadence=CAD, missiles=NAM, status=STAT, regen=REGEN, velocity=VEL,
   special=c("UNTESTED", "V read", None, "Fire Hit (srvstfunc 42, FUN_005cae40), its 0x5a / 0x5b state and overlay, walk to the nearest ally under aip1 percent life: head V read, never differenced"), uniques=UNIQ)),
 dict(id="D5", ids="sandmaggot1 sandmaggot3 maggotegg1 maggotegg3 maggotbaby1 maggotbaby3", name="Sand Maggot and Devourer with eggs and young (Far Oasis, Canyon)", ai="SandMaggot / MaggotEgg", killShare=0.9, spawnShare=3.4, verdict="UNTESTED",
  cells=dict(stats=STATS, think=thinkold("SandMaggot, MaggotEgg", note="; CI corpus 42 cases"), wake=WAKE,
   melee=c("MATCH", "V run", 100000, "A1 only"), cadence=CAD,
   missiles=c("UNTESTED", "V read", None, "goospit1 / 3 record closed at head (HitShift, element, poison units: V run 0 of 120,000 on the local branch, S missilediff); flight and poison cloud U"),
   status=STAT, regen=REGEN, velocity=VEL,
   special=c("UNTESTED", "V read", None, "MagottUp / Down / Lay (FUN_005cb170, 005cb270, 005cb300, 005cb3c0), egg hatch (FUN_005cafa0), burrow heal calc1 percent: head V read, no run"), uniques=UNIQ)),
 dict(id="D6", ids="clawviper2 clawviper3", name="Claw Viper and Salamander (Valley of Snakes)", ai="ClawViper", killShare=0.5, spawnShare=None, verdict="UNTESTED",
  cells=dict(stats=STATS, think=thinkold("ClawViper", note="; CI corpus 66 cases"), wake=WAKE,
   melee=c("UNTESTED", "D", None, "A1 lightning (clawviper2) and fire (clawviper3) side parts not run"), cadence=CAD, missiles=NAM, status=STAT, regen=REGEN, velocity=VEL,
   special=c("UNTESTED", "V read", None, "SerpentCharge (srvstfunc 31, FUN_005cf6b0) runs at Run 10 / 12 with path cap 0x14; usable gate needs a clear path mask 0xc01 (monsterskill D1): head feeds usable only for two AIs"), uniques=UNIQ)),
 dict(id="D7", ids="sandleaper1 sandleaper2 sandleaper3", name="Sand Leaper, Cave Leaper, Tomb Creeper (Rocky Waste, Dry Hills, Lost City)", ai="SandLeaper", killShare=24.2, spawnShare=10.8, verdict="UNTESTED",
  cells=dict(stats=STATS, think=thinkold("SandLeaper", note="; CI corpus 36 cases"), wake=WAKE,
   melee=c("MATCH", "V run", 100000, "A1 and A2, no side part"), cadence=CAD,
   missiles=c("UNTESTED", "V read", None, "leapknockback record (no damage, range 2)"), status=STAT, regen=REGEN, velocity=VEL,
   special=c("UNTESTED", "V run", None, "landing wait FUN_005da120 V run (leap_land_wait.py, upstream, S); leap start spot FUN_005d9d50, leaper knockback 10 vs 5 and the 15-frame think instead of GH (FUN_005a8520) V read only"), uniques=UNIQ)),
 dict(id="D8", ids="pantherwoman1..4", name="Huntress, Saber Cat, Night Tiger, Hell Cat (all four areas but Far Oasis)", ai="PantherWoman", killShare=9.9, spawnShare=15.0, verdict="MATCH",
  cells=dict(stats=STATS, think=thinkold("PantherWoman", note="; CI corpus 30 cases"), wake=WAKE,
   melee=c("MATCH", "V run", 100000, "no side part on any of the four rows"), cadence=CAD, missiles=NAM, status=STAT, regen=REGEN, velocity=VEL,
   special=c("NA", "D", None, "runs in with pace 75 (Run 10 to 13), walks to its nearest kin; both in the think (V run)"), uniques=UNIQ)),
 dict(id="D9", ids="swarm1", name="Itchies (Far Oasis)", ai="Swarm", killShare=7.4, spawnShare=9.8, verdict="UNTESTED",
  cells=dict(stats=STATS, think=thinkold("Swarm", note="; CI corpus 18 cases"), wake=WAKE,
   melee=c("UNTESTED", "D", None, "A1 stamina drain side part (chance 40) not run"), cadence=CAD, missiles=NAM, status=STAT, regen=REGEN, velocity=VEL,
   special=c("NA", "V read", None, "Swarm Move (seq 166) is never cast by the think (head comment, ai.cpp:1720)"), uniques=UNIQ)),
 dict(id="D10", ids="scarab1 scarab2 scarab4", name="Dung Soldier, Sand Warrior, Steel Weevil (Rocky Waste, Far Oasis, Canyon; Beetleburst row)", ai="Scarab", killShare=9.8, spawnShare=15.9, verdict="UNTESTED",
  cells=dict(stats=STATS, think=thinkold("Scarab", note="; CI corpus 54 cases"), wake=WAKE,
   melee=c("UNTESTED", "D", None, "A1 lightning side part (chance 20 to 25) not run"), cadence=CAD, missiles=NAM, status=STAT, regen=REGEN, velocity=VEL,
   special=c("UNTESTED", "V read", None, "Jab (do 7, FUN_005db2d0) S1 hit; leader rally command 1 sends the pack charging at pace 100; room scan reach L12 U"), uniques=UNIQ)),
 dict(id="D11", ids="mummy3", name="Embalmed (Valley of Snakes)", ai="Mummy", killShare=0.0, spawnShare=None, verdict="UNTESTED",
  cells=dict(stats=STATS, think=thinkold("Mummy", note="; CI corpus 36 cases"), wake=WAKE,
   melee=c("UNTESTED", "D", None, "A1 poison side part (chance 10, 200 frames) not run"), cadence=CAD, missiles=NAM, status=STAT, regen=REGEN, velocity=VEL,
   special=c("NA", "D", None, "none"), uniques=UNIQ)),
 dict(id="D12", ids="unraveler2", name="Guardian (Valley of Snakes)", ai="GreaterMummy", killShare=0.2, spawnShare=None, verdict="UNTESTED",
  cells=dict(stats=STATS, think=thinkold("GreaterMummy", note="; CI corpus 42 cases"), wake=WAKE,
   melee=c("UNTESTED", "D", None, "A1 poison side part (chance 20, 1,100 frames) not run"), cadence=CAD,
   missiles=c("UNTESTED", "V read", None, "mummy2 and unholybolt2 records closed at head (V read); flight U"), status=STAT, regen=REGEN, velocity=VEL,
   special=c("UNTESTED", "V read", None, "Resurrect2 (FUN_005ccb10 / 005cc960, corpse and line test FUN_005fd470 never differenced), Bestow (FUN_005cc840), UnHolyBolt (FUN_005cb0c0), minion skeleton3"), uniques=UNIQ)),
 dict(id="D13", ids="vulture1 vulture2", name="Carrion Bird and Undead Scavenger (Rocky Waste, Dry Hills, Far Oasis)", ai="Vulture", killShare=19.6, spawnShare=11.8, verdict="MATCH",
  cells=dict(stats=STATS, think=thinkold("Vulture", note="; the 719 y-label cases of the first run were a harness artifact, fixed; CI corpus 72 cases"), wake=WAKE,
   melee=c("MATCH", "V run", 100000, "A1 only, no side part"), cadence=CAD, missiles=NAM, status=STAT, regen=REGEN, velocity=VEL,
   special=c("NA", "D", None, "no skill; flight and path type U (L9)"), uniques=UNIQ)),
 dict(id="D14a", ids="slinger1 slinger4", name="Slinger and Hell Slinger (javelins)", ai="PantherJavelin", killShare=3.3, spawnShare=7.4, verdict="MATCH",
  cells=dict(stats=STATS, think=thinkold("PantherJavelin", note="; CI corpus 30 cases"), wake=WAKE,
   melee=c("NA", "D", None, "A1 is the javelin"), cadence=CAD,
   missiles=c("UNTESTED", "V read", None, "pantherjav1 / 4 record: physical brackets, element chance per hit, to-hit set (V run before the fix, V read at head C7); javelin Pierce 1, speed 20, range 80: flight U (L6)"),
   status=STAT, regen=REGEN, velocity=VEL, special=c("NA", "D", None, "backs off 16 under 8, moves 4 about the target, walks to kin"), uniques=UNIQ)),
 dict(id="D14b", ids="slinger5 slinger6", name="Spear Cat and Night Slinger (pot throwers)", ai="PantherJavelin", killShare=12.5, spawnShare=6.2, verdict="UNTESTED",
  cells=dict(stats=STATS, think=thinkold("PantherJavelin", note="; CI corpus 30 cases"), wake=WAKE,
   melee=c("NA", "D", None, "A1 is the pot"), cadence=CAD,
   missiles=c("UNTESTED", "V read", None, "pantherpotorange (fire, explosion client side) and pantherpotgreen (poison, HitSubMissile1 rancidgascloud): records closed at head, the cloud's own record and flight U"),
   status=STAT, regen=REGEN, velocity=VEL, special=c("NA", "D", None, "same think as the javelin rows"), uniques=UNIQ)),
 dict(id="D15", ids="Beetleburst (scarab2), Dark Elder (zombie5), champions and uniques of every row above", name="Desert superuniques and mod packs", ai="class think", killShare=None, spawnShare=None, verdict="UNTESTED",
  cells=dict(stats=c("MATCH", "V run", 184064, "boss_level 184,064 cases, 0 differ (S MA06); the two rows' placement from the superuniques table is I"), think=c("MATCH", "V run", 1500, "their class think (Scarab, Zombie)"), wake=WAKE,
   melee=c("UNTESTED", "D", None, "mod damage riders"), cadence=CAD, missiles=NAM, status=STAT, regen=REGEN, velocity=VEL,
   special=c("UNTESTED", "U", None, "Lightning Enchanted spark, Fire Enchanted explosion, Extra Fast, Teleport, Multishot: inits V run, runtime never compared"), uniques=UNIQ)),
]
for f in F:
    f["cells"] = {k: f["cells"][k] for k in LAYERS}
SH = ["L6 monster missile flight and aim", "L7 action frame and fight loop", "L9 path, crowd, flyer and leaper collision", "L12 pack integration (room scan, rally, kin walk)", "L13 Act 2 spawn population and layout"]
out = dict(card="monfid2a", date="2026-12-05", part="A outdoor desert (Levels 41 to 46)", head="didle/navtruth-20261204 c8e3eeeab", layers=LAYERS, sharedLayers=SH, families=F)
if __name__ == "__main__":
    print(json.dumps(out, indent=1))
