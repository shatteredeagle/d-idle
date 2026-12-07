#!/usr/bin/env python3
"""Write docs/research/data/act3-fidelity-chart.json (card act3fid) in the Act 1 chart schema (11 layers per family).

Inputs: docs/research/data/act3-population.tsv (game.exe's own Act 3 Normal population, 12 seeds, V run; made by
tools/emu/mf3_popsum.py) for the weights; the verdict text below is the audit's (docs/research/act3-monster-fidelity-2026-12-06.md).
Run from the repo root: python3 -I tools/research/act3_chart_gen.py ; check: python3 -I tools/research/check_act3_chart.py"""
import csv
import json
import os

ROOT = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "..")
DATA = os.path.join(ROOT, "docs", "research", "data")
LAYERS = ["stats", "think", "wake", "melee_roll", "cadence", "missiles_flight", "status_effects", "regeneration", "velocity",
          "special", "uniques_champions"]


def c(value, tag, count, note, partial=False):
    out = {"value": value, "tag": tag, "count": count, "note": note}
    if partial:
        out["partial"] = True
    return out


WAKE = c("MATCH", "S", None, "stand 85,820 and aidel 55,268 cases 0 differ (class-wide, S matrix MA07; random inputs, not re-run here)")
VEL = c("MATCH", "S", 122646, "velocity base 75 percent, 122,646 cases x 2 seeds 0 differ (class-wide, S matrix MA12); not re-run here")
STATUS = c("MATCH", "S", None, "freeze, chill, Static Field equal (S matrix MA11); poison and stun on monsters not re-run; curse put rule differs, not met by an Act 3 monster", True)
CAD = c("UNTESTED", "V run", 100000, "mode rate of the 68 Act 3 classes: 100,000 cases (seed 20261206) 0 differ (this run); get-hit length 110,836 cases 0 differ (S, class-free inputs); action frame D, fight loop U (L7, L10)", True)
UNIQ = c("UNTESTED", "S", 157618, "mod inits 157,618 cases 0 differ (S); runtime effects (death explosion, spark per hit, teleport, volley) never compared", True)
NAMISS = c("NA", "I", None, "no ranged skill or missile on the row")


def melee(el=None):
    if el is None:
        return c("MATCH", "S", 100000, "physical roll oracle 0 differ (class-wide, S monster-attack-trace); no numeric El side part on the row")
    return c("UNTESTED", "S", 100000, "physical roll 100,000 cases 0 differ (S); " + el, True)


def regen(v, extra=""):
    return c("MATCH", "V read", None, "stat 0x4a from DamageRegen %s, applied each frame (head fight/strike.cpp:1031, S act1 C5)%s" % (v, extra))


def think(ai, n, bad, note):
    if bad == 0:
        return c("MATCH", "V run", n, "%s 0 of %d differ against the fork head (this run, seed 20261206)%s" % (ai, n, note))
    return c("DEVIATES", "V run", n, "%s %d of %d differ against the fork head (this run, seed 20261206)%s" % (ai, bad, n, note))


