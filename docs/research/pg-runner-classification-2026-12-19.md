# Proving Ground rows against the ScenarioRunner: classification, gap list, pilot (2026-12-19)

> status: current, 2026-12-19 (card pgclass, TASK-75147). Research and lab evidence only: nothing in the fork, the bot or the scenario files was changed. Runner and Proving Ground results here are lab evidence (label Unverified, setup CHEATED), not earned game runs. Fork code is not in this repo (GPL); the runner is described in [sr-p2-loader.md](../probes/sr-p2-loader.md), [sr-p4-driver.md](../probes/sr-p4-driver.md), [sr-p5-proof.md](../probes/sr-p5-proof.md) and [sr-sessiontick.md](../probes/sr-sessiontick.md). Plan: [scenario-runner-build-plan.md](scenario-runner-build-plan.md).

Tags: **V** = verified this session (command or file named), **S** = secondary (read in a doc or in code, not run), **U** = not verified.

## 0. Answers in short

- **Counts (V, `tools/provingground/scenarios/*.json`, 417 rows, the same 417 as `go run ./cmd/d2scenario smoke`): A 3, B 398, C 16.** A = 3 (2 distinct engine questions, one of them in two bot variants). B = 398 (381 active, 17 pending). C = 16 (4 active, 12 pending).
- **Why A is so small:** every Proving Ground row runs the real bot (`trigger.goals` is set on 414 of 417 rows and defaults to `campaign` on the other 3; 163 rows also tap the quest board; 279 active rows judge a bot log line). The rows test the bot, not the engine. A runner scenario file has fixed commands at fixed ticks and no bot; a row is only A when its verdict is an engine fact that one scripted interaction decides. Only the three Akara talks in town qualify.
- **So the way forward for the bot is B, not A:** run the unchanged bot against `d2d --scenario` through the devctl socket (the "bot seam"). Its determinism is already shown ([sr-p5-t6-rerun2.md](../probes/sr-p5-t6-rerun2.md): five full-bot runs identical to 12,000 ticks). What the 381 active B rows need from the runner is a converter (section 4) and verdict readers, not a new engine.
- **Pilot (section 5, V):** path 1 (Proving Ground, real bot, lab d2d) GREEN for cain.read, cain.read.stepexec, cain.report and, outside A, cain.scroll.field, cain.cage and cain.stones (all GREEN). Path 2 (runner session tier, hand-written recipe of wire verbs, no bot): **cain.report reproduces** (quest record 4 goes 8210 to 8209 on the Akara interaction, the same fact the row asserts); **cain.read does not** (the scroll stays, cause not found); a hostile-level row (cain.scroll.field) killed the scripted hero in 250 ticks. 
- Setup finding with weight for the converter: the runner's `hero.class` is the game's class id (0 Amazon, 1 Sorceress, 2 Necromancer, 3 Paladin, 4 Barbarian, 5 Druid, 6 Assassin; V: class 4 gave Barbarian stats, class 1 gave a Sorceress with a `sst` staff), the Proving Ground's `ClassIndex` is d2d's UI order (Barbarian 0, Necromancer 1, Paladin 2, Amazon 3, Sorceress 4). The two must be mapped.

## 1. Rule used

Each row is read from its own JSON (`internal/scenario/scenario.go` fields) and classified by the first rule that matches; a script (kept outside the repo, 30 lines of Python over the same JSON) printed the table of section 2 so a reader can redo it.

1. **C, row never ran anywhere (`status: pending`) and its `pending_reason` names a missing capability** (durability observer, `debug difficulty` form, the unlock state seed, tab layout before the start, a boss-kill event verb, the sandbox build, a state reader for the merc): 12 rows. A pending row that waits for bot-side work, a kit decision or a lab slot is B (17 rows).
2. **C, `build: sandbox`, or `needs` lists `sandbox-d2d-binary` or `unlock.state`:** the shipped sandbox d2d is not the runner build, and `unlock.state` is not in the `caps` of the runner build (V: `caps` of the sessiontick `d2d` with `--lab-verbs --item-verbs --vault-verbs --vault-pay` lists `item.create`, `item.full`, `item.vault`, `item.decode`, `item.price`, `vault.paygold`, `vault.creditgold`, `cube.make`, `read.minions`, `input.cast-point` and the rest of the `needs` names, but not `unlock.state`). 4 active rows.
3. **A, all of:** (a) `kind: step` with `step.action: talk`, start town; (b) every assert except `no_writes` is an engine-state kind (`item_in_pack`, `item_absent`, `quest_bits`, `stat_between`, `life_pct_at_least` and the like); (c) no `spawn`, `summon`, bot API, restart, fault, Vault seed. In words: one NPC dialog in a town, a verdict that is a fact of the game state, no combat, no travel, no policy. `no_writes` is neutral: the runner's seal makes it true by construction.
4. **B, everything else:** the bot's choices are what the row tests or what produces its verdict (a bot log line, the quest board, the Vault HTTP API, a boss kill judged from the bot log, a policy such as belt refill or points banking, a walk through a level with monsters).

What is not a rule: the class and seed matrix (a row is classified once; class and seed are parameters), `tier` (fast, full, nightly), and whether the row is green today.

Counts by group (V): A 3 (rows 2 fast, 1 full; 12 matrix runs), B 398 (33 fast, 253 full, 112 nightly; 1,220 matrix runs of the 381 active rows), C 16 (all full; 16 matrix runs).

## 2. The table (every row, 417 ids)

Rows of one group, file and reason are folded into one line. "bot log lines are the verdict" means at least one `log_line` assert (279 rows have one; the others of that line only differ in the first matching kind, which is why the order of the checks matters).

