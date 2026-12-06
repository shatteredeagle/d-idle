#!/usr/bin/env python3
"""Write docs/research/data/act5-fidelity-chart.json (card act5fid) in the Act 1 / Act 3 chart schema (11 layers per family).

The verdict text is the audit's (docs/research/act5-monster-fidelity-2026-12-06.md); the weights come from
docs/research/data/act5-population.tsv (game.exe's own Act 5 Normal room population, made by tools/emu/mf5_pop.sh and
mf5_popsum.py) when it is there, else from the spawn model of the doc (Levels.txt MonDen over the mon slots, tag I).
Run from the repo root: python3 -I tools/research/act5_chart_gen.py ; check: python3 -I tools/research/check_act5_chart.py"""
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


STATS = c("MATCH", "V run", 45348, "boss_level.py at the fork head: 45,348 of 136,624 cases on Act 5 rows (plain, champion, unique, superunique, minion kinds) 0 differ; monstats.py 2,202 row x difficulty cases equal (this run)")
WAKE = c("MATCH", "S", None, "stand 85,820 and aidel 55,268 cases 0 differ (class-wide, S matrix MA07; random inputs, not re-run here)")
MELEE = c("MATCH", "S", 100000, "physical roll oracle 0 differ (class-wide, S monster-attack-trace); the oracle draws the damage range itself, so the Act 5 rows' ranges are not special (I)", True)
CAD = c("UNTESTED", "V run", 100000, "mode rate 100,000 cases drawn from the Act 5 rows only 0 differ; get-hit length 110,836 cases 0 differ (this run); action frame D, fight loop U (L7, L10)", True)
STATUS = c("MATCH", "S", None, "freeze, chill, Static Field equal (S matrix MA11); poison and stun on monsters not re-run", True)
VEL = c("MATCH", "V run", 100000, "moving-mode rate from the row's Velocity / Run inside the 100,000-case mode-rate run 0 differ (this run); velocity base 75 percent 122,646 cases x 2 seeds 0 differ (class-wide, S MA12)")
UNIQ = c("UNTESTED", "V run", 45348, "boss_level 45,348 Act 5 cases 0 differ (this run); runtime effects (death explosion, spark per hit, teleport, volley) never compared", True)
NA = c("NA", "I", None, "no ranged skill or missile on the row")


def regen(v):
    return c("MATCH", "V read", None, "stat 0x4a from DamageRegen %s, applied each frame (head fight/strike.cpp:1031, S act1 C5)" % v)


def think(n, bad, note, tag="V run"):
    return c("MATCH" if bad == 0 else "DEVIATES", tag, n, note)


def fam(fid, name, ids, verdict, think_c, missiles, special, regen_v="2", status=None, uniq=None, melee=None, note=""):
    return {"id": fid, "name": name, "monster_ids": ids, "verdict": verdict, "layers": {
        "stats": STATS, "think": think_c, "wake": WAKE, "melee_roll": melee or MELEE, "cadence": CAD, "missiles_flight": missiles,
        "status_effects": status or STATUS, "regeneration": regen(regen_v), "velocity": VEL, "special": special,
        "uniques_champions": uniq or UNIQ}, "note": note}


