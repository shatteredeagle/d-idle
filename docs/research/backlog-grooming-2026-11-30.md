# Backlog grooming: is the board ranked by priority and by development stage? (2026-11-30)

> status: proposal for the user, 2026-11-30, branch agent/groom (docs only; no card, priority or tool was changed). Nothing here is applied until the user approves.
> Author: Claude (Sonnet 5.5), research agent.
> Tags: **V** read in this tree or counted with a script over `backlog/tasks/` at commit 749d3cb36 (file or command named), **S** a doc's claim not re-checked, **U** my judgment or unverified. Counts are a snapshot of 2026-11-30; they have no owner, so they will drift (`python3 -I tools/backlog/plan.py` is the live view).

## Answer in three lines

- Priority: yes, one derived field (`high`/`medium`/`low`) sorts the NEXT list, then due date, then card number. V (tools/backlog/plan.py `key`).
- Development stage: only half. The card STATUS says where a card is in its life (Proposed to Done), but nothing says "what step is next" (design approved, build, merge, verify live, flip, graduate, delete the knob), and plan.py does not sort by status at all. V.
- The data is also stale: of the 87 cards in NEXT, 26 carry a commit trailer from main (probably merged) and 11 are Dark mirror cards, so 37 (43 percent) are not "work to start next". V (section 2).

## 1. How ranking works today

### 1.1 Priority (V)

- Field `priority: high|medium|low` (docs/backlog-howto.md "Labels and fields": high = blocks a gate or the friends/tester build; medium = planned; low = parked or nice to have).
- `tools/backlog/prio_sync.py` DERIVES it for open cards, first match wins: lane `parked` or status Deferred = low; tier label T0 or T1 = high; T2 or T3 = medium; T4 or T5 = low; lane `now` = high; lane `later` = low; anything else keeps the hand-set value. Dry run unless `--write`.
- `tools/backlog/plan.py` sorts every lane by `(priority, due date, task number)`: `key()` = `(PRIO[prio], due or 9999, tid_num)`. Within a priority the OLDEST card wins. There is no use of milestone, tier, status, dependency fan-out or kind. V.
- A card in lane `next` or `now` with an open dependency is shown as BLOCKED (`plan.py build`); a dependency on a Done or Verify card counts as met. V.

### 1.2 Milestone (V)

- One per initiative (docs/backlog-howto.md "Milestones: one per initiative", user 2026-11-29): 27 files under `backlog/milestones/` (m-0 to m-26). `tools/backlog/milestones.py` summarises each (cards, Done, In Progress, To Do plus Proposed, percent, next three open cards sorted by status then priority then number).
- Milestone is a grouping and a progress view, not a rank: nothing orders m-26 "Skill proof" against m-4 "Find the fun". The fun-first direction (ADR 0017, 2026-11-07) lives in prose (decisions.md "Next two weeks"), not in any field. V.

### 1.3 Direction in the tier ladder and ADR 0017 (V, docs/decisions.md Current truth)

- ADR 0016 (2026-11-05): automation is the progression, tiers T0 Order-taker to T5 Farmer; "tier order T0 to T5 replaces the goals G-A to G-F as the ranking". Ladder work starts at T0.
- ADR 0017 (2026-11-07): for two weeks rank fun-first (m-4); parity is the floor; Gate 2/3/A runs and fidelity slices 3 to 6 pause; the tester container continues at high priority; metacurrency paused; questions queue for the player's return (idle game).
- User direction 2026-11-29 (card text of TASK-1292, S): every skill a build uses is proven in the lab or blocked (m-26).
- Ranking by the tier is wired only through `prio_sync.py` (T0/T1 high, T4/T5 low).

### 1.4 What "stage" information exists (V)