| Group | File (`tools/provingground/scenarios/`) | Scenario ids | Why |
|---|---|---|---|
| A | `cain.json` | `cain.read`, `cain.report`, `cain.read.stepexec` | one town NPC talk (Akara), engine-state asserts only, no combat or travel |
| B | `act1.json` | `act1.den.clear`, `act1.forgotten.countess`, `act1.forgotten.countess.sorc` | combat decisions (kill step) |
| B | `act1more.json` | `act1.burial.blood_raven`, `act1.tools.malus`, `act1.tools.malus.basic`, `act1.tools.barracks`, `act1.andariel.slaughter` | bot log lines are the verdict |
| B | `act2merc.json` | `drill.act2.merc.standin` | bot log lines are the verdict |
| B | `act2rerun.json` | `rerun.act2.cube.hubs` | bot log lines are the verdict |
| B | `act2town.json` | `drill.act2.town` | bot log lines are the verdict |
| B | `act2waypoints.json` | `drill.act2.waypoints.oasis` | bot log lines are the verdict |
| B | `agency.json` | `agency.plan-matches-profile` | bot log lines are the verdict |
| B | `amazon-assassin.json` | `points.amazon-bow-normal30-lands-at-30`, `points.amazon-javelin-normal30-lands-at-30`, `amazon.level-1-30`, `amazon.earned-act2`, `amazon.soak-3h-kit`, `points.assassin-fireblast-normal30-lands-at-30`, `points.assassin-sentry-endgame90-lands-at-30`, `assassin.level-1-30`, `assassin.earned-act2`, `assassin.soak-3h-kit` | bot log lines are the verdict |
| B | `apppreset.json` | `app.preset-fresh-andariel` | boss kill, judged from the bot log |
| B | `autoalloc.json` | `points.autoalloc-follows-build`, `points.autoalloc-follows-build-sorc-fire`, `points.autoalloc-refuses-locked-switch`, `points.autoalloc-necro-clvl4`, `points.autoalloc-handoff` | verdict from the bot API or a bot restart |
| B | `behaviour-scenarios.json` | `town.stash-gold-withdraw`, `town.resupply`, `belt.refill-after-fight`, `heal.town`, `loot.rare-ring-classified` | bot policy under test (state asserts) |
| B | `behaviour-scenarios.json` | `chicken.recovery`, `flail.areachanges` | bot navigation (area changes) |
| B | `board.json` | `board.sm.stop-cascades`, `board.sm.stop-idempotent`, `board.sm.start-idempotent`, `board.sm.busy-second-quest`, `board.sm.restart-mid-chain`, `board.park.persist-restart`, `board.retry.runs-a-step`, `board.handin.field-tap`, `board.handin.without-run`, `board.stale-accept-unblocks` | verdict from the bot API or a bot restart |
| B | `board.json` | `board.sm.one-head`, `board.view.reason-always` | verdict from the quest board (bot plan store) |
| B | `board.json` | `board.sm.regress-proxy`, `board.hold.too-weak`, `board.hold.timeout`, `board.auto.chain-safe-only`, `board.park-retry-after-release` | pending, never run: bot-side work, a kit decision or a lab slot first |
| B | `board.json` | `board.hold.restock`, `board.hold.restock-stash-gold`, `board.hold.broke` | bot log lines are the verdict |
| B | `cain.json` | `cain.scroll`, `cain.scroll.field`, `cain.stones`, `cain.cage`, `cain.scroll.stepexec` | travel or hostile level, bot decides (state asserts) |
| B | `cain.json` | `cain.scroll-already-taken`, `cain.scroll-already-taken.key`, `board.two-accepted-chunks`, `board.prereq-not-accepted`, `act1.wp.dark-wood`, `act1.wp.dark-wood.layout` | bot log lines are the verdict |
| B | `cain.json` | `cain.chain` | chain played end to end by the bot |
| B | `cain.json` | `board.stop-parked-chunk`, `board.prereq-start-tap` | verdict from the bot API or a bot restart |
| B | `cls-druid-barbarian.json` | `druid.level-1-30`, `druid.earned-act2`, `druid.soak-3h-kit`, `barbarian.level-1-30`, `barbarian.earned-act2`, `barbarian.soak-3h-kit` | bot log lines are the verdict |
| B | `combatdrills.json` | `combat.whirlwind-clears`, `combat.whirlwind-clears.control`, `combat.hold-interruptible`, `combat.teleport-reposition`, `combat.corpse-explodes`, `combat.hammer-in-pack`, `combat.hammer-in-pack.control`, `combat.point-spell-hits`, `combat.point-spell-hits.druid`, `combat.traps-stand`, `combat.army-holds`, `combat.army-holds.control`, `combat.pets-hold` | bot log lines are the verdict |
| B | `earnedsave.json` | `arena.andariel.sorceress.from-earned-save`, `arena.andariel.paladin.from-earned-save`, `act2entry.paladin.from-earned-save`, `act2entry.sorceress.from-earned-save` | boss kill, judged from the bot log |
| B | `engagement.json` | `engage.pack.paladin`, `engage.pack.sorceress` | bot log lines are the verdict |
| B | `evidence.json` | `evid.missile-dodge`, `evid.threat-dodge`, `evid.stand-ok`, `evid.stand-ok.control`, `evid.portal-guard`, `evid.checkpoint-cast`, `evid.checkpoint-idle` | bot log lines are the verdict |
| B | `faultsoak.json` | `soak.fault.socket-timeouts`, `soak.fault.socket-drops`, `soak.fault.cancel-storm`, `soak.fault.slow-input`, `soak.fault.mixed` | fault proxy between bot and game |
| B | `labstat.json` | `labstat.sanctuary.resist30`, `labstat.sanctuary.resist0`, `labstat.sanctuary.duriel0` | bot log lines are the verdict |
| B | `levelfresh.json` | `level.fresh-clvl18` | chain played end to end by the bot |
| B | `levelfresh.json` | `level.fresh-andariel-a`, `level.fresh-andariel-b`, `level.fresh-andariel-b-chicken`, `level.fresh-andariel-b-dmgfix`, `level.fresh-andariel-sorc-a`, `level.fresh-andariel-sorc-b`, `level.fresh-andariel-sorc-b-chicken`, `level.fresh-andariel-sorc-b-dmgfix`, `level.fresh-andariel-sorc-c`, `level.fresh-act2`, `level.fresh-andariel-b-nofloor`, `level.fresh-andariel-sorc-b-nofloor`, `level.fresh-andariel-b-potion`, `level.fresh-andariel-b-den1`, `level.fresh-andariel-b-den8`, `level.fresh-andariel-sorc-b-potion`, `level.fresh-andariel-sorc-b-den1`, `level.fresh-andariel-sorc-b-den8`, `level.fresh-andariel-necro-b`, `level.fresh-andariel-necro-c`, `level.fresh-act2-sorc`, `level.fresh-act2-nostaffx`, `level.fresh-act2-sorc-nostaffx`, `level.fresh-andariel-b-keep`, `level.fresh-andariel-sorc-b-keep`, `level.fresh-andariel-b-mercrev`, `level.fresh-andariel-sorc-b-mercrev`, `level.fresh-andariel-b-packdanger`, `level.fresh-andariel-sorc-b-packdanger`, `level.fresh-andariel-b-dangerflat`, `level.fresh-andariel-sorc-b-dangerflat`, `level.fresh-andariel-b-hitclass`, `level.fresh-andariel-sorc-b-hitclass`, `level.fresh-andariel-b-andy11`, `level.fresh-andariel-sorc-b-andy11`, `level.fresh-andariel-b-denarm-ours`, `level.fresh-andariel-b-denarm-sl`, `level.fresh-andariel-b-denarm-sp`, `level.fresh-andariel-sorc-b-denarm-ours`, `level.fresh-andariel-sorc-b-denarm-sl`, `level.fresh-andariel-sorc-b-denarm-sp`, `level.fresh-andariel-b-recert`, `level.fresh-andariel-sorc-b-recert` | boss kill, judged from the bot log |
| B | `loadout-atk.json` | `loadout.sorceress-atk-andariel-board`, `arena.andariel.sorceress-atk.l18-t10-merc`, `arena.andariel.sorceress-atk.l18-t10-merc-hc` | boss kill, judged from the bot log |
| B | `loadout-energy.json` | `loadout.sorceress-energy-fresh`, `loadout.sorceress-quests-energy-fresh` | bot log lines are the verdict |
| B | `loadout-retreat.json` | `loadout.paladin-andariel-board-retreat` | boss kill, judged from the bot log |
| B | `loadout-strength.json` | `loadout.sorceress-quests-str-fresh` | bot log lines are the verdict |
| B | `loadout.json` | `loadout.paladin-example-fresh`, `loadout.paladin-quests-fresh`, `loadout.paladin-quests-long-fresh`, `loadout.paladin-quests-gear-fresh`, `loadout.paladin-act1-andariel`, `loadout.paladin-hammerdin-fresh`, `loadout.paladin-hammerdin-late-cheated`, `loadout.sorceress-example-fresh`, `loadout.sorceress-example-early`, `loadout.paladin-example-clone`, `loadout.paladin-hammerdin-clone`, `loadout.sorceress-blizzard-late-cheated`, `loadout.sorceress-quests-fresh`, `loadout.paladin-act2-slices` | bot log lines are the verdict |
| B | `loadout.json` | `loadout.paladin-andariel-board` | boss kill, judged from the bot log |
| B | `manage.json` | `manage.equip-immediate`, `manage.identify-immediate`, `manage.recall-now` | verdict from the bot API or a bot restart |
| B | `manakitfit.json` | `route.manakitfit-sorc` | bot log lines are the verdict |
| B | `merc.json` | `merc.kashya-handin` | verdict from the bot API or a bot restart |
| B | `navexit.json` | `nav.bloodmoor-coldplains`, `nav.barracks-return`, `nav.barracks-return.goto`, `nav.inner-cloister-cathedral`, `nav.catacombs-hop-33-34`, `nav.catacombs-hop-34-35`, `nav.catacombs-hop-35-36`, `nav.catacombs-hop-36-37` | bot log lines are the verdict |
| B | `necro-acts.json` | `necro.drill.act2.radament`, `necro.drill.act2.cube`, `necro.drill.act2.shaft`, `necro.drill.act2.amulet`, `necro.drill.act2.assemble`, `necro.drill.act2.summoner`, `necro.drill.act2.duriel`, `necro.drill.act2.radament.handin`, `necro.drill.act3.lam_esen`, `necro.drill.act3.blade`, `necro.drill.act3.golden_bird`, `necro.drill.act3.council`, `necro.drill.act4.izual`, `necro.drill.act4.hellforge`, `necro.drill.act5.siege`, `necro.drill.act5.prison`, `necro.drill.act5.betrayal`, `necro.drill.act5.ancients`, `necro.drill.act5.baal` | bot log lines are the verdict |
| B | `necro-epic.json` | `points.necro-leveling-normal30-lands-at-30`, `points.necro-summoner-normal30-lands-at-30`, `points.necro-summoner-sme-lands-at-30`, `points.necro-poison-nova-sme-lands-at-30`, `points.necro-summoner-endgame90-lands-at-30`, `necro.level-1-30`, `necro.earned-act2`, `necro.soak-3h-kit` | bot log lines are the verdict |
| B | `necro.json` | `necro.upkeep-pack`, `necro.curse-unique`, `necro.revive-after-death`, `necro.paladin-pack`, `necro.corpse-ce5`, `necro.corpse-ce1` | combat decisions (minions or casts) |
| B | `necro.json` | `necro.mana-budget-10min`, `necro.nova-pack`, `necro.nova-immune`, `necro.act1-stage1`, `necro.act1-tools`, `necro.act1-andariel`, `necro.act1-stage1-nomp`, `necro.tools-paladin-control` | bot log lines are the verdict |
| B | `necro.json` | `necro.act1-earned` | chain played end to end by the bot |
| B | `necro.json` | `necro.den-l14`, `necro.den-l16` | combat decisions (kill step) |
| B | `official.json` | `official.paladin-andariel-t10`, `official.sorceress-andariel-t18`, `official.paladin-andariel-t18-town`, `official.sorceress-andariel-t18-town`, `official.necromancer-andariel-t18-town` | boss kill, judged from the bot log |
| B | `points.json` | `points.bank-by-default`, `points.autopilot-spends-by-verb` | bot policy under test (state asserts) |
| B | `points.json` | `points.api-skill-legal-and-illegal`, `points.sheet-matches-dump` | pending, never run: bot-side work, a kit decision or a lab slot first |
| B | `points.json` | `points.sorc-fire-lands-at-30`, `points.necro-summoner-lands-at-30`, `points.paladin-hammerdin-lands-at-30`, `points.barbarian-frenzy-lands-at-30`, `points.druid-fire-lands-at-30` | bot log lines are the verdict |
| B | `questdrill.json` | `drill.andariel.clvl19`, `drill.andariel.kit19`, `drill.act1.sail`, `drill.act2.radament`, `drill.act2.cube`, `drill.act2.shaft`, `drill.act2.amulet`, `drill.act2.assemble`, `drill.act2.summoner`, `drill.act2.duriel`, `drill.act2.radament.l30`, `drill.act2.radament.handin`, `drill.act3.lam_esen`, `drill.act3.blade`, `drill.act3.golden_bird`, `drill.act3.council`, `drill.act3s.lam_esen`, `drill.act3s.blade`, `drill.act3s.golden_bird`, `drill.act4.izual`, `drill.act4.hellforge`, `drill.act5.siege`, `drill.act5.prison`, `drill.act5.betrayal`, `drill.act5.ancients`, `drill.act5.baal`, `drill.andariel.stand`, `drill.tools.merc17`, `drill.act3s.lam_esen.bazaar`, `drill.andariel.live21`, `drill.act1.kill-to-sail`, `drill.andariel.live21.kit`, `drill.andariel.live21.life`, `drill.andariel.live21.bold`, `drill.andariel.live21.kit.bold`, `drill.act2.amulet.strong`, `drill.act2.radament.l30.strong`, `drill.act1.warriv-nobit`, `drill.act1.warriv-nightmare`, `drill.act2.sail`, `drill.act2.sail.pending`, `drill.act3.orb-stairs`, `drill.act4.hop`, `drill.act5.summit-stairs`, `drill.act4.seals` | bot log lines are the verdict |
| B | `questdrill.json` | `drill.act5.baal-restart` | verdict from the bot API or a bot restart |
| B | `readycombat.json` | `rc.buffs-stay-up.sorceress`, `rc.buffs-stay-up.barbarian`, `rc.buffs-stay-up.paladin`, `rc.missile.lightning`, `rc.missile.firewall`, `rc.missile.hydra`, `rc.stand-ok.fallen`, `rc.checkpoint.cast`, `rc.missile.council`, `rc.missile.vampire` | bot log lines are the verdict |
| B | `readycombat.json` | `rc.checkpoint.lowlife` | bot policy under test (state asserts) |
| B | `skpassa.json` | `loadout.assassin-fireblast-cheated`, `loadout.paladin-hammerdin-guide-cheated` | bot log lines are the verdict |
| B | `skpbarb.json` | `loadout.barbarian-frenzy-cheated` | bot log lines are the verdict |
| B | `skpdruid.json` | `loadout.druid-tornado-cheated` | combat decisions (minions or casts) |
| B | `skpdruid.json` | `loadout.druid-fire-cheated` | bot log lines are the verdict |
| B | `skpround2.json` | `loadout.amazon-bow-cheated` | bot log lines are the verdict |
| B | `skpround2.json` | `loadout.necromancer-summoner-cheated` | combat decisions (minions or casts) |
| B | `stepexec-act2.json` | `drill.act2.assemble.stepexec`, `drill.act2.duriel.stepexec` | bot log lines are the verdict |
| B | `stepexec-act2chunks.json` | `drill.act2.radament.stepexec`, `drill.act2.cube.stepexec`, `drill.act2.shaft.stepexec`, `drill.act2.amulet.stepexec`, `drill.act2.summoner.stepexec`, `drill.act2.radament.handin.stepexec` | bot log lines are the verdict |
| B | `stepgrounds.json` | `step.act1.smith.stand_click_pickup`, `step.act1.smith.malus_pickup`, `step.act1.smith.malus_pickup.sorc`, `step.act1.smith.stand_click_pickup.control`, `step.act1.smith.stand_click_pickup.control.sorc`, `step.act1.smith.stand_click_pickup.necro`, `step.act1.smith.stand_click_afar.necro`, `step.act1.caster_belt.restock.necro`, `step.act1.smith.room_stand.necro`, `step.act1.caster_loop.barracks.necro`, `step.act1.plan_overlap.necro` | bot log lines are the verdict |
| B | `stepgrounds_gen.json` | `step.act1.den_of_evil.clear_den.walk_blood_moor`, `step.act1.sisters_burial_grounds.blood_raven.travel_cold_plains`, `step.act1.sisters_burial_grounds.blood_raven.enter_burial_grounds`, `step.act1.sisters_burial_grounds.blood_raven.kill_blood_raven`, `step.act1.search_for_cain.scroll.travel_dark_wood`, `step.act1.search_for_cain.scroll.take_scroll`, `step.act1.search_for_cain.stones.travel_stony_field`, `step.act1.forgotten_tower.countess.travel_black_marsh`, `step.act1.forgotten_tower.countess.descend_to_cellar`, `step.act1.forgotten_tower.countess.kill_countess`, `step.act1.tools_of_the_trade.malus.travel_barracks`, `step.act1.sisters_to_the_slaughter.andariel.travel_catacombs`, `step.act2.radament.radament.travel_sewers`, `step.act2.radament.radament.kill_radament`, `step.act2.tainted_sun.amulet.kill_fangskin`, `step.act2.horadric_staff.shaft.travel_far_oasis`, `step.act2.horadric_staff.shaft.travel_maggot_lair`, `step.act2.arcane_sanctuary.portal.travel_palace_cellar`, `step.act3.guardian.mephisto.travel_durance2`, `step.act3.guardian.mephisto.travel_durance3`, `step.act4.terrors_end.seals.kill_vizier`, `step.act4.terrors_end.seals.kill_de_seis`, `step.act4.terrors_end.seals.kill_infector`, `step.act4.terrors_end.diablo.travel_river_of_flame`, `step.act4.terrors_end.diablo.travel_chaos_sanctuary`, `step.act5.rescue_arreat.doors.travel_frigid_highlands`, `step.act5.prison_of_ice.thaw.travel_frozen_river` | bot log lines are the verdict |
| B | `stepgrounds_gen.json` | `step.act1.den_of_evil.clear_den.clear_den`, `step.act2.summoner.kill_summoner.kill_summoner`, `step.act2.seven_tombs.duriel.kill_duriel`, `step.act3.guardian.mephisto.kill_mephisto`, `step.act4.hellforge.smash.place_soulstone`, `step.act4.terrors_end.seals.open_seals`, `step.act4.terrors_end.diablo.kill_diablo`, `step.act5.prison_of_ice.thaw.thaw_anya` | pending, never run: bot-side work, a kit decision or a lab slot first |
| B | `teleportproof.json` | `loadout.sorceress-teleport-cheated` | bot log lines are the verdict |
| B | `townplan.json` | `town.plan.guard-blocked-restock`, `town.plan.broke-after-bank`, `town.plan.malus-errand-gold`, `town.plan.belt-refill-from-pack`, `town.plan.sell-keeps-need`, `town.plan.scroll-hoard`, `town.plan.no-cast-in-town`, `town.plan.mana-kit-satisfiable`, `town.plan.short-gold-handover`, `town.plan.one-visit`, `town.plan.determinism` | bot log lines are the verdict |
| B | `townplan.json` | `town.plan.gold-short-priorities` | pending, never run: bot-side work, a kit decision or a lab slot first |
| B | `tphoard.json` | `town.tp-scroll-hoard` | bot log lines are the verdict |
| B | `vaultequip.json` | `vault.equip-one-tap`, `vault.equip-swap`, `vault.equip-ring-left`, `vault.equip-ring-right`, `vault.equip-set10`, `vault.equip-unid-one`, `vault.equip-revealed` | verdict from the bot API or a bot restart |
| B | `vaultequipv2.json` | `vault.equip-v2-swap`, `vault.equip-v2-set10` | verdict from the bot API or a bot restart |
| B | `vaultfull.json` | `vault.full-no-trim`, `vault.full-notice` | verdict from the bot API or Vault records |
| B | `vaultplacer.json` | `vault.placer-player-chain` | pending, never run: bot-side work, a kit decision or a lab slot first |
| B | `vaultreveal.json` | `vault.reveal-gold`, `vault.reveal-all`, `vault.reveal-gold-short` | verdict from the bot API or a bot restart |
| B | `vaultsell.json` | `vault.sell-instant` | verdict from the bot API or a bot restart |
| B | `vaultsellall.json` | `vault.sell-all` | verdict from the bot API or a bot restart |
| B | `vaulttabs.json` | `vault.tabs-place` | verdict from the bot API or Vault records |
| B | `vaulttabs.json` | `vault.tabs-move` | verdict from the bot API or a bot restart |
| C | `behaviour-scenarios.json` | `town.repair-trip` | pending: durability observer and `debug durability` argument form missing |
| C | `behaviour-scenarios.json` | `merc.hire-act1` | pending: merc fact not in the state reader |
| C | `behaviour-scenarios.json` | `difficulty.nightmare-start` | pending: `debug difficulty` argument form and a difficulty fact missing |
| C | `cain.json` | `cain.scroll.sandbox`, `cain.stones.shipped` | needs the shipped sandbox d2d build, not the runner build |
| C | `input-scenarios.json` | `input.skill-select-verb` | pending: needs the sandbox build (cmd select not switched in) |
| C | `input-scenarios.json` | `input.cast-point-lands` | pending: needs a fork build listing input.cast-point (now in caps of the runner build; row still pending) |
| C | `vaulttabs.json` | `loot.copy-and-sell` | pending: item verbs need a hidden lab slot; layout/unlock seed missing |
| C | `vaulttabs.json` | `loot.filter-reveal` | needs `unlock.state` (not in the runner build caps) |
| C | `vaulttabs.json` | `loot.filter-reveal-andariel` | pending: no event verb for a boss kill, unlock engine cannot see it |
| C | `vaulttabs.json` | `vault.tabs-affinity`, `vault.gemtab-cap` | pending: tabs cannot be laid out before the start |
| C | `vaulttabs.json` | `vault.shop-buy`, `vault.shop-reserve` | pending: no seed for the unlock state (`unlock.state` not in caps) |
| C | `vaulttabs.json` | `cube.gems-from-tab` | pending: needs the Horadric Cube item and the read-only `cube make` verb (in caps of the runner build; row still pending) |
| C | `vaulttabs_nowhere.json` | `vault.tabs-nowhere` | needs `unlock.state` (not in the runner build caps) |

