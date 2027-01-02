# The architecture owner (charter)

> status: proposed charter (card TASK-76350, card `dtcharter`). Source: the systemic decision-tree review of 2027-01-02 (sections 5.3, 5.4, 5.5, falsifier 7 of section 6, question 1 of section 8) and the owner decisions of 2027-01-03. Enforcement (the `arch-ok` and `decision` keys in `tools/ci/ownscheck.py`) is card `dtarchtags`, not this card; until it merges, this page is the rule and the coordinator holds it by hand. The decision-file list is `docs/process/decision-files.md`. Evidence tags: V read in this repo for this card, S from the review, U not verified.

## Why the role exists

Each of the seven decisions (survival, supply trip, merc, gear, what to do next, character building, facts) has several deciders in several lanes, and each symptom card added a condition at the symptom site (S, review section 1.3). The coordinator is measured on merges and throughput, and a lane lead is measured on its own lane's cards. Neither can be the one who says "that condition goes in the owner function, and the old one leaves in the same merge". This page creates that one role.

## Owner decisions encoded here (owner 2027-01-03)

1. One architecture owner with a veto, the veto carried by the card key `arch-ok`. The role's NAME is left to the owner; this page says "the architecture owner".
2. One decision lives in one lane (`docs/process/decision-files.md`).
3. The count of decision parameters becomes a failing gate (card `dtgate`, not this card). While it is not merged, the knob freeze stays: no new knob, override or threshold unless the same change deletes one, and the card result gives the counts before and after.
4. No shadow, no switch between an old and a new path: the owner function and the deletion of the old path merge together; a revert is the rollback.
5. The architecture owner's rulings are relayed by the coordinator as the owner's (the same relay rule as the window changes, AGENTS.private.md "Coordinator relays").

## The role

- One named role, run singly (one session, never fanned out), separate from the coordinator and from every lane lead.
- It owns: the decision pages under `docs/contracts/` (one per decision, when they exist), `tools/ci/decision-budget.json` (when the gate exists), the dead-stock list, the golden tables, the area tags in `tools/lanes/lanes.tsv` (the third column), and `docs/process/decision-files.md`.
- It does not write feature code, does not change a contract line whose `Source:` is an owner decision, and brings to the owner only the open questions of the review (its section 8).

## Authority

1. Veto. A card that changes a file tagged with a decision (`docs/process/decision-files.md`) needs `arch-ok: true` in its card. Only the architecture owner sets that key; a worker or lane lead that writes it itself is a finding. The semantics copy `allow-adr` in `tools/ci/ownscheck.py` (V: the check reads `^allow-adr:\s*true\s*$` from the front matter of the branch's cards and opens the guard for every card of the branch): `arch-ok` is checked the same way, by the same check, for the tagged paths instead of the ADR paths. The key is per card; it is not inherited by a later card.
2. Re-scope. When a decision is not yet consolidated, the role may turn a fix card into "merge these two deciders (owner function plus deletion of the old path)". The card keeps its id and its metric.
3. Deletion cards. The role may file a deletion card in any lane's files. The owning lane's lead assigns it; the lane may not drop it for a feature card.
4. Queue duty. A card waiting on `arch-ok` is this role's queue. It answers inside the lane's working loop (the same cadence as a lane lead's wake-up). A stale queue is reported to the owner, with card ids and ages.
5. Exemptions. Only a line in `docs/decisions.md` that names the card and the counter, written by the owner or the architecture owner (review section 5.2, rule 6). No other source counts, and a card never writes its own exemption.

## Known hole (describe, do not fix here)

Since 2027-01-01 `ownscheck.py` lets any card append lines to `docs/decisions.md` without `allow-adr` (S, review 5.2 rule 6; its header says so). Until the card that closes it lands, an exemption line in `docs/decisions.md` is recognised by people, not by the check: a line whose writer is not the owner or the architecture owner is void, and the coordinator removes it at merge. The fix (recognise exemption lines only inside the guarded block, or exclude them from the append exception) belongs to `dtarchtags`, a card that owns `tools/ci/ownscheck.py`; this card does not touch it.

## What a card in a decision file must show

The rules are in `docs/process/decision-files.md` ("Rules for a card in a decision file"). The architecture owner applies them at `arch-ok` time: one rule inside the owner function or one deleted path; no new emit site, latch, cooldown, threshold site, mode switch or dark knob; a behaviour card names its metric and the command that reads it, and stays Proposed until a group is assigned to read it.

## Stop condition (falsifier 7 of the review)

The role becomes the bottleneck if cards wait on `arch-ok` longer than they wait on the merge queue. Measure: for each card touching a decision file, the time from "ready for arch-ok" to the `arch-ok` key, against the time from `mergeq add` to merge (median over a rolling window; the window and the reading command are set by the card that first reads it, U). If the first exceeds the second, the role is throttling both lanes. The answer is a second reviewer or narrower tags, and the role reports it to the owner instead of continuing. This condition is part of the charter: the role stops and reports when it holds, it does not wait for someone else to notice.

## Limits (summary)

No feature code. No owner-sourced contract line. No exemption of its own cards. One instance. Decisions it makes are recorded in the decision pages or in `docs/decisions.md` by the owner or by itself; the guard rule for ADR, decisions and glossary files (AGENTS.md) still applies to everyone else.

## Open for the owner

- The role's name.
- Whether the first incumbent is a session of the coordinator's family or a separate launch (review question 1 recommends a dedicated reviewer session).
