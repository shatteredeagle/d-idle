---
id: TASK-75472
title: 'notifyapi: notify event toggles API and glance vaultFull (api half)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-22T23:35:00Z'
updated_date: '2026-12-23T02:53:00Z'
labels:
  - bot
  - feature
  - lane-api
milestone: m-19
dependencies: []
priority: medium
ordinal: 69255000
card: "notifyapi"
branch: agent/notifyapi
partial: true
partial_reason: "card only, work not started; stays open after the board batch merges"
result: 'api half done, merged not verified live: GET/POST /api/notify (NotifyDesk interface, 503 off when unbound) and additive glance vaultFull. The didle.json writer, the vault-full notice kind (default ON) and the launcher trigger are card notifyship.'
evidence: 'go test -p 1 ./internal/watch (TestNotifyDefaultsReadWriteAndGates, TestGlanceVaultFull, TestContractShapesAppNotify, TestRouteTable)'
lane: next
verified: U
owns:
  - "internal/watch/notifyapi.go"
  - "internal/watch/notifyapi_test.go"
  - "internal/watch/funwire.go"
  - "internal/watch/glance.go"
  - "internal/watch/vaultapi.go"
  - "internal/watch/testdata/"
  - "docs/watch-api.md"
  - "docs/contracts/watch-api/"
exclusive: []
contracts:
  - "docs/contracts/watch-api/vq.md"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: owner decision 2026-12-22 (card notifydefaults): hero-died, needs-attention and vault-full notifications are all on by default; the vault-full event is listed but not wired today. Additive only. Done when: toggles served and persisted, vault-full fires, defaults documented.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 GET/POST /api/notify read and write the three toggles (hero-died, needs-attention, vault-full) through a NotifyDesk interface (persistence hook; the writer is card notifyship); documented in docs/watch-api.md
- [x] #2 Glance carries additive vaultFull from the vault capacity meter's full level (no second threshold), wired from Fun.Vault
- [x] #3 Defaults ALL ON documented (owner 2026-12-22); tests cover read, write, unknown kind, defaults and vaultFull true/false on two builds; shape golden app-notify.shape and routes.tsv added; no existing field changes
<!-- AC:END -->
