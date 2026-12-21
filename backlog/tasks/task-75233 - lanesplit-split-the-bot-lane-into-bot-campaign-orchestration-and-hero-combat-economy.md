---
id: TASK-75233
title: >-
  lanesplit: split the bot lane into bot (campaign, orchestration) and hero
  (combat, economy)
status: Done
assignee:
  - credit-runner
created_date: '2026-12-20T23:39:00Z'
updated_date: '2026-12-21T08:04:00Z'
labels:
  - docs
  - chore
  - lane-ops
dependencies: []
priority: high
ordinal: 69104000
card: "lanesplit"
no_milestone: "owner decision 2026-12-20, lane layout change (ADR 0045)"
branch: agent/lanesplit
lane: next
verified: U
allow-adr: true
owns:
  - "AGENTS.md"
  - "backlog/tasks/"
  - "tools/lanes/"
  - "lanes/"
  - "docs/adr/"
  - "docs/decisions.md"
  - "docs/research/"
  - "docs/process/"
  - "tools/backlog/check.py"
  - "tools/backlog/test_check.py"
  - "docs/backlog-howto.md"
  - "backlog/config.yml"
  - "tools/areas/"
  - "tools/ci/test_areascheck.sh"
  - "docs/ci.md"
result: "New session lane hero (label lane-hero) split from bot: 32 internal prefixes (37 packages, 918 files) plus 9 knob files, 7 data trees, tools/capgen and 6 contract/digest docs move to hero; bot keeps 2,046 files incl. goal.go and cmd/d2bot; data/ffmpeg to ship. 30-day merges: 518 bot only, 133 hero only, 209 both. Areas follow (hero/vault, hero/combat, hero/town, bot/survival). ADR 0045 accepted, one decisions.md line. relabel_cards.py --write run on origin/main fc834256a: 77 open lane-bot cards relabelled to lane-hero, 139 stay, 84 mixed, 29 other; hygiene lane_mismatch 86 before, 11 after (baseline 21). AGENTS.md Lanes text updated (hero lane named). Docs and tooling only, nothing to verify live. Build-specific: none."
evidence: "python3 -I tools/lanes/check.py; python3 -I tools/lanes/test_check.py; python3 -I tools/lanes/test_relabel_cards.py --write; python3 -I tools/backlog/hygiene.py --check; python3 -I tools/backlog/test_check.py; go test -count=1 ./tools/areas; tools/ci/test_areascheck.sh; python3 -I tools/lanes/relabel_cards.py; python3 -I docs/research/lane-drafts/botsplit.py --until origin/main; go run ./cmd/leakcheck -mode fail -base origin/main; tools/preflight-local.sh"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner decision 2026-12-20: start the lane-bot split. The bot lane owns all of internal/ and data/ and is the bottleneck (590 lane-bot cards, goal.go hot file). Done when the new lane exists in the manifest, its role file and ADR are on main, and the relabel script is ready for the coordinator.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Data-driven path map of the split (import graph and 30-day co-change), lane name chosen, straddlers and tie-break rules named
- [x] #2 tools/lanes/lanes.tsv, check.py and tests, tools/backlog/check.py and backlog/config.yml know the new lane; check.py passes on the whole tree
- [x] #3 lanes/hero/CLAUDE.md written, lanes/bot/CLAUDE.md reduced; AGENTS.md Lanes replacement text in the report
- [x] #4 ADR 0045 (accepted, amends 0044) and one decisions.md index line
- [x] #5 tools/lanes/relabel_cards.py (dry-run default, --write) with tests; dry-run counts in the report, not run with --write
- [x] #6 leakcheck and tools/preflight-local.sh clean
<!-- AC:END -->
