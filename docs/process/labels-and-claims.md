# Labels and claims: what a run may be called

> status: current (task govlabels, owner decisions 2026-12-03 from the governance review). Sources: [docs/cheats.md](../cheats.md), [ADR 0033](../adr/0033-setup-equipped.md), [ADR 0014](../adr/0014-memory-writes-allowed-no-crutch.md), GLOSSARY "SOLID".

## 1. The three run labels
Every measured run carries exactly one label, set by the ledger (`d2cheat ledger --since-run <run>`), not by the author.

| label | meaning |
|---|---|
| **EARNED** | Zero gameplay writes before the start that give power (no gear, level, gold, item, skill) and zero after. Hero is fresh or a played / lab-played save. |
| **SETUP-EQUIPPED** | The fixed gear tier of `data/gearTiers/<class>.json` written BEFORE `runstart` through the ledger (tag `gear_tier=<class>/T<n>`), zero writes after the start. Levels, skills, quests and the boss kill are earned (the hero starts from a played clone). Any other pre write breaks the label. |
| **CHEATED** | Any gameplay-affecting write after the start, a pre write outside the tier kit, a missing `runstart` marker, or a bot path that needs a write. |

A CHEATED run counts toward nothing (gate, baseline, verdict). It may still test that a mechanic loads.

## 2. Claim wording
- SETUP-EQUIPPED pass: "kills <boss> wearing the fixed <class>/T<n> kit (setup-equipped)". Only when the worn set read at the end matches the table; otherwise "having started in the fixed kit".
- EARNED pass: "kills <boss> uncheated". Never use it for a setup-equipped run.
- Never: "uncheated", "earned gear" or "solid" for a SETUP-EQUIPPED run without the qualifier. Use the glossary forms: "solid (earned)" and "kit-solid <class>/T<n> (setup-equipped)".
- A SETUP-EQUIPPED result never speaks for a release.
- Every record carries `writes after start: N`; N above 0 means CHEATED.

## 3. Evidence tags
V = verified (say how: log lines, ledger, test), S = secondary (derived or read from another source), U = unverified. A claim without a tag is read as U. A pass is stated only from V lines.

## 4. When a run counts toward a gate
- Label is EARNED, or SETUP-EQUIPPED where the gate names kit-solid.
- Seeds are the held-out seeds of `data/seeds/heldout.json` (101, 102, 103); the rule is the boss killed on 2 of 3. Seed 13 and every earlier seed are exploratory: tune on them, never count them.
- Nothing was tuned on a held-out seed. A rerun after a fix, even on 101 to 103, is exploratory only.
- The character is not in the cheat ledger as a CHEATED or IMPOSSIBLE hero (`docs/probes/test-characters.md`).