Reading the B reasons (V counts): 245 rows judge bot log lines, 58 a boss kill from the bot log, 37 the bot API or a bot restart, 8 combat decisions by minions or casts, 8 a bot policy with state asserts, 5 combat on a kill step, 5 a travel or hostile-level walk with state asserts (the cain rows beside A), 5 a fault proxy, 3 an end-to-end chain, 3 Vault records, 2 navigation, 2 the quest board, 17 pending.

## 3. A rows in detail

| Row | Setup (`pre`) | Question and assert | Commands a script needs |
|---|---|---|---|
| `cain.read` (fast) | Sorceress or Paladin, clvl 17, purse 5000, a Scroll of Inifuss `bks` in the pack | Akara deciphers it: `bkd` in the pack, `bks` gone | walk to Akara, interact, one dialog line |
| `cain.read.stepexec` (fast) | the same, bot knob `quests.stepExec` 1 | the same fact; the knob is a bot knob, on a script path it does not exist | the same |
| `cain.report` (full) | clvl 17, purse 5000, quest record 4 = 8210 (0x2012, Cain free) | quest record 4 turns 0x2012 into 0x2011 (set 1, clear 2) | the same |

Near-A rows that stay B (V, the same asserts, but the interaction is not in a town): `cain.scroll`, `cain.scroll.stepexec`, `cain.scroll.field` (the tree click in the Dark Wood; the field twin skips the waypoint walk, the hero still crosses a level of monsters), `cain.stones` (five stones in the Stone Field), `cain.cage` (three champion archers stand beside the arrival in Tristram, `cain.cage` notes). The heal, shop and belt rows of `behaviour-scenarios.json` (`heal.town`, `town.resupply`, `belt.refill-after-fight`, `town.stash-gold-withdraw`) have state asserts and a short budget, but the question is the bot's policy (when to heal, what to buy), so a script that "talks to Akara" would pass without testing it: B.

