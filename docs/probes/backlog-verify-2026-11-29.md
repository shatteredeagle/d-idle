# Backlog Verify backfill (card backlogstates, 2026-11-29)

> status: current (one-off record of the Verify backfill; reader: the coordinator, who sets each card Done after its live check). Statuses: docs/backlog-howto.md "Statuses".

Rule (user go 2026-11-29): a card that was Done, was merged in the 48 hours before 2026-11-29 17:40 UTC, and whose `result:` says it was not verified live is set to `Verify`. Older Done cards were not touched. V: `tools/backlog/check.py` clean after the change; the list below is the script's own output.

How the window was read: the card's `branch:` (else `agent/<card>`) is named by a `Merge agent/...` subject on origin/main in that window, or a subject in that window names its TASK-N (the auto-done follow-ups `TASK-N Done: status sync (auto)`, the card's own commits). `updated_date` was left as it was, so the Verify age (board.py, drift F) counts from the merge.

To close one after the live check: `backlog task edit <n> -s Done`, then add a `verified:` line to the front matter (date, where, how; for example `verified: 2026-11-30 sandbox i2, vault tab moved a charm, log line X`). To reopen: `-s "In Progress"` with a note.

127 cards:

| Task | Card | Matched by | Result says |
|---|---|---|---|
| TASK-43 | playsession | merge of agent/playsession | ...stop, cleanup and a ready-to-run live checklist. NOT verified live (offline only). The test is not ye... |
| TASK-314 | uifix | merge of agent/uifix | ..., node scheduler test, console smoke in uishots). Not verified on the live sandbox: the browser consol... |
| TASK-604 | boardmoderace | named TASK-604 | ...ed, and the whole-package -race run was not done. Not verified live. AC 2 verified 2026-11-27 ~18:20 E... |
| TASK-716 | wpstep | named TASK-716 | ...Done on the builder, NOT verified live in the sandbox. Layout objects of... |
| TASK-726 | dlv-cast-verbs | named TASK-726 | ...differential run 2026-11-27 in two headless d2d, NOT verified live: the fused cast verb equals select... |
| TASK-754 | pgnightly | named TASK-754 | .../probes/pg-nightly-earned-handoff-2026-11-27.md). Not verified live.... |
| TASK-759 | town7 | merge of agent/town7 | ...offline only, not verified live: priority table is data (internal/... |
| TASK-762 | town9 | named TASK-762 | ...offline only, not verified live: GET /api/townplan (watch.townplan... |
| TASK-766 | countess3b | named TASK-766 | ...live-only (docs/probes/countess-nav-fixture.md). Not verified live. Remaining (live): AC 2 Paladin 11... |
| TASK-770 | levelobjects | named TASK-770 | ...Done on the builder, NOT verified in the live sandbox. Fork debug levelmo... |
| TASK-787 | autoalloc | merge of agent/autoalloc | ...Done offline, NOT verified live. Design doc (feature spec, respec... |
| TASK-856 | qdmatrix | named TASK-856 | ...d). Lab verdicts (CHEATED setups, mechanics only, not verified on the live hero): Sail east GREEN (Pal... |
| TASK-970 | admit1 | named TASK-970 | ...eir numbers from it, table tests for two classes. Not verified live. Step 2: wiring in shadow (interna... |
| TASK-982 | bsmchk | merge of agent/bsmchk | ...s, shipped data clean, no allow entries. Offline, not verified live. closecards3: status set to Done,... |
| TASK-985 | agencyp3 | merge of agent/agencyp3 | ...Done offline, not verified live. ReadShared, ImportKolbotBuild, ex... |
| TASK-991 | advisor1 | merge of agent/advisor1 | ...Built dark, offline only (not verified live): internal/advisor (runeword table... |
| TASK-1016 | necrocorpse | named TASK-1016 | ...to 1 move waits for the live pair; SME numbers U. Not verified live. Build-specific: Necromancer only,... |
| TASK-1022 | necroaudit | named TASK-1022 | ...main attack Corpse Explosion had no key before); not verified live, lab drill rows not rerun in this... |
| TASK-1029 | cardsync | merge of agent/cardsync | ...Done, 5 stale In Progress cards back to Proposed. Not verified live (cards only).... |
| TASK-1033 | necroteeth | merge of agent/necroteeth | ...Not verified live. Cause is the lab prep: the featur... |
| TASK-1049 | mercvault | merge of agent/mercvault | ...ilt offline, unit-tested for two classes (fakes). NOT verified live: needs the fork build with item me... |
| TASK-1051 | akarafix | merge of agent/akarafix | ...goal serves the tap in town. Offline tests only, not verified live; live drill open. closecards3 Rema... |
| TASK-1052 | charmvault | merge of agent/charmvault | ...Offline only, not verified live. Charms already reach the Vault un... |
| TASK-1053 | tyrael | merge of agent/tyrael | ...as; scenario record 14 asserts 0x20 + 0x2000 (S). Not verified live; rerun listed in the probe doc. cl... |
| TASK-1054 | vaultpoll | merge of agent/vaultpoll | ...copies on the poll path. Offline benchmark only, not verified live.... |
| TASK-1055 | skillcapretire | merge of agent/skillcapretire | ...etired; knobs.md regenerated. Offline tests only, not verified live; default behaviour unchanged. clos... |
| TASK-1056 | act2chunks | merge of agent/act2chunks | ...tepexec scenarios (validate ok). Unit tests only, NOT verified live; the Book pick-up, Cain scroll tal... |
| TASK-1057 | townguard | merge of agent/townguard | ...offline only, not verified live: the guard needs_gold_farm hold sa... |
| TASK-1058 | diffready | merge of agent/diffready | ...Built and tested offline, not verified live: per-class Nightmare rows (S) and... |
| TASK-1060 | advisorwire | merge of agent/advisorwire | ...Offline only, not verified live: cmd/d2bot/advisewire.go builds ad... |
| TASK-1061 | diffgo | merge of agent/diffgo | ...Built and tested offline, not verified live: verb go-difficulty, persisted go,... |
| TASK-1062 | fliptool | merge of agent/fliptool | ...offline only, not verified against a real container or systemd: do... |
| TASK-1063 | classkeys | merge of agent/classkeys | ...Not verified live (offline tests only). New combat p... |
| TASK-1064 | townwire | merge of agent/townwire | ...llapsed (follow-up); Town plan card stays opt-in; not verified live... |
| TASK-1067 | gearcopy | merge of agent/gearcopy | ...Offline only, not verified live. Gear scoring now reads the plan t... |
| TASK-1068 | flakearb | merge of agent/flakearb | ...sed an area border); test now starts in the zone. Not verified live (offline test). Before ~5% per run... |
| TASK-1069 | logsink | merge of agent/logsink | ...) and d2bot ops log reads it. Offline tests only, not verified live.... |
| TASK-1070 | fieldstate | merge of agent/fieldstate | ...Not verified live (offline). Cause (V code read, inc... |
| TASK-1071 | questresume | merge of agent/questresume | ...Built and tested offline only, not verified live: pause policy (data/questboard/res... |
| TASK-1074 | mercaura | merge of agent/mercaura | ...ads it via task.MercAuraChooser. Unit tests only, NOT verified live; Sorceress/Paladin identical.... |
| TASK-1075 | nightcheck | merge of agent/nightcheck | ...lane runs one job at a time with a 150 min limit. Not verified live.... |
| TASK-1076 | racefix | merge of agent/racefix | ...side boardHandIn. 300/300 under -race -cpu 1,2,4 (not verified live; baseline never reproduced the fla... |
| TASK-1077 | tuningwrite | merge of agent/tuningwrite | ...ard on a zero-byte or missing file. Offline only, not verified live.... |
| TASK-1078 | zonepace | merge of agent/zonepace | ...ark bot.zoneModel 1); offline tests, both builds; NOT verified live. Hardness decay and xp/min-ranked... |
| TASK-1079 | relaunches | merge of agent/relaunches | ...launchBy, refusal-storm detail top=[..]. Offline, not verified live. Behaviour change (coded park reas... |
| TASK-1080 | recoverydeath | merge of agent/recoverydeath | ...d-entry-no-kit detail carries gold. Offline only, not verified live. Problem 5 cause not reproduced.... |
| TASK-1081 | refusalpark | merge of agent/refusalpark | ...Offline only, not verified live. quests.refusalPark (default 0): r... |
| TASK-1082 | auraflap | merge of agent/auraflap | ...rofile Concentration or Holy Fire). Offline only, not verified live.... |
| TASK-1083 | mercgold | merge of agent/mercgold | ...ven start NOT done; knob stays off. Offline only, not verified live.... |
| TASK-1085 | questauto-visible | named TASK-1085 | ...een lists chunks waiting for Start. Offline only, not verified live. Chunk start rules unchanged; auto... |
| TASK-1086 | devupdatefix | merge of agent/devupdatefix | ...rap, host line printed, offline fake-labrun test; NOT verified live.... |
| TASK-1087 | townapply | merge of agent/townapply | ...tacombs, tristram, countess); offline tests only, not verified live. Skipped: antidote and thawing lin... |
| TASK-1088 | holereach | merge of agent/holereach | ...logs once per area per hour; offline tests only, not verified live. Knob-free.... |
| TASK-1089 | xplostfalse | merge of agent/xplostfalse | ...once and show in ops status --why. Offline only, not verified live.... |
| TASK-1090 | farmresetretire | merge of agent/farmresetretire | ...FarmResetKeyLoads), so no sandbox edit is needed. Not verified live.... |
| TASK-1094 | fix3 | merge of agent/fix3 | ...Not verified live (unit tests only, fake clock). Fiv... |
| TASK-1095 | fix1 | merge of agent/fix1 | ...NOT verified live (offline fakes only). Direct Equip... |
| TASK-1096 | fix7 | merge of agent/fix7 | ...Offline only, NOT verified live. A1: controlled recovery and gold... |
| TASK-1097 | fix8 | merge of agent/fix8 | ...Offline, not verified live. Consistency test with ratchet (11... |
| TASK-1098 | fix6 | merge of agent/fix6 | ...Not verified live (no lab run). Smoke tier (no game)... |
| TASK-1099 | fix2 | merge of agent/fix2 | ...must-fail tests on fakes (Paladin and Sorceress); not verified live. Build-specific part: none (board,... |
| TASK-1101 | labtriage | merge of agent/labtriage | ...Not verified live (no game run by this card; evidenc... |
| TASK-1109 | cls2 | merge of agent/cls2 | ...Offline, not verified live. Amazon and Assassin: Act 2 and le... |
| TASK-1111 | cls1 | merge of agent/cls1 | ...Offline only, not verified live. Druid and Barbarian have decide r... |
| TASK-1112 | grad1 | merge of agent/grad1 | ...at.standOK (no log line). Nothing build-specific. Not verified live after the change.... |
| TASK-1113 | vault2 | merge of agent/vault2 | ...NOT verified live (offline fakes only). The store ha... |
| TASK-1114 | fix1b | merge of agent/fix1b | ...NOT verified live (offline fakes only, Sorceress and... |
| TASK-1115 | fix7b | merge of agent/fix7b | ...Offline only, NOT verified live. N1: arbiter back-off is per (sour... |
| TASK-1116 | ops2 | merge of agent/ops2 | ...Not verified live (offline tests only; phone check o... |
| TASK-1117 | fix8b | merge of agent/fix8b | ...Offline, not verified live. Fighter: plan error and selection... |
| TASK-1118 | evid1 | merge of agent/evid1 | ...hing build-specific (shared fight and loop code). Not verified live: no scenario has run in the lab.... |
| TASK-1121 | road4 | merge of agent/road4 | ...er, upkeep on a Sorceress and a Barbarian skill), not verified live and not yet run on a sandbox log.... |
| TASK-1122 | sweep1 | merge of agent/sweep1 | ...Offline only, NOT verified live. docs/probes/review-sweep-2026-11-... |
| TASK-1124 | ops4 | merge of agent/ops4 | ...Not verified live (tooling, nothing to run live). ch... |
| TASK-1125 | sec2 | merge of agent/sec2 | ...Offline only, NOT verified live (box 8 is the live check). Report... |
| TASK-1128 | sweep2 | merge of agent/sweep2 | ...Offline only, NOT verified live. docs/probes/review-sweep2-2026-11... |
| TASK-1129 | zone5 | merge of agent/zone5 | ...ed offline. Offline tests, Sorceress and Paladin; NOT verified live (lab checklist in docs/survival/zo... |
| TASK-1130 | flipfix2 | merge of agent/flipfix2 | ..., status and graduate-list ran on the real state. Not verified live: a CLOSE with the new note (the wa... |
| TASK-1132 | savesafe | merge of agent/savesafe | ...NOT verified live (unit tests with built character f... |
| TASK-1133 | road5 | merge of agent/road5 | ...Offline only, NOT verified live and nothing installed in the ops r... |
| TASK-1145 | fastlane | merge of agent/fastlane | ...ps branch agent/fastlane). Docs and tooling only, not verified live; nothing build-specific.... |
| TASK-1146 | ledexec | merge of agent/ledexec | ...yTome and ladder.enabled by_design. Offline only, not verified live.... |
| TASK-1148 | mergefix | merge of agent/mergefix | ...t/mergefix. Not build-specific. No game involved; not verified live (nothing to verify live).... |
| TASK-1150 | herotpl | merge of agent/herotpl | ...eed-save/--seed-state (ops branch agent/herotpl). Not verified live: no hero built by the tool. Build-... |
| TASK-1152 | herogen | merge of agent/herogen | ...spec, ten corrections. Docs only, nothing built, not verified live. No build-specific code; rules rea... |
| TASK-1153 | bootpid | merge of agent/bootpid | ...nding write retry idempotent. Offline tests only, not verified live.... |
| TASK-1156 | legitfacts | named TASK-1156 | ...Golden Bird: fixed to all (both copies). Offline, not verified live.... |
| TASK-1162 | legitbit | named TASK-1162 | ...unpaid; TestDenOfEvilBitZeroIsUnchecked. Offline, not verified live.... |
| TASK-1166 | zoneretire | merge of agent/zoneretire | ...t board), shadow ledger and glance. Offline only, not verified live.... |
| TASK-1168 | plannerclose | merge of agent/plannerclose | ...etired, mode 2 drive deleted; offline tests only, NOT verified live.... |
| TASK-1169 | userlook | merge of agent/userlook | ...y; ADR 0031 plus decisions and dark-launch lines. Not verified live (docs only).... |
| TASK-1170 | loadoutspec | merge of agent/loadoutspec | ...uestions for the user with defaults (section 12); not verified live.... |
| TASK-1171 | lootspec | merge of agent/lootspec | ...Design spec written (docs only, nothing built, not verified live): docs/design/loot-vault-player-ag... |
| TASK-1172 | townplanwaive | merge of agent/townplanwaive | ...2026-11-28, ADR 0031). Docs and ledger JSON only; not verified live.... |
| TASK-1174 | mgmtfix | merge of agent/mgmtfix | ...Sorceress); chest lane left as a design decision; not verified live... |
| TASK-1178 | admissiongrad | named TASK-1178 | ...offline, not verified live: internal/admit decides the entry... |
| TASK-1179 | itemgen-gaps | merge of agent/itemgen-gaps | ...cards (G0a, G5, G1, G4 can start now). Docs only, not verified live.... |
| TASK-1181 | arbitergrad | named TASK-1181 | ...ault-on, docs/knobs.md regenerated. Offline only, not verified live.... |
| TASK-1186 | lootspec2 | merge of agent/lootspec2 | ...Docs only, nothing built, not verified live (no game ran). Spec v2 written: do... |
| TASK-1187 | loadoutspec2 | merge of agent/loadoutspec2 | ...Spec amended (docs only, not verified live): amendment section, Q1 Q2 Q3 Q6 a... |
| TASK-1193 | itemgen-fix3 | merge of agent/itemgen-fix3 | ...mod (ported, defence only). Build-specific: none. Not verified live.... |
| TASK-1195 | warpgrad | merge of agent/warpgrad | ...sting and also RED with the knob off (TASK-1102). Not verified live. nav.fullGrid untouched (stays dar... |
| TASK-1201 | lootstage1 | merge of agent/lootstage1 | ...ata). Proof is sim with real tables, two classes; not verified live.... |
| TASK-1204 | tabstore | merge of agent/tabstore | ...nd tested against the merged internal/vaultplace. NOT verified live (offline tests only: replay both w... |
| TASK-1205 | tabplace | merge of agent/tabplace | ...s placeholders (U). Not wired yet (card tabwire). Not verified live: unit and property tests only. Bui... |
| TASK-1206 | filterscope | merge of agent/filterscope | ...funwire or the bot yet (cards tabwire, filterui). Not verified live: unit tests only. Build-specific:... |
| TASK-1207 | appetite | merge of agent/appetite | ...light; looter unchanged; not wired in d2bot yet, not verified live.... |
| TASK-1208 | forkcube | merge of agent/forkcube | ...cubemain (8 upgrades, refusals, state unchanged); NOT verified live against an in-game transmute, and... |
| TASK-1209 | forkintegrate | merge of agent/forkintegrate | ...aps, vault round trip pass. Build-specific: none. Not verified live; nothing switched.... |
| TASK-1210 | tabapi | merge of agent/tabapi | ...is unlimited with tabs on (the shelf is the net). NOT verified live (offline tests, two heroes, armor... |
| TASK-1211 | tabwire | merge of agent/tabwire | ...at its start state, not updated yet) are mounted. NOT verified live (offline tests, Sorceress and Amaz... |
| TASK-1212 | tabui | merge of agent/tabui | ...ed 74,000 to 86,000 gzip bytes (80,329 measured). NOT verified live. Not build-specific (no class or s... |
| TASK-1216 | tabshop | merge of agent/tabshop | ...Built, offline only (not verified live): vaultkeep.Shop sells a plain tab... |
| TASK-1219 | shopwire | merge of agent/shopwire | ...Built, offline only (not verified live): cmd/d2bot builds the hero's vaul... |
| TASK-1220 | shopui | merge of agent/shopui | ...Built, proven synthetically (ADR 0031), NOT verified live. New page module internal/watch/we... |
| TASK-1223 | cubeback | merge of agent/cubeback | ...Built, offline only (not verified live): vaultcube.Desk.Combine holds the... |
| TASK-1224 | cubewire | merge of agent/cubewire | ...Built, offline only (not verified live): cmd/d2bot builds the hero's vaul... |
| TASK-1225 | cubeui | merge of agent/cubeui | ...Built, proven synthetically (ADR 0031), NOT verified live. New module internal/watch/web/vau... |
| TASK-1226 | loadoutmodel | named TASK-1226 | ...Offline only, not verified live. internal/loadout: didle.loadout/1... |
| TASK-1227 | loadoutexec | named TASK-1227 | ...Offline only, not verified live. Fighter.rotationFor is the one se... |
| TASK-1229 | loadoutwire | named TASK-1229 | ...Offline only, not verified live. cmd/d2bot wires the per-hero file... |
| TASK-1230 | loadouteditor | named TASK-1230 | ...Offline only, not verified live. /watch/loadout, fourth tab of the... |
| TASK-1235 | fromsave | merge of agent/fromsave | ...and ledger, created is CHEATED; unit tests only, NOT verified live (d2d load of a staged save is U).... |
| TASK-1241 | upstreamsync2 | merge of agent/upstreamsync2 | ...unts on upstream owed. Read-only, nothing posted, not verified live.... |
| TASK-1242 | forkrebase3 | merge of agent/forkrebase3 | ...e-20261130-d7e6d776-linuxbuild (sha256 6a0e3d85). Not verified live; nothing rolled out. docs/probes/f... |
| TASK-1243 | upstreamindex | merge of agent/upstreamindex | ...Docs only, read-only on the fork, nothing posted; not verified live.... |
| TASK-1244 | forksyncdoc | merge of agent/forksyncdoc | ...nd script and runbook in the ops repo. Docs only, not verified live.... |

## Dependency chains added the same day (card backlogdeps)

`dependencies:` lines written from the design docs' "After" columns, only between cards that exist. V: `python3 -I tools/backlog/check.py` clean (no cycle), and `backlog task 1220 --plain` prints the graph.

- Vault tabs (docs/design/vault-tabs-2026-11-28.md section 14): tabapi after tabstore, tabplace; tabwire after tabstore, tabplace, filterscope; tabui after tabapi; tabshop after tabstore; shopwire after tabshop (it had that); shopui (design cards 11 and 12) after shopwire, tabui, tabshop, filterscope; revealoverlay after tabwire; cubeback after tabstore, tabplace, forkcube; cubewire after cubeback; cubeui after cubewire, tabui, cubeback; tabs-pg after tabwire; tabs-docs after tabui. No card exists yet for filterui (inside shopui), porterground or porterpack.
- Loadout (docs/design/combat-loadout-2026-11-28.md section 9): loadoutmodel after loadoutspec2; loadoutexec after loadoutmodel and loadoutwire after loadoutexec (both had that); loadouteditor (L5) after loadoutwire (it carries the L4 API).
- Words (stacked branches): wordsdata after loadoutexec (B1 after L2); wordsreveal after wordsdata, wordsexec after wordsui (they had that); wordsui after wordsreveal and loadouteditor (the picker lives on the Loadout tab).
