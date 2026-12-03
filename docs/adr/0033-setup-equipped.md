---
status: accepted
date: 2026-12-02
decision-makers: user
---
# 0033: SETUP-EQUIPPED, a run label for fixed gear tiers

Source: user, 2026-12-02 (brief of card gearsetup; research [fixed-loadouts-2026-12-02](../research/fixed-loadouts-2026-12-02.md)). Builds on [ADR 0014](0014-memory-writes-allowed-no-crutch.md) (setup writes before the start only; the CRUTCH RULE) without changing it.

## Decision
1. A fifth ledger setup tag, `SETUP-EQUIPPED`, sits between EARNED and SETUP. Meaning: the hero's gear is written from a fixed table (`data/gearTiers/<class>.json`, scenario field `pre.gear_tier: "<class>/T<n>"`) before `d2cheat runstart`, ledgered with reasons; levels, skills, stats, quests, gold and boss kills are earned; writes after start are 0.
2. Wording of a result: "kills X wearing the fixed <class>/T<n> kit (setup-equipped)". Never "uncheated", never "earned gear".
3. Only gear writes qualify. Any other pre write (level, gold, items, position, merc, stats) keeps the run CHEATED; a write after the start makes the ledger line CHEATED; the ledger refuses SETUP-EQUIPPED without a recorded zero.
4. The table is the only source of worn gear: `BuildSetup` refuses an item outside it. Only items whose base code the research doc tags V are in the table; named finds, runewords and rings no verb can fix are listed as gaps.
5. A save that went through a gear verb has the hero save provenance `setup-equipped`; its runs carry SETUP-EQUIPPED and it never joins the EARNED chain (`SaveManifest.Validate`).
6. SETUP-EQUIPPED runs do not speak for a release (`ReleaseView`).

## Consequences
Build tests ("is this build solid for an act") can carry a gear-controlled verdict without being called earned. Mercenary gear, runewords and unique-by-name items need fork verbs and stay out until they exist (U).
