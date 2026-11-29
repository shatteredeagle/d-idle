# Loadout words (option B, O3)

> status: current (cards wordsdata, wordsreveal, wordsui, wordsexec; 2026-11-29). Design: [combat-loadout-2026-11-28.md](design/combat-loadout-2026-11-28.md) section 6 and its amendment (Q1 O3, Q2 gold, Q3 reveal per hero, purchase per account); payment rules: [ADR 0029](adr/0029-vault-gold-payment.md) amended 2026-11-28. Tags: V verified by the offline test named, U unverified.

The words are the plain-language conditions on a skill slot of an own loadout. Since card wordsexec **all seven words are active**: the Fighter reads them, and a slot with a word applies only while its word holds (section "In play"). Heroes that follow their example, a preset or Auto carry no word and play exactly as before (V the unchanged parity tests `TestLoadoutSeamFollowExampleIdentical`, `TestLoadoutSeamSameFightOnTheSimulator`, `TestPresetFromProfileEqualsRotation`, plus `TestExampleIgnoresWordState`).

## Pieces

| piece | where |
|---|---|
| word table (id, label, phrase, one-line meaning, purposes it may narrow, predicate, reveal row, price, number choices) | `data/loadout/words.json`, loader `loadout.ShippedWords` (strict) |
| reveal rows `word.<id>`, group `words`, one overlay each with a lead per trigger and a one-sentence `how`; no teaser (no hint before the moment) | `data/unlocks/ladder.json` |
| per-hero reveals: the words rows only, in `unlocks-<profile>~words~<hero>.json` | `internal/loadoutwords` (`Account.Observe`) |
| account ledger: owned words and the order journal, `loadout-words-<profile>.json` | `internal/loadoutwords` |
| API: `GET /api/loadout/words` (viewer), `POST /api/loadout/words {word, key, price?}` (answer listener, the loadout gates) | `internal/watch/loadoutwordsapi.go` |
| bot wiring: every ladder event also reaches the hero's reveals (`watch.Unlocks.Words`); the loadout PUT refuses `word_locked`; the payment is the vault shop's stash path with the reason `player loadout word order <id>` | `cmd/d2bot/loadoutwordswire.go` |

## v1 words and their moments

All prices are PLACEHOLDERS (U) until the economy simulator sets them. The moment is the ladder trigger; the `how` is the sentence the reveal card and the `[?]` show.

| word | meaning | moment (trigger) | price |
|---|---|---|---|
| tough | only when the target is a champion, a unique or a boss | first champion or named monster met (`codex_first` champion, alt the Act 1 named monsters; same as the elites sense) | 500 |
| groups | only when several monsters stand around the hero | Den of Evil cleared (`quest_stage den_of_evil 2`) | 1 000 |
| hurt | only when the hero's life is below the line | first brush with death survived (`seen near_death_survived`) | 1 500 |
| opening | only in the first moments against a new target | Blood Raven killed (`quest_stage sisters_burial 2`, U: stage 2 read as "cleared") | 2 500 |
| mana | only while mana is above the line | level 6 (`level 6`) | 2 500 |
| close | only when a monster is right next to the hero | level 12 | 4 000 |
| far | only while the target is still far away | level 12 | 4 000 |

Proposed later moments (no emitter today): `groups` on the first fight with five or more hostiles survived, `mana` on the first fight that ended with an empty pool, `opening` on the first act boss. Each needs a `seen` emitter; the row then gains it as its trigger.

## Rules

