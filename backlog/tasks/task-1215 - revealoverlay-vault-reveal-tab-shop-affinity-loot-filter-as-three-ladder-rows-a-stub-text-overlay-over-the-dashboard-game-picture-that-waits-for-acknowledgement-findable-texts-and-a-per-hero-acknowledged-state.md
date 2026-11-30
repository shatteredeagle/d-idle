---
id: TASK-1215
title: >-
  revealoverlay: vault reveal (tab shop, affinity, loot filter) as three ladder
  rows, a stub-text overlay over the dashboard game picture that waits for
  acknowledgement, findable [?] texts and a per-hero acknowledged state
status: Done
assignee:
  - credit-runner
created_date: '2026-11-29T06:25:00Z'
updated_date: '2026-11-29T07:00:00Z'
labels:
  - watch
  - feature
milestone: m-5
dependencies:
  - TASK-1211
priority: medium
parent_task_id: TASK-1333
ordinal: 571000
card: "revealoverlay"
lane: now
ship: on
result: "The vault reveal is in the unlock ladder: rows vaultshop, vaultaffinity and lootfilter open together on the first drop with nowhere to go (seen vault_nowhere) or the first Andariel kill, which also unlocks /api/lootfilter. The dashboard draws one stub-text card over the game picture (lead per trigger, the three texts, the word-of-mouth sentence, Show me and Later); the bot is never paused and the card never takes focus. Acknowledgement is saved per hero (GET /api/reveals, POST /api/reveals/ack) and the [?] control shows the card again afterwards. Build-neutral (world events, ladder data; tests with Sorceress and Paladin rigs). Headless Chrome picture on the worker host, 800 px: a dark card centred on the striped picture stand-in, title Vault upgrades, the No room lead, three bold-titled bullets, the Andariel sentence in small grey text, Show me and Later bottom right, [?] in the toolbar below; at 360 px the text scrolls inside the card and the buttons stay visible below it. Verified offline only, not live."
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

Why: decision B4 of docs/design/vault-tabs-2026-11-28.md (card 13): the shop, affinity and filter appear together, explained on the dashboard, without stopping the bot. Done when: the rows open on the fake events, the overlay waits for an acknowledgement saved per hero, and the explanation stays findable.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 three ladder rows vaultshop, vaultaffinity, lootfilter open together on seen vault_nowhere or the first Andariel kill (fake events)
- [x] #2 acknowledged state persisted per profile (reload keeps it), POST /api/reveals/ack on the answer listener
- [x] #3 overlay layer on the video panel with stub text and the word-of-mouth sentence, Show me and Later, no pause call, no focus steal
- [x] #4 [?] on the panel reopens the explanation after acknowledgement; the rows stay in the unlocks list
- [x] #5 headless-browser picture of the overlay described in the result
<!-- AC:END -->
