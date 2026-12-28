---
id: TASK-76041
title: 'unlocktreeapi: GET /api/automation/tree (branches, nodes, prices, feat progress, edges) and POST buy, additive'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-28T02:23:00Z'
labels:
  - watch
  - feature
  - lane-api
dependencies: []
priority: medium
ordinal: 69463000
branch: agent/apicards1227
result: 'merged, not verified live: GET /api/automation/tree and POST /api/automation/buy built; goldens app-automation-tree and app-automation-buy; docs/watch-api.md also covers /api/playcap and /api/playcap/resume. Wiring of ServeOptions.AutomationPayer in cmd/d2bot is a one-line follow-up.'
evidence: 'go vet ./internal/watch; go test -p 1 ./internal/watch (TestTree*, TestContractShapes*); python3 -I ui/tools/wirecheck.py clean'
card: "unlocktreeapi"
serves: "player:see the unlock ladder as a talent tree and buy a node"
no_milestone: "owner idea 2026-12-27 popup, ADR 0046 item 8"
lane: next
verified: U
owns:
  - "internal/watch/unlocktreeapi.go"
  - "internal/watch/unlocktreeapi_test.go"
  - "internal/watch/serve.go"
  - "docs/watch-api.md"
  - "docs/contracts/watch-api"
  - "internal/watch/testdata/contract"
exclusive: []
contracts: []
updated_date: '2026-12-28 16:21'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner idea 2026-12-27 via coordinator: unlocks as a talent tree in the D2 skill-panel style (ADR 0046 item 8). Shape is taken from the lane-ui card and the lane-bot engine cards (grant/buy kinds, cap steps in data/playcap/playcap.json). Additive only. Needs the gold and Ether Spender engine cards first. Done when goldens are green.

Node shape per lane-bot (docs/automation-unlocks.md "Rows, kinds and the tree", branch agent/ladderkinds): id, title, text (not planned), teaser (planned only), kind grant|buy, branch automation|cap|view, pos {col,row} optional, prereq [ids], prices [{currency gold|ether, amount, scope hero|account}] + prices_note, feat {kind,boss,difficulty} with have/need, plus Status kind/branch/open. Wire work for this card: expose pos, prereq, prices and teaser (read Catalog.Planned, planned nodes are not in Statuses()); cap nodes come from data/playcap/playcap.json (card ladderplaycap). Buy rows stay never-unlocked until card ladderspend (Gate.Bought hook) lands; start after ladderkinds is on main, buy POST after ladderspend.

Buy wire (coordinator 2026-12-27): POST /api/automation/buy {id, currency?} -> {ok, needsConfirm?, why?} calls Gate.Buy(ctx,id,currency,payer,now) (internal/automation, branch agent/ladderspend ad01c76640, merges after ladderkinds #4544): gold buys for that hero, Ether for the account, idempotent by order key, purchases ledger, player-worded refusals. The refusal wording (why) and the Payer adapter hook are to be asked of lane-bot; shape golden and docs/watch-api.md in this card. Buy POST starts only after ladderspend is on main.

No-collision note (lane-bot 2026-12-27): card ladderpartb (TASK-76053, agent/ladderpartb) owns internal/watch/unlock.go, funwire.go and the unlock tests and the /api/unlocks/buy docs and golden; this card does not touch them. Buy handler here calls automation.Gate.Buy(ctx, id, currency, activeBuyPayer.Load(), time.Now()); payer refusals are a typed automation.Refusal (errors.As) with the player text, mapped to 402 (503 with no payer), like /api/unlocks/buy. Start after ladderpartb merges (activeBuyPayer).

UPDATE 2026-12-28: ladderkinds, ladderspend, ladderpayer, ladderpartb, diffstepnodes are on main; nothing blocks the start. Wire asks: docs/ui-unlock-tree.md section 4 (nodes[] with state locked|available|owned|off plus planned/teaser, kind grant|buy|teaser, feat {text,have,need}, price {currency,amount,scope}, canBuy/why, cap branch with minutes per step and current step id, POST /api/automation/buy). Also in this card's docs: /api/playcap (see 76007) and /api/onboarding entries (76042).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 GET /api/automation/tree returns branches (tabs) and nodes {id,title,branch,pos{col,row},state locked|available|owned|off,price{kind gold|ether,amount},feat{n,m,text},requires[]} plus cap steps as nodes; shape golden added; /api/automation and /api/playcap bytes unchanged
- [x] #2 POST /api/automation/buy {id,currency?} -> {ok,needsConfirm?,why?} on the answer listener: token and origin rules, ADR 0029 ledgered path, 409 locked or unaffordable, shape golden, docs/watch-api.md entries
<!-- AC:END -->
