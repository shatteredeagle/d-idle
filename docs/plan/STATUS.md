# Where we are (hand-written part rewritten 2026-11-27 by TASK-46; the generated block at the bottom is current)

> status: hand-written part is a 2026-11-27 snapshot (the generated block at the bottom is current); where it disagrees with Current truth and the 2026-12 to 2027-01 lines of docs/decisions.md, those win: G1 is the release gate (Earned only), class order of 2026-12-15, the per-act freeze rule, the worker host open all day. Ranking is the tier ladder of [ADR 0016](../adr/0016-automation-ladder.md), not the goals G-A to G-F of ADR 0015. Source of every line: [Current truth in decisions.md](../decisions.md), the ADRs it links, and `python3 tools/backlog/plan.py` (the ranked board; per-task status is in `backlog/tasks/`). Numbers are not copied here: they live in the doc each line links, `git log` or the generated block. Tags: V verified, S secondary, U unverified; a line without a tag is a pointer.

## Direction
- d.idle is an incremental Diablo II on d2d: the player gives orders and answers questions, never controls the hero; automation is the progression, tiers T0 Order-taker to T5 Farmer ([ADR 0016](../adr/0016-automation-ladder.md), [ladder](../research/automation-ladder.md)).
- Work is ranked fun-first for now ([ADR 0017](../adr/0017-direction-fun-first-2026-11-07.md), [direction review](../research/direction-review.md)); tier order T0 to T5 ranks the work, a bot defect is fixed now when it breaks play at the tier being built.
- Proving Ground first ([ADR 0020](../adr/0020-proving-ground-and-stat-skill-agency.md), gate rules [ADR 0027](../adr/0027-proving-ground-gate-and-night-window.md)): scripted lockstep scenarios are meant as the merge gate. What the merge step really runs today is stated in the Current truth bullet, not here.
- Decision records since the ladder: quest board lifecycle ([ADR 0025](../adr/0025-quest-board-lifecycle-stored-runs.md), [questboard](../questboard.md)), combat engine ([ADR 0026](../adr/0026-combat-engine-capability-table-and-grammar.md)), one supply need in town ([ADR 0028](../adr/0028-one-supply-need-town-planner.md)), vault gold, sale and equip ([ADR 0029](../adr/0029-vault-gold-payment.md)), operator quest control ([ADR 0030](../adr/0030-operator-quest-control.md)), the logic review ([research](../research/fable-logic-review-2026-11-25.md), [arbiter](../arbiter.md)).
- Backends: d2d is the product and the development backend; game.exe 1.14d is the fidelity oracle; deviations are fixed upstream or listed as shims in [d2d-deviations.md](../d2d-deviations.md). Fidelity is judged by per-rule differentials ([ADR 0023](../adr/0023-fidelity-by-rule-differentials.md)), not the old A:B verdict.

## Gates
- Gate names: Gate 0 to 3 are the d2d ladder (drills, 2 h, 8 h, 24 h); Gate A is the 24 h unattended d2d run of the Done-means bullet (docs/decisions.md Current truth). Rules and numbers: [soak-gates](../contracts/soak-gates.md); run records: [g1-log](../g1-log.md).
- Gate 2 and Gate 3 are kept as the T4 acceptance and run once T4 is reached; Gate 2 and Gate 3 (the d2d ladder) run once T4 is reached; the fun-first pause of [ADR 0017](../adr/0017-direction-fun-first-2026-11-07.md) D1 has ended ([ADR 0016](../adr/0016-automation-ladder.md)). The release gates G1 to G8 are a different set. No gate is a ranking of work.
- Checks that still need a live game are not ticked on cards; they are rows in [live-checks.md](../live-checks.md).

## What is being built (the ranked list is `python3 tools/backlog/plan.py`)
- The ladder and the watch screen: the tier slice, the player screen and its video feed ([watch screen design](../research/watch-screen-design.md), [video feed](../video-feed.md)); a LAN play session is one command (`docs/play-session.md`, card TASK-43).
- Agency and the arbiter migration, the Proving Ground, town planning, the input layer and the first-hour work: each is a Backlog.md task; read its card, not this page, for its state.
- The tester build is the d2d container with the fork's source, tester brings their own game data (no tester channel since 2027-01-02, only the owner tests; the container is a packaging, [ADR 0032](../adr/0032-standalone-app.md); [plan](../research/tester-build-plan.md), card TASK-28 and TASK-29 for licence and pack).
- Dark-launched features and their review dates: the DARK-LAUNCH table of `plan.py`, rows in `data/darklaunch.json`.

## Upstream and the fork
- The d.idle fork of d2d is public as `d2d-didle` (GPL, lab verbs flag-gated, off by default); nothing goes upstream or to GitHub without the user, except the decomp lane's standing go for its own PRs (AGENTS.md; [ADR 0003](../adr/0003-d2d-fork-private-gpl.md)). PR state: [openpr-log](../research/openpr-log.md), [upstreamsync](../upstreamsync.md), contract [upstream-pr](../contracts/upstream-pr.md).

## What runs where
- The worker host runs d2d gates, drills and the heavy lab work all day, hidden, at nice 19, and stops only for a Steam game or the owner at the desktop (owner 2027-01-01, docs/decisions.md section 2027-01-01; the night-window texts of [ADR 0027](../adr/0027-proving-ground-gate-and-night-window.md) and ADR 0037 are superseded). The coordinator manages resourcing until Orrery takes over ([worker capacity](../process/worker-capacity.md) is history for the window). Whether anything is in flight now is not known from this page (U): check the board before starting.
- This public repo holds the bot, docs, contracts and tasks; lab tooling and the fork patches live in the private ops repo and the fork (never here, [public split](../process/public-split.md)).

## Waiting on the owner
- The tasks assigned to the user are listed under "WAITING ON OWNER" in `plan.py`; the list is generated, not copied here. The class order was set by the owner on 2026-12-15 (docs/decisions.md, U whether it still governs) and the per-act rule of 2027-01-01 replaced the third-class freeze.