| Source | Values | What it tells you |
|---|---|---|
| `status` | Proposed, To Do, Deferred, In Progress, Queued, Dark, Verify, Done | life of the card: idea, accepted, parked, branch active, in the merge queue, merged behind a knob, merged ON but not live-checked, closed |
| `kind` label | feature, bug, probe, oracle, drill, research, chore, ... | the type of work, not the step |
| `ship: on\|dark` | optional | the rollout path (fast lane, docs/process/fast-lane.md); `on` needs `evidence:`, `dark` needs `knob:` |
| `verify: live` | optional | merge closes it as Verify, not Done |
| `assignee` | live-agent, credit-runner, pro-runner, user | who can do it (live game or not, user decision) |
| `lane` | now, next, later, blocked, waiting-owner, parked | WHEN it is worked (a scheduling bucket, set by the coordinator) |
| `wireframe` | optional | UI cards are wireframe-first (howto "Wireframes", user 2026-11-29) |
| Dark ledger `data/darklaunch/*.json` | dark, trial, enabled, by_design | the knob's rollout state; mirrored by Dark cards |

### 1.5 Gaps

1. No field says what step comes next. The path "design or wireframe approved, build, merge, verify live, dark flip, graduate (default on), delete the knob" is encoded in three places that do not talk: the status column (build to Verify), the dark ledger (flip states), and the free text of cards (`flipwave2`, `bsmdef`, `dark-*`). A "flip" card and a feature card look the same to plan.py. U (judgment from the field list above).
2. plan.py default lane is wrong for Dark and To Do cards: its map only sends In Progress and Queued to `now` and Deferred to `parked`; every other open card without an explicit `lane:` becomes `next`. All 11 Dark mirror cards (status Dark, no lane) therefore sit in NEXT. V (plan.py `load`; `grep` of the 11 `dark-*` cards: status Dark, lane absent).
3. prio_sync's first-match order lets "parked" beat the tier: a T0 card that is Deferred becomes low even though T0 is the direction. TASK-19 `decision-point-store` is T0, Deferred, low, lane parked, and its own `result:` says the store is built offline (default-parity 1168 match / 0 mismatch, only gate 4 open, S: the card's result line). Two high T0 cards (TASK-108 `qdensity`, TASK-115 `qqueue`) wait on it. V (card files).
4. Ordering ignores unblock value: TASK-1292 blocks 19 cards and ties with 12 other `high` cards; plan.py shows it 12 rows below the top only because of its task number. V.
5. Closure drift: cards stay open after their branch merged (section 2.1), because auto-done closes only cards whose `branch:` key is on the merged branch; cards without a `branch:` or merged by a sibling card are missed. S/U (cause not traced).
6. Priority has three values and 25 open cards are `high` (12 percent of 203); `high` carries no order inside itself except age. V.

## 2. Data audit (snapshot 2026-11-30, commit 749d3cb36)

### 2.1 Counts (V, script over backlog/tasks and `plan.py --ref HEAD --json`)

- 1326 cards: Done 959, Verify 164, Proposed 102, Deferred 61, To Do 26, Dark 11, In Progress 2, Queued 1. Open (not Done/Verify) 203.
- Open by priority: medium 95, low 83, high 25. Open by lane: next 95 (explicit), parked 53, later 18, now 8, waiting-owner 3, no lane key 26 (all To Do or Dark: they fall to `next`).
- plan.py view: NOW 8, NEXT 87, WAITING ON OWNER 3, BLOCKED 28, LATER 18, PARKED 59.
- Open cards by tier label: no tier 170, T4 19 (the 16 `epic-*` cards plus the three Deferred m3 cards), T0 8 (all Deferred except TASK-108 and TASK-115), T5 4, T1 1, T2 1. So the tier ladder, the stated ranking order, labels only 33 of 203 open cards. V.
- Assignee on open cards: credit-runner 107, live-agent 87, user 7, pro-runner 2.

### 2.2 NEXT is not "next" (V)

Method: for each open card in lane now/next, look for a line `Change: <card>` or `Card: <card>` in the log of origin/main (the merge trailer) or for its `branch:` merged into main. 33 of the 119 cards in NOW plus NEXT plus To Do match (all by trailer). Of NEXT's 87, 26 match; of NOW's 8, 6 match; of BLOCKED's 28, 1.