def fams():
    F = []

    def add(fid, name, ids, classes, verdict, cells):
        F.append({"id": fid, "name": name, "monster_ids": ids, "_classes": classes, "verdict": verdict, "layers": cells})

    def stats(note=""):
        return c("MATCH", "V run", None, "rows 242,220 cases 0 differ (S monster-stats-trace R1); Act 3 units: 29,429 plain units of the game.exe population (12 seeds, Levels 75 to 102) 0 differ in level, life range, experience, defence, resists (this run)" + note)

    def mk(thinkc, melee_c, cad, miss, special, regen_c, uniq=UNIQ):
        return {"stats": stats(), "think": thinkc, "wake": WAKE, "melee_roll": melee_c, "cadence": cad, "missiles_flight": miss,
                "status_effects": STATUS, "regeneration": regen_c, "velocity": VEL, "special": special, "uniques_champions": uniq}

    add("F1", "Flayer, Soul Killer, Undead Flayer line (Fetish AI)", ["fetish2", "fetish3", "fetish4", "bonefetish3", "bonefetish4", "bonefetish5"],
        ["fetish2", "fetish3", "fetish4", "bonefetish3", "bonefetish4", "bonefetish5"], "UNTESTED",
        mk(c("MATCH", "V run", 3000, "Fetish 0 of 3,000 differ on upstream main 32caac4 (card act345refresh, seed 20261207); the 13 of 3,000 at the fork head were the replay feed of the target's life (upstream test 70a2d11; the Act 1 refresh control reproduces them)"),
           melee(), CAD, NAMISS,
           c("UNTESTED", "I", None, "SkeletonRaise (seq_fethisraise) is a spawn skill U; the pack walks as a rally group (L12 U); the pack leader's FetishAura is not a deviation (game.exe never applies it, V read, V run; see F3)", True),
           regen("2")))
    add("F2", "Flayer dart (Fetish Blowgun AI: fetishblow2 to 4)", ["fetishblow2", "fetishblow3", "fetishblow4"], ["fetishblow2", "fetishblow3", "fetishblow4"], "MATCH",
        mk(think("FetishBlowgun", 3000, 0, ""), melee(),
           CAD, c("UNTESTED", "V run", None, "blowgun missile record V run (fetishblow1 and 2 rows, S monster-missile-trace: physical, ToHit set, blockable, reach 84.4); flight, aim, collision U (L6)", True),
           c("UNTESTED", "I", None, "SkeletonRaise spawn skill U; poison El row is blank on the Normal rows (no damage on either side, I)", True), regen("2")))
    add("F3", "Flayer Shaman, Soul Killer Shaman (Fetish Shaman AI)", ["fetishshaman2", "fetishshaman3", "fetishshaman4"], ["fetishshaman2", "fetishshaman3", "fetishshaman4"], "UNTESTED",
        mk(think("FetishShaman", 6000, 0, " (3,000 own think + 3,000 other think)"), melee(),
           CAD, c("UNTESTED", "U", None, "FetishInferno fire breath (do 95): d2d has the do-function (V read), record fetishinferno1 is not in the launch table (U)", True),
           c("UNTESTED", "V run", None, "FetishAura (do 111, FUN_005ce670): not a deviation. game.exe applies no state: the function skips a unit when the hostility test FUN_00554200 is non-zero and its filter FUN_005c3420 then passes only when that same test is non-zero; 1,008 shaman and fetish pairs run natively, none got the state (V read, V run); d2d never casts it, so it matches by omission. Resurrect2 outcome U", True),
           regen("2")))
    add("F4", "Zakarumite, Faithful, Zealot (Zakarum Zealot AI)", ["zealot1", "zealot2", "zealot3"], ["zealot1", "zealot2", "zealot3"], "MATCH",
        mk(think("ZakarumZealot", 3000, 0, ""), melee(), CAD, NAMISS, c("NA", "I", None, "no skill; Run 8 / 9 / 11"), regen("2")))
    add("F5", "Sexton, Cantor, Heirophant (Zakarum Priest AI)", ["cantor1", "cantor2", "cantor3"], ["cantor1", "cantor2", "cantor3"], "UNTESTED",
        mk(think("ZakarumPriest", 3000, 0, ""), melee("A1 El lightning 45 percent 28 to 57 (Sexton) or cold 55 / 65 percent (Cantor, Heirophant); points against 256ths U"),
           CAD, c("UNTESTED", "U", None, "ZakarumLightning (monsterlight), MonBlizzard (monblizcenter) records not in the launch table (U); flight U", True),
           c("UNTESTED", "V read", None, "ZakarumHeal (do 96 as Bestow, ai.cpp:2814), MonTeleport (ai.cpp:2821), summons its zealot; the effects never compared (MA23)", True), regen("2")))
    add("F6", "Thorned Hulk, Bramble Hulk, Thrasher (Thorn Hulk AI)", ["thornhulk1", "thornhulk2", "thornhulk3"], ["thornhulk1", "thornhulk2", "thornhulk3"], "UNTESTED",
        mk(think("ThornHulk", 3000, 0, ""), melee("A2 El type stun 100 percent, duration 7: applied since upstream 9baf321c (stun length, V read; the drain oracle covers life, mana, stamina, not the stun, U)"),
           CAD, NAMISS, c("UNTESTED", "V read", None, "MonFrenzy (do 109): d2d has it (ai.cpp:2986), state `monfrenzy` velocity percent; not compared by value", True), regen("4")))
    add("F7", "Preserved Dead, Cadaver (Mummy AI)", ["mummy4", "mummy5"], ["mummy4", "mummy5"], "UNTESTED",
        mk(think("Mummy", 3000, 0, ""), melee("A1 El poison 10 percent, 33 over 200 frames: the conversion of a long poison row is not understood (MA20)"),
           CAD, NAMISS, c("UNTESTED", "S", None, "family mod 10: corpse poison cloud four frames after death, read on both sides, never run (MA21)", True), regen("2")))
    add("F8", "Horadrim Ancient and the Horror skeletons it raises (Greater Mummy, Skeleton AI)", ["unraveler4", "skeleton5"], ["unraveler4", "skeleton5"], "UNTESTED",
        mk(c("MATCH", "V run", 6000, "Greater Mummy 3,000 and Skeleton 3,000 of 3,000 differ 0 against the fork head (this run, seeds 20261206 and 20261207)"),
           melee("Ancient A1 El poison 30 percent, 120 to 153 over 1,500 frames: conversion of a long row U (MA20)"), CAD,
           c("UNTESTED", "S", None, "UnHolyBolt rows 1 to 3 record 3,416 cases 0 differ (S); the Ancient's own row and flight U", True),
           c("UNTESTED", "U", None, "Resurrect2 and Bestow (seq_mummyres): raise outcome and the line or corpse test were never differenced (MA23)", True), regen("3 (Ancient), 2 (Horror)")))
    add("F9", "Hell Buzzard, Winged Nightmare (Vulture AI)", ["vulture3", "vulture4"], ["vulture3", "vulture4"], "MATCH",
        mk(think("Vulture", 3000, 0, ""), melee(), CAD, NAMISS, c("NA", "I", None, "flyer: crowd and door path cases U (L9)"), regen("2")))
    add("F10", "Cloud Stalker (Blood Hawk AI, plain unit)", ["foulcrow4"], ["foulcrow4"], "MATCH",
        mk(think("BloodHawk", 3000, 0, ""), melee(), CAD, NAMISS, c("NA", "I", None, "no skill; A1 El poison row has no numbers (no damage on either side, I)"), regen("2")))
    add("F11", "Drowned Carcass (Zombie AI)", ["zombie4"], ["zombie4"], "UNTESTED",
        mk(think("Zombie", 3000, 0, ""), melee("A1 El cold 75 percent, 21 to 42, duration 25; roll unit U (MA19)"), CAD, NAMISS, c("NA", "I", None, "runs when aware inside aip2"), regen("2")))
    add("F12", "Poison Spinner, Flame Spider, Spider Magus (Arach AI)", ["arach3", "arach4", "arach5"], ["arach3", "arach4", "arach5"], "UNTESTED",
        mk(c("MATCH", "V run", 3000, "Arach 0 of 3,000 differ on upstream main 32caac4 (card act345refresh, seed 20261207) (was 832 at the fork head: the walk and Spider Lay at no unit were fixed upstream by cc46d2c and 43a9c27, the oracle's flags-0 back-offs by 967600d)"),
           melee("A1 El poison 33 / 50 percent (Spinner, Magus), fire 40 percent (Flame Spider); roll U (MA19)"), CAD, NAMISS,
           c("UNTESTED", "V read", None, "SpiderLay (do 23, A2): web laying effect read on both sides, never compared", True), regen("3")))
    add("F13", "Fiend, Gloombat, Blood Diver (Bat Demon AI)", ["batdemon2", "batdemon3", "batdemon4"], ["batdemon2", "batdemon3", "batdemon4"], "UNTESTED",
        mk(c("MATCH", "V run", 6000, "Bat Demon 3,000 own think and 3,000 other (curse) think, 0 differ against the fork head (this run)"),
           melee("A2 El lightning 70 to 80 percent, 61 to 100; roll U (MA19)"), CAD, NAMISS, c("NA", "I", None, "flyer: crowd and door path cases U (L9)"), regen("2")))
    add("F14", "Hell Swarm (Swarm AI)", ["swarm4"], ["swarm4"], "UNTESTED",
        mk(think("Swarm", 3000, 0, ""), melee("A1 El type stam 90 percent, 78 to 92: lands on the player since upstream 9baf321c (V read; monster_drain.py 4,000 fresh cases 0 differ, V run); the per-row roll unit U (MA18)"), CAD, NAMISS,
           c("UNTESTED", "U", None, "Swarm Move (do 90, seq_swarmmove) never compared; Normal physical resist 90 on the row (D)", True), regen("2")))
    add("F15", "Water Watcher limb and head (Tentacle, Tentacle Head AI)", ["tentacle1", "tentacle2", "tentacle3", "tentaclehead1", "tentaclehead2", "tentaclehead3"],
        ["tentacle1", "tentacle2", "tentacle3", "tentaclehead1", "tentaclehead2", "tentaclehead3"], "UNTESTED",
        mk(c("MATCH", "V run", 6000, "Tentacle 3,000 and Tentacle Head 3,000, 0 differ against the fork head (this run, seed 20261207)"), melee(), CAD,
           c("UNTESTED", "U", None, "the head spits tentaclegoo: record not in the launch table (U); flight U", True),
           c("NA", "I", None, "stationary (Velocity 0); sits in the swamp levels"), regen("2")))
    add("F16", "Night Lord, Dark Lord, Blood Lord (Vampire AI)", ["vampire2", "vampire3", "vampire4"], ["vampire2", "vampire3", "vampire4"], "UNTESTED",
        mk(think("Vampire", 3000, 0, " (the first own run of this AI; Act 1 had only the upstream corpus)"), melee("A1 El cold 65 to 75 percent, 40 to 68, duration 25; roll U (MA19)"),
           CAD, c("UNTESTED", "S", None, "vampirefirewallmaker and vampiremeteorcenter records V run (S monster-missile-trace); VampireFireball and VampireMissile records U; flight U", True),
           c("UNTESTED", "V read", None, "four skills at SC; Firewall (do 24) and Fireball go through the generic skill path (ai.cpp:1713); never compared", True), regen("3")))
    add("F17", "Sucker, Feeder, Blood Wing (Mosquito AI)", ["mosquito1", "mosquito2", "mosquito4"], ["mosquito1", "mosquito2", "mosquito4"], "UNTESTED",
        mk(think("Mosquito", 3000, 0, ""), melee("A1 El type stam 60 to 90 percent, 357 to 562: lands on the player since upstream 9baf321c (V read; the drain record monster_drain.py, 4,000 fresh cases, 0 differ, V run, act345refresh); the per-row roll unit U (MA19)"), CAD, NAMISS,
           c("UNTESTED", "V run", 2000, "Mosquito skill (do 107, FUN_005cda00): ported upstream by 4a0de480; its oracle mosquito_bite.py, 2,000 fresh game.exe cases (seed 20261207), 0 differ against test_mosquito_bite (V run, act345refresh); the skill inside a live fight U (was D2)", True), regen("2")))
    add("F18", "Swamp Dweller, Bog Creature, Slime Prince (Frog Demon AI)", ["frogdemon1", "frogdemon2", "frogdemon3"], ["frogdemon1", "frogdemon2", "frogdemon3"], "UNTESTED",
        mk(c("MATCH", "V run", 6000, "Frog Demon 3,000 own think and 3,000 other think, 0 differ against the fork head (this run)"), melee("Slime Prince A1 El poison 10 percent, 100 over 600; conversion U (MA20)"),
           CAD, c("UNTESTED", "U", None, "frogfire and frogpois missiles (MissA2): records not in the launch table (U); flight U", True),
           c("UNTESTED", "V read", None, "Submerge and Emerge: d2d kEmerge path (ai.cpp:1712, 1760); never compared", True), regen("2")))
    add("F19", "Gloam (Will-o-Wisp AI)", ["willowisp1"], ["willowisp1"], "UNTESTED",
        mk(c("MATCH", "V run", 3000, "57 of 3,000 differ on unrestricted scenes (all at dance state 5 with word 3 = 0, which the effects never set, I); 0 of 3,000 on reachable scenes (a4_gen.py with A4_WISP_REACHABLE, %s)" % "upstream main 32caac4 (card act345refresh, seed 20261207)"),
           c("UNTESTED", "V read", 100000, "physical roll 0 differ (S); A1 El type mana 40 percent, 14 to 64: lands on the player since upstream 9baf321c (V read; monster_drain.py 4,000 fresh cases 0 differ, V run); the per-row roll unit U (MA18, MA19)", True), CAD,
           c("UNTESTED", "U", None, "chainlightning and willowisplightningbolt records U; flight U", True),
           c("UNTESTED", "V read", None, "dance of four or five wisps and the magic-find blessing: d2d effect `bless` (ai.cpp:1536); value never compared", True), regen("2")))
    add("F20", "Arrow traps (Trap-LeftArrow, Trap-RightArrow AI)", ["trap-vertmissile", "trap-horzmissile"], ["trap-vertmissile", "trap-horzmissile"], "UNTESTED",
        mk(c("MATCH", "V run", 6000, "Trap-LeftArrow 3,000 and Trap-RightArrow 3,000, 0 differ against the fork head (this run, seed 20261207)"), melee(), CAD,
           c("UNTESTED", "U", None, "missile `trap spike left / right`: record not in the launch table (U); flight U", True),
           c("NA", "I", None, "an object-like unit that fires on sight"), regen("2")))
    add("F21", "Jungle Hunter, Doom Ape, Temple Guard (Baboon AI)", ["baboon3", "baboon4", "baboon5"], ["baboon3", "baboon4", "baboon5"], "MATCH",
        mk(think("Baboon", 3000, 0, ""), melee(), CAD, NAMISS, c("NA", "I", None, "Run 13 / 13 / 14: fast runner, path and crowd cases U (L9)"), regen("2")))
    add("F22", "Flesh Hunter (Corrupt Rogue AI) and Sarina's row", ["corruptrogue5"], ["corruptrogue5"], "MATCH",
        mk(c("MATCH", "V run", 6000, "Corrupt Rogue 6,000 cases (two seeds) 0 differ against the fork head (this run)"), melee(), CAD, NAMISS,
           c("NA", "I", None, "runs in past `20 - 3 x difficulty`"), regen("2")))
    add("F23", "Flesh Archer (Corrupt Archer AI)", ["cr_archer5"], ["cr_archer5"], "MATCH",
        mk(think("CorruptArcher", 3000, 0, " (not in the Act 1 night run)"), melee(), CAD,
           c("UNTESTED", "S", None, "cr_arrow1 to 4 records V run (S monster-missile-trace); the row-5 missile is the same mechanism, its record not in the table (U); flight U", True),
           c("NA", "I", None, "no skill slot; second-target search, back-off"), regen("2")))
    add("F24", "Albino Roach (Scarab AI)", ["scarab5"], ["scarab5"], "UNTESTED",
        mk(think("Scarab", 3000, 0, ""), melee("A1 El lightning 30 percent, 18 to 25; roll U (MA19)"), CAD, NAMISS,
           c("UNTESTED", "S", None, "Jab (seq_scarabjab) and family mod 20 (buglightning) read on both sides, never run (MA21, MA23)", True), regen("6 (three times the plain rows)")))
    add("F25", "Tree Lurker (Sand Leaper AI)", ["sandleaper4"], ["sandleaper4"], "UNTESTED",
        mk(think("SandLeaper", 3000, 0, ""), melee(), CAD, c("UNTESTED", "S", None, "leapknockback record V run (S monster-missile-trace)", True),
           c("UNTESTED", "V read", None, "Leap landing wait and spot test read, never run (MA23); Run 8", True), regen("2")))
    add("F26", "Mauler (Pin Head AI)", ["blunderbore3"], ["blunderbore3"], "UNTESTED",
        mk(think("PinHead", 3000, 0, ""), melee(), CAD, NAMISS,
           c("UNTESTED", "V read", None, "Smite (do 150, seq_pinheadsmite): d2d kSmite at strike.cpp:803 and ai.cpp:2953; effect U (MA23)", True), regen("4")))
    add("F27", "Giant Lamprey (Sand Maggot AI)", ["sandmaggot4"], ["sandmaggot4"], "UNTESTED",
        mk(c("MATCH", "V run", 6000, "Sand Maggot 3,000 own think and 3,000 other think, 0 differ against the fork head (this run)"), melee(), CAD,
           c("UNTESTED", "U", None, "goospit4 record not in the launch table (goospit1 to 3 are, S); flight U", True),
           c("UNTESTED", "V read", None, "MagottUp, MagottDown, MagottLay and the egg and hatch loop: d2d ai.cpp:1758; never compared (MA23)", True), regen("2")))
    add("F28", "Serpent Magus (Claw Viper AI)", ["clawviper5"], ["clawviper5"], "UNTESTED",
        mk(think("ClawViper", 3000, 0, ""), melee("A1 El cold 100 percent, 50 to 93, duration 100; roll U (MA19)"), CAD, NAMISS,
           c("UNTESTED", "V read", None, "Serpent Charge (do 67): path mask 0xc01 read, never run (MA23)", True), regen("2")))
    add("F29", "Wailing Beast (Brute AI)", ["brute5"], ["brute5"], "MATCH",
        mk(think("Brute", 3000, 0, ""), melee(), CAD, NAMISS, c("NA", "I", None, "no skill; A1 El fire row has no numbers (I)"), regen("2")))
    add("F30", "Dark Shape (Wraith AI)", ["wraith5"], ["wraith5"], "UNTESTED",
        mk(c("MATCH", "V run", 3000, "pace corpus 0 of 3,000 differ (Act 1 refresh, upstream main 32caac4, seed 20261207); the act-file run shows 499 differing cases, the `keep` y label of the Act 1 audit (act345refresh)"),
           c("UNTESTED", "V read", 100000, "physical roll 0 differ (S); A1 El type mana 70 percent, 50 to 107: lands on the player since upstream 9baf321c (V read; monster_drain.py 4,000 fresh cases 0 differ, V run); the per-row roll unit U (D3 fixed upstream)", True),
           CAD, NAMISS, c("NA", "I", None, "drifts to 12 subtiles (keep); phys 60 resist, poison 50"), regen("2")))
    add("F31", "Infidel (Sand Raider AI)", ["sandraider4"], ["sandraider4"], "UNTESTED",
        mk(think("SandRaider", 3000, 0, ""), melee("S1 El cold 100 percent, 100 to 130, duration 75 on Fire Hit; roll U (MA19)"), CAD, NAMISS,
           c("UNTESTED", "V read", None, "Fire Hit (seq_firehit) read on both sides, never run (MA23)", True), regen("2")))
    add("F32", "High Council: Ismail Vilehand, Geleb Flamefinger, Bremm Sparkfist, Toorc Icefist, Wyand Voidfinger, Maffer Dragonhand (High Priest AI, Hydras)",
        ["councilmember1", "councilmember2", "councilmember3", "hydra1", "hydra2", "hydra3"], ["councilmember1", "councilmember2", "councilmember3"], "UNTESTED",
        mk(c("MATCH", "V run", 6000, "High Priest 3,000 and Hydra 3,000, 0 differ against the fork head (this run, seed 20261206)"), melee(), CAD,
           c("UNTESTED", "U", None, "HydraMissile (fire), ZakarumHeal: records U; Hydra do 144 read (kHydra)", True),
           c("UNTESTED", "V read", None, "Hydra and ZakarumHeal skills (S1 mode); three of six spawn per game (U which); placement is a DS1 preset (U)", True), regen("0"),
           c("UNTESTED", "S", None, "superunique mods: inits S, runtime U", True)))
    add("F33", "Mephisto (act boss, Durance of Hate 3) and the dummy spirit", ["mephisto", "mephistospirit"], ["mephisto", "mephistospirit"], "UNTESTED",
        mk(c("MATCH", "V run", 3000, "Mephisto 3,000 of 3,000, 0 differ against the fork head (this run; also covmonai2, S); aidel 15 / 10 / 6 (D)"), melee(), CAD,
           c("UNTESTED", "U", None, "six A2 skills: PrimeLightning and ZakarumLightning (monsterlight), PrimeBolt (chargedstrikebolt), PrimePoisonNova (primepoisoncloud, do 99), MephistoMissile, MephFrostNova (do 22), Blizzard: no record run; flight U", True),
           c("UNTESTED", "S", None, "NoShldBlock 1, ToBlock 20: a player's melee blows block in game.exe (decomp43 B2, S), the head's state of that gate not read here (U); regen 0 (D); boss rows are not in the plain-unit compare", True), regen("0")))
    add("F34", "Act 3 superuniques and champions: Web Mage the Burning, Witch Doctor Endugu, Stormtree, Sarina the Battlemaid, Icehawk Riftwing", ["arach4", "fetishshaman4", "thornhulk3", "corruptrogue5", "batdemon3"], [], "UNTESTED",
        mk(c("MATCH", "V run", None, "class thinks as in their rows above (the class think runs the unique)"), melee(), CAD, NAMISS,
           c("UNTESTED", "S", None, "records and inits S; placement is a DS1 preset (U); the Council uniques are F32", True), regen("2"), UNIQ))
    return F


