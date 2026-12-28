---
id: TASK-76051
title: 'ladderprices: gold column of the buy rows by time to afford (owner pricing)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-28T03:18:00Z'
labels:
  - bot
  - feature
  - lane-bot
milestone: m-22
dependencies: []
priority: medium
ordinal: 69464000
card: "ladderprices"
serves: "player:unlock ladder"
branch: agent/ladderprices
lane: next
verified: U
result: "Gold column of the eight buy rows set to the owner prices (900, 1300, 2200, 3400, 5200, 7800, 10300, 10300); the Ether column stays PLACEHOLDER and the prices_note says which is which; the Buy test now reads the price from the catalog. effcfg --app hash c2b1ba0fd83f before and after: prices are outside the hash, so this is not a CFG move and gates.json is unchanged. Not verified live."
evidence: "go test -count=1 -p 1 ./internal/automation ok (TestShippedGoldPrices); go run ./cmd/effcfg --app hash c2b1ba0fd83f == release/gates.json config_hash"
owns:
  - "data/unlocks/automations.json"
  - "release/gates.json"
  - "docs/automation-unlocks.md"
  - "internal/automation/automation_test.go"
exclusive: []
contracts: []
updated_date: '2026-12-28 04:06'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner pricing, coordinator 2026-12-27: hours to afford 2/3/5/8/12/18/24/24 at about 430 gold per game hour saved. Do after ladderspend (the Buy test reads the price from the catalog) is on main.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 gold prices set: vault tidy 900, route picker 1300, merc swap 2200, auto-cube 3400, rotations 5200, auto-gamble 7800, auto-imbue 10300, auto-runewords 10300; Ether stays PLACEHOLDER and marked
- [x] #2 effcfg --app hash checked before and after (prices are outside the hash: expected unmoved); if it moves, re-pin gates.json and ask lane-lab for the verdict (CFG alone)
<!-- AC:END -->
