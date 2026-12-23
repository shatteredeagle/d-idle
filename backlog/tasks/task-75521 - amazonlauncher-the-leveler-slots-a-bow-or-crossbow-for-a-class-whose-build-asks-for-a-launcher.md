---
id: TASK-75521
title: >-
  amazonlauncher: the leveler slots a bow or crossbow for a class whose build
  asks for a launcher
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-23T07:39:00Z'
updated_date: '2026-12-23T12:02:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
dependencies: []
priority: medium
ordinal: 69286000
card: "amazonlauncher"
no_milestone: "from docs/probes/amazoncast-cause-2026-12-23.md ranked fix 1 (agent/amazoncastbug 80cecfcdb0)"
branch: agent/amazonlauncher
lane: next
verify: live
verified: U
result: "merged, not verified live. ONE-TIME CROSS-LANE EXCEPTION (coordinator 2026-12-23): this card also edits internal/gear/gear.go (buildNames: the four sololeveling_amazon_* names) and internal/combat/bandratchet_test.go (SL walk skips tables with main_attack, counts 6 classes, knownGaps for Throw and Lightning Bolt, stale slKnownGaps removed); TASK-75523 amazonbuildnames is covered by it. All tests green: gear, combat, leveler, plandata, cmd/d2bot. The 'RED until hero companions' note below is obsolete; the remaining hero items (loot g-poor-gear, town rebuy trigger, profile bands for Power Strike/Charged Strike/Lightning Bolt at clvl 12) stay open. Leveler: a build whose table declares ammo path \"bow\" (data, build.go) now gets a slot for bows and crossbows (score.go slotsFor, wired in Leveler.cand via wantsLauncher in equip.go) and a launcher scores +1000 (wLauncher) above any melee weapon; every other class and build is unchanged, exported Candidate (town, vault) keeps the old rule. Data: the four sololeveling Amazon tables got an \"ammo\" key (start and witchyzon bow, javazon and leveling javelin) and a main_attack (start: Throw, Fire Arrow 3-11, Exploding Arrow 12+; witchyzon: Throw, Magic Arrow 2-5, Multiple Shot 6+; javazon: Throw, Jab 6-11, Lightning Bolt 12+; leveling: Throw, Poison Javelin 6-11, Lightning Bolt 12+; Power Strike and Charged Strike are in no combat band so they are not used). Effective config hash f107771bd2a4 -> cadf6c6dd84d on the old base, 79637f16d90f after merging main (gates.json still the old value) (release/gates.json not edited: coordinator, alone after drustartband-hero). RED until hero companions land (the plandata commit): gear buildNames lacks the four names (TestBuildNamesMatchPlandata fails) and combat TestBandRatchetSL says drop the four files from its walk. Hero-lane halves as text: (1) internal/gear/gear.go buildNames: add sololeveling_amazon_start, _witchyzon, _javazon, _leveling; (2) internal/lootrules/starter.json:43 g-poor-gear must keep a bow or crossbow for a build with ammo bow; (3) town rebuy trigger when the worn weapon makes the build skills unusable (Fighter.WeaponProblem / gearFilter empty), not only an empty weapon slot; (4) combat TestBandRatchetSL: skip files with main_attack; (5) combat profile bands amazon/javelin and lightningfury lack Power Strike and Charged Strike. Launcher gap other classes: none found, no class table asks for a bow today (only Amazon tables carry ammo or weapon kinds bow/jave); javelin builds (javazon, leveling, amazon_javelin_normal30) and the Assassin claws, Barbarian, Paladin, Sorceress, Necromancer weapons are not missile weapons; javelins and thrown stacks keep the old rule and are not given a slot by this card (not a launcher)."
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "an earned Amazon rerun logs Magic Arrow or Exploding Arrow hits and the equipment lines show a bow or crossbow in the main hand"
started: 2026-12-23
owns:
  - "internal/leveler/score.go"
  - "internal/leveler/amazonlauncher_test.go"
  - "internal/leveler/equip.go"
  - "internal/gear/gear.go"
  - "internal/combat/bandratchet_test.go"
  - "internal/plandata/build-sololeveling_amazon_start.json"
  - "release/gates.json"
  - "internal/plandata/build-sololeveling_amazon_witchyzon.json"
  - "internal/plandata/build-sololeveling_amazon_javazon.json"
  - "internal/plandata/build-sololeveling_amazon_leveling.json"
evidence: "go test -p 1 internal/leveler, internal/plandata, internal/buildlint, internal/buildfile ok; cmd/d2bot main-attack tests ok; internal/gear TestBuildNamesMatchPlandata and combat TestBandRatchetSL red until the hero companions; go run ./cmd/effcfg --app --check: cadf6c6dd84d"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Cause V in the study: the Amazon never wielded a bow so gearFilter (internal/combat/gearcheck.go:80) dropped every bow skill and she cast plain Attack (155400 hits in run R). Both runs swapped the starting Javelin for melee weapons because slotsFor gives launchers no slot. Bot-lane half only (internal/leveler is bot). Owner decision: SoloLeveling emulation for every class; the Amazon default is now sololeveling_amazon_start.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 slotsFor (internal/leveler/score.go:115-117) gives a launcher a slot for a class/build whose data asks for one (data: the build's main_attack skills or the class profile, no class check in Go); other classes unchanged; test on two classes (Amazon and Sorceress or Paladin)
- [x] #2 effcfg --app --check reported; the hero-lane halves (gear.go buildNames, loot g-poor-gear row, town rebuy trigger) are listed in the card result as text for the hero brief, not edited here
- [ ] #3 Live check: an earned Amazon rerun logs Magic Arrow or Exploding Arrow hits and the equipment lines show a bow or crossbow in the main hand (live check)
<!-- AC:END -->
