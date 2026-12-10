#!/usr/bin/env python3
"""monfid2b: kills per monster name from bot logs ("combat kill" lines), restricted to the Act 2 dungeon family names.

    python3 -I tools/emu/mf2b_killmix.py LOG [LOG ...]

Prints every name seen (not only the top 70 of mf1_killmix.py) with kills, share of all kills and credited XP, then the
Act 2 dungeon families' totals. Read only: no game."""
import sys, json, collections

FAM = {
    "Skeleton (Burning Dead, Horror)": ["Burning Dead", "Horror"],
    "Skeleton Archer (Burning Dead Archer, Horror Archer)": ["Burning Dead Archer", "Horror Archer"],
    "Skeleton Mage (Burning Dead Mage, Horror Mage)": ["Burning Dead Mage", "Horror Mage"],
    "Sand Raider (Sand Raider, Invader)": ["Sand Raider", "Invader"],
    "Dune Beast": ["Dune Beast"],
    "Huntress": ["Huntress"],
    "Spear Cat": ["Spear Cat"],
    "Maggots (Sand Maggot, Rock Worm)": ["Sand Maggot", "Rock Worm"],
    "Black Locusts": ["Black Locusts"],
    "Scarabs (Dung Soldier, Sand Warrior, Scarab)": ["Dung Soldier", "Sand Warrior", "Scarab"],
    "Mummies (Dried Corpse, Decayed, Embalmed)": ["Dried Corpse", "Decayed", "Embalmed"],
    "Greater Mummy (Hollow One, Guardian)": ["Hollow One", "Guardian"],
    "Claw Viper (Claw Viper, Salamander)": ["Claw Viper", "Salamander"],
    "Desert Wing": ["Desert Wing"],
    "Blunderbore": ["Blunderbore"],
    "Act 2 superuniques": ["Radament", "Bloodwitch the Wild", "Fangskin", "Coldworm the Burrower", "Fire Eye", "Leatherarm", "Dark Elder"],
}
c = collections.Counter(); x = collections.Counter(); files = 0
for p in sys.argv[1:]:
    files += 1
    for l in open(p, errors="replace"):
        if '"combat kill"' not in l:
            continue
        try:
            d = json.loads(l)
        except Exception:
            continue
        if "monster" in d:
            c[d["monster"]] += 1; x[d["monster"]] += d.get("xp", 0)
t = sum(c.values())
print("files", files, "kills", t)
sel = 0
for fam, names in FAM.items():
    k = sum(c[n] for n in names); sel += k
    print(f"{fam}|{k}|{100 * k / max(t, 1):.2f}|" + ",".join(f"{n}={c[n]}" for n in names))
print("dungeon family kills", sel, f"{100 * sel / max(t, 1):.2f}")
