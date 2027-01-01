---
status: accepted
date: 2026-12-02
decision-makers: user
---
# 0033: SETUP-EQUIPPED, a run label for fixed gear tiers

> Amended 2027-01-01 (owner, CHEATED split, docs/decisions.md section 2027-01-01): item 3 now reads: a pre write outside the fixed gear tier makes the setup "generated" (judged against what the scenario measures), not CHEATED by itself; CHEATED = a tampered run, an impossible setup, or a setup that handed over the quantity under test. Items 7 and 8 use CHEATED in the new sense. Item 1's tag list is the code's; GENERATED is a setup class in GLOSSARY and becomes a tag with the lane-lab card TASK-76287. A generated save is not a staged-from source and does not join the EARNED chain, as SETUP-EQUIPPED (audit answer Q1a). The gear tier, its level tie and SETUP-EQUIPPED stay.

Source: user, 2026-12-02 (brief of card gearsetup; research [fixed-loadouts-2026-12-02](../research/fixed-loadouts-2026-12-02.md)). Builds on [ADR 0014](0014-memory-writes-allowed-no-crutch.md) (setup writes before the start only; the CRUTCH RULE) without changing it.

## Decision
1. A fifth ledger setup tag, `SETUP-EQUIPPED`, sits between EARNED and SETUP. Meaning: the hero's gear is written from a fixed table (`data/gearTiers/<class>.json`, scenario field `pre.gear_tier: "<class>/T<n>"`) before `d2cheat runstart`, ledgered with reasons; levels, skills, stats and quests are earned and nothing writes gold (the kit and the displaced starter items can be sold, so earned gold is not claimed); writes after start are 0.
2. Wording of a result: "kills X wearing the fixed <class>/T<n> kit (setup-equipped)". Never "uncheated", never "earned gear".
3. Only gear writes qualify. Any other pre write (level, gold, items, position, merc, stats) keeps the run CHEATED; a write after the start makes the ledger line CHEATED; the ledger refuses SETUP-EQUIPPED without a recorded zero.
4. The table is the only source of worn gear: `BuildSetup` refuses an item outside it. Only items whose base code the research doc tags V are in the table; named finds, runewords and rings no verb can fix are listed as gaps.
5. A save that went through a gear verb has the hero save provenance `setup-equipped`; its runs carry SETUP-EQUIPPED and it never joins the EARNED chain (`SaveManifest.Validate`).
6. SETUP-EQUIPPED runs do not speak for a release (`ReleaseView`).

## Amendment 2026-12-03 (card gearsetup2, review solid-methodology-review-2026-12-03 F1, F2, F4, F5)
7. "Writes after start: 0" counts ACCEPTED mutating commands, not only refusals: every run reads the bot d2d's command journal (`journalWriteVerbs`: `debug` write verbs, `debug paygold`, `item create|equipdirect|unequipdirect`) and records each accepted one as a successful entry after the marker in the run's cheat ledger. A journal that cannot be read makes the count -1 (unknown), never 0. A row whose `needs` include `item.*` (other than `item.equip` and `item.identify`), `vault.paygold`, `vault.creditgold` or `flag.item-verbs` is not SETUP-EQUIPPED (it is CHEATED with its tier recorded) and not EARNED (`SETUP-only`), because its bot phase can write.
8. The tier is tied to the hero's level: `GearTier.Clvl` is enforced. A fresh clvl 1 hero is refused every tier. The staged form: `pre.gear_tier` with `pre.from_save` starts from a save whose provenance is EARNED (played-clone or lab-played), the runner reads the hero's level and refuses a hero below the tier's clvl, then re-applies the WHOLE tier (all table slots) as setup writes; the run is SETUP-EQUIPPED with the tier tag and its save provenance is `setup-equipped`. A save that is itself setup-equipped, CHEATED or IMPOSSIBLE is not a stage source.
9. The worn set is read from the game after the seeding (run start) and again from the observer reload (end of run), slot and code (and quality when both sides name one), and compared with the table. A mismatch at the start blocks the run; the ledger refuses a SETUP-EQUIPPED line without `worn_start_ok`. The sentence "wearing the fixed kit" needs `worn_end_ok`; otherwise the result is worded "having started in the fixed kit" (`EquippedSentence`). Rolls and item level are not pinned (U): same table, possibly different stats.
10. A save cannot be declared EARNED by typing a word: a corpus set with provenance `lab-played` must carry `run` and `run_setup: EARNED` (the producing run's ledger line), and any gear tag (`SETUP-EQUIPPED`, `gear-tier`, `gear_tier=...`, any case) in `run_setup` or `run_setup_tags` refuses played-clone and lab-played. The nightly pick prefers EARNED rows only (an allow list).

## Consequences
Build tests ("is this build solid for an act") can carry a gear-controlled verdict without being called earned. Mercenary gear, runewords and unique-by-name items need fork verbs and stay out until they exist (U).