T0 = "fresh game.exe cases (seed 20261206) replayed through rules::mon_think at the fork head 4a766efab: act, pace, effects, seed after, 0 differ"
SHOT_NOTE = "record (physical, element, poison, can-block) 0 differ in the mm_diff run on the Act 5 shooter rows (29,471 cases); flight, aim, collision U (L6)"
FAMS = [
    fam("F1", "Reanimated Horde (RotWalker ... Defiled Warrior)", ["reanimatedhorde1", "reanimatedhorde2", "reanimatedhorde3", "reanimatedhorde4", "reanimatedhorde5"],
        "UNTESTED", think(3000, 0, T0), NA,
        c("UNTESTED", "U", None, "Skill1 Self-resurrect and Skill2 Charge (monster skill do-functions) never compared: how often it rises, with what life, and the charge speed")),
    fam("F2", "Siege Beast (Crush Biest) and its Imp riders", ["siegebeast2"], "UNTESTED", think(3000, 0, T0), NA,
        c("UNTESTED", "V run", 1024, "riding imp init 1,024 cases 0 differ (ai_imp_ride_init, this run); Siege Beast Stomp (do 134, FUN_005d2320) and Charge effects never compared")),
    fam("F3", "Snow Yeti (Brute AI)", ["snowyeti1", "snowyeti2", "snowyeti4"], "MATCH", think(3000, 0, "Brute think replayed at the fork head with the Act 1 pace corpus (this run, section 6 of the doc): 0 differ"), NA,
        c("NA", "I", None, "no skill; Cold resist 75 is a table value (D)"), regen_v="2"),
    fam("F4", "Minion line (Hell Spawn, Slayer, Ice Spawn, Greater Hell Spawn)", ["minion1", "minion2", "minion6", "minion7"], "MATCH", think(3000, 0, T0), NA,
        c("MATCH", "V run", 3000, "no skill; Bloodlust and the Cry Help command arrive as inputs of the think, in the 3,000 cases")),
    fam("F5", "Frenzied Ice Spawn (Suicide Minion)", ["suicideminion6"], "UNTESTED", think(3000, 0, T0), NA,
        c("UNTESTED", "U", None, "walks in and dies (the think, 3,000 cases 0 differ); what its death does to the hero (damage record, cold) never compared")),
    fam("F6", "Succubus line (Vile Temptress, Stygian Harlot, Hell Temptress, Blood Temptress)", ["succubus2", "succubus3", "succubus4", "succubus5"], "UNTESTED",
        think(3000, 0, T0), NA, c("UNTESTED", "U", None, "Defense Curse and Blood Mana (skills 1 to 3) as put on the hero never compared"),
        status=c("UNTESTED", "S", None, "curse put rule differs in d2d for monsters (S matrix MA11); how a curse of a monster lands on the hero not compared", True)),
    fam("F7", "Succubus Witch line (Vile Witch, Stygian Fury)", ["succubuswitch2", "succubuswitch3"], "UNTESTED", think(3000, 0, T0), NA,
        c("UNTESTED", "U", None, "Amplify Damage, Weaken, Defense Curse, Blood Mana put on the hero never compared"),
        status=c("UNTESTED", "S", None, "as F6", True)),
    fam("F8", "Overseer line (Shenk the Overseer's class, Lasher, Over Lord, Blood Boss)", ["overseer1", "overseer2", "overseer3", "overseer4"], "UNTESTED", think(3000, 0, T0), NA,
        c("UNTESTED", "S", None, "Cry Help, Overseer Whip (bloodlust on a minion), Healing Vortex, Smite: read upstream (monster-ai.md, do 128 / 131); the Cry Help overlay has its own d2d test; effects never compared with game.exe")),
    fam("F9", "Imp line (Imp1, Imp2, Imp4, Imp5)", ["imp1", "imp2", "imp4", "imp5"], "UNTESTED", think(3000, 0, T0),
        c("UNTESTED", "V run", 29471, "impmiss21 / 22 / 24 / 25 records 0 differ (this run); the skills ImpBolt, Imp Fireball, Imp Fire Missile go through the skill path: not compared; flight U", True),
        c("UNTESTED", "V run", 1088, "teleport destination 1,088 cases 0 differ and ride init 1,024 cases 0 differ (this run); the bolt, fireball and fire missile skill effects never compared")),
    fam("F10", "Frozen Horror", ["frozenhorror1", "frozenhorror2", "frozenhorror3"], "UNTESTED", think(3000, 0, T0),
        c("UNTESTED", "U", None, "Horror Arctic Blast (skill 4 / 5) is a skill missile: record and flight never compared"), c("UNTESTED", "U", None, "Arctic Blast effect (cold, length, hit on the hero) never compared"), regen_v="2"),
    fam("F11", "Blood Lord", ["bloodlord1", "bloodlord2", "bloodlord3", "bloodlord5"], "UNTESTED", think(3000, 0, T0), NA,
        c("UNTESTED", "U", None, "BloodLordFrenzy (a self buff: state, rate, damage) never compared")),
    fam("F12", "Death Mauler", ["deathmauler1", "deathmauler2", "deathmauler3"], "UNTESTED", think(3000, 0, T0), NA,
        c("UNTESTED", "S", None, "Death Maul (skills 1 to 3): timing of the sequence run in game.exe (death_maul_timing.py, S upstream), the damage record never compared with d2d")),
    fam("F13", "Putrid Defiler", ["putriddefiler1", "putriddefiler2", "putriddefiler3", "putriddefiler4"], "UNTESTED",
        c("UNTESTED", "V run", 3000, "8 of 3000 differ in the cast skill number where the generated scene leaves the skill slot unset (never in the data), 0 in the other 2,992; the think's two find callbacks have an upstream oracle (S act5_search)", True), NA,
        c("UNTESTED", "S", None, "Impregnate (do 133): find and order checked upstream (act5_search); state 0x6e and the painworm on its death never compared")),
    fam("F14", "Burning Dead Archer (SkeletonBow AI)", ["sk_archer6"], "MATCH", think(3000, 0, "SkeletonBow think replayed at the fork head with the Act 1 pace corpus (this run): 0 differ"),
        c("UNTESTED", "V run", 29471, SHOT_NOTE, True), c("NA", "I", None, "no special rule beyond the think")),
    fam("F15", "Afflicted (Bighead6)", ["bighead6"], "MATCH", think(3000, 0, T0), c("UNTESTED", "V run", 29471, SHOT_NOTE, True), c("NA", "I", None, "no special rule beyond the think")),
    fam("F16", "Quill Rat (QuillRat6)", ["quillrat6"], "MATCH", think(3000, 0, "QuillRat think replayed at the fork head with the Act 1 pace corpus (this run): 0 differ"),
        c("UNTESTED", "V run", 29471, SHOT_NOTE, True), c("NA", "I", None, "no special rule beyond the think")),
    fam("F17", "Ancient Barbarians (Talic, Madawc, Korlic; Rocky Summit)", ["ancientbarb1", "ancientbarb2", "ancientbarb3"], "UNTESTED",
        c("MATCH", "V run", 3000, "0 differ when the target's spot and the AI distance agree (the real feed); the raw random scenes (distance and spots independent) give 468 of 3,000: the generator's scene, D1; Korlic 1,024 and Madawc 1,152 no-skill oracles 0 differ (this run)"),
        c("UNTESTED", "U", None, "Ancient throwing axe (Madawc's MissA1) cannot be a case-line word in the missile oracle: not compared"),
        c("UNTESTED", "U", None, "Whirlwind@15, Shout@5, Leap Attack@5 never compared; the altar, the wake and the death chain of the quest (a5q5) read upstream only"),
        regen_v="0", uniq=c("UNTESTED", "V run", 45348, "boss_level 45,348 Act 5 cases 0 differ (this run), the rows are also superuniques 43 to 45; runtime effects never compared", True)),
    fam("F18", "Nihlathak", ["nihlathakboss"], "UNTESTED", think(3000, 0, T0), NA,
        c("UNTESTED", "U", None, "his teleport, Corpse Explosion, Bone Armor-like skills and the minion call never compared; the quest marker tries have an upstream oracle (S nihlathak_tries)"), regen_v="0"),
    fam("F19", "Baal (throne Baal, Vile Effigy clone, tentacles, minions, the wave Subjects)", ["baalthrone", "baalcrab", "baalclone", "baaltentacle1", "baalminion1", "baalminion2", "baalminion3", "baalhighpriest", "venomlord", "fallenshaman5", "unraveler5"], "UNTESTED",
        c("MATCH", "V run", 3000, "BaalCrab, BaalCrabClone, BaalTentacle, BaalMinion, HighPriest, Megademon, GreaterMummy: 3,000 each, 0 differ; Baal's choice oracles 2,048 / 1,536 / 1,536 / 1,536 cases 0 differ once the room spot input is supplied (D2); clone count 24, portal range 11, target score 10 cases 0 differ (this run)"),
        NA, c("UNTESTED", "U", None, "BaalThrone (waves, MonAI 134, game/ai/act5.cpp:239-298) and BaalToStairs have no think generator; the skills Nova, Inferno, Tentacle, Cold Missiles, Teleport, Clone effects, the wave timing and the leave rule never compared"), regen_v="0"),
    fam("F20", "Act 5 superuniques and champions (Shenk, Eyeback ... Frozenstein, Nihlathak Boss, Baal Subjects)", ["overseer1", "siegebeast3", "snowyeti4", "deathmauler1", "bloodlord3", "imp3", "minion1", "reanimatedhorde2", "reanimatedhorde5", "frozenhorror1", "succubus4", "succubuswitch2"], "UNTESTED",
        c("MATCH", "V run", 3000, "the class think of each host row, as its family"), NA,
        c("UNTESTED", "I", None, "the 18 Act 5 superunique mod sets and their minion packs: inits equal (boss_level), runtime effects never compared; Shenk's quest rules U")),
    fam("F21", "Siege engines and spawners (Catapult, Catapult Spotter, Barricade Tower, Minion Spawner, Evil Hut, Act 5 Barbarians, Baal Taunt)", ["catapult1", "catapultspotter1", "barricadetower", "minionspawner1", "evilhut", "act5barb1", "baaltaunt"], "UNTESTED",
        c("UNTESTED", "V run", 3000, "Catapult, SiegeTower, MinionSpawner, NpcBarb 0 differ; Catapult Spotter 4 and Generic Spawner 7 of 3,000 differ where the scene leaves a skill slot unset (I)", True),
        NA, c("UNTESTED", "V run", 5, "catapult launcher 5, spawner lay 9, minion detach / remove / retreat cases 0 differ (this run); the quest chain, the Baal Taunt effect (600 runs S) and the siege events never compared", True)),
]