- Reveal per HERO, purchase per ACCOUNT: a word is usable on a hero that revealed it AND that the account owns. A word the hero has not revealed is not listed at all, even when the account bought it on another hero (V `TestRevealPerHeroPurchasePerAccount`). The profile's own ladder opens the same rows once per account, so the reveal card shows on the dashboard the first time any hero meets the moment.
- The account's FIRST word is free at its reveal: the first word the hero revealed (table order on a tie), owned without a payment (V `TestFirstWordFreeOnce`).
- Payment (ADR 0029 amended 2026-11-28): player-ordered only, stash gold only, the bot's reserve (one upkeep round plus its reserve line) protected first, refused in a measured run, idempotent by order key (paygold id `lw-<key>`), ledgered before the verb by `d2dctl.Pay` (V `TestReserveProtectedFirst`, `TestTypedRefusals`).
- Crash safety: queued is journaled before the payment; the word is owned in the same write that ends the order; a restart's `Resume` finishes an open order and pays nothing new (V `TestCrashAfterEachStep`, crash after journal, after the unjournaled payment and after paid).
- Refusals (code, HTTP): `broke` 402, `locked` 403, `unknown` 404, `key` 400, `pending` 202, `noshop`/`payoff`/`nohero` 503, `owned`/`reserve`/`price`/`busy`/`measured`/`pay` 409.

## In play (card wordsexec)

- Compile (`internal/loadout`) resolves each word of an own slot to a `delivery.Cond` (predicate, number, kinds, slot) on the compiled slot. The number is the slot's own pick, else the word's `n.default`, else its fixed `param`; target kinds come from `kinds`. All thresholds are data in `data/loadout/words.json`; no class, skill or build literal is in the code.
- The Fighter (`internal/combat/words.go`) records the fight part of the situation each engage tick and in the cast-first loop (target, its champion/boss/elite flags, distance, casts at it, hostiles within the crowd radius, nearest hostile), and `rotationFor` drops the slots whose words do not hold (`loadout.Narrow`). The order of the rest is kept, so the first applicable slot still fires and the next one applies when a word does not hold. Upkeep groups, the aura ladder and the attack order all read the narrowed rotation.
- Outside a fight (no engage tick for 1.5 s) every fight word is false; `hurt` and `mana` read life and mana at any time, so they also narrow upkeep between fights. An unknown value never makes a word hold.
- A word that is not in the table or whose predicate is not in `activePredicates` keeps its slot OUT with a compile note (`word_unknown`, `word_inactive`); it never plays without its condition (V `TestCompileInactiveWordKeepsSlotOut`).
- Fallback: an own list whose every attack slot carries a word is refused with `no_fallback` (typed `*loadout.Error`); one attack without a word (the basic attack will do) is enough (V `TestValidateNoFallback`, Paladin and Sorceress).
- Decision line: `combat loadout slot=<n> word=<id> skill=<s> holds=<bool>` on each switch of a slot, at most one per slot per 5 s.

| word | predicate | holds when (V `TestWordPredicates`, Paladin melee and Sorceress at range) | threshold (data, U until a live drill) |
|---|---|---|---|
| tough | targetIs | in a fight, the current target is a champion or a boss (named unique or boss) | kinds champion, boss |
| groups | crowdAtLeast | in a fight, at least n hostiles within the crowd radius (8) | n 5 (3, 5, 8) |
| hurt | heroLifeBelowPct | life percent below n (also between fights) | n 50 (25, 50, 75) |
| opening | castsOnTargetBelow | in a fight, fewer than param attack casts at the current target (per target, per fight) | param 2 |
| mana | manaAbovePct | mana percent above n (also between fights) | n 50 (25, 50, 75) |
| close | enemyWithin | in a fight, the nearest hostile within param subtiles | param 5 |
| far | targetDistAbove | in a fight, the current target farther than param subtiles | param 20 |

Build-specific: none in code; the thresholds and kinds live in the word table. Inactive predicates: `resting` and `targetNotImmuneTo` name no word and stay out of `activePredicates`.

## Not done

- U live: no word was run against a game. The thresholds (`param` of close, far, opening) are placeholders; the champion and boss flags are the ones the potion and elite rules read (docs/champions.md).
- An aura slot with `hurt` or `mana` may switch at the line; the aura hold of the crowd rule does not apply to words (watch the decision lines in the first soak).
- A file saved before wordsexec whose attack slots all carry words still compiles (Validate runs at save time); when no word holds, the Fighter falls back to its basic attack rule.
- U live: the bot wiring was not run against a game; the stash path is the vault shop's (`wireVaultKeep`), so words answer `noshop` until the vault is wired.
- An open word order (a lost reply, a crash) is finished at the next Buy press or by `Account.Resume`; nothing calls `Resume` at the bot's vault step yet.
