---
id: TASK-1215
title: 'revealoverlay: vault reveal (tab shop, affinity, loot filter) as three ladder rows, a stub-text overlay over the dashboard game picture that waits for acknowledgement, findable [?] texts and a per-hero acknowledged state'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-11-29T06:25:00Z'
labels:
  - watch
  - feature
dependencies: []
priority: medium
ordinal: 571000
card: "revealoverlay"
lane: now
ship: on
evidence: "go test ./internal/unlock ./internal/watch -run 'Reveal|VaultReveal' (rows open on seen vault_nowhere and on the first Andariel kill, ack persisted per profile, no pause call); on the canary, once loot.vaultTabs emits vault_nowhere, the bot log shows the Chronicle line 'Unlocked: Vault shop.' and GET /api/reveals lists overlay 'vault'"
owns:
  - "internal/watch/web/panels/video/"
  - "data/unlocks/ladder.json"
  - "internal/unlock/"
  - "internal/watch/revealapi.go"
  - "internal/watch/revealapi_test.go"
  - "internal/watch/funwire.go"
  - "docs/unlock-reveal.md"
  - "internal/watch/unlock_test.go"
  - "internal/pact/ladder_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 three ladder rows vaultshop, vaultaffinity, lootfilter open together on seen vault_nowhere or the first Andariel kill (fake events)
- [ ] #2 acknowledged state persisted per profile (reload keeps it), POST /api/reveals/ack on the answer listener
- [ ] #3 overlay layer on the video panel with stub text and the word-of-mouth sentence, Show me and Later, no pause call, no focus steal
- [ ] #4 [?] on the panel reopens the explanation after acknowledgement; the rows stay in the unlocks list
- [ ] #5 headless-browser picture of the overlay described in the result
<!-- AC:END -->