# spawn-model weights (tag I): Levels.txt MonDen of levels 110 to 131 split over each level's mon slots, the family's share; used when the
# game.exe population table is not there. Families without a random spawn (bosses, quest units) carry no weight.
MODEL = {"F1": 0.1212, "F2": 0.0395, "F3": 0.0619, "F4": 0.0599, "F5": 0.0277, "F6": 0.0988, "F7": 0.0461, "F8": 0.0731, "F9": 0.1173,
         "F10": 0.054, "F11": 0.1726, "F12": 0.054, "F13": 0.0738}
FAM_OF_AI = {"ReanimatedHorde": "F1", "SiegeBeast": "F2", "Brute": "F3", "Minion": "F4", "SuicideMinion": "F5", "Succubus": "F6", "SuccubusWitch": "F7",
             "Overseer": "F8", "Imp": "F9", "FrozenHorror": "F10", "BloodLord": "F11", "DeathMauler": "F12", "PutridDefiler": "F13", "SkeletonBow": "F14",
             "Bighead": "F15", "QuillRat": "F16", "Ancient": "F17", "Nihlathak": "F18", "BaalThrone": "F19", "BaalTaunt": "F19",
             "Catapult": "F21", "CatapultSpotter": "F21", "SiegeTower": "F21", "MinionSpawner": "F21", "GenericSpawner": "F21", "NpcBarb": "F21"}


