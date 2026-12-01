# Skill proof round 3: Necromancer summoner with the minion census, 2026-12-01

Author: Claude (agent skpround3). Card TASK-1472. Follows `skill-proof-round2-2026-12-01.md` section 3. CHEATED hero (clvl 30, table points, 30000 gold, max mana 235 by debug stat 9 and 8): mechanics only. One run, seed 11, `-parallel 1`, nice 19, load 11, lab d2d `d2d.rebase-20261130-d7e6d776-linuxbuild`.

Changes: the row needs `read.minions` (round 2 ran without it: the census was blind), has spare mana, and asserts `minions_at_least 2`. The Amazon row already asserts Exploding Arrow, not Fire Arrow (round 2 fix); not rerun.

## Result: BLOCKED on the final census only (V: bot log, results.json)
- writes after start 0; deaths 0.
- Summon lines: 69 `grew=true`, 33 `grew=false` (round 2: 0 true). Raise Skeleton 54+35 lines (`minions=2 paid=true`), Raise Skeletal Mage 40 (`minions=7`).
- Corpse Explosion: 202 `combat corpse-explosion` lines, 222 kills with it as the last cast (round 2: 0).
- Kills by last_skill: Teeth 587, Amplify Damage 363, Corpse Explosion 222, Raise Skeleton 11, Raise Skeletal Mage 3, Bone Armor 6 (buff lines 17).
- All other assertions pass; the row is BLOCKED because `debug minions` was not observed at the end. Fix applied, not rerun: the row now also needs `lab-verbs-attach` (as `necro.upkeep-pack`).
- Revive is in no row of the normal30 table: still unproven.