A vacuous-pass check (V, by reading): `points.bank-by-default` asserts that 25 stat and 5 skill points are still unspent. A runner script with no commands would pass it; the row only means something with the bot running. That is why "state asserts only" is not enough for A.

## 4. Gap list: what the runner file lacks against `internal/scenario`

The runner file is `d2d.scenario/1` (format doc of the fork, S from [sr-p2-loader.md](../probes/sr-p2-loader.md) and the fork's `docs/scenario-runner.md` at `5051ddd36`/`63100bb9e`): `seed`, `ticks`, `checkpoint_every`, `hero` {class, name, expansion, hardcore, seed}, `start` {level}, `setup` ops, `commands`; no assertions at all (a checkpoint is a hash `H` line and the event log). Setup ops: `rng_seed`, `goto` (level, cell), `spawn` (monster, count 1..20), `give` (ground item at the feet), `set_level` (also experience), `set_stat` (0..15), `set_points`, `set_skill`, `equip`, `quest`, `merc`, `object`. Commands: `move`, `skill`, `interact` (unit id), `pickup`, `select_skill`, `stat_point`. Counts below are active rows (388) unless said. The count of active B rows with no setup gap is 132 (section 6).

### 4.1 Setup (`pre`) fields

| PG field (rows) | Runner op today | Gap and what the converter does |
|---|---|---|
| `level` (308) | `set_level` | covered. `hero_profile` banked: leave the points; played (98 rows): `set_points` plus `set_skill` per the build table (the converter must run `internal/scenario/hero` and resolve skill names by class, never ids in the file) and a `select_skill` command at tick 0 for the main attack |
| `gold`, `stash` (283, 53) | `set_stat` 14 / 15 | covered (S: P2 says "purse and stash gold") |
| `start`, `area`, `warp` (field start: 172 rows) | `start.level`, `goto` with a cell | covered; the PG field start is "town hero warped by `debug goto`", the runner starts the hero in the level directly (the arrival cell differs, `warp` rows give it) |
| `quests` (119) | `quest` (0..47, 16-bit flags) | covered. V: `quest` 4 = 8210 read back as 8209 after the Akara interaction (section 5). Records 0..6 of the fork layout map to quest ids 0..6 (S) |
| `merc`, `merc_level` (122, 82) | `merc` (type, level 1..98) | covered |
| `objects` (3), `skills` (18), `bind` (10), `summon` (6) | `object`, `set_skill`, `select_skill`, `skill` command at tick 0 | covered by ops and commands; `bind` and `summon` are commands, not setup, so they count as commands before tick 1 |
| `spawn` (54; 7 with `mod` or `super`) | `spawn` (monster, count) | plain spawn covered; champion, unique and `Super` (SuperUniques row) missing |
| `items` (200), `pack` (2), `belt` (193), `worn` (118), `kit_extra` (2) | `give` (ground), `equip` (ilvl 1 normal item) | **gap**: no placement in pack, belt, stash or body for an arbitrary item with quality and identified state. The session tier has `item move`, `item equip`, `belt` verbs, so the converter can emit a command list (give, pickup, move to the belt box), at the price of ticks before the "start". `give` quality 0..8 exists; `unid` and affixes (rares in `loot.rare-ring-classified`, the Vault rows) do not |
| `waypoints` (164) | none | **gap, the largest single one**: no op sets waypoint bits. A town-start row that travels by waypoint (the cain, quest and act rows) has no runner equivalent; the `goto` twin changes the question (travel excluded). Needs a `waypoint` op (a World call exists behind `debug wp`, S) |
| `stats` (118, raw `debug stat` ids) | `set_stat` 0..15 | ids in use are 0, 2, 4..9 (V from the JSON): covered; `resists` (2 rows, ids 39..46) outside 0..15: gap; fixed-point life and mana (`full_life`, `life_pct`, 11 rows): `set_stat` of life, scale U |
| `rooms_up` (9) | none | gap (U whether the runner's level has rooms up at the start) |
| `difficulty` (9) | `hero.difficulty` in the world tier only | gap in the session tier (sr-next section 2: it refuses `hero.difficulty`) |
| `gear_tier`, `gate_profile`, `kit_extra` (9, 3, 2) | `equip` | gap: the tiers in `data/gearTiers` are specific rares and sets, `equip` makes ilvl 1 normal items |
| `from_save` (8) | `hero.save` with a sha256 (plan 2.3, S: never exercised) | U |
| `board`, `board_also` (44, 6), `vault_records` (21), `ether` (0 active) | none | not the engine's: the bot's plan store, Vault records and wallet files. The converter writes them into the bot's data directory exactly as `d2scenario` does today; no runner change |
| `save_edit` (0 active) | none | none in use |

### 4.2 Verdicts (`assert` kinds)

| Kind (assert count over 417 rows) | Reader | Gap |
|---|---|---|
| `no_writes` (321) | the seal (`SealedError`, refused setup counted) | none; `writes after start: 0` becomes a property of the runner. The row's `cheats.jsonl` ledger of setup writes is replaced by the file's `setup` list |
| `log_line` (663), `boss_killed` (58) | the bot's own log | none if the bot runs; the verdict does not use the engine |
| `item_in_pack`, `item_absent`, `belt_at_least` (51, 9, 1) | socket `items`, `dump items` (V: the pilot read the pack with `items`) | a reader in the driver; belt vs pack is the `loc` field of `items` |
| `quest_bits` (81), `stat_between` (28), `skill_points` (27), `level_at_least` (23), `life_pct_at_least` (21), `merc_hired` (3), `portal_open` (2), `object_state` (0) | `dump quests` (V), `dump stats`, `state`, `debug portals` | readers only; the runner has none, a checkpoint file `expect` (hash per tick) is the planned form, a state assert is not |
| `api_reply` (69), `vault_*` (67), `board*` (14) | the bot's HTTP listeners and plan store | none if the bot runs |
| `area_changes_le`, `minions_at_least`, `hero_casts_at_least` (12, 8, 0) | bot log, `debug minions`, combat journal | readers exist as verbs of the fork |

### 4.3 Goals, triggers, class, build, seed

- **Goals and triggers:** the runner has no goal and no bot. `trigger.goals`, `knobs` (372 rows), `build` (121), `acts`, `driver: board-taps` (163), `api` (36), `restart_at_s` (3), `faults` (5) are bot arguments or bot-side drivers. On the bot seam they are the bot's command line and the tapper, unchanged; in a runner file they have no field. A is the only group where they are dropped.
- **Class:** 1,248 matrix runs (388 rows, classes Paladin 250, Sorceress 213, Necromancer 65, Barbarian 9, Druid 8, Assassin 7, Amazon 6 as row-class pairs). The runner takes one `hero.class` as game class id; the converter must map the PG UI index to it (section 0) and emit one file per class. Never fall back to Sorceress (AGENTS.md build flexibility).
- **Build:** the PG `trigger.build` names a leveler table; in the runner it is only the skill bytes (`set_skill`, `select_skill`) the converter derives from that table. The bot reads its own build from its config.
- **Seeds:** PG matrix seeds are the `--seed` of the bot run, which is the d2d map seed (S). The runner has the map `seed` and a separate `rng_seed` for the World's rng; a Proving Ground seed maps to `seed`, and `rng_seed` stays a fixed constant per row unless a row needs a second dimension. V: an unchanged `rng_seed` gives identical runs, a changed one differs from tick 1 ([sr-p5-proof.md](../probes/sr-p5-proof.md) T3).
- **Time:** PG budgets are virtual minutes (`budget.virtual_min`); runner `ticks` are 40 ms (25 per second): 10 virtual minutes = 15,000 ticks.

### 4.4 What a converter has to do (order of work)

1. Class map and `hero` block; `start` and `goto`; `set_level`, purse, stash, quests, merc, plain spawns, objects, skills (all covered today).
2. Emit the bot side unchanged (config, plan store, Vault records) and start `d2d --scenario FILE --devctl SOCK` instead of the lab d2d with `--lab-verbs` attach; the bot connects to the socket. U: the managed-start path (`--managed`) of `d2bot` with a scenario file is not tried; T6 used `--d2d-args "--lockstep"` against the plain d2d.
3. Fill the three op gaps in the fork, in order of rows unlocked: `waypoint` (164), item placement (200), then `Super`/champion spawns (7), resists (2), difficulty in the session tier (9).
4. Add the readers as a small Go package in this repo (`items`, `dump quests`, `dump stats`, `state`), shared by A scripts and B verdicts, so the existing `scenario.Evaluate` runs unchanged on a `State` read from the runner.
5. One file per (row, class, seed), a golden hash per file (`expect`) once the row is green.

## 5. Pilot

Both paths ran headless on the lab worker host, `nice -n 19`, registered through `tools/agentrun.sh pgclass`, at most two d2d at once, no game window, nothing of another agent touched (load 5 to 10 on 16 cores, idle plus nice above 25 percent, checked with `top`). Class Sorceress, seed 11.

**Path 1, the Proving Ground (V):** `PG_DIR=<lab dir>/pgclass PG_DATA=<game data> PG_D2D_BIN=<lab d2d: the line build 20261209-e882f88b> tools/provingground/run.sh -id <row> -class Sorceress -seed 11 -parallel 1`, bot built from this worktree (main at `30bdb6deb` plus the card). Result file of each run in the lab dir (`results.json`, `ledger.jsonl`).

**Path 2, the runner session tier (V):** the sessiontick build of the fork (`63100bb9e`, `d2d` sha256 `b8da0d252ea3b5000762cd1599025fd9ab9f3937998ab08498f4a66f4f95c694`): `d2d --no-save --data <game data> --scenario FILE --headless --devctl SOCK`, `lockstep on`, then a hand-written recipe of wire verbs through the socket (`step`, `npcs`, `cmd interact`, `cmd move`, `menu`, `items`, `dump quests`, `pickup`, `debug position`). The scenario files are generated by hand (a converter was not built; the three files are in the lab dir). No bot.

| Row | Path 1 (PG, real bot) | Path 2 (runner, recipe) | Compared |
|---|---|---|---|
| `cain.report` | GREEN, 10 virtual min, 31 s wall; `quest_bits` record 4 set 1 clear 2 ok | `quest` op record 4 = 8210; the interact `cmd interact 9` walks Akara's corner (3 side steps, the same `ApproachNPC` problem the bot has), the menu opens, record 4 reads **8209** (0x2011) after the approach (V) | same fact, **equal** |
| `cain.read` | GREEN, 31 s; pack `bkd`, no `bks`. Journal digest of `dump items` changes at tick 746 and of `dump quests` at 754, 32 ticks after the third `cmd interact 9` at tick 714, before any menu click (V, journal) | `set_level` 17, purse 5000, `give bks` (ground), `pickup`, approach Akara (menu opens), then `menu choose talk`, a real `move`+`click` on the talk line, 100 to 200 ticks: the pack still holds `bks`, no `bkd`, record 4 stays 0, record 1 stays 4 (V, five variants). The same on a plain lab game (`--lab-verbs`, `debug stat`, `debug give bks pack`, the PG setup verbs): the same, so it is not the runner's setup (V) | **not reproduced**; cause U. Candidates: the PG hero is saved and reloaded before the bot's game (Akara's greeting state), the bot's third interact timing, a dialog step the recipe misses |
| `cain.read.stepexec` | GREEN, 10 virtual min (the same setup as `cain.read`, one bot knob) | not run: the path-2 recipe is identical to `cain.read`, so the result would be too | n/a |
| `cain.scroll.field` (boundary, B) | GREEN, 15 virtual min, 39 s | Dark Wood, `goto` 5, `set_level` 17: the Tree of Inifuss is object 0 at (44.5, 44.5), 33 monsters in the level. A straight `cmd interact 0` walk: the hero was dead 250 ticks later (V: the staff gone from the body, 5000 gold on the ground, life 55 at clvl 17 from `set_level` alone) | a scripted walk fails where the bot succeeds: **B, as classified** |
| `cain.cage` (boundary, B) | GREEN, 25 virtual min, 68 s | not tried | n/a |
| `cain.stones` (boundary, B) | GREEN, 25 virtual min | not tried | n/a |

Findings (V unless marked):

1. **A is not "no commands needed".** Even a town NPC dialog needs the bot's own approach logic (`internal/d2dctl/town_verbs.go` `ApproachNPC`: the straight walk stops at an object, a side step and a second interact reach the NPC). The recipe needed three tries. A "fixed commands" script therefore means a small policy per row (a `PolicyDriver`, [sr-p4-driver.md](../probes/sr-p4-driver.md)), or a recorded command list from a green bot run replayed by a `ScriptDriver` (the d2ddet journals of T6 are such lists, S).
2. **The runner reproduces the engine facts of one of the two pilot rows** (`cain.report`), and the other diverges from the path that the bot's journal shows. That is a finding about the engine setup of path 1 (a saved and reloaded hero) as much as about the runner, and it is the first thing to settle before the A group is trusted: run `cain.read` once with the runner starting from `hero.save` of the PG hero's `.d2s` (the PG slot keeps it), U.
3. **`set_level` alone gives a level-17 hero with 55 life** (V: `dump stats`). The PG hero is the same on path 1 (banked profile: statpts 80 unspent) and the bot survives the Dark Wood because it chooses what to fight and what to avoid. Rows with a level and no stat spend need the converter's `set_stat` of life, or the bot.
4. **Path 1 is cheap enough to compare against every B row later:** 31 to 68 s wall per row at 10 to 25 virtual minutes (V, five runs), one lab d2d slot.

## 6. Recommendation for the bot (owner order: bot first)

1. Do not build A first. Three rows, two engine questions, one of them already diverging between paths: it is the cheapest place to learn the converter's setup differences, nothing more.
2. Build the converter for the B rows that need no fork change: the 132 active B rows whose setup uses none of the fields without a runner op (`waypoints`, `items`, `pack`, `belt`, `worn`, `kit_extra`, `gear_tier`, `gate_profile`, `resists`, `rooms_up`, `difficulty`, `from_save`, champion or `Super` spawns; V, counted from the JSON; 44 of them are `levelfresh.json`). Run each on both paths and compare the PG verdict. The first deliverable is the pair of verdicts per row, not a speed-up.
3. Fork work in order: a `waypoint` op, item placement in `give`, then `Super` and champion spawns. Each is a fork card; this doc names them only.
4. Keep the C rows out until their capability exists (the 12 pending rows name theirs; `unlock.state` is the one that blocks the Vault tab rows).

## 7. Limits (U)

One seed (11), one class (Sorceress), one host, one day. The class map for classes other than Barbarian (4) and Sorceress (1) is S (game ids). A is judged from the row JSON and the notes, not from a run of every row; the five path-1 runs are single runs. The path-2 recipe is hand-written and not committed (lab dir). The converter's setup differences (section 5, finding 2) are not isolated. No game window, no Wine game, no earned run.
