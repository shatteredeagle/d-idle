---
id: TASK-1808
title: >-
  vaultverbs: item full answers a #-1 unit on the rebase-20261130 d2d line,
  vault scenarios blocked at seeding
status: Done
assignee:
  - credit-runner
created_date: '2026-12-05T14:39:00Z'
updated_date: '2026-12-05T17:18:00Z'
labels:
  - d2d
  - bug
  - lane-core
dependencies: []
priority: medium
ordinal: 759000
card: "vaultverbs"
no_milestone: "follows vaultstatus"
branch: agent/vaultverbs
lane: later
exclusive: []
contracts: []
result: "Decided: the bot side reads it, the fork is unchanged (nothing to push). d2dctl.ParseVaultLine accepts exactly `#-1` and sets VaultRecord.NoUnit (typed, every field parsed); parseVaultLines (GroundFull, ItemFull, ItemVault, GroundTake) drops NoUnit records because no verb can address them. Tests TestParseVaultLineNoUnit and TestParseVaultLinesSkipsNoUnit; go test -p 1 ./internal/d2dctl ./internal/vaultkeep ./internal/d2dloot green. Verified live on the Mac lab (engine d7e6d7769 of the rebase-20261130 line): the vault scenarios seed and run GREEN on it (vault.tabs-place Paladin 11 was the first, then 12 of 12 rows of place, nowhere, filter-reveal); the raw line was captured from a run without the fix: it is the hero's own starting Short Sword (code ssd, ilvl 1), a loaded item with no unit id (V)."
evidence: "docs/probes/vault-verbs-itemfull-2026-12-05.md Cleanup 2026-12-20: the vault scenario rows that were blocked at seeding on the rebase line now run GREEN on the Mac lab (see TASK-1805, docs/probes/vault-tabs-graduation-runs-2026-12-05.md); ParseVaultLine NoUnit tests in internal/d2dctl."
verify: live
verified: live
owns:
  - "docs/probes/vault-verbs-itemfull-2026-12-05.md"
  - "internal/d2dctl/vault_verbs.go"
  - "internal/d2dctl/vault_verbs_test.go"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: blocks any rerun of the tab scenarios (docs/probes/darklaunch-ready-town-quests-vault-2026-12-03.md section 3).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 decide which side is wrong (fork line or d2dctl.ParseVaultLine) and fix it so the vault scenarios seed on the current image line
<!-- AC:END -->