<!-- statusgen:begin (generated by `python3 -I tools/backlog/status.py status --write`; do not edit by hand) -->
### Active changes
| task (backlog/tasks) | status | agent | owns | exclusive |
|---|---|---|---|---|
| fid-poison-res-diag | deferred | - | `docs/research/fid-poisonres-trace.md` | - |
| drillskills | deferred | - | `internal/scenario/`<br>`cmd/d2scenario/`<br>`tools/provingground/scenarios/combatdrills.json`<br>`tools/provingground/scenarios/necro.json`<br>`tools/provingground/golden/setup-played.tsv` | - |
| act2night | deferred | - | `internal/bot/`<br>`tools/provingground/scenarios/stepexec-act2chunks.json` | - |
| missilekind | deferred | - | `internal/combat/`<br>`internal/d2/`<br>`tools/provingground/scenarios/evidence.json` | - |
| updkey | deferred | - | `docs/self-update-keys.md` | - |
| dark-bot.arbiterControl | deferred | - | `data/darklaunch/bot.arbiterControl.json` | - |
| dark-bot.arbiterFamilies | deferred | - | `data/darklaunch/bot.arbiterFamilies.json` | - |
| dark-bot.checkpointEnable | deferred | - | `data/darklaunch/bot.checkpointEnable.json` | - |
| dark-combat.missileDodge | deferred | - | `data/darklaunch/combat.missileDodge.json` | - |
| dark-combat.standOK | deferred | - | `data/darklaunch/combat.standOK.json` | - |
| dark-items.advisor | deferred | - | `data/darklaunch/items.advisor.json` | - |
| dark-ladder.enabled | deferred | - | `data/darklaunch/ladder.enabled.json` | - |
| dark-quests.stepExec | deferred | - | `data/darklaunch/quests.stepExec.json` | - |
| dark-resource.gearDecisions | deferred | - | `data/darklaunch/resource.gearDecisions.json` | - |
| dark-resource.pointsDecisions | deferred | - | `data/darklaunch/resource.pointsDecisions.json` | - |
| dark-town.identifyTome | deferred | - | `data/darklaunch/town.identifyTome.json` | - |
| skp-amazon-default | deferred | - | `tools/provingground/scenarios/loadout.json`<br>`data/capabilities/proven.json`<br>`docs/probes/` | `d2d-lab-binary` |
| skp-amazon-javelin | deferred | - | `tools/provingground/scenarios/loadout.json`<br>`data/capabilities/proven.json`<br>`docs/probes/` | `d2d-lab-binary` |
| skp-amazon-multishot | deferred | - | `tools/provingground/scenarios/loadout.json`<br>`data/capabilities/proven.json`<br>`docs/probes/` | `d2d-lab-binary` |
| skp-assassin-default | deferred | - | `tools/provingground/scenarios/loadout.json`<br>`data/capabilities/proven.json`<br>`docs/probes/` | `d2d-lab-binary` |
| skp-barbarian-default | deferred | - | `tools/provingground/scenarios/loadout.json`<br>`data/capabilities/proven.json`<br>`docs/probes/` | `d2d-lab-binary` |
| skp-barbarian-frenzy | deferred | - | `tools/provingground/scenarios/loadout.json`<br>`data/capabilities/proven.json`<br>`docs/probes/` | `d2d-lab-binary` |
| skp-barbarian-warcry | deferred | - | `tools/provingground/scenarios/loadout.json`<br>`data/capabilities/proven.json`<br>`docs/probes/` | `d2d-lab-binary` |
| skp-druid-default | deferred | - | `tools/provingground/scenarios/loadout.json`<br>`data/capabilities/proven.json`<br>`docs/probes/` | `d2d-lab-binary` |
| skp-druid-fire | deferred | - | `tools/provingground/scenarios/loadout.json`<br>`data/capabilities/proven.json`<br>`docs/probes/` | `d2d-lab-binary` |
| skp-druid-tornado | deferred | - | `tools/provingground/scenarios/loadout.json`<br>`data/capabilities/proven.json`<br>`docs/probes/` | `d2d-lab-binary` |
| skp-necromancer-default | deferred | - | `tools/provingground/scenarios/loadout.json`<br>`data/capabilities/proven.json`<br>`docs/probes/` | `d2d-lab-binary` |
| skp-necromancer-bonespear | deferred | - | `tools/provingground/scenarios/loadout.json`<br>`data/capabilities/proven.json`<br>`docs/probes/` | `d2d-lab-binary` |
| skp-necromancer-poisonnova | deferred | - | `tools/provingground/scenarios/loadout.json`<br>`data/capabilities/proven.json`<br>`docs/probes/` | `d2d-lab-binary` |
| skp-necromancer-summoner | deferred | - | `tools/provingground/scenarios/loadout.json`<br>`data/capabilities/proven.json`<br>`docs/probes/` | `d2d-lab-binary` |
| skp-paladin-hammerdin | deferred | - | `tools/provingground/scenarios/loadout.json`<br>`data/capabilities/proven.json`<br>`docs/probes/` | `d2d-lab-binary` |
| skp-paladin-hammerdinzeal | deferred | - | `tools/provingground/scenarios/loadout.json`<br>`data/capabilities/proven.json`<br>`docs/probes/` | `d2d-lab-binary` |
| skp-sorceress-blizzard | deferred | - | `tools/provingground/scenarios/loadout.json`<br>`data/capabilities/proven.json`<br>`docs/probes/` | `d2d-lab-binary` |
| skp-sorceress-fire | deferred | - | `tools/provingground/scenarios/loadout.json`<br>`data/capabilities/proven.json`<br>`docs/probes/` | `d2d-lab-binary` |
| skp-sorceress-lightning | deferred | - | `tools/provingground/scenarios/loadout.json`<br>`data/capabilities/proven.json`<br>`docs/probes/` | `d2d-lab-binary` |
| skb-unsupported | proposed | - | `internal/combat/classdata/profiles.json`<br>`data/capabilities/capabilities.json`<br>`docs/probes/` | - |
| fam-dlv | deferred | - | `backlog/` | - |
| fam-town | deferred | - | `backlog/` | - |
| fam-vaulttabs | deferred | - | `backlog/` | - |
| legacycharm | deferred | - | `docs/research/legacy-charm.md` | - |
| bundleuserdir | deferred | - | `cmd/didlebundle/`<br>`docs/standalone-windows.md`<br>`docs/standalone-bundle.md` | - |
| skpbarb | deferred | - | `tools/provingground/scenarios/skpbarb.json`<br>`tools/provingground/scenarios/tiers.json`<br>`tools/provingground/golden/`<br>`docs/probes/skill-proof-barbarian-2026-12-01.md`<br>`docs/probes/test-characters.md` | `d2d-lab-binary` |
| paldiffs | queued | - | `internal/plandata/`<br>`internal/combat/classdata/`<br>`internal/resource/`<br>`internal/leveler/`<br>`internal/power/`<br>`internal/agency/`<br>`cmd/d2bot/`<br>`docs/plan/data/`<br>`tools/provingground/golden/` | - |
| sensesvideo | deferred | - | `docs/research/senses-video.md` | - |
| bossarena | deferred | - | `cmd/d2scenario/bossarena.go`<br>`cmd/d2scenario/bossarena_test.go`<br>`tools/provingground/bossarena/`<br>`tools/provingground/bossarena.sh`<br>`docs/process/boss-arena.md`<br>`docs/probes/bossarena-2026-12-03.md`<br>`cmd/d2scenario/main.go` | - |
| uxwins1 | deferred | - | `README.md`<br>`cmd/didlebundle/`<br>`cmd/d2bot/vaultkeep.go`<br>`docs/reset.md`<br>`docs/standalone-bundle.md`<br>`docs/standalone-quickstart.md`<br>`internal/questboard/desk.go`<br>`internal/watch/funwire.go`<br>`internal/watch/herostrip_test.go`<br>`internal/watch/resetui_test.go`<br>`internal/watch/returnscreen.go`<br>`internal/watch/returnscreen_test.go`<br>`internal/watch/vaultapi.go`<br>`internal/watch/vaultapi_test.go`<br>`internal/watch/testdata/quests/`<br>`internal/watch/testdata/questui/`<br>`internal/watch/testdata/returnscreen/`<br>`internal/watch/web/panels/hero-meters/`<br>`internal/watch/web/panels/quest-board/`<br>`internal/watch/web/panels/quest-list/`<br>`internal/watch/web/resetui.js`<br>`internal/watch/web/shell.css`<br>`internal/watch/web/shell.js`<br>`internal/watch/web/utilities.css` | - |
| dark-boss.retreat | deferred | - | `data/darklaunch/boss.retreat.json` | - |
| dark-bot.savePointInPlace | deferred | - | `data/darklaunch/bot.savePointInPlace.json` | - |
| arenagates | deferred | - | `cmd/d2scenario/bossarena.go`<br>`cmd/d2scenario/bossarena_test.go`<br>`cmd/d2scenario/arenastats.go`<br>`cmd/d2scenario/arenastats_test.go`<br>`tools/provingground/bossarena.sh`<br>`data/gearTiers/sorceress.json`<br>`data/gearTiers/paladin.json`<br>`data/seeds/heldout.json`<br>`internal/scenario/scenario.go`<br>`internal/scenario/setup.go`<br>`internal/scenario/geartier_test.go`<br>`internal/scenario/setup_test.go`<br>`docs/probes/arena-gates-2026-12-04.md`<br>`docs/process/boss-arena.md`<br>`tools/provingground/golden/setup-played.tsv`<br>`cmd/d2scenario/seed_test.go`<br>`cmd/d2scenario/run.go`<br>`tools/provingground/scenarios/loadout-atk.json` | - |
| unlockhall | deferred | - | `internal/watch/unlockhall.go`<br>`internal/watch/unlockhall_test.go` | - |
| pacthall | deferred | - | `internal/watch/pacthall.go`<br>`internal/watch/pacthall_test.go` | - |
| necroarena | deferred | - | `data/seeds/heldout.json`<br>`docs/probes/necromancer-compare-2026-12-05.md`<br>`docs/probes/necromancer-arena-2026-12.md` | - |
| pactoverlay | deferred | - | `docs/research/pact-overlay.md` | - |
| pactnightmare | deferred | - | `internal/pact/nightmare.go`<br>`internal/pact/nightmare_test.go` | - |
| monxp | deferred | - | `internal/bot/recoveryxp.go` | - |
| roadmanasupply | deferred | - | `docs/research/roadmanasupply.md` | - |
| recoverypace | deferred | - | `docs/soaks/recoverypace.md`<br>`docs/probes/recoverypace/`<br>`cmd/d2bot/ladder.go`<br>`cmd/d2bot/playertuning_test.go`<br>`internal/resource/recovery.go`<br>`internal/resource/recovery_test.go`<br>`internal/resource/tuning.go`<br>`internal/env/tuning_resource.go`<br>`docs/knobs.md` | - |
| act2xp | deferred | - | `internal/levelplan/areaxp.csv`<br>`internal/levelplan/act2xp_test.go` | - |
| act2targets | deferred | - | `internal/combat/target.go`<br>`internal/combat/act2targets_test.go` | - |
| mercboss | deferred | - | `internal/merc/policy.go`<br>`internal/plandata/boss_levels.go`<br>`internal/merc/mercboss_test.go` | - |
| bosscure | deferred | - | `internal/plandata/bosscure.go`<br>`internal/plandata/bosscure.json`<br>`internal/plandata/bosscure_test.go` | - |
| antidotestack | deferred | - | `internal/combat/hard.go`<br>`internal/resource/hell.go`<br>`internal/boss/preantidote_test.go`<br>`internal/resource/hell_test.go`<br>`internal/env/tuning_combat.go`<br>`cmd/d2scenario/bossarena.go`<br>`data/darklaunch/combat.antidoteNormal.json` | - |
| amazonammo | deferred | - | `internal/combat`<br>`internal/leveler` | - |
| affixrows | deferred | - | `internal/danger/affixrows.json`<br>`internal/danger/affixrows_test.go` | - |
| earlyrules | deferred | - | `internal/combat/classdata/earlyrules.json`<br>`docs/research/earlyrules-2026-12-05.md` | - |
| andgateladder | deferred | - | `docs/research/andariel-gate-ladder-2026-12.md` | - |
| sorcfirevs | deferred | - | `docs/research/sorc-andariel-element-2026-12.md` | - |
| stairstage | deferred | - | `docs/research/andariel-staging-plan-2026-12.md` | - |
| rogueandy | deferred | - | `docs/research/andariel-rogue-merc-2026-12.md` | - |
| necroiron | deferred | - | `docs/research/necro-ironmaiden-andariel-2026-12.md` | - |
| gaspotions | deferred | - | `docs/research/gas-potion-leveling-2026-12.md` | - |
| townchip | deferred | - | `docs/research/andariel-chip-retreat-2026-12.md` | - |
| bloodpool | deferred | - | `docs/research/andariel-terrain-kite-2026-12.md` | - |
| xpcrosscheck | deferred | - | `docs/research/xp-table-crosscheck-2026-12.md` | - |
| serverhost | deferred | - | `docs/research/priorart/dedicated-server-oracle.md` | - |
| kolbotsorccaps | deferred | - | `data/capabilities/proven.json` | - |
| kolbotsorcmeasure | deferred | - | `docs/probes/kolbot-sorceress-arena-2026-12.md` | - |
| kolbotpaladin | deferred | - | `internal/combat/aura.go`<br>`internal/combat/aura_test.go` | - |
| kolbotamazon | deferred | - | `internal/combat/classdata/profiles.json` | - |
| kolbotassassin | deferred | - | `data/capabilities/capabilities.json` | - |
| kolbotdruid | deferred | - | `internal/combat/aim.go`<br>`internal/combat/aim_test.go` | - |
| kolbotnecro | deferred | - | `internal/combat/necro.go`<br>`internal/combat/necro_test.go` | - |
| kolbotrecast | deferred | - | `data/darklaunch/combat.recastRows.json` | - |
| kolbotranges | deferred | - | `docs/probes/kolbot-range-diff-2026-12.md` | - |
| necroearned | deferred | - | `tools/provingground/scenarios/levelfresh.json`<br>`tools/provingground/scenarios/tiers.json`<br>`tools/provingground/golden/setup-banked.tsv`<br>`data/seeds/heldout.d/necroearned.json` | - |
| ready-audit | deferred | - | `docs/probes/ready-audit.md` | - |
| hcarena | deferred | - | `internal/scenario/scenario.go`<br>`internal/scenario/setup.go`<br>`internal/scenario/newkinds_test.go`<br>`cmd/d2scenario/run.go`<br>`cmd/d2scenario/main_test.go`<br>`tools/provingground/scenarios/loadout-atk.json`<br>`tools/provingground/scenarios/tiers.json`<br>`tools/provingground/golden/setup-played.tsv`<br>`data/seeds/heldout.d/hcarena.json` | - |
| ready-wire-gates | deferred | - | `internal/bot/riskfacts.go`<br>`internal/bot/geargate.go`<br>`internal/task/gate.go` | - |
| decisions-mirror | deferred | - | `tools/backlog/decisions_mirror.py`<br>`backlog/decisions/` | - |
| respecwire | proposed | - | `internal/bot/respecdriver_wire.go` | - |
| ready-whyline | deferred | - | `internal/bot/whyline.go`<br>`internal/bot/whyline_test.go` | - |
| ready-bossrows | deferred | - | `internal/readiness/bossrows.go`<br>`internal/readiness/bossrows_test.go` | - |
| ready-policy | deferred | - | `internal/watch/funwire.go` | - |
| mercwire | proposed | - | `internal/town/mercplan_wire.go` | - |
| ready-calibrate | deferred | - | `docs/probes/ready-calibrate.md` | - |
| sfopener | deferred | - | `docs/research/sfopener-2026-12.md` | - |
| necrostance | deferred | - | `docs/research/necrostance-2026-12.md` | - |
| codexscenarios | deferred | - | `docs/research/codexscenarios-2026-12.md` | - |
| venuslabops | deferred | - | `docs/research/venuslab-labrun-host-2026-12.md` | - |
| venuslabdrill | deferred | - | `docs/research/venuslab-guard-drill-2026-12.md` | - |
| venuslabledger | deferred | - | `docs/research/venuslab-ledger-2026-12.md` | - |
| venuslabsweep | deferred | - | `docs/research/venuslab-speed-2026-12.md` | - |
| rulesfreeze | deferred | - | `internal/decide/store.go`<br>`internal/decide/persist.go`<br>`internal/decide/rulesfreeze.go`<br>`internal/decide/rulesfreeze_test.go`<br>`internal/watch/returnscreen.go` | - |
| onedial | deferred | - | `internal/survival/params.json`<br>`internal/survival/params.go`<br>`internal/decide/policy_chores.json`<br>`internal/survival/onedial_test.go`<br>`docs/policy-sheet.md` | - |
| setuppicks | deferred | - | `docs/design/setup-picks-2026-12.md` | - |
| qretire | deferred | - | `internal/decide/store.go`<br>`internal/decide/store_test.go`<br>`internal/decide/behaviour_test.go`<br>`internal/decide/repeat_test.go`<br>`internal/decide/catalogue.json`<br>`internal/watch/http_answer.go`<br>`internal/watch/glance_questions.go`<br>`internal/watch/glance_questions_test.go`<br>`internal/watch/cardtext.go`<br>`docs/t0-slice.md`<br>`docs/first-session.md`<br>`docs/research/decision-point-store-spec.md`<br>`docs/archive/t0-slice.md` | - |
| noadvice | deferred | - | `internal/watch/web/vault.js`<br>`internal/watch/web/vault-logic.js`<br>`internal/watch/advisorsection.go`<br>`internal/watch/gearjs_test.go` | - |
| sessions | deferred | - | `docs/session-record.md` | - |
| awaydrill | deferred | - | `docs/away-drill.md` | - |
| ordersux2 | deferred | - | `internal/watch/orders.go`<br>`internal/watch/mapview.go`<br>`internal/watch/ordersmap_test.go`<br>`docs/orders-slice2.md` | - |
| stashany | deferred | - | `docs/ui/redesign-2026-11-14/stash-anywhere.md` | - |
| ordersux3 | deferred | - | `internal/watch/mapdata.go`<br>`internal/watch/web/**`<br>`docs/orders-slice3.md` | - |
| abmerc | deferred | - | `tools/ab/prep`<br>`tools/ab/mercrun.sh`<br>`tools/ab/mercab.sh`<br>`tools/ab/mercan.py`<br>`tools/ab/test_mercan.py`<br>`docs/ab-merc.md`<br>`docs/ab-design.md`<br>`docs/backlog-howto.md` | - |
| support | deferred | - | `internal/support`<br>`internal/watch/supportapi.go`<br>`internal/watch/supportapi_test.go`<br>`internal/watch/web/supportui.js`<br>`internal/watch/web/shell.css`<br>`internal/watch/web/shell.js`<br>`internal/watch/funwire.go`<br>`internal/watch/http_view.go`<br>`internal/watch/supportui_test.go`<br>`cmd/d2bot/supportwire_test.go`<br>`cmd/d2bot/ladder.go`<br>`cmd/d2bot/live.go`<br>`cmd/d2bot/d2dbackend.go`<br>`tools/uishots`<br>`tools/uishots.sh`<br>`tools/friendpack/compose.yml`<br>`tools/friendpack/install.sh`<br>`docs/friend-guide.md`<br>`docs/process/leakcheck-allow.txt`<br>`cmd/d2supportrecv`<br>`cmd/d2bot/supportwire.go`<br>`docs/support-bundle.md` | - |
| fidprobe-vendor | deferred | - | `internal/fidvendor`<br>`docs/research/fidelity-vendor-probe.md` | - |
| custom-overlay | deferred | - | `docs/research/custom-overlay-spec.md`<br>`docs/overlay.md`<br>`docs/research/custom-items.md`<br>`internal/overlay/`<br>`internal/data/`<br>`cmd/d2bot/d2dbackend.go`<br>`cmd/d2bot/d2dbackend_test.go` | - |
| custom-item-1 | deferred | - | `docs/research/custom-item-1.md` | - |
| currency-rows | deferred | - | `data/overlay/didle-v1/`<br>`internal/overlay/didlev1_test.go`<br>`internal/loot/currencymark_test.go`<br>`internal/loot/pickit_starter.json`<br>`docs/research/currency-rows.md`<br>`docs/probes/currency1.md`<br>`docs/probes/currency1-drill.py`<br>`docs/overlay.md` | - |
| currency-slice | deferred | - | `internal/currencyflow/`<br>`docs/probes/currency-drill.md` | - |
| uiclient | proposed | - | `ui/lib/data/`<br>`ui/test/fixtures/`<br>`ui/test/api_client_test.dart`<br>`ui/test/sse_test.dart` | - |
| dlv-mark | deferred | - | `internal/combat/` | - |
| dlv-cleanup | deferred | - | `internal/combat/`<br>`internal/power/`<br>`tools/ci/` | - |
| mgonejob | deferred | - | `docs/process/pg-ops-mgonejob.md` | - |
| areadec-07 | proposed | - | `docs/research/areas-proposal-2026-12-14.md` | - |
| uici-required | proposed | - | `.github/workflows/ci.yml`<br>`docs/ci.md` | - |
| necrodefault | deferred | - | `internal/plandata/` | - |
| zonepick | proposed | - | `internal/bot/recoveryxp.go`<br>`internal/bot/recoveryxp_test.go` | - |
| pr29run | deferred | - | `docs/probes/pr29-negfbr-run.md` | - |
| epic-slecon | proposed | - | `docs/epics/epic-slecon.md` | - |
| epic-scenariorunner | proposed | - | `docs/epics/epic-scenariorunner.md` | - |
| sr-p6-split | proposed | - | `docs/probes/sr-p6-split.md` | `fork-branch:scenario-runner`<br>`d2d-lab-binary` |
| loadsens | proposed | - | `docs/probes/load-sensitivity-2026-12-18.md` | - |
| d2botreprof | proposed | - | `docs/probes/d2bot-cpu-reprofile-2026-12-18.md` | - |
| slotgc | proposed | - | `docs/probes/slot-gc-2026-12-18.md` | - |
| slecontoolsdrop | proposed | - | `tools/provingground/scenarios/levelfresh.json` | - |
| tapgate | proposed | - | `cmd/d2scenario/tap.go`<br>`cmd/d2scenario/tap_test.go` | - |
| fkdevctlopt | deferred | - | `docs/probes/dx-fkdevctlopt.md` | `fork-branch:dx-devctl-option` |
| dxpausemenu | proposed | - | `internal/d2denv/freeze.go`<br>`internal/d2denv/freeze_test.go`<br>`docs/pause.md` | - |
| dxshipcheck | proposed | - | `cmd/didlebundle/enginecheck.go`<br>`cmd/didlebundle/enginecheck_test.go`<br>`deploy/d2d-container/entrypoint.sh`<br>`docs/probes/dx-shipcheck.md` | - |
| fkjournal | deferred | - | `docs/probes/dx-fkjournal.md` | `fork-branch:dx-journal` |
| fkcmdfeed | deferred | - | `docs/probes/dx-fkcmdfeed.md` | `fork-branch:dx-cmdfeed` |
| dxviewsrc | deferred | - | `cmd/d2dview/frames.go`<br>`cmd/d2dview/frames_test.go` | - |
| dxhashfirstb | deferred | - | `cmd/d2ddet/main.go`<br>`cmd/d2ddet/main_test.go` | - |
| dxsetupfile | proposed | - | `cmd/d2scenario/emit.go`<br>`cmd/d2scenario/emit_test.go`<br>`internal/scenario/d2dargs.go`<br>`internal/scenario/d2dargs_test.go` | - |
| dxsetupflip | deferred | - | `internal/scenario/d2dargs.go`<br>`tools/provingground/scenarios/`<br>`docs/probes/dx-setupflip.md` | - |
| dxreframe | deferred | - | `docs/research/devctl-exit-plan-2026-12-19.md`<br>`docs/research/devctl-exit-cards-2026-12-19.md` | - |
| ticksync1 | proposed | - | `internal/d2dctl/client.go`<br>`internal/d2dinput/pacer.go` | - |
| drvcontract | proposed | - | `docs/contracts/driver-tick.md` | - |
| d2botsock | proposed | - | `cmd/d2bot/d2dbackend.go`<br>`cmd/d2bot/d2dbackend_test.go` | - |
| tsdocs | deferred | - | `docs/d2d-container/README.md`<br>`docs/d2d-container/design.md`<br>`docs/d2d-container-bot.md`<br>`docs/d2d-container/my-d2dbot.xml.draft` | - |
| tripworth | deferred | - | `internal/bot/tripcap.go`<br>`internal/bot/tripreturn.go`<br>`internal/bot/triptrigger_test.go`<br>`internal/town` | - |
| act2quests | proposed | - | `tools/provingground/scenarios/act2quests.json`<br>`data/seeds/heldout.d/act2quests.json`<br>`tools/provingground/golden` | - |
| act2merc | proposed | - | `docs/research/act2quests-merc-2026-12-20.md` | - |
| act2slfloors | proposed | - | `internal/plandata/admission.json`<br>`internal/plandata/act2floors_test.go` | - |
| act2summfloor | proposed | - | `data/questboard/act2.json`<br>`internal/task/act2.go`<br>`internal/task/act2_campaign.go`<br>`internal/plandata/progression-normal.json` | - |
| act2thawing | proposed | - | `internal/boss/encounters.json`<br>`internal/boss/cure.go`<br>`internal/supply/profiles.json` | - |
| act2retry5 | proposed | - | `internal/bot/questboard.go` | - |
| act2arrivalrow | proposed | - | `internal/combat/arrival.go`<br>`internal/plandata/admission.json`<br>`internal/combat/arrival_test.go` | - |
| palrespec19 | proposed | - | `internal/plandata/build-sololeveling_paladin_start.json`<br>`internal/plandata/build-sololeveling_paladin_hammerdin.json` | - |
| palmercprayer | proposed | - | `internal/d2/classtraits.json`<br>`internal/merc/auraplan.go`<br>`internal/merc/policy_test.go` | - |
| act2datacheck | proposed | - | `internal/nav/act2datacheck_test.go`<br>`internal/plandata/act2datacheck_test.go` | - |
| archetypesrc | proposed | - | `internal/d2/classtraits.go`<br>`internal/bot/admission.go`<br>`internal/bot/earlyroute.go` | - |
| slpalholdwake | proposed | - | `internal/bot/boardmode.go`<br>`internal/questboard/sm_reason.go`<br>`internal/bot/outcome_hold_test.go` | - |
| padseeddrill | proposed | - | `internal/nav/padseed_test.go`<br>`tools/provingground/scenarios/stepexec-act2chunks.json` | - |
| andyrecertclass | proposed | - | `tools/provingground/andyrecert.sh`<br>`tools/provingground/andyrecert.py` | - |
| amazonslammo | proposed | - | `internal/plandata/build-sololeveling_amazon_start.json`<br>`internal/plandata/build-sololeveling_amazon_leveling.json`<br>`internal/plandata/build-sololeveling_amazon_javazon.json`<br>`internal/plandata/build-sololeveling_amazon_witchyzon.json`<br>`internal/town/ammo_test.go` | - |
| amazonband | proposed | - | `internal/combat/classdata/profiles.json`<br>`internal/plandata/build-sololeveling_amazon_start.json`<br>`internal/combat/amazonband_test.go`<br>`internal/combat/testdata/tablerotations.golden.txt` | - |
| amazongate | proposed | - | `internal/plandata/actgates.json`<br>`internal/plandata/actgates_test.go` | - |
| amazonrecert | proposed | - | `tools/provingground/scenarios/levelfresh.json`<br>`data/seeds/heldout.d/amazonrecert.json` | - |
| assassinmana | proposed | - | `internal/plandata/build-sololeveling_assassin_start.json`<br>`internal/agency/testdata/agreement.json`<br>`internal/combat/assassinband_test.go` | - |
| assassinrecert | proposed | - | `tools/provingground/scenarios/levelfresh.json`<br>`data/seeds/heldout.d/assassinrecert.json` | - |
| barbband | proposed | - | `internal/combat/classdata/profiles.json`<br>`internal/plandata/build-barbarian_melee_normal30.json`<br>`internal/combat/barbband_test.go` | - |
| barbbelt | proposed | - | `internal/plandata/build-barbarian_melee_normal30.json`<br>`internal/resource/potion.go`<br>`internal/resource/potion_test.go` | - |
| barbgate | proposed | - | `internal/plandata/actgates.json`<br>`internal/plandata/actgates_test.go` | - |
| barbrecert | proposed | - | `tools/provingground/scenarios/levelfresh.json`<br>`data/seeds/heldout.d/barbrecert.json` | - |
| druidstartband | proposed | - | `internal/combat/classdata/profiles.json`<br>`internal/plandata/build-sololeveling_druid_start.json`<br>`internal/combat/druidstartband_test.go` | - |
| druidandygate | proposed | - | `internal/plandata/actgates.json`<br>`internal/plandata/actgates_test.go` | - |
| druidrecert | proposed | - | `tools/provingground/scenarios/levelfresh.json`<br>`data/seeds/heldout.d/druidrecert.json` | - |
| necroandygate | proposed | - | `internal/plandata/actgates.json`<br>`internal/plandata/actgates_test.go` | - |
| necromerc | proposed | - | `internal/d2/classtraits.json`<br>`internal/merc/policy_test.go` | - |
| beltgridclick | proposed | - | `internal/town/beltrepair.go`<br>`internal/town/beltslot_test.go`<br>`internal/town/sim/sim.go`<br>`internal/town/sim/input.go` | - |
| ctlsite | proposed | - | `internal/d2dctl/journal.go`<br>`internal/d2dctl/journal_site_internal_test.go` | - |
| sorcexp | proposed | - | `docs/probes/sorcexp-2026-12-20.md` | - |
| g1pal | proposed | - | `docs/probes/g1-paladin-current-tip-2026-12.md` | - |
| herostatlive | deferred | - | `docs/probes/herostat-live-2026-12.md` | - |
| census1-hero | proposed | - | `internal/env/tuning_combat.go`<br>`internal/env/tuning_town.go`<br>`internal/env/tuning_resource.go` | - |
| fabletrack | proposed | - | `backlog/tasks/` | - |
| census2-bot | proposed | - | `internal/env/tuning.go`<br>`internal/env/tuning_boss.go`<br>`internal/env/tuning_bot.go`<br>`internal/env/tuning_ladder.go`<br>`internal/env/tuning_leveler.go`<br>`internal/env/tuning_nav.go`<br>`internal/env/tuning_quests.go`<br>`internal/env/tuning_respec.go`<br>`internal/env/tuning_route.go`<br>`internal/env/tuning_senses.go`<br>`docs/knobs.md`<br>`internal/bot/`<br>`internal/boss/`<br>`internal/nav/`<br>`internal/leveler/`<br>`cmd/d2bot/` | - |
| slclassrecert-launch | proposed | - | `tools/provingground/andyrecert.py` | - |
| palsldefault | proposed | - | `cmd/d2bot/class.go`<br>`cmd/d2bot/sorcready_test.go`<br>`internal/env/tuning_quests.go` | - |
| slpal-holyfire | proposed | - | `internal/combat/classdata/profiles.json` | - |
| drustartband-bot | proposed | - | `internal/plandata/build-sololeveling_druid_start.json`<br>`internal/boss/encounters.json` | - |
| slclassrecert-data | deferred | - | `tools/provingground/scenarios/barbdruidrows.json`<br>`data/seeds/heldout.d/barbdruidrows.json`<br>`internal/scenario/barbdruidrows_test.go`<br>`tools/provingground/golden/setup-banked.tsv`<br>`tools/provingground/scenarios/tiers.json` | - |
| slmana-arm | proposed | - | `tools/provingground/scenarios/slmanabuf.json` | - |
| sorckite-arm | deferred | - | `tools/provingground/scenarios/slsorckite.json` | - |
| sloutofmana | proposed | - | `internal/env/tuning_resource.go`<br>`internal/combat/classdata/earlyrules.json` | - |
| amakite | proposed | - | `internal/combat/classdata/profiles.json`<br>`internal/combat/fight.go` | - |
| necro-dim-curse | proposed | - | `internal/combat/classdata/profiles.json` | - |
| procsmoke | proposed | - | `backlog/tasks/` | - |
| livepolicy | proposed | - | `docs/process/live-checks-policy.md` | - |
| forkcad | proposed | - | `docs/process/fork-sync-cadence.md` | - |
| forkgaps | proposed | - | `docs/process/fork-sync-cadence.md` | - |
| andygate | proposed | - | `internal/plandata/admission.json`<br>`internal/plandata/admission_test.go`<br>`docs/probes/andygate-fire-row-2026-12-22.md` | - |
| procmeasure | proposed | - | `docs/probes/process-remeasure-2026-12-29.md` | - |
| act1rowrefresh | proposed | - | `data/stepgrounds/verdicts/step.act1.json`<br>`data/stepgrounds/verdicts/drill.tools.json` | - |
| skpevidence | deferred | - | `backlog/tasks/` | - |
| jnllean-lab | proposed | - | `cmd/d2scenario/`<br>`internal/d2denv/`<br>`cmd/d2ddet/`<br>`docs/d2d-determinism.md` | - |
| effcfghelp | proposed | - | `cmd/effcfg/main.go` | - |
| necrokitlive | proposed | - | `tools/probes/necrokitlive.md` | - |
| epiclabels | proposed | - | `backlog/tasks/` | - |
| beltlift | proposed | - | `internal/town/beltlift_test.go` | - |
| cgdecision | deferred | - | `docs/agents/codegraph.md` | - |
| catafarm | proposed | - | `internal/plandata/farmband.json`<br>`internal/plandata/farmband_test.go`<br>`docs/probes/deathcards-2026-12-22.md` | - |
| cave1 | proposed | - | `internal/plandata/admission.json`<br>`internal/plandata/farmband.json`<br>`internal/plandata/farmband_test.go`<br>`internal/admit/admit_test.go` | - |
| monasteryfloors | deferred | - | `internal/plandata/admission.json`<br>`internal/admit/admit_test.go`<br>`docs/probes/deathcards-2026-12-22.md` | - |
| necrodamage | proposed | - | `internal/plandata/build-sololeveling_necromancer_start.json` | - |
| bossgold | proposed | - | `internal/bot/bossgold.go`<br>`internal/bot/bossgold_test.go` | - |
| dumpinstr | proposed | - | `tools/provingground/` | - |
| towernomerc | proposed | - | `internal/env/tuning_route.go`<br>`internal/task/route.go`<br>`internal/bot/routeguard.go` | - |
| andydoorpotions | proposed | - | `internal/boss/encounters.json` | - |
| classchain | proposed | - | `backlog/tasks/task-75309 - slclassrecert-data-earned-Andariel-rows-and-seeds-for-Assassin-Amazon-Barbar.md`<br>`backlog/tasks/task-75313 - amakite-Amazon-always-on-distance.md`<br>`backlog/tasks/task-75314 - necro-ab-earned-A-B-Necromancer-SoloLeveling-Start-vs-summoner.md`<br>`backlog/tasks/task-75316 - slstat-arms-SoloLeveling-stat-order-as-a-paired-arm-per-class.md`<br>`backlog/tasks/task-75317 - slmerc-arm-Act-1-merc-with-and-without-the-free-Rogue-no-default-change.md`<br>`backlog/tasks/task-75318 - assassin-range-trap-Fire-Blast-range-probe-trap-burst.md` | - |
| upfloorcheck | proposed | - | `internal/plandata/admission.json` | - |
| firebladeprobe | deferred | - | `docs/probes/firebladeprobe-2026-12-22.md`<br>`docs/probes/test-characters.md` | - |
| earnedkitarm | proposed | - | `docs/probes/earnedkitarm-2026-12-22.md` | - |
| econlinequiet | proposed | - | `internal/bot/invariants.go`<br>`internal/bot/invariants_test.go` | - |
| hashclassdata | proposed | - | `docs/probes/hash-classdata-2026-12-22.md` | - |
| bossready-ui | deferred | - | `ui/lib/panels/quest_strip.dart`<br>`ui/lib/panels/quests.dart`<br>`ui/test/quest_strip_act_test.dart`<br>`ui/lib/live/live_api.dart`<br>`ui/lib/panels/live.dart`<br>`ui/test/live_boss_ready_test.dart` | - |
| vaulttips | proposed | - | `ui/lib/panels/vault.dart` | - |
| notifyui | deferred | - | `ui/lib/panels/settings.dart`<br>`ui/test/settings_test.dart` | - |
| gstiers | proposed | - | `data/gearTiers/assassin.json`<br>`data/gearTiers/druid.json` | - |
| d2dorphans | proposed | - | `cmd/d2ddet/wirecheck.go`<br>`tools/d2ddet/wirecheck.sh` | - |
| hygdocsonly | proposed | - | `tools/ci/check.sh`<br>`tools/ci/test_check_docsonly.sh` | - |
| qsmeasure | proposed | - | `docs/research/queuespeed-measure-2026-12.md` | - |
| pfstamp | proposed | - | `tools/preflight-local.sh`<br>`tools/preflight_local_test.sh` | - |
| amazonboss | proposed | - | `internal/bot/bossguard.go` | - |
| amazonbuildnames | proposed | - | `internal/gear/gear.go`<br>`internal/gear/amazonbuildnames_test.go` | - |
| amazonjunkbow | proposed | - | `internal/lootrules/starter.json` | - |
| gscombine | proposed | - | `internal/gearscore/combine.go`<br>`internal/gearscore/combine_test.go`<br>`internal/gearscore/derive_mana.go` | - |
| gstablesskip | proposed | - | `internal/town/rebuy_weapon_test.go`<br>`internal/leveler/amazonlauncher_test.go` | - |
| pgequipfix | proposed | - | `tools/provingground/scenarios/manage.json` | - |
| bossrunrecord | proposed | - | `docs/probes/bossrunrecord-spec-2026-12-23.md` | - |
| gsmode | proposed | - | `cmd/d2scenario/run.go`<br>`internal/scenario/runlabel.go`<br>`internal/scenario/runlabel_test.go` | - |
| r4taunt | proposed | - | `docs/probes/timedstate-r4-live-2026-12-23.md` | `d2d-lab-binary` |
| r5pierce | proposed | - | `docs/probes/pierce-r5-live-2026-12-23.md` | `d2d-lab-binary` |
| slrespecrepl | proposed | - | `tools/provingground/scenarios/slrespecrepl.json`<br>`docs/probes/slrespecrepl-2026-12-23.md` | - |
| slrespecon | proposed | - | `internal/plandata/build-sololeveling_amazon_start.json`<br>`internal/plandata/build-sololeveling_assassin_start.json`<br>`internal/plandata/build-sololeveling_barbarian_start.json`<br>`internal/plandata/build-sololeveling_druid_start.json`<br>`internal/plandata/build-sololeveling_necromancer_start.json`<br>`internal/plandata/build-sololeveling_paladin_start.json`<br>`internal/plandata/build-sololeveling_sorceress_start.json`<br>`internal/env/tuning_respec.go`<br>`internal/bot/respecset.go` | - |
| slbossflat | proposed | - | `tools/provingground/scenarios/slbossflat.json`<br>`docs/probes/slbossflat-2026-12-23.md` | - |
| slbossflatdef | proposed | - | `internal/env/tuning_boss.go`<br>`internal/boss/encounters.json` | - |
| sltristfarm | proposed | - | `internal/plandata/farm-runs.json` | - |
| slcountessrunes | proposed | - | `internal/plandata/farm-runs.json` | - |
| slapproach | proposed | - | `internal/boss/encounters.json` | - |
| slpotlock | deferred | - | `tools/provingground/scenarios/slpotlock.json` | - |
| slportal35 | deferred | - | `tools/provingground/scenarios/slportal35.json` | - |
| slbrokefarms | proposed | - | `internal/plandata/farm-runs.json`<br>`internal/plandata/progression-normal.json` | - |
| slresupkeep | proposed | - | `internal/town/chores.go`<br>`internal/supply/profiles.json` | - |
| slrunewords | deferred | - | `internal/advisor/advisor.go`<br>`internal/town/runewords.go` | - |
| slprecast | proposed | - | `internal/combat/skillrows.go` | - |
| slcharms | proposed | - | `internal/gearscore/charms.go`<br>`internal/gearscore/weights.json` | - |
| slcountessclear | proposed | - | `internal/plandata/progression-normal.json` | - |
| slearlygrind | proposed | - | `internal/plandata/progression-normal.json` | - |
| slstamina | proposed | - | `internal/town/chores.go` | - |
| slmercwatch | proposed | - | `docs/research/slmercwatch-2026-12-23.md` | - |
| slmercswap | deferred | - | `internal/plandata/act2plan.json` | - |
| sltombsfarm | proposed | - | `internal/plandata/farm-runs.json` | - |
| slchicken10 | proposed | - | `internal/env/tuning_combat.go`<br>`internal/combat/fighter.go` | - |
| sldiffauto | deferred | - | `internal/diffready/diffready.go`<br>`internal/diffready/difficulty_ready.json` | - |
| slimbue | deferred | - | `internal/town/imbue.go` | - |
| slgamble | deferred | - | `internal/town/gamble.go` | - |
| slcubing | deferred | - | `internal/cubejobs/jobs.go` | - |
| sldeathread | deferred | - | `docs/research/sldeathread-2026-12-23.md` | - |
| jnlcap | proposed | - | `internal/d2dctl/journal.go`<br>`internal/d2dctl/journal_test.go`<br>`docs/d2d-determinism.md` | - |
| coldjnldoc | proposed | - | `docs/process/lab-cold-journals.md`<br>`docs/process/lab-lane.md` | - |
| pierceharness | proposed | - | `tools/emu/pp_arrow.py` | - |
| d4gate4 | proposed | - | `docs/upstream/d4-gate4-result.md` | `d2d-lab-binary`<br>`fork-branch:fid/timedstate-d4-r1` |
| cr1245 | proposed | - | `docs/upstream/cr-1245-log.md` | - |
| brokenoportal | proposed | - | `internal/bot/broke.go`<br>`internal/bot/broke_test.go` | - |
| mercjudge | proposed | - | `internal/leveler/judge.go`<br>`internal/leveler/judge_test.go` | - |
| mercstatsrc | proposed | - | `internal/d2dsrc/items.go`<br>`internal/d2dsrc/items_test.go` | - |
| lanesafe | proposed | - | `docs/agents/lane-worktrees.md` | - |
| armleavetime | deferred | - | `docs/probes/armleavetime-2026-12-24.md` | - |
| armdangerscore | deferred | - | `docs/probes/armdangerscore-2026-12-24.md` | - |
| crowdn5 | deferred | - | `docs/probes/crowdn5-2026-12-24.md` | - |
| supplyarm | deferred | - | `docs/probes/class-supply-arms-2026-12-24.md` | - |
| manatripgatebase | proposed | - | `docs/probes/manatripgatebase-2026-12-25.md` | - |
| refuselogread | proposed | - | `docs/probes/refuselogread-2026-12-25.md` | - |
| threatobsdoc | proposed | - | `docs/research/threatobs-refusals-2026-12-25.md` | - |
| paldoorproof | proposed | - | `docs/probes/paldoorproof-2026-12-25.md`<br>`data/seeds/heldout.d/paldoorproof.json` | - |
| revivemode-cell | proposed | - | `tools/emu/revivemode_d2d.py`<br>`tools/emu/revivemode_d2d.sh` | - |
| act2fam-cells | proposed | - | `tools/emu/act2fam_cells.py`<br>`tools/emu/act2fam_cells.sh` | - |
| act5ai-cells | proposed | - | `tools/emu/act5ai_cells.py`<br>`tools/emu/act5ai_cells.sh` | - |
| ledgerfresh | proposed | - | `docs/coverage/ledger.tsv`<br>`docs/coverage/rule-coverage.md` | - |
| portalmsproof | proposed | - | `docs/probes/portalmsproof-2026-12-25.md`<br>`data/seeds/heldout.d/portalmsproof.json`<br>`data/seeds/heldout.d/quiverproof.json` | - |
| baregoldproof | proposed | - | `docs/probes/baregoldproof-2026-12-25.md`<br>`data/seeds/heldout.d/baregoldproof.json` | - |
| tspilots23 | proposed | - | `tools/provingground/scenarios/pilot-quiver-reserve.json`<br>`tools/provingground/scenarios/pilot-portal-timing.json` | - |
| threatguard | deferred | - | `backlog/tasks/` | - |
| tslogescape | proposed | - | `internal/bot/counters.go`<br>`internal/bot/minute_signals_test.go`<br>`cmd/d2bot/adapters.go` | - |
| tslogsoakparse | proposed | - | `cmd/d2soak/minutelines_test.go` | - |
| builddrift3 | proposed | - | `internal/leveler/plan.go`<br>`internal/leveler/autoalloc.go`<br>`internal/leveler/drift.go`<br>`internal/leveler/leveler.go`<br>`internal/leveler/builddrift_test.go`<br>`internal/plandata/build-sololeveling_barbarian_start.json`<br>`internal/plandata/build-sololeveling_paladin_start.json`<br>`internal/bot/invariants.go`<br>`internal/bot/invariants_test.go` | - |
| ammolean | proposed | - | `internal/bot/leveling.go`<br>`internal/bot/resource.go`<br>`internal/bot/ammolean_test.go` | - |
| mergeqtables | proposed | - | `backlog/tasks/` | - |
| floorsskip | proposed | - | `internal/power/floors_report_test.go` | - |
| onehandwire | proposed | - | `internal/leveler/score.go`<br>`internal/leveler/gearscore.go`<br>`internal/leveler/onehandwire_test.go` | - |
| attemptcause | proposed | - | `internal/attempt/attempt.go`<br>`internal/attempt/attempt_test.go`<br>`cmd/d2bot/boss.go`<br>`cmd/d2bot/boss_test.go` | - |
| agentttl | proposed | - | `tools/agentrun.sh`<br>`tools/agentreap.sh`<br>`tools/agentrun_test.sh`<br>`tools/agentreap_test.sh` | - |
| voiddoor | proposed | - | `internal/bot/goal.go` | - |
| voidgate | proposed | - | `internal/bot/areaskip.go` | - |
| reportfix | proposed | - | `tools/provingground/exp/report.py`<br>`tools/provingground/exp/report_test.py` | - |
| arenarow | proposed | - | `tools/provingground/doorbench.sh`<br>`tools/provingground/doorbench.py`<br>`tools/provingground/doorbench_test.sh`<br>`tools/provingground/scenarios/doorbench.json`<br>`data/doorbench/variants.json` | - |
| portalio | proposed | - | `internal/town/portalverb.go`<br>`internal/combat/portalverb.go` | - |
| sidecarreap | proposed | - | `tools/provingground/sidecar/start.sh`<br>`tools/provingground/sidecar/wire.sh`<br>`tools/provingground/sidecar/test_sidecar.py`<br>`tools/provingground/andyrecert.sh`<br>`tools/provingground/andyrecert_drain_test.sh`<br>`tools/provingground/exp/launch.sh` | - |
| taunt-r4 | proposed | - | `tools/emu/taunt_r4.py`<br>`tools/emu/taunt_r4.sh` | `d2d-lab-binary`<br>`d2d-control-socket` |
| arenapool | proposed | - | `tools/provingground/arena.py`<br>`tools/provingground/arena_test.py` | - |
| playcapunlock | proposed | - | `docs/design/playcap-unlock-rows-2026-12-27.md` | - |
| autopayerwire | proposed | - | `cmd/d2bot/ladder.go` | - |
| missiledodgeretire | proposed | - | `internal/combat/dodge.go`<br>`internal/combat/fight.go`<br>`internal/combat/dodge_test.go`<br>`internal/combat/evidence_test.go`<br>`internal/env/tuning_combat.go` | - |
| salerelease | proposed | - | `internal/vaultkeep/sale.go`<br>`internal/vaultkeep/sale_test.go` | - |
| snapkeep3 | proposed | - | `tools/provingground/andyrecert.sh`<br>`tools/provingground/andyrecert_drain_test.sh`<br>`docs/probes/snapkeep-promote-gap-2026-12-28.md` | - |
| playsession4h | proposed | - | `backlog/tasks` | - |
| slsafety | proposed | - | `internal/boss/encounter.go` | - |
| classhash | proposed | - | `cmd/effcfg/main.go` | - |
| cfgautopin | proposed | - | `backlog/tasks/` | - |
| armsdbfollow | proposed | - | `tools/provingground/armsdb.py`<br>`tools/provingground/armsdb_test.py`<br>`tools/provingground/armsdb_refresh.sh`<br>`docs/probes/armsdb-spike-2026-12-28.md` | - |
| leakwords | proposed | - | `cmd/leakcheck/main.go` | - |
| pgfight | proposed | - | `internal/bot` | - |
| pgscen | proposed | - | `tools/provingground/scenarios/board.json`<br>`tools/provingground/scenarios/cain.json`<br>`tools/provingground/scenarios/tiers.json` | - |
| queuespeedflags | proposed | - | `backlog/tasks/` | - |
| ckptrows | proposed | - | `tools/provingground/scenarios/evidence.json`<br>`backlog/tasks/task-990 - ckptlive-Checkpoint-portals-live-drill-portal-cast-retreat-at-low-life-retur.md` | - |
| bossretreatgame | proposed | - | `internal/bot/bossretreat_proposal.md` | - |
| gatedoorctx | proposed | - | `internal/bot/gatedoorctx_proposal.md` | - |
| armlockblk | proposed | - | `tools/agentrun.sh`<br>`tools/agentrun_test.sh` | - |
| ammoexitreview | proposed | - | `internal/town/ammo.go`<br>`internal/town/supplypolicy.json`<br>`internal/env/tuning_town.go`<br>`data/darklaunch/town.ammoMeleeExit.json`<br>`data/darklaunch/town.ammoFirst.json`<br>`internal/town/ammo_test.go`<br>`docs/knobs.md`<br>`release/gates.json`<br>`docs/MILESTONES.md` | - |
| reflexdrink | proposed | - | `internal/bot/safetylat.go`<br>`internal/bot/safetylat_test.go` | - |
| rowdesign | proposed | - | `tools/provingground/scenarios/senses.json`<br>`tools/provingground/scenarios/corpse.json`<br>`tools/provingground/golden/setup-played.tsv`<br>`backlog/tasks/task-76260*.md` | - |
| akararow | proposed | - | `tools/provingground/scenarios/board.json`<br>`tools/provingground/golden/` | - |
| rowround4 | proposed | - | `tools/provingground/scenarios/senses.json`<br>`tools/provingground/scenarios/corpse.json`<br>`tools/provingground/scenarios/board.json`<br>`tools/provingground/golden/` | - |
| rowround5 | proposed | - | `tools/provingground/scenarios/senses.json`<br>`tools/provingground/scenarios/corpse.json`<br>`tools/provingground/scenarios/board.json`<br>`tools/provingground/golden/` | - |
| sensesany | proposed | - | `tools/provingground/scenarios/senses.json`<br>`tools/provingground/golden/` | - |
| rowround6 | proposed | - | `tools/provingground/scenarios/corpse.json`<br>`tools/provingground/golden/` | - |
| akararow2 | proposed | - | `tools/provingground/scenarios/board.json` | - |
| leavefall2 | proposed | - | `internal/combat/safety.go`<br>`internal/combat/fighter.go`<br>`internal/combat/leavefalllog_test.go` | - |
| tunesheet | proposed | - | `docs/probes/tunesheet.md`<br>`backlog/tasks/` | - |
| admissionscript | proposed | - | `tools/rowmetrics` | - |
| critd1lab | proposed | - | `backlog/tasks/`<br>`tools/emu/critd1_seedstep.py`<br>`docs/research/monster-record-seedstep-d1-trace.md` | - |
| umblastlab | proposed | - | `backlog/tasks/`<br>`tools/emu/um50_blast.py` | - |
| strafeammolab | proposed | - | `backlog/tasks/`<br>`tools/emu/sk_ammo.py` | - |
| corpsebody | proposed | - | `cmd/d2scenario/run.go`<br>`internal/scenario/setup.go`<br>`internal/scenario/scenario.go`<br>`internal/scenario/corpseseed.go`<br>`internal/scenario/bodydeath.go`<br>`internal/scenario/bodydeath_test.go`<br>`cmd/d2scenario/body.go`<br>`cmd/d2scenario/body_test.go`<br>`tools/provingground/scenarios/corpse.json`<br>`tools/provingground/golden/setup-played.tsv` | - |
| auralab | proposed | - | `backlog/tasks/`<br>`tools/emu/umod_aura_pick.py`<br>`docs/research/aura-pick-result.md` | - |
| portalcast | proposed | - | `internal/resource/castguard.go`<br>`internal/combat/castguard.go`<br>`docs/portalcast.md` | - |
| riskmapapply2 | proposed | - | `docs/research/d2d-fidelity-riskmap.md`<br>`docs/decomp-queue.md`<br>`docs/research/decomp-row27-trace.md`<br>`docs/upstream/pack-inventory-2026-12-17.md`<br>`docs/research/shrine-trace.md`<br>`docs/upstream/next-pack-pick-2026-12-23.md`<br>`docs/research/fidelity-matrix.md`<br>`docs/sme/d2decomped-findings-2.md`<br>`backlog/tasks/task-76263*` | - |
| corpserestart | proposed | - | `internal/bot/death.go` | - |
| pairrace | proposed | - | `tools/d2ddet/pair.sh`<br>`tools/d2ddet/pair_test.sh` | - |
| combatcache | proposed | - | `internal/combat/` | - |
| manatrip4 | proposed | - | `internal/resource/attack.go`<br>`internal/resource/attack_test.go`<br>`internal/combat/reach_test.go`<br>`docs/manatrip4.md` | - |
| barbdualdrill | proposed | - | `tools/provingground/scenarios/barbdualdrill.json`<br>`tools/provingground/golden/setup-played.tsv`<br>`backlog/tasks/task-76282*`<br>`tools/provingground/scenarios/tiers.json` | - |
| genlabel | proposed | - | `internal/scenario/setup.go`<br>`internal/scenario/scenario.go`<br>`internal/scenario/setup_test.go`<br>`tools/provingground/golden/setup-*.tsv`<br>`backlog/tasks/task-76290*` | - |
| barbpoints | proposed | - | `internal/points/autoalloc.go`<br>`internal/points/autoalloc_test.go`<br>`internal/points/store.go`<br>`cmd/d2bot/pointswire.go` | - |
| pendingscen | proposed | - | `tools/provingground/scenarios/board.json`<br>`tools/provingground/scenarios/behaviours.json` | - |
| churnmetric | proposed | - | `internal/bot/townentry.go`<br>`docs/g1-churn-metric.md`<br>`internal/churnmetric/`<br>`tools/areas/areas.tsv` | - |
| potionwalk | proposed | - | `internal/bot/` | - |
| srhash1 | proposed | - | `docs/upstream/srhash1-pack.md` | - |
| srhash2 | proposed | - | `docs/upstream/srhash2-pack.md` | - |
| provedocs-b | proposed | - | `docs/process`<br>`docs/contracts`<br>`docs/ci.md`<br>`docs/operator.md`<br>`docs/standalone-quickstart.md`<br>`docs/roadmap-fable.md` | - |
| srhash3 | proposed | - | `docs/upstream/srhash3-pack.md` | - |
| srevents1 | proposed | - | `docs/upstream/srevents1-pack.md` | - |
| srevents2 | proposed | - | `docs/upstream/srevents2-pack.md` | - |
| srevents3 | proposed | - | `docs/upstream/srevents3-pack.md` | - |
| srevents4 | proposed | - | `docs/upstream/srevents4-pack.md` | - |
| srdebuginv | proposed | - | `docs/research/sr-debug-setter-inventory.md` | - |
| pr4difflab | proposed | - | `docs/probes/pr4-setup-ops-differential.md` | - |
| srconfirm | proposed | - | `docs/probes/upstream-runner-confirm-2027-01-02.md`<br>`backlog/tasks/task-76308 - srhash1-hash-coverage-quest-records.md`<br>`backlog/tasks/task-76309 - srhash2-hash-coverage-Monster-stats-props-Missile-src-HitRecords-blows-upstream-PR-SR-program.md`<br>`backlog/tasks/task-76312 - srhash3-hash-coverage-lay-fields-World-day-Player-members-config-header-upstream-PR-SR-program.md`<br>`backlog/tasks/task-76313 - srevents1-1.4-events-hit-miss-block-in-the-Event-variant-tick-order-upstream-PR-SR-program.md`<br>`backlog/tasks/task-76314 - srevents2-1.4-events-kill-and-death-upstream-PR-SR-program.md`<br>`backlog/tasks/task-76315 - srevents3-1.4-event-drop-upstream-PR-SR-program.md`<br>`backlog/tasks/task-76316 - srevents4-1.4-events-state-on-and-off-upstream-PR-SR-program.md`<br>`backlog/tasks/task-76323 - srdebuginv-inventory-of-devctl-debug-setters-vs-the-8-runner-ops-and-of-tests-_d2d.py-users-SR-program.md`<br>`backlog/tasks/task-76324 - pr4difflab-lab-card-for-lane-lab-game.exe-oracle-run-for-the-8-PR4-setup-ops-SR-program.md` | - |
| revivehold | proposed | - | `internal/merc/` | - |
| mercdel1 | proposed | - | `internal/merc/farm.go`<br>`internal/merc/farm_test.go` | - |
| mercdel2 | proposed | - | `cmd/d2bot/boss.go`<br>`internal/boss/act1.go`<br>`internal/boss/run.go`<br>`internal/boss/script.go`<br>`internal/boss/mercwatch_test.go` | - |
| mercdel3 | proposed | - | `internal/combat/fighter.go`<br>`internal/combat/mercfield_test.go` | - |
| provedocs-c | proposed | - | `docs/contracts`<br>`docs/process` | - |
| dtcorpus | proposed | - | `docs/probes/dt-corpus.md` | - |
| dtmove-chores | proposed | - | `internal/bot/goal.go`<br>`internal/bot/choresdue.go`<br>`internal/bot/goal_drink_sites_test.go` | - |
| dtarchtags | proposed | - | `tools/lanes/lanes.tsv`<br>`tools/ci/ownscheck.py`<br>`tools/ci/test_ownscheck.py` | - |
| dtdead-m1 | proposed | - | `internal/combat/`<br>`internal/bot/loop.go` | - |
| dtdead-m3 | proposed | - | `internal/combat/`<br>`internal/resource/`<br>`data/`<br>`tools/ci/decision-budget.json`<br>`tools/ci/decisionbudget.py`<br>`docs/process/decision-files.md`<br>`docs/chickenpct.md` | - |
| dtdead-m4 | proposed | - | `docs/contracts/merc-policy.md`<br>`internal/merc/`<br>`internal/combat/mercfield.go`<br>`cmd/d2bot/mercwire.go`<br>`cmd/d2bot/`<br>`internal/bot/resource.go`<br>`internal/quest/`<br>`internal/town/merc.go`<br>`internal/town/merc_test.go`<br>`internal/town/palprobe_merc_test.go`<br>`internal/d2dmerc/d2dmerc_test.go`<br>`internal/watch/mercapi_test.go`<br>`tools/ci/literalcount-baseline.json`<br>`docs/merc-wire.md`<br>`docs/merc.md`<br>`docs/wiring.md`<br>`docs/act2.md`<br>`docs/gear-policy.md`<br>`docs/difficulty.md` | - |
| dtdead-m5 | proposed | - | `internal/leveler/`<br>`internal/town/`<br>`internal/items/`<br>`internal/loot/`<br>`internal/bot/goal.go`<br>`internal/bot/death.go`<br>`internal/bot/corpsereset.go`<br>`internal/bot/contracts.go`<br>`internal/bot/amazonrebuybot_test.go`<br>`internal/env/tuning_bot.go`<br>`docs/bot.md`<br>`docs/knobs.md`<br>`tools/ci/decision-budget.json`<br>`release/gates.json` | - |
| dtdead-m6 | proposed | - | `internal/bot/questboard.go`<br>`internal/plandata/actgates.json`<br>`internal/readiness/`<br>`data/questboard/`<br>`data/darklaunch/`<br>`internal/task/`<br>`internal/bot/plan.go`<br>`internal/bot/plan_test.go`<br>`internal/bot/merc_test.go`<br>`internal/bot/actgate.go`<br>`internal/bot/routeguard.go`<br>`internal/bot/fix2_test.go`<br>`internal/bot/brokeroute_test.go`<br>`internal/goals/chain.go`<br>`docs/difficulty.md`<br>`docs/nightmare-campaign.md` | - |
| dtdead-m7 | proposed | - | `internal/leveler/`<br>`internal/points/`<br>`internal/bot/respec_test.go`<br>`internal/plandata/respec_test.go`<br>`internal/plandata/hammerunlock_test.go`<br>`internal/plandata/unlocks_class_test.go`<br>`internal/plandata/build-barbarian_warcry_endgame90.json`<br>`internal/plandata/build-druid_tornado_endgame90.json`<br>`internal/plandata/build-necromancer_summoner_endgame90.json`<br>`internal/plandata/build-paladin_hammerdin_endgame90.json`<br>`internal/plandata/build-sorceress_blizzard_endgame90.json`<br>`internal/plandata/build-paladin-zealot-lite.json`<br>`docs/plan/data/build-paladin-zealot-lite.json`<br>`docs/points.md`<br>`docs/palfix.md`<br>`docs/skill-unlocks.md`<br>`release/gates.json` | - |
| dtown-facts | proposed | - | `internal/resource/`<br>`internal/town/`<br>`internal/combat/` | - |
| dttrip-rule | proposed | - | `internal/resource/`<br>`internal/town/`<br>`docs/probes/dt-trip-rule.md` | - |
| dtown-trip | proposed | - | `internal/resource/`<br>`internal/town/`<br>`internal/bot/choresdue.go` | - |
| dtown-survival | proposed | - | `internal/combat/`<br>`internal/resource/`<br>`internal/boss/`<br>`internal/bot/loop.go` | - |
| dtown-bossstart | proposed | - | `internal/bot/questboard.go`<br>`internal/boss/`<br>`internal/plandata/actgates.json`<br>`internal/plandata/runs.json` | - |
| dtown-merc | proposed | - | `internal/merc/`<br>`internal/combat/mercfield.go`<br>`cmd/d2bot/mercwire.go` | - |
| dtvendor-reserve | proposed | - | `internal/leveler/shop.go`<br>`internal/town/shop.go`<br>`data/`<br>`docs/probes/dt-vendor-reserve.md` | - |
| dtown-gear | proposed | - | `internal/leveler/`<br>`internal/town/shop.go`<br>`internal/loot/`<br>`internal/items/` | - |
| dtdark-rows | proposed | - | `data/darklaunch/`<br>`docs/probes/dt-dark-rows.md` | - |
| dtown-build | proposed | - | `internal/leveler/`<br>`internal/plandata/build-catalog.json`<br>`internal/bot/` | - |
| dtstaged-ladder | proposed | - | `internal/combat/`<br>`internal/boss/`<br>`internal/bot/` | - |
| dtlabprod | proposed | - | `internal/bot/fakes_test.go`<br>`cmd/d2bot/`<br>`docs/probes/dt-labprod.md` | - |
| epic-decisiontree | proposed | - | `docs/epics/epic-decisiontree.md` | - |
| epicrule | proposed | - | `docs/decisions.md` | - |
| town11 | deferred | - | `internal/town/`<br>`docs/town.md`<br>`town-basics`<br>`docs/design/townflip-p5.md`<br>`backlog/tasks/task-765 - town12-SME-review-of-the-supply-profile-numbers-advice-only.md` | - |
| mercdead2 | proposed | - | `internal/merc`<br>`cmd/d2bot/mercwire.go`<br>`docs/merc.md`<br>`docs/mercdead2.md` | - |
| deadfn1 | in-progress | - | `cmd/d2bot/`<br>`cmd/d2cheat/`<br>`cmd/d2dview/`<br>`cmd/d2soak/`<br>`cmd/didlebundle/`<br>`internal/agency/`<br>`internal/api/`<br>`internal/bot/`<br>`internal/campaign/`<br>`internal/charsel/`<br>`internal/combat/`<br>`internal/d2dctl/`<br>`internal/d2dsoakstat/`<br>`internal/d2dtown/`<br>`internal/data/`<br>`internal/dbusmini/`<br>`internal/dbusmini/sni/`<br>`internal/decide/`<br>`internal/delivery/`<br>`internal/gclock/`<br>`internal/gear/`<br>`internal/launch/`<br>`internal/legit/`<br>`internal/lootrules/`<br>`internal/nav/`<br>`internal/questboard/`<br>`internal/resource/`<br>`internal/saves/`<br>`internal/scenario/`<br>`internal/task/`<br>`internal/town/`<br>`internal/town/sim/`<br>`internal/vaultkeep/`<br>`internal/watch/`<br>`internal/watch/palfeed/`<br>`docs/oog.md`<br>`docs/d2d-backend.md` | - |
| fid-missile-monster | deferred | - | `docs/probes/fid/fid-missile-monster.md` | - |
| fid-boss-skills | deferred | - | `docs/probes/fid/fid-boss-skills.md` | - |
| fid-sorc-upstream | deferred | - | `docs/probes/fid/fid-sorc-upstream.md` | - |
| fid-teleport | deferred | - | `docs/probes/fid/fid-teleport.md` | - |
| epic-act1 | proposed | - | `docs/epics/epic-act1.md` | - |
| epic-act2 | deferred | - | `docs/epics/epic-act2.md` | - |
| epic-act3 | deferred | - | `docs/epics/epic-act3.md` | - |
| epic-act4 | deferred | - | `docs/epics/epic-act4.md` | - |
| epic-act5 | deferred | - | `docs/epics/epic-act5.md` | - |
| epic-class-amazon | deferred | - | `docs/epics/epic-class-amazon.md` | - |
| epic-class-barbarian | deferred | - | `docs/epics/epic-class-barbarian.md` | - |
| epic-class-sorceress | deferred | - | `docs/epics/epic-class-sorceress.md` | - |
| epic-class-paladin | proposed | - | `docs/epics/epic-class-paladin.md` | - |
| epic-class-druid | deferred | - | `docs/epics/epic-class-druid.md` | - |
| epic-class-assassin | deferred | - | `docs/epics/epic-class-assassin.md` | - |
| epic-normal | deferred | - | `docs/epics/epic-normal.md` | - |
| epic-nightmare | deferred | - | `docs/epics/epic-nightmare.md` | - |
| epic-hell | deferred | - | `docs/epics/epic-hell.md` | - |
| epic-merc | deferred | - | `docs/epics/epic-merc.md` | - |
| fid-death | deferred | - | `docs/probes/fid/fid-death.md` | - |