def weights():
    path = os.path.join(DATA, "act5-population.tsv")
    if not os.path.exists(path):
        return dict(MODEL), "spawn model", "I"
    units, total = {}, 0
    for row in csv.DictReader(open(path), delimiter="\t"):
        f = FAM_OF_AI.get(row["ai"])
        total += int(row["units12"])
        if f:
            units[f] = units.get(f, 0) + int(row["units12"])
    return ({k: round(v / total, 4) for k, v in units.items()}, "game.exe population, Levels 110 to 131 Normal, 12 seeds, %d units; weight = share of all units placed (doors, town Barbarians and other Idle / Wussie units are the unattributed rest)" % total,
            "V run")


def main():
    w, basis, tag = weights()
    for f in FAMS:
        f["weight"] = w.get(f["id"])
        f["weight_tag"] = tag if f["id"] in w else None
    tally = {}
    for f in FAMS:
        tally[f["verdict"]] = tally.get(f["verdict"], 0) + 1
    out = {
        "title": "Act 5 monster fidelity chart data", "date": "2026-12-06", "card": "act5fid",
        "sources": ["docs/research/act5-monster-fidelity-2026-12-06.md", "docs/research/data/act5-population.tsv",
                    "docs/research/act1-monster-fidelity-2026-12-04.md", "docs/research/boss-fidelity-static-2026-12-04.md"],
        "target": "classic 1.14d vs d2d fork head 4a766efab (branch didle/rebase-20261205; think replay, oracles and population run 2026-12-06)",
        "population_mix": {"basis": basis, "weight_tag": tag, "unattributed_pct": round(100 * (1 - sum(w.values())), 1),
                           "caveat": "per-clear unit mix, not a kill share: no Act 5 kill logs exist. F14 to F16 stand in Bloody Foothills only and did not appear in the 12 seeds (its monsters come from presets the population run places differently), F20 (superuniques) and the Ancients' arena have no unit in a plain clear; F19 counts the BaalThrone and BaalTaunt units only"},
        "value_legend": {"MATCH": "compared or read and equal", "DEVIATES": "a difference was found", "UNTESTED": "not compared, or only a part compared (see partial)", "NA": "the layer does not apply to the family"},
        "tag_legend": {"V run": "game.exe's own code run against d2d, counts cited", "V read": "read in disassembly or source", "S": "an existing trace or upstream proof, not re-run", "I": "inferred", "U": "unverified"},
        "layers": LAYERS, "verdict_tally": tally, "families": FAMS}
    path = os.path.join(DATA, "act5-fidelity-chart.json")
    with open(path, "w") as fh:
        json.dump(out, fh, indent=1)
        fh.write("\n")
    print("wrote", path, len(FAMS), tally)


if __name__ == "__main__":
    main()
