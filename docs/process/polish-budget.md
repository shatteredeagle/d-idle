# Polish budget: how much pilot polish may run at once

> status: PROPOSAL, numbers are placeholders, the owner sets them after the grill

Consumer: the owner's grill session, and cards serveskey (TASK-76000, the `serves:` key) and driftrep (TASK-76001, the drift alert). Tags: V = verified in a repo file, S = source is the owner/coordinator relay of 2026-12-27, U = unverified, D = a decision already on record. Every number below is a placeholder: OWNER SETS AFTER THE GRILL.

## 1. The problem

"Pilot polish" here means work in the bot, hero, lab and decomp lanes that serves the bot or its evidence rather than a player-facing outcome.
- The ADR 0036 audit found 51% of merged work is bot/lab evidence and 11% is player-facing (S). Of 200 open NOW/NEXT cards, 147 serve the bot and 9 serve the player (S).
- ADR 0036 (V, `docs/adr/0036-idle-vs-play-balance.md`) already says the product is the player's experience of the hero; the soaks that drove most evidence work measured a hero nobody plays (V, same ADR, Context).
- Nothing today caps how many lanes or workers run this kind of work, and nothing asks a bot card which player outcome it serves (U: no `serves:` key exists yet; TASK-76000 adds it).

## 2. Options: how many lanes and workers may run pilot polish at once

Counted in concurrent running workers across the bot, hero, lab and decomp lanes. Player-facing work (ui, api, a card with a player outcome) is never counted. Decomp keeps its own budget (D, owner 2026-12-14: its own lane and agents outside the coordinator's queue), so the options differ on whether it counts.

| Option | Cap on concurrent polish workers | Cost |
|---|---|---|
| A: soft ratio | No fixed cap. Polish workers may be at most N percent of running workers (placeholder N = 50). | Cheap to run. Tracks the audit directly. A ratio is easy to game by launching more player-facing filler, and it needs a running count (U). |
| B: fixed cap (recommended) | At most K polish workers at once across bot, hero and lab (placeholder K = 3); decomp is outside it. Freed slots go to player-facing cards first. | Simple to read on the status board and to enforce at launch time. Can idle capacity when no player-facing card is ready; the rule then allows filling a slot with a card that carries a `serves:` outcome, not with more polish. |
| C: lane rotation | One polish lane at a time per day (bot, then hero, then lab). | Strongest reduction. Slows evidence work that gates a release and starves the lab lane, whose job is running the heavy jobs (V, `lanes/lab/CLAUDE.md`). |

Recommendation: B, K placeholder 3, reviewed after two weeks against the audit ratio (a re-run of the 51/11 count). Reason: it is the easiest to see on the board and to apply when the coordinator launches a worker; A needs a metric nobody computes today, C costs the evidence the release gates need. OWNER SETS AFTER THE GRILL: K, whether decomp counts, the review date.

## 3. The `serves:` rule

- Every card in the bot, hero and lab lanes names the player-facing outcome it serves in the `serves:` key (TASK-76000): one line in the owner's words, such as "the hero survives the first boss without a death spiral" (U: key syntax and its check belong to that card).
- Exempt (no `serves:` needed, `serves: exempt:<reason>` instead): upstream PRs; infra and tooling (ops lane); evidence a release gate or a named contract number explicitly requires (the card cites the gate); security and leak fixes; a red-main fix.
- A bot card without an outcome and without an exemption is not launched. The coordinator sends it back to its author to name the outcome or mark it exempt with the reason; a card that cannot name one goes to the end of the queue and counts as polish against the cap in section 2. Existing open cards are not rewritten in bulk: the key is required when a card is next touched or launched (placeholder, OWNER SETS AFTER THE GRILL).
- The outcome is a claim, not proof. The card result still says verified live or not (V, AGENTS.md "Earned evidence").

## 4. Drift alert triggers a review, not a block

Card driftrep (TASK-76001) adds an alert, with limits in `tools/backlog/drift-thresholds.json` (U: not yet in this tree). Proposed behaviour:
- When the polish share of open or merged work passes the file's threshold (placeholder: polish above 60 percent of the last 7 days of merged cards, OWNER SETS AFTER THE GRILL), the drift report prints a line and the coordinator's next STATUS read shows it. Nothing is blocked automatically: no launch is refused and no merge fails because of the alert.
- The alert asks the coordinator to run a short review: list the polish cards in flight, check each has a `serves:` or an exemption, and tell the owner which ones to pause. The owner or coordinator decides; a pause is a card status change, not a script action.
- Reason: the thresholds are rough counts of card labels (U), and a hard block on a miscount would stall a release gate. The report stays read-only, as `tools/backlog/drift.py` is today (V, AGENTS.md "Optional, read-only").

## 5. Open questions for the owner grill

1. Is the audit ratio (51 percent evidence, 11 percent player-facing) a problem to fix, or the expected shape before a release gate? What ratio would you accept?
2. Option A, B or C, and the value of N or K?
3. Does decomp count against the cap, given its own budget (2026-12-14)?
4. Which exemptions are right, and is "evidence a release gate requires" too wide a door?
5. Rewrite the 147 open polish cards' `serves:` now, or only when each is next launched?