### Gates
- contract [act1-campaign](../contracts/act1-campaign.md): 9 requirements
- contract [backend-contract](../contracts/backend-contract.md): 44 requirements
- contract [bot-loop](../contracts/bot-loop.md): 6 requirements
- contract [combat-loop](../contracts/combat-loop.md): 12 requirements
- contract [d2d-farm](../contracts/d2d-farm.md): 8 requirements
- contract [dashboard-pub](../contracts/dashboard-pub.md): 5 requirements
- contract [death-rule](../contracts/death-rule.md): 8 requirements
- contract [early-game-policy](../contracts/early-game-policy.md): 17 requirements
- contract [fidelity-gate](../contracts/fidelity-gate.md): 17 requirements
- contract [lab-rules](../contracts/lab-rules.md): 12 requirements
- contract [licence-policy](../contracts/licence-policy.md): 7 requirements
- contract [merc-policy](../contracts/merc-policy.md): 15 requirements
- contract [process-hygiene](../contracts/process-hygiene.md): 9 requirements
- contract [public-split](../contracts/public-split.md): 10 requirements
- contract [replay](../contracts/replay.md): 7 requirements
- contract [soak-gates](../contracts/soak-gates.md): 28 requirements
- contract [town-basics](../contracts/town-basics.md): 23 requirements
- contract [upstream-pr](../contracts/upstream-pr.md): 14 requirements
- contract [vault-tabs](../contracts/vault-tabs.md): 13 requirements

### Recent merges
- 14f2bf387f 01-02 10:34 `Merge agent/revivehold: Merge branch 'main' into revivehold` (revivehold)
- 7664efe613 01-02 10:32 `Merge branch 'main' into revivehold` (-)
- d66fb81f57 01-02 10:29 `Merge agent/mercleftovers: Merge branch 'main' into mercleftovers` (mercleftovers)
- 329425016f 01-02 10:27 `Merge branch 'main' into mercleftovers` (-)
- 23087fa369 01-02 09:04 `Merge agent/dtdecpages: Merge branch 'main' into dtdecpages` (dtdecpages)
- 0295fda9fb 01-02 09:02 `Merge branch 'main' into dtdecpages` (-)
- 3989ebe9e5 01-02 04:20 `Merge agent/pair-finaltick2: Merge branch 'main' into pair-finaltick2` (pair-finaltick2)
- 24c4f412c1 01-02 04:17 `Merge branch 'main' into pair-finaltick2` (-)
- 0f02bc44ff 01-02 04:12 `Merge agent/d4rufffix: Merge branch 'main' into d4rufffix` (d4rufffix)
- 0a72316f59 01-02 04:10 `Merge branch 'main' into d4rufffix` (-)
<!-- statusgen:end -->
