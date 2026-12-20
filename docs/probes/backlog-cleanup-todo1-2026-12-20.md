# Backlog cleanup, shard todo1 (2026-12-20)

> status: current. Card bcleantodo1 (TASK-75231), branch agent/bclean-todo1, coordinator cleanup RULES of 2026-12-20. Every card of the shard (93 To Do cards) is examined once; the reason is on the card (`result:` for closed cards, `lane_note:` for kept, parked or deferred ones). Tags: V read from git or a ledger file in this job, S read from a card or doc, U not shown.

Context used for every row: the dark-launch ledger files under `data/darklaunch/`, `git log origin/main`, the card files, the owner freeze (AGENTS.md Freeze; Act 1 open for other classes after the Paladin earned kill, Act 2 for other classes only after Paladin is green in Act 2; no new Act 3 to 5 chains).

## Chain roots

- TASK-757 town5: ALIVE (town.plan stays enabled-not-default, extended by the owner 2026-12-18). Dependents: townflip TASK-972 (kept on it), town10 TASK-763 (its real gate is the arbiter leaving shadow, so moved to arbmig TASK-973). town5 now waits for malusgold TASK-74864.
- TASK-19 and TASK-1292 are not in this shard (their dependents are Proposed cards of other shards).

## Table

| TASK | old | new | lane | reason + evidence | open question |
|---|---|---|---|---|---|
| TASK-723 | To Do | To Do | bot, later | dlv-upkeep-minions: AC 2 moot (combat.deliveryUpkeep default-on mode 2, V ledger); AC 3 A11 for summoner specials kept; Done dep 721 removed | |
| TASK-727 | To Do | To Do | bot, later | dlv-aim-point: AC 1 scenarios ran RED 2026-12-17; now depends on pointtrap TASK-74865; Done dep 726 removed | |
| TASK-730 | To Do | To Do | bot, later | dlv-press: A1 rate and race x20 remain; Done dep 726 removed | |
| TASK-731 | To Do | To Do | bot, later | dlv-move-tele: D22, row 16/A5, race x20 remain; Done deps 720, 721 removed | |
| TASK-732 | To Do | To Do | bot, later | dlv-move-melee: race x20 and live rows remain; waits for 730, 731 | |
| TASK-757 | To Do | To Do | bot, next (was now) | town5 root alive; AC 3 waits for malusgold TASK-74864 (RED 4/4, V card); Done dep 715 removed | |
| TASK-763 | To Do | To Do | bot, later | town10: dependency moved 757 -> arbmig TASK-973 (AC 2 is the arbiter leaving shadow); Done dep 715 removed | |
| TASK-972 | To Do | To Do | bot, later | townflip: owner kept town.plan dark until the earned runs (V ledger 2026-12-18); Done deps 955, 758, 759, 761 removed | |
| TASK-973 | To Do | To Do | bot, later | arbmig: AC 2 now depends on dlgradbot TASK-74799 (graduate or by_design bot.arbiterControl) | |
| TASK-983 | To Do | Done (obsolete) | bot | bsmdef: quests.boardSM graduated default-on and deleted in gradwave-quests b91c59b86e (V); restart drill never recorded, not claimed | |
| TASK-1628 | To Do | Deferred | lab, parked | arenagates: cheated-arena level re-derivation overtaken by the owner order 2026-12-17 (SL align, earned runs decide); sweep never written up (V probe doc) | |
| TASK-1677 | To Do | To Do | lab, next | paladinrow: row still asserts an uncast buff (V readycombat.json unchanged); hygiene fix | |
| TASK-1714 | To Do | Deferred | lab, parked | necroarena: cheated arena gate read conflicts with SL alignment and the earned rule; Necromancer path is act1-ready-necromancer 2026-12-20 | |
| TASK-1735 | To Do | To Do | bot, later | monxp: still the 10 x mlvl fit (V code) | |
| TASK-1736 | To Do | Done (obsolete) | bot | monretreat: d2d is the product engine; fiddyn TASK-1721 found Andariel equivalent (S) | |
| TASK-1792 | To Do | To Do | bot, later | roadmanasupply: AC 2 unmet; manaKitFit default-on; current Sorceress analysis is sordeath TASK-75026 | |
| TASK-1873 | To Do | To Do | bot, later | act2xp: rows still missing (V csv); Act 2 open for the Paladin | |
| TASK-1875 | To Do | To Do | bot, later | act2targets: name list still in target.go (V) | |
| TASK-1877 | To Do | To Do | bot, later | mercboss: no boss damage percent read (V grep); waits for D13 | |
| TASK-1879 | To Do | To Do | core, next | summonercaster: quick stale check, test absent (V) | |
| TASK-1902 | To Do | Done (offline) | bot | flatwatch: all boxes ticked, delivered by nestfight/pinfirst (1891, 1892 Done) | |
| TASK-1903 | To Do | Done (offline) | bot | holyfirst: opt-in data variant, A/B no difference (direction only), boxes ticked | |
| TASK-1908 | To Do | To Do (partial) | bot, later | potionact: chooser on main, walk open; matters from Act 2 | |
| TASK-1909 | To Do | To Do (partial) | bot, later | bosscure: thawing line for Duriel open; Mephisto frozen | |
| TASK-2001 | To Do | To Do (partial) | ops, next | priorartprocess: register update and next sweep card open | |
| TASK-2025 | To Do | Done (offline) | bot | evademask: always on, pure tests; rode in the earned pin 6c033f5d1 (V ancestor), no targeted live read | |
| TASK-2027 | To Do | Done (obsolete) | lab | mercdrink: merc.potionLifePct already 75 = SoloPlay since 2f2ebddc09 (V); SL-align rule | |
| TASK-2028 | To Do | To Do (partial) | bot, later | shrinewell: lab count and walk wiring open | |
| TASK-2029 | To Do | Done (obsolete) | lab | stagehold: pre-pull hold built default-on (2f2ebddc09, V); earned kills exist | |
| TASK-2047 | To Do | Deferred | bot, parked | affixrows: rows empty in Normal; Nightmare/Hell follow the frozen Acts 3-5 | |
