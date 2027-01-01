---
status: accepted
date: 2026-12-05
decision-makers: user
---
# 0034: d.idle drops the live player questions

> status: accepted; hardcore parity amended 2026-12-07 by [ADR 0035](0035-one-system-mode-keyed-variables.md) (owner): the item 1 sentence "Softcore and hardcore differ only in what follows a death" and the "What was built" bullet on decision data now mean one system with no hardcore code path or decision rows, while per-mode values of existing variables (chicken, retreat, potion lines) are allowed as mode-keyed data rows.

Source: owner, 2026-12-05, after the Fable review [player-questions-review-2026-12-05](../design/player-questions-review-2026-12-05.md) (card questionsreview, TASK-2340; section 6 of the review proposed the text of item 1). Evidence record: [questions-evidence-2026-12-05](../probes/questions-evidence-2026-12-05.md). Amends [ADR 0016](0016-automation-ladder.md) and [ADR 0020](0020-proving-ground-and-stat-skill-agency.md); neither is rewritten, the lines below are the ones this record replaces.

## Decision
1. d.idle plays for the player. The player picks a plan and an objective from vetted lists, sets a small number of earned dials, dresses the hero, and reads what the hero decided and why. The hero asks nothing while it plays and never waits on a tactical or chore decision. Automation is still the progression: it is earned through unlocks, not taught through answers. Every choice offered to a player has a proof row. Softcore and hardcore differ only in what follows a death.
2. Fights and chores never wait. At the end of an objective (an act done, a difficulty hop, a retire) the hero farms safely and asks on the return screen, with a default that applies meanwhile. This overrides the 2026-11-29 rule that a stall at a player choice is fine, for objective ends only.
3. Picking a vetted plan turns Auto-spend on for stat and skill points; spending by hand is the opt-in. This replaces the "the player spends every point" line of ADR 0020 for plan players (ADR 0032's respec and the Vault pages are unchanged).
4. "Learned from answers" (ADR 0016 items 1 in part, 10, 12, 13, 16, 18, 19, 21 to 23: fading thoughts, streaks, learned rules, confirm, the rules list) is withdrawn as the product hook. The code goes in steps: first the switch below, later the removal (cards 2345 to 2351, not this record; status 2027-01-01 from the audit, U: 2345 and 2347 To Do, 2346 and 2348 to 2351 Deferred, 2344 done). Existing learned rules stay in the log; the log is the undo.
5. The policy sheet at launch is six rows of at most three options plus one risk dial. No two rows set the same knob or decision point (data test `internal/decide/policy_isolation_test.go`); an option ships only with a proof row.
6. The equip sheet loses its better or worse line. The "Worth making" advisor stays only as an earned late unlock. The rule "no game-knowledge giveaways" stands.
7. Decided now on the evidence at hand (no answer in any record changed behaviour; no human session was run). The switch stays reversible.

## What was built with this record (wave 1)
- `ladder.cards` (default 0): with 0 no card opens at any decision point, the policy sheet row answers where one covers the point, else the default (the call site's legacy answer at a wired point); learned rules are not read while it is 0; every firing is still recorded. Setting it to 1 restores today's behaviour. A scripted `--ladder-profile` and the T0 drill set it to 1 (they exist to answer cards).
- Softcore and hardcore decide the same in the decision data: no hardcore risk rows, no hardcore default, the `hc` field is a constant in the key. The two bot branches left (no corpse run, no gold sweep) are consequences of death.
- Proof: unit tests on two classes, and the arena smoke cell with 8 fresh seeds per arm registered before the run (`data/seeds/heldout.d/cardsoff.json`, result in the card).

## Consequences
The first ten minutes of a stranger's session carry no cards; the return screen, the decision log and d2why carry the trust. Zone proposals (the hero proposes the next zone and waits, F3) still exist and are the next thing to align with item 2. The glossary terms "thought", "fade" and "teach" become historical once the code is removed; "dial", "vetted plan" and "proof row" need entries (not written here: the glossary is the owner's).
