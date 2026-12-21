---
id: TASK-75125
title: >-
  dxwirepin4: golden wire text for vault, gold, direct equip, respec and cube
  make
status: Done
assignee:
  - credit-runner
created_date: '2026-12-19T18:09:00Z'
updated_date: '2026-12-20T04:20:00Z'
labels:
  - bot
  - chore
  - lane-core
milestone: m-8
dependencies:
  - TASK-75119
priority: medium
ordinal: 69052000
card: "dxwirepin4"
branch: agent/dxwirepins
lane: next
verified: offline
result: "Closed 2026-12-20 (cleanup TASK-75229): golden wire text for the vault, gold, direct equip, respec and cube make family is on main with its replay test; the blocks tagged U or S are to be replaced against a real binary by card dxwirelive (TASK-75127), so this card needs no live check of its own. Original result: merged, not verified live: vault.txt holds 60 blocks (2 V: the recorded respec reply and the fork cube-make test output; 46 S from the d2dctl tests and fork docs; 12 U: the direct equip verbs are a spec the fork had not built, the direct lockstep refusal text, cube random row, decode refusal); families 13, 14, 15 and 18 are pinned by request text and parsed reply; the refusals under --lockstep for paygold, creditgold and equipdirect are blocks (pay and credit S, direct U); VaultFake, PayFake, RespecFake, RespecGoldFake and DirectFake are checked against the golden replies (same results, same refusal sentinels; the codec-version and older-fork refusals exist only on the client side); no block is hash-recorded, dxwirelive replaces the S and U ones; no production file changed"
evidence: "go test -p 1 -count=1 -run TestWireVault ./internal/d2dctl; GOOS=windows go vet ./internal/d2dctl; tools/preflight-local.sh; cleanup 2026-12-20: internal/d2dctl wire tests and testdata/wire files on origin/main; follow-up TASK-75127; merge 0c19d46481 (agent/dxwirepins)"
owns:
  - "internal/d2dctl/wire_vault_test.go"
  - "internal/d2dctl/testdata/wire/vault.txt"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Plan item 7, NOW, 3 h, Sonnet. Full text: docs/research/devctl-exit-cards-2026-12-19.md (position in docs/research/devctl-exit-plan-2026-12-19.md section 5.1). Records tagged V, S or U.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 request text and reply blocks for families 13, 14, 15 and 18, including the refusals under --lockstep for pay and direct equip (text from existing tests or the fork record, tagged)
- [x] #2 internal/d2dctl/vault_fake.go answers every block's request with a reply the same parser accepts (test)
- [x] #3 no production file changes
<!-- AC:END -->
