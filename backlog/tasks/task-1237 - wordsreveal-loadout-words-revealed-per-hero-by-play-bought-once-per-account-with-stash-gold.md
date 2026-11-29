---
id: TASK-1237
title: >-
  wordsreveal: loadout words revealed per hero by play, bought once per account
  with stash gold
status: Done
assignee:
  - credit-runner
created_date: '2026-11-29T13:14:00Z'
updated_date: '2026-11-29T14:08:00Z'
labels:
  - bot
  - feature
milestone: m-6
dependencies:
  - TASK-1236
priority: medium
ordinal: 584000
card: "wordsreveal"
lane: next
ship: on
evidence: "log lines 'loadout words: <hero> revealed the word <id>' and 'loadout words: order lw-<key> done'; go test ./internal/loadoutwords ./internal/watch -run 'Words'"
result: "Built, verified offline with fakes, not live (behaviour-neutral: words change no play). Seven ladder rows word.<id> (new group words) with one reveal overlay each (lead per trigger, one-sentence how, show /watch/loadout?words=1, no teaser): tough on the first champion or named monster, groups on the Den of Evil cleared, hurt on the first near death survived, opening on Blood Raven killed (U: sisters_burial stage 2 read as cleared), mana at level 6, close and far at level 12. internal/loadoutwords: per-hero reveal file unlocks-<profile>~words~<hero>.json, account ledger loadout-words-<profile>.json (the vault shop's order journal: queued, paid, done; owned in the same write that ends the order), the first word free at its reveal, ADR 0029 rails (reserve first, stash only, measured refused, idempotent key lw-<key>, reason 'player loadout word order'), typed refusals broke, reserve, locked, unknown, owned, key, price, measured, noshop, busy, pending. GET/POST /api/loadout/words; the loadout PUT refuses word_locked; cmd/d2bot binds it to the ladder and pays through the vault shop's stash path. Proof: go test ./internal/loadoutwords (reveal per hero, purchase per account across two heroes, crash after each of three steps, reserve, first word free), ./internal/watch -run LoadoutWords, ./cmd/d2bot -run LoadoutWordsWired. Build-specific: nothing. Doc docs/loadout-words.md."
owns:
  - "internal/loadoutwords/"
  - "data/unlocks/ladder.json"
  - "internal/unlock/ladder.go"
  - "internal/watch/loadoutapi.go"
  - "internal/watch/loadoutwordsapi.go"
  - "internal/watch/loadoutwordsapi_test.go"
  - "internal/watch/unlock.go"
  - "cmd/d2bot/loadoutwordswire.go"
  - "cmd/d2bot/loadoutwordswire_test.go"
  - "cmd/d2bot/loadoutwire.go"
  - "cmd/d2bot/ladder.go"
  - "docs/loadout-words.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Card 2 of 3 of the loadout words (O3, design section 6 and amendment Q1 to Q3; ADR 0029 amended 2026-11-28). Behaviour-neutral: the executor reads no word. Done when the reveal and the purchase work offline with fakes and the API answers.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 ladder rows word.<id> (group words) with one overlay each: lead per trigger and a one-sentence how; no teaser (no hint)
- [x] #2 per-hero reveal file and an account ledger with the shop's crash-safe order journal; first word free at its reveal; ADR 0029 rails: reserve first, stash only, measured refused, idempotent key
- [x] #3 typed refusals broke, reserve, locked, unknown, owned (and key, price, measured, noshop, busy, pending)
- [x] #4 GET /api/loadout/words (viewer) and POST /api/loadout/words (answer listener gates); the loadout PUT refuses a word the hero may not use (word_locked)
- [x] #5 tests: reveal per hero, purchase per account across two heroes, crash after each step, reserve protection, first word free
<!-- AC:END -->