- Matches are candidates, not proof: a trailer also appears on a slice of a multi-slice card (for example `sorcstall-rerun`, merged as part of today's `sorcrerun` run; `arbmig` and `townflip` have later stages). The coordinator must confirm each; I did not check results card by card. U.
- Candidates, with the last relevant merge date for those I looked at: TASK-1110 `led1` (2026-11-28, the card-result commit is on main), TASK-1119 `live1` (2026-11-28, L1 to L8), TASK-1131 `fix14` (2026-11-28), TASK-1141 `navdodge` (2026-11-28), TASK-337 `campaign1` (2026-11-11, "card result" commit), TASK-757 `town5` (2026-11-22, card result), TASK-738 `pgtaps` (step 1 only, 2026-11-21: probably partial), TASK-972 `townflip` and TASK-973 `arbmig` (2026-11-26/27, stage commits with docs and "card result": probably done with the flip left to TASK-998). Others: TASK-1034, 1100, 1103, 1104, 1107, 1127, 1135, 1140, 1142, 1143, 1144, 1240, 1249, 1291, 1326, 722, 723, 724, 727, 744, 763, 764, 777, 981. Plan.py lists TASK-1245 as Queued (now, correct) and TASK-1240 as In Progress (matches because today's work merged in slices).
- 11 Dark mirror cards (TASK-1253 to 1276: `dark-bot.arbiterControl`, `dark-combat.missileDodge`, ... `dark-town.plan`) are in NEXT because of the default-lane gap (section 1.5 item 2). They are a flip queue, not build work. V.
- So NEXT really holds about 50 build candidates, not 87. Estimated: 87 minus 26 minus 11 = 50. U (the 26 are candidates).

### 2.3 Priority labels that look wrong against the direction (V unless marked)

| Card | Now | Why it looks off |
|---|---|---|
| TASK-48 `onboardtour` (m-1, onboarding) | medium, next | The coordinator pulled it as low value. It has no `ship`, no dependency, and a sibling bug TASK-1357 `onboardroute` (the tour files are not served) has no milestone. Proposed: low or `later` until a friend asks for it. |
| TASK-19 `decision-point-store` (T0) | low, parked, Deferred | Core of T0 and blocks qdensity and qqueue (both high); built offline (result line). Un-park or close with a live check card. |
| TASK-108, TASK-115 (T0, m-4) | high, BLOCKED | High priority and in the stated fun-first direction, but shown under BLOCKED behind a parked low card: the only "high" cards the direction names are hidden. |
| skp-* cards TASK-1295 to 1313 (m-26, 19 cards) | medium, BLOCKED by TASK-1292 | One blocker with a high priority gates 19 cards; the chain looks like a shared-file serialisation (all own `tools/provingground/scenarios/loadout.json` and `data/capabilities/proven.json`; U, cause not stated on the card). |
| TASK-1314 `skb-unsupported`, TASK-1348 `skb-sorc-lightning-plans` (m-26) | medium | Part of the same user direction as TASK-1292 (high) and not blocked. |
| 16 `epic-*` T4 cards | low, later | Consistent with the ladder (T4/T5 low) and ADR 0017; fine. Only noted because the tier map makes the whole Act and class epic low. |
| 11 `dark-*` and 4 `fam-*` cards | medium, next | Dark mirror and family parent cards sit among build cards. |
| TASK-39 `earlydeath13` (m-0) | high, next | A death at clvl 4 breaks play at the tier being built (decisions.md "A bot defect is fixed now when it breaks play at the tier being built"); right priority, but sorted under cards that are merged. |

### 2.4 Cards with no milestone (V)

Open cards with none: 3 (TASK-1357 `onboardroute`, TASK-1245 `imgroll4`, TASK-1240 `paladinlate`). check.py fails a card numbered 1252 or later with neither `milestone:` nor `no_milestone:`; these three are 1245 and 1240 (older than the cutoff) and 1357 (a bug card on main with neither key, which check.py should reject; not traced). Proposed: m-1 for 1357 (friends build, the tour), m-12 for 1245 (sandboxes), m-26 for 1240 (Skill proof, the card text says so). U.

### 2.5 Blocked chains whose blocker is low or parked (V)

Count of open cards waiting on each open blocker (28 cards in BLOCKED):

| Blocker | Status/priority | Waiting | Verdict |
|---|---|---|---|
| TASK-1292 `skp-sorceress-cold` | Proposed, high | 19 | The blocker is NOT low: it is the real critical path. But it is one card of L size ("Size: L") gating everything in m-26; split or unlink (section 3.3). |
| TASK-92 `fid-lab-rebase` | Deferred, low | 3 | parked fidelity chain, consistent with ADR 0017. |
| TASK-19 `decision-point-store` | Deferred, low | 2 (both high) | priority inversion: high waits on low. |
| TASK-72 `fid-probe-readers` | Deferred, low | 2 | consistent. |
| TASK-1291 `skp-paladin-default` | Proposed, high (trailer found, maybe merged) | 2 | if merged, the 2 hammerdin cards are unblocked and still show BLOCKED. |
| TASK-28 `testerlicence` | Deferred, low | 1 (TASK-29 testerpack, high) | priority inversion: friends build (high per ADR 0017 D3) behind a low parked licence card. |
| TASK-1102, 1105, 1107 | Proposed, medium | 1 each | 1107 is a merged-trailer candidate. |
| TASK-112 `h3verdict` | Proposed, waiting-owner | 1 (TASK-114 designbrief) | the design brief that unpauses Gate A waits on the user's play session. |

Three of the 28 blocked cards are waiting on a card that is Deferred and low while they are high: TASK-108, TASK-115 and TASK-29. V.

## 3. Proposed re-rank (nothing applied)

### 3.1 Principles (U, mine)

Order by three things in this order: (a) direction fit (ADR 0016 T0 first, ADR 0017 fun-first and friends build, the 2026-11-29 skill-proof direction), (b) how much work it unblocks (open dependants, counted with the script), (c) stage readiness (no open dependency, owner can start without a user decision, no live-instance conflict). Cards that are probably merged (section 2.2) are excluded until the coordinator closes or confirms them.

### 3.2 Top 15

| # | Card | Why |
|---|---|---|
| 1 | TASK-1292 `skp-sorceress-cold` (m-26, high) | User direction 2026-11-29; gates 19 cards; ready (no deps, `ship: on`); the chain's head. |
| 2 | TASK-246 `sessions` (m-4, high) | The record format for H4/H1, H3 and 4-hour away runs; the fun-first track has no number without it (ADR 0017 context 2); unblocks TASK-107/112 plays. |
| 3 | TASK-19 `decision-point-store` (T0, Deferred/low) | Un-park (or close on its live check): the store is built offline; unblocks qdensity and qqueue. Needs the user's or coordinator's go. |
| 4 | TASK-115 `qqueue` (T0, m-4, high, blocked by 19) | ADR 0017 D2: questions queue for the return; the first player-visible T0 step. |
| 5 | TASK-108 `qdensity` (T0, m-4, high, blocked by 19) | Question density as data; the knob the H1 session needs to be judged. |
| 6 | TASK-998 `flipwave2` (m-12, high) | Flips `arbiterControl` and `stepExec` on one sandbox with a 24 h watch; graduates dark knobs (the Dark queue of 11 cards). |
| 7 | TASK-983 `bsmdef` (m-16, high, To Do) | `quests.boardSM` default 1 then remove the old paths; a graduation card that deletes code. |
| 8 | TASK-120 `ghcrpublish` (m-1, high, To Do) | Friends build is high by ADR 0017 D3; no open dependency. |
| 9 | TASK-39 `earlydeath13` (m-0, high, pro-runner) | A clvl 4 death breaks early play; small bug fix. |
| 10 | TASK-1314 `skb-unsupported` (m-26) | Blocks skills with no driver; the same direction as 1292; no dependency. |
| 11 | TASK-1348 `skb-sorc-lightning-plans` (m-26) | Default sorceress plans broken for Lightning; the proof matrix needs it before the Lightning proof card. |
| 12 | TASK-984 `agencyp1b` (m-22, To Do) | Planner drives combat choice: the T2/T3 agency step after T0. |
| 13 | TASK-248 `awaydrill` (m-4) | The 4-hour away run and return screen: the idle-game claim (ADR 0017 D2) as a drill. |
| 14 | TASK-426 `cut012` (m-1) | Friends release 0.1.2, ships fixes already merged. |
| 15 | TASK-1357 `onboardroute` (no milestone) | A bug: shipped tour files not served; cheap; give it m-1. TASK-48 stays below it. |

Waiting on the user (not ranked here): TASK-107 `h1baseline`, TASK-112 `h3verdict` (the user plays 1 h; unblocks TASK-114 `designbrief`, which unblocks Gate A work). These are the real top of the fun-first track; the list above only counts what an agent can start.

Needs a go before it counts: rows 3 to 5 depend on re-opening TASK-19; ADR 0017 paused "unwired ladder points" (TASK-35, 37, 38) but not TASK-19 by name, so the reading that 19 is paused is mine (U).

### 3.3 Fix the two structural problems before re-ranking

1. Default lane: in `plan.py` map Dark to a new `flip` view (or `now`/`later`) instead of `next`, so the 11 mirror cards stop padding NEXT. About 5 lines.
2. `prio_sync.py` order: apply the tier before the parked rule for T0 and T1 (or keep a card out of the `parked` lane until it is truly parked). Then TASK-19 is high.
3. skp-* chain: replace `dependencies: [TASK-1292]` on the other 18 cards with a shared lane (`lane: later`) plus a note, or an epic card; keep a dependency only where one card reads the other's result (hammerdin on paladin-default). This frees the 18 for a parallel live slot, subject to one `d2d-lab-binary` slot and the shared `loadout.json`; U (the dependency reason is not on the card).
4. Closure sweep: one pass over the 33 merged-trailer candidates, closing or setting Verify with a `result:` that says what merged.

### 3.4 A small closed "stage" label set

Proposal: one new key `stage:` (front matter, closed set; check.py would validate it; absent means derive from status), set by the coordinator or by the merge step:

| stage | Meaning | Next stage |
|---|---|---|
| `design` | needs a decision, wireframe or brief; owner is the user or a grill session | `build` |
| `build` | accepted, an agent can implement it (statuses To Do, In Progress, Queued) | `merged` |
| `merged` | on main, knob or live check outstanding (status Dark or Verify) | `flip` or `verified` |
| `flip` | ready to turn ON on a sandbox or the canary (dark ledger row met criteria) | `graduate` |
| `graduate` | default on; the knob and old path still in the tree | `closed` |
| `closed` | knob and old path deleted, or no knob; Done | - |

Rules (U):
- Derive it where possible: Proposed/To Do/In Progress/Queued = `build` unless the card has `design: needed` (or `assignee: user`) = `design`; Dark = `merged`; ledger row `enabled` = `flip`; ledger row default 1 and knob still in `data/darklaunch/` = `graduate`.
- plan.py would sort NEXT by `(priority, stage_rank, unblocks, due, id)` with `stage_rank` = build 0, flip 1, graduate 2, merged 3, design 4 (a ready build is shown before a flip only because most flips need a live window; the order is a one-line constant). `unblocks` = number of open cards that list it in `dependencies` (the same graph `plan.py` already walks), descending, so TASK-1292 leads its priority group.
- Show a `STAGE` column in plan.py and `milestones.py` ("next three open cards" gets a stage tag).
- prio_sync would not touch `stage`.

Cost: one key in check.py plus a column and a sort in plan.py (about 40 lines and a test); no migration needed if absent means derive. U.

## 4. What I did not check

- Whether each of the 33 merged-trailer candidates is actually complete; a trailer can be a slice. Needs the coordinator or `drift.py` per card.
- Why the 18 skp-* cards depend on TASK-1292 (design or file serialisation); the card does not say.
- Not read: the full text of ADR 0016 and 0017 beyond decisions.md "Current truth" and the first 30 lines of ADR 0017 (the Decision and Consequences sections); the tier definitions come from decisions.md.
- Did not touch priorities, cards, tools or the live board.
