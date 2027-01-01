# Labels and claims: what a run may be called

> status: current (task govlabels, owner decisions 2026-12-03 from the governance review). Sources: [docs/cheats.md](../cheats.md), [ADR 0033](../adr/0033-setup-equipped.md), [ADR 0014](../adr/0014-memory-writes-allowed-no-crutch.md), GLOSSARY "SOLID".

> Amended 2027-01-01 (owner, the CHEATED split; docs/decisions.md section 2027-01-01): CHEATED below means a tampered run (a gameplay write after the start, a missing `runstart`, or a bot path that needs a write), an impossible setup, or a setup that handed over the quantity under test. A pre write outside the tier kit no longer makes a run CHEATED by itself: it makes the setup generated, which is evidence for what the scenario measures (not for a quantity the setup handed over) when the run is clean and the realism check (legit audit, `herokit.py validate`, ADR 0033 gear tier) passes. G1 and the release check stay Earned only.

## 1. The three run labels
> Display words since 2026-12-06: Unverified, Verified (kit), Earned (play), derived from the tags below. Definitions, mapping and rules: [run-labels.md](run-labels.md). The internal tags in this section are unchanged.

Every measured run carries exactly one label, set by the ledger (`d2cheat ledger --since-run <run>`), not by the author.

| label | meaning |
|---|---|
| **EARNED** | Zero gameplay writes before the start that give power (no gear, level, gold, item, skill) and zero after. Hero is fresh or a played / lab-played save. |
| **SETUP-EQUIPPED** | The fixed gear tier of `data/gearTiers/<class>.json` written BEFORE `runstart` through the ledger (tag `gear_tier=<class>/T<n>`), zero writes after the start. Levels, skills, quests and the boss kill are earned (the hero starts from a played clone). Any other pre write breaks the label. |
| **GENERATED** (setup class, not a label) | A clean run (no gameplay write after the start) on a realistic written setup that passed the mechanical realism check. Claim wording: "<what the scenario measures> on a generated <class> setup (named)". Evidence for what its scenario measures, never for a quantity the setup handed over (docs/decisions.md section 2027-01-01, question 1). |
| **CHEATED** | Any gameplay-affecting write after the start (or an unknown count), an impossible setup, a setup that handed over the quantity under test, a missing `runstart` marker, or a bot path that needs a write. A pre write outside the tier kit on a realistic setup is GENERATED (2027-01-01), not CHEATED. |

A CHEATED run counts toward nothing (gate, baseline, verdict). It may still test that a mechanic loads.

## 2. Claim wording
- SETUP-EQUIPPED pass: "kills <boss> wearing the fixed <class>/T<n> kit (setup-equipped)". Only when the worn set read at the end matches the table; otherwise "having started in the fixed kit".
- EARNED pass: "kills <boss> uncheated". Never use it for a setup-equipped run.
- Never: "uncheated", "earned gear" or "solid" for a SETUP-EQUIPPED run without the qualifier. Use the glossary forms: "solid (earned)" and "kit-solid <class>/T<n> (setup-equipped)".
- kit-solid certifies a hero at the gate's own level with the tier for that level, a capped purse, the gate's potions and the merc as the gate says (owner decision 2026-12-04). A kit-solid result speaks only for the smoke bar and arena readiness, through the certification rule (never for G1 or the release check): a runner verdict on a committed `official.*` row at a commit on main, stop condition in the row, launched by a mechanical agent that fixes nothing. A hand-judged result is exploratory by definition. Not for G1 or the release check: G1 counts Earned only (docs/decisions.md section 2027-01-01, question 8); kit-solid speaks for the smoke bar and arena readiness only.
- First-release pass rule: 8 kills of 10 fresh held-out seeds per class, one attempt per code version, runner-judged. 2 of 3 is a smoke bar and never supports the word "solid" (`release_rule` in `data/seeds/heldout.json`).
- Clock: budgets are in virtual minutes; wall time is only a VOID cap. The release claim also needs one real-time twin run per class on the shipping engine.
- Arena results are direction only (which of two arms is better) unless the arena hero is faithful (kit, stats, skills as in the staged runs) and n is at least 8 per cell, runner-judged; only then may one set a readiness level. The gate rows Paladin 15/14 (+retreat) and Sorceress 18 are PROVISIONAL until re-derived (evidence and rules: [boss-arena](boss-arena.md), card arenagates).
- "Boss kill" means the quest boss run ending `killed=true` with the quest word changing; a `combat kill` log line is not a boss kill.
- The checklist of what else a run must hold equal is [variable-control](variable-control.md).
- Every record carries `writes after start: N`; N above 0 means CHEATED.

## 3. Evidence tags
V = verified (say how: log lines, ledger, test), S = secondary (derived or read from another source), U = unverified. A claim without a tag is read as U. A pass is stated only from V lines.

## 4. When a run counts toward a gate
- Label is EARNED (G1 and the release check). SETUP-EQUIPPED, or a clean run on a generated setup, counts only where a card names a mechanics or kit gate other than G1.
- Seeds are the held-out seeds of `data/seeds/heldout.json`; the release rule is `release_rule` there (8 of 10 fresh seeds per class). The 2-of-3 sets (101 to 103, 104 to 106) are smoke results. Seed 13 and every earlier seed are exploratory: tune on them, never count them.
- Nothing was tuned on a held-out seed. A rerun after a fix, even on 101 to 103, is exploratory only.
- The character is not in the cheat ledger as a CHEATED or IMPOSSIBLE hero (`docs/probes/test-characters.md`).
