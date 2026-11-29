# Loadout words (option B, O3)

> status: current (cards wordsdata, wordsreveal, wordsui; 2026-11-29). Design: [combat-loadout-2026-11-28.md](design/combat-loadout-2026-11-28.md) section 6 and its amendment (Q1 O3, Q2 gold, Q3 reveal per hero, purchase per account); payment rules: [ADR 0029](adr/0029-vault-gold-payment.md) amended 2026-11-28. Tags: V verified by the offline test named, U unverified.

The words are the plain-language conditions on a skill slot of an own loadout. **They change no play yet**: no executor reads them (`activePredicates` in `internal/loadout/words.go` is empty), so a slot that carries a word plays exactly as without it and the editor marks the word "not active yet" (V `TestCompileWordsNotActiveYet`, Paladin and Sorceress). The executor card adds each predicate with its engine code.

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

## Not done

- No executor reads a word (later card, B1 of the design).
- U live: the bot wiring was not run against a game; the stash path is the vault shop's (`wireVaultKeep`), so words answer `noshop` until the vault is wired.
- An open word order (a lost reply, a crash) is finished at the next Buy press or by `Account.Resume`; nothing calls `Resume` at the bot's vault step yet.
