# Backlog cleanup shard verify6, 2026-12-20

> status: record of card bclean-verify6 (92 Verify cards). Evidence for each row is in the card itself (`result:`, `evidence:`, `live_check:`). Tags: V read from git or the card, U unverified.

Rule used: a Verify card whose change is proven by an offline test, tool test, doc, or Flutter fixture test, and whose result names no open live criterion, is Done with `verified: offline`. Lab drills with a CHEATED setup are mechanics evidence only and are closed on their written criteria, never as progress evidence. Cards that change play behaviour (or whose acceptance still names a real-bot check) stay in Verify with a `live_check:` line.

| TASK | card | old | new | reason | open question |
|---|---|---|---|---|---|
| TASK-59502 | radfix2 | Verify | Done | docs or research only; nothing to run; draft r2 and addendum merged |  |
| TASK-59900 | notes018f | Verify | Done | docs or research only; nothing to run |  |
| TASK-59901 | nighttools | Verify | Done | tooling or shell change proven by its own offline test; no game involved |  |
| TASK-59905 | radfix3 | Verify | Done | decomp/upstream doc with the oracle or emulator run recorded in result; the PR outcome is tracked on the upstream card, not here |  |
| TASK-59908 | leanloop | Verify | Verify (kept) | live check still wanted: run the 0.1.9 recert row for a Normal lean hero (no portal, under 4 potions) at clvl 13+ and read the farm-are |  |
| TASK-59911 | bandfix | Verify | Done (obsolete) | retired: the farm band tamoe_pit2_late no longer exists in internal/plandata/farmband.json, replaced by the caster_*_late rows of TASK-74375 (commit ce00e7899c) |  |
| TASK-59915 | imbueverify2 | Verify | Done | decomp/upstream doc with the oracle or emulator run recorded in result; the PR outcome is tracked on the upstream card, not here |  |
| TASK-61802 | councilfix6 | Verify | Done | decomp/upstream doc with the oracle or emulator run recorded in result; the PR outcome is tracked on the upstream card, not here |  |
| TASK-61803 | flakes | Verify | Done | test-only flake or race fix; its red-before/green-after test (named in result) is the proof, no game involved |  |
| TASK-62604 | stallfreeze | Verify | Done | tooling or shell change proven by its own offline test; no game involved |  |
| TASK-62605 | roamloop | Verify | Done | bot fix with a rig test red before and green after (loop guard); behaviour at play level is not claimed |  |
| TASK-62606 | soakfreeze | Verify | Done | tooling or shell change proven by its own offline test; no game involved |  |
| TASK-62619 | flakes2 | Verify | Done | test-only flake or race fix; its red-before/green-after test (named in result) is the proof, no game involved |  |
| TASK-64601 | precheck | Verify | Done | tooling or shell change proven by its own offline test; no game involved |  |
| TASK-64602 | imbuetext2 | Verify | Done | decomp/upstream doc with the oracle or emulator run recorded in result; the PR outcome is tracked on the upstream card, not here |  |
| TASK-65204 | campaignflake | Verify | Done | test-only flake or race fix; its red-before/green-after test (named in result) is the proof, no game involved |  |
| TASK-65213 | rowmetrics | Verify | Done | tooling or shell change proven by its own offline test; no game involved |  |
| TASK-65214 | paladintools | Verify | Done | tooling or shell change proven by its own offline test; no game involved |  |
| TASK-65215 | akaraheal | Verify | Verify (kept) | live check still wanted: earned Paladin or Sorceress run with a free Akara heal that refills mana: success = fewer mana potions bought  |  |
| TASK-65221 | probes | Verify | Done | logging only (new probe lines read by no decision); unit-tested |  |
| TASK-65224 | tapswitch | Verify | Done | tooling or shell change proven by its own offline test; no game involved |  |
| TASK-67601 | orderflake | Verify | Done | test-only flake or race fix; its red-before/green-after test (named in result) is the proof, no game involved |  |
| TASK-68700 | cleanupfix | Verify | Done | test-only flake or race fix; its red-before/green-after test (named in result) is the proof, no game involved |  |
| TASK-69102 | councilfollow | Verify | Done | decomp/upstream doc with the oracle or emulator run recorded in result; the PR outcome is tracked on the upstream card, not here |  |
| TASK-69103 | nightfix | Verify | Done | tooling or shell change proven by its own offline test; no game involved |  |
| TASK-69104 | nightproof | Verify | Done | tooling or shell change proven by its own offline test; no game involved |  |
| TASK-69109 | apicontract | Verify | Done | offline contract tests on main (go test ./internal/watch) |  |
| TASK-69110 | uiextract | Verify | Done | updater extraction tests on Linux plus the lab Mac APFS/codesign probe (docs/probes/extract-apfs-codesign-2026-12-11.md, TASK-69125); AC4 met by that probe |  |
| TASK-69113 | uigates | Verify | Done | UI gate scripts: python3 -I ui/tools/test_gates.py now passes 17 of 17 on main (the earlier SECTIONS failure is fixed); the lab Mac numbers (CPU 0.2-0.3 pct, RSS 142.9 MB, gates 10 pct and 250 MB) are in the result of TASK-71914 and TASK-71918 (gates.sh PASS) |  |
| TASK-69116 | fwvault | Verify | Done | Flutter widget/golden tests on the lab Mac against fixture or fake data; real-bot UI checks are kept on the open UI rows (74347, 74379, 74380, 74382, 74383, 74385) |  |
| TASK-69118 | uisign | Verify | Done | Flutter widget/golden tests on the lab Mac against fixture or fake data; real-bot UI checks are kept on the open UI rows (74347, 74379, 74380, 74382, 74383, 74385) |  |
| TASK-69123 | extractsec | Verify | Done | adversarial extractor admission tests pass; macOS side covered by TASK-69125 |  |
| TASK-69125 | extractmac | Verify | Done | verified on the lab Mac: no APFS name-folding admission, codesign --strict --deep passes on an extracted symlinked bundle (docs/probes/extract-apfs-codesign-2026-12-11.md) |  |
| TASK-69128 | decompnext2 | Verify | Done | decomp/upstream doc with the oracle or emulator run recorded in result; the PR outcome is tracked on the upstream card, not here |  |
| TASK-69130 | decompnext3 | Verify | Done | decomp/upstream doc with the oracle or emulator run recorded in result; the PR outcome is tracked on the upstream card, not here |  |
| TASK-69131 | winfix4 | Verify | Done | test-only flake or race fix; its red-before/green-after test (named in result) is the proof, no game involved |  |
| TASK-69133 | apiresume | Verify | Done | offline contract tests on main (go test ./internal/watch) |  |
| TASK-69136 | tripprobe | Verify | Done | research probe; the run record is the doc named in result |  |
| TASK-71900 | g5tool2 | Verify | Done | tooling or shell change proven by its own offline test; no game involved |  |
| TASK-71901 | winfix5 | Verify | Done | test-only flake or race fix; its red-before/green-after test (named in result) is the proof, no game involved |  |
| TASK-71902 | flakefix2 | Verify | Done | test-only flake or race fix; its red-before/green-after test (named in result) is the proof, no game involved |  |
| TASK-71903 | redfix | Verify | Done | tooling or shell change proven by its own offline test; no game involved |  |
| TASK-71906 | utcdate | Verify | Done | tooling or shell change proven by its own offline test; no game involved |  |
| TASK-71911 | potionA | Verify | Verify (kept) | live check still wanted: earned recert run: success = fewer town trips with reason heal-only and fewer town portal scrolls bought per h |  |
| TASK-71912 | evidmask | Verify | Done | tooling or shell change proven by its own offline test; no game involved |  |
| TASK-71914 | uiwire2 | Verify | Done | Flutter widget/golden tests on the lab Mac against fixture or fake data; real-bot UI checks are kept on the open UI rows (74347, 74379, 74380, 74382, 74383, 74385) |  |
| TASK-71918 | uiquests | Verify | Done | Flutter widget/golden tests on the lab Mac against fixture or fake data; real-bot UI checks are kept on the open UI rows (74347, 74379, 74380, 74382, 74383, 74385) |  |
| TASK-71919 | uisignfix | Verify | Done | test-only flake or race fix; its red-before/green-after test (named in result) is the proof, no game involved |  |
| TASK-74300 | tablesrace | Verify | Done | test-only flake or race fix; its red-before/green-after test (named in result) is the proof, no game involved |  |
| TASK-74301 | deskpanic | Verify | Done | bot fix proven by a runtime red-before/green-after test; no play-behaviour claim made |  |
| TASK-74302 | relfix | Verify | Verify (kept) | live check still wanted: dispatch didle-release with the Mac job skipped (dry run): success = the sign and draft jobs still run after b |  |
| TASK-74305 | relreviewer | Verify | Done | docs or research only; nothing to run |  |
| TASK-74306 | rel017main | Verify | Done | docs or research only; nothing to run |  |
| TASK-74307 | soakmerc | Verify | Done | tooling or shell change proven by its own offline test; no game involved |  |
| TASK-74308 | flakeclear | Verify | Done | test-only flake or race fix; its red-before/green-after test (named in result) is the proof, no game involved |  |
| TASK-74313 | nightharden | Verify | Done | tooling or shell change proven by its own offline test; no game involved |  |
| TASK-74314 | apifields | Verify | Done | offline contract tests on main (go test ./internal/watch) |  |
| TASK-74315 | uiports | Verify | Done | Flutter widget/golden tests on the lab Mac against fixture or fake data; real-bot UI checks are kept on the open UI rows (74347, 74379, 74380, 74382, 74383, 74385) |  |
| TASK-74316 | relmetafix | Verify | Done | tooling or shell change proven by its own offline test; no game involved |  |
| TASK-74326 | rel018main | Verify | Done | docs or research only; nothing to run |  |
| TASK-74328 | brgate | Verify | Done (obsolete) | superseded: boss.brCasterLevel and boss.brManaPotions defaults are back at 6 and 0 in internal/task/gate.go; the Sorceress Blood Raven gate is now a class row (commits a2dc888efa sleconkit, 04c8ac067d sleckit) |  |
| TASK-74333 | act2nav | Verify | Done | offline plan-row tests over the committed corpus sample with four mutations failing them |  |
| TASK-74334 | splitpromote | Verify | Verify (kept) | live check still wanted: d2splits promote the act2_entry snapshots for both classes from a run stopped by D2SCEN_STOP_AFTER_SPLIT; succ |  |
| TASK-74337 | act2sorckit | Verify | Done | lab drill with a CHEATED setup and writes after start 0: mechanics evidence only, never progress evidence; the acceptance criteria are met as written |  |
| TASK-74338 | tyraeldoor | Verify | Done | decomp/upstream doc with the oracle or emulator run recorded in result; the PR outcome is tracked on the upstream card, not here |  |
| TASK-74347 | flactions | Verify | Verify (kept) | live check still wanted: on the lab Mac against a real running bot (labrun, ui/tools/realbot2.sh pattern): press a quest verb, Pause/Re |  |
| TASK-74348 | act2tests | Verify | Done | lab drill with a CHEATED setup and writes after start 0: mechanics evidence only, never progress evidence; the acceptance criteria are met as written |  |
| TASK-74351 | land019claim | Verify | Done | bot fix proven by a runtime red-before/green-after test; no play-behaviour claim made |  |
| TASK-74352 | land019lean | Verify | Done | dev-tool or test-data change proven offline (golden/knob/band tests on main) |  |
| TASK-74353 | land019gold5 | Verify | Done | dev-tool or test-data change proven offline (golden/knob/band tests on main) |  |
| TASK-74354 | land019knobs | Verify | Done | dev-tool or test-data change proven offline (golden/knob/band tests on main) |  |
| TASK-74355 | land019zero | Verify | Done | dev-tool or test-data change proven offline (golden/knob/band tests on main) |  |
| TASK-74356 | tidy019 | Verify | Verify (kept) | live check still wanted: earned run with loot.rulesEngineLate 1 (the default): success = tidy chore stash and drop decisions come from  |  |
| TASK-74358 | act2sailgate | Verify | Done | bot fix proven by a runtime red-before/green-after test; no play-behaviour claim made |  |
| TASK-74359 | tyrbot | Verify | Done | lab drill with a CHEATED setup and writes after start 0: mechanics evidence only, never progress evidence; the acceptance criteria are met as written |  |
| TASK-74362 | act2fix3 | Verify | Done | lab drill with a CHEATED setup and writes after start 0: mechanics evidence only, never progress evidence; the acceptance criteria are met as written |  |
| TASK-74365 | land019p7fix | Verify | Done | bot fix proven by a runtime red-before/green-after test; no play-behaviour claim made |  |
| TASK-74369 | uitrip | Verify | Done | Flutter widget/golden tests on the lab Mac against fixture or fake data; real-bot UI checks are kept on the open UI rows (74347, 74379, 74380, 74382, 74383, 74385) |  |
| TASK-74375 | casterband | Verify | Verify (kept) | live check still wanted: next earned night run: success = farm band pick log line with id caster_*_late (Tamoe 14-15, Pit 1 16-17, Pit  |  |
| TASK-74377 | uislice | Verify | Done | Flutter widget/golden tests on the lab Mac against fixture or fake data; real-bot UI checks are kept on the open UI rows (74347, 74379, 74380, 74382, 74383, 74385) |  |
| TASK-74378 | uiart | Verify | Done | Flutter widget/golden tests on the lab Mac against fixture or fake data; real-bot UI checks are kept on the open UI rows (74347, 74379, 74380, 74382, 74383, 74385) |  |
| TASK-74379 | livegame | Verify | Verify (kept) | live check still wanted: run the d.idle app against a real bot with -watch-video: success = live view shows frames at about 25 fps, sta |  |
| TASK-74380 | uirc | Verify | Verify (kept) | live check still wanted: on the lab Mac run ui/tools/mac.sh dmg (console unlocked): success = DMG builds and the app opens; the app and |  |
| TASK-74381 | uihero | Verify | Done | Flutter widget/golden tests on the lab Mac against fixture or fake data; real-bot UI checks are kept on the open UI rows (74347, 74379, 74380, 74382, 74383, 74385) |  |
| TASK-74382 | uiact | Verify | Verify (kept) | live check still wanted: against a real bot (ui/tools/realbot2.sh pattern) place, charter and cancel an order and flip an automation sw |  |
| TASK-74383 | uigo | Verify | Verify (kept) | live check still wanted: start the d.idle launcher with a real bundle: success = ui-token file written 0600, bin/didle-ui starts with D |  |
| TASK-74385 | uiwire3 | Verify | Verify (kept) | live check still wanted: against a real bot: Vault Sell (quote, confirm), Equip, Identify, merc Claim and Revive from the UI; success = |  |
| TASK-74386 | uigo2 | Verify | Done | offline contract tests on main (go test ./internal/watch) |  |
| TASK-74387 | act2town | Verify | Done | lab drill with a CHEATED setup and writes after start 0: mechanics evidence only, never progress evidence; the acceptance criteria are met as written |  |
| TASK-74388 | uireal2 | Verify | Done | real-bot check on a lab instance, /stream 25.01 fps and pause/resume measured; record docs/probes/ui-real-bot-2026-12-13.md |  |
| TASK-74389 | act2duriel | Verify | Done | lab drill with a CHEATED setup and writes after start 0: mechanics evidence only, never progress evidence; the acceptance criteria are met as written |  |
| TASK-74390 | act2summoner | Verify | Done | lab drill with a CHEATED setup and writes after start 0: mechanics evidence only, never progress evidence; the acceptance criteria are met as written |  |

Notes: TASK-74302 relabelled lane-ops to lane-ship (owns the release workflow). TASK-59911 and TASK-74328 closed obsolete. Needs-triage: none.