def main():
    pop = {}
    for r in csv.DictReader(open(os.path.join(DATA, "act3-population.tsv")), delimiter="\t"):
        pop[r["class"]] = int(r["units12"])
    F = fams()
    used = set()
    for f in F:
        for k in f["_classes"]:
            assert k not in used, k
            used.add(k)
    # classes that are not monsters of the audit: towners, NPCs, hirelings, quest dummies
    skip = {"act3male", "act3female", "alkor", "cain3", "asheara", "ormus", "natalya", "meshif2", "hratli", "darkwanderer", "compellingorb", "act3hire"}
    left = set(pop) - used - skip
    assert not left, left
    total = sum(pop[k] for k in used)
    for f in F:
        n = sum(pop[k] for k in f["_classes"])
        f["population_units_12_seeds"] = n
        f["weight"] = round(n / total, 4) if n else None
        f["weight_tag"] = "V run"
        del f["_classes"]
    tally = {"MATCH": 0, "DEVIATES": 0, "UNTESTED": 0}
    for f in F:
        tally[f["verdict"]] += 1
    out = {
        "title": "Act 3 monster fidelity chart data",
        "date": "2026-12-06", "card": "act3fid",
        "sources": ["docs/research/act3-monster-fidelity-2026-12-06.md", "docs/research/data/act3-population.tsv",
                    "docs/research/act2-monster-fidelity-d-bosses-2026-12-05.md", "docs/research/covmonai2-trace.md"],
        "target": "classic 1.14d vs d2d fork head c8e3eeeab (think replay and mode-rate run of 2026-12-06; Act 3 units from game.exe's own room population)",
        "population_mix": {"basis": "units of game.exe's own room population, Levels.txt 75 to 102 Normal, 12 seeds (V run); weight = share of the audited units, towners and NPCs excluded",
                           "units": total, "unattributed_pct": 0.0,
                           "caveat": "per-clear unit mix, not a kill share: no Act 3 kill logs exist; Flayer Jungle and the two marsh and forest levels carry the most units"},
        "value_legend": {"MATCH": "compared or read and equal", "DEVIATES": "a difference was found", "UNTESTED": "not compared, or only a part compared (see partial)", "NA": "the layer does not apply to the family"},
        "tag_legend": {"V run": "game.exe's own code run against d2d, counts cited", "V read": "read in disassembly or source", "S": "an existing trace or upstream proof, not re-run", "I": "inferred", "U": "unverified"},
        "layers": LAYERS, "verdict_tally": tally, "families": F,
    }
    with open(os.path.join(DATA, "act3-fidelity-chart.json"), "w") as fh:
        json.dump(out, fh, indent=1)
        fh.write("\n")
    print("wrote act3-fidelity-chart.json", len(F), tally, total)
    for f in F:
        print(f["id"], f["verdict"], f["weight"], f["name"][:50])


if __name__ == "__main__":
    main()
