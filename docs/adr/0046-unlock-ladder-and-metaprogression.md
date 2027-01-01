---
status: accepted
date: 2026-12-27
decision-makers: owner
---
# 0046: The unlock ladder: feats grant or open automation, gold and Ether buy it, the cap grows by boss feats

Source: owner, grill 0007 on 2026-12-27 ([prebrief](../grills/0007-unlock-ladder/prebrief.md), [outcome](../grills/0007-unlock-ladder/outcome.md)). Tags: V = read in a repo file, D = a decision of the owner (date given), U = unverified.

> Merc line 2027-01-02 (owner, Q11): where this ADR and the merc line of docs/decisions.md section 2027-01-02 differ, the merc line wins. Whether the row "Merc swap" and `auto_merc_hire` (docs/automation-unlocks.md) are one row is UNVERIFIED.

Amends [ADR 0036](0036-idle-vs-play-balance.md) item 5 (earned automation: the two scopes become grant and buy rows) and item 6 (the cap is raised by feats only, never by currency). Builds on [ADR 0040](0040-quest-auto-start-at-andariel.md) (quest auto-start at the Andariel kill, accepted 2026-12-27) and the 2026-12-27 lines of [docs/decisions.md](../decisions.md) (cap starts at 30 minutes; earned-unlock rule, respec excepted). Retires the Tally currency of [ADR 0016](0016-automation-ladder.md) Amendment 2026-11-06 and the tally prices of [ADR 0019](0019-pacts-and-unlocks-2026-11-07.md) (the ladder rows of `data/unlocks/ladder.json`). Closes the "Unlock ladder" and "hardcore heroes counting" parks of ADR 0036.

## Context

- Two systems stood side by side with nothing linking either to the cap (prebrief section 3, V): the automations table (`data/unlocks/automations.json`: four boss-kill feats, a hero tier and an account tier of 3 heroes, hardcore weight 2) and the ladder table (`data/unlocks/ladder.json`: about 20 view-only rows opened by firsts, levels, quest stages, kills or bought with tally: loot 40, danger 80, alerts 60, order queue slots 2 and 3 as an alternative).
- (History at 2026-12-27; landed: `data/playcap/playcap.json` 30 with the step table.) The cap decision of 2026-12-27 (D) sets 30 minutes and says unlocks raise it; the shipped `data/playcap/playcap.json` said 60 and no row raises it (V). Card playcapunlock waits on these rungs (V, card file on main).
- Three meta currencies exist (V, GLOSSARY.md): Marks (per hero, banked into Tally), Tally (account-wide, prices ladder rows, charters and the pact multiplier) and Ether (account-wide, spent in the Vault). Stash gold already pays player costs through the ledgered, bounded payment of [ADR 0029](0029-vault-gold-payment.md) (vault tabs, loadout words, gold respec).
- Pace fact: the earned Paladin Andariel kill came at 415.7 game minutes (V, decisions.md 2026-12-17, one bot run). That the app runs at one game minute per real minute is U.

## Considered Options

- Two currencies split by kind: feats for automation and cap, tally for views (the grill agent's first recommendation).
- Feats only; or tally only.
- Gold replaces tally on the ladder, feats only for automation and cap (the agent's revised recommendation).
- **Chosen (owner):** feats are the account's persistent achievements; a feat either grants an automation or opens it for purchase; per-hero purchases cost gold, account-wide purchases cost Ether; tally is dropped entirely; the cap grows by boss feats only.

## Decision Outcome

1. **Red lines.** No ladder row ever gates: anything always automatic under ADR 0036 item 1 (fights, potions, chicken, retreat, town portal, death handling, repair, town chores, points from the plan, the free Rogue); any skill (2026-11-30 rule); the player's view of their own gold and loot; the basics the first session needs. Nothing is bought with real money. An earned or bought unlock never relocks (the engine already never relocks, V `docs/unlock-ladder.md`).
2. **Currencies.** Per-hero upgrades cost that hero's stash gold through the ADR 0029 payment path (bot reserve first, ledgered, never in a measured run); vault and stash upgrades cost gold, as in other ARPGs. Account-wide upgrades cost Ether. **Tally is retired** everywhere; its ladder prices move to gold.
   Amended 2026-12-28 (owner, decisions.md pricerule line): per-hero gold buys draw on a savings pot filled at 10 percent of the hero's gold income; prices are set by hours to afford.
3. **Feats.** A feat is an account achievement: recorded once by any hero in the account ledger (`account-feats.jsonl`, which already keeps deleted heroes, V) and never lost. Each automation row names its feat and its kind:
   - **Grant**: the feat turns it on for the hero who did it; the same feat counted on 3 heroes (hardcore hero counts 2, softcore 1, as shipped) turns it on for every hero, existing and new.
   - **Buy**: once any hero has the feat, the row is buyable on every hero: gold buys it for that hero, Ether buys it for the account.
   - Once held, each automation is a per-hero switch, default On (unchanged from ADR 0036).
4. **Play-time cap.** Grows only by grant rows on boss feats; never bought, never time-based. Steps (data in `data/playcap/playcap.json`):

   | feat | cap |
   |---|---|
   | start | 30 min |
   | Andariel, Normal | 60 min |
   | Duriel, Normal | 90 min |
   | Mephisto, Normal | 120 min |
   | Diablo, Normal | 150 min |
   | Baal, Normal | 180 min |
   | Baal, Nightmare | 6 h |
   | Baal, Hell | 8 h (ceiling; overnight) |

5. **The four shipped automations.**

   | automation | kind | feat |
   |---|---|---|
   | Quest auto-start (`auto_quests`) | grant | Andariel, Normal (ADR 0040) |
   | Mercenary care (`auto_merc`) | grant | Andariel, Normal |
   | Auto-equip (`auto_equip`) | grant | Baal, Nightmare |
   | Vault tidy (`auto_vault_tidy`) | buy | Andariel, Normal opens it; gold per hero, Ether per account |

6. **The deferred automations** (earned-unlock rule of 2026-12-27). Each row ships with its feature card, never ahead of it (rows exist as `planned` data entries until their feature cards merge); the Act 3 to 5 freeze is untouched (data rows only).

   | automation | kind | feat |
   |---|---|---|
   | Route picker (farm by goal) | buy | Duriel, Normal |
   | Merc swap | buy | Duriel, Normal |
   | Auto-cube | buy | Duriel, Normal |
   | Route rotations | buy | Mephisto, Normal |
   | Auto-gamble | buy | Diablo, Normal |
   | Auto-imbue, auto-runewords | buy | Baal, Normal |
   | Difficulty step | grant | Baal on that difficulty |

7. **Pace target.** First unlock within 5 minutes (true today: the Chronicle opens on the first kill). Hours 1 to 3: at least one unlock or gold buy in each 30-minute cap window (view rows and the gold-priced senses and alerts). First feat, Andariel on Normal, at about 6 h of play for a median player. No target for the whole ladder.
8. **Visibility.** Automations and cap steps are shown in advance as a tech tree (name, feat, kind, price, "have n of m" for the 3-hero count). Senses and UI rows stay teasers (teaser and price, never the text). The next-unlock chip shows the nearest automation, cap step or affordable buy.
9. **Death and retire.** Account feats, Ether purchases and account-wide grants are never lost. A hero's own grants and gold purchases are the hero's: a softcore death loses nothing; a hardcore death or a retire ends them with the hero, the feat stays in the ledger and the row stays buyable for others.

## Consequences

- Data cards: `data/playcap/playcap.json` gets the step table (and 30 as its base); `data/unlocks/automations.json` gets a `kind` (grant or buy) and price fields and the four rows above; `data/unlocks/ladder.json` drops `tally_spend` for a gold price; the unlock engine gains a gold `Spender` (ADR 0029 path) and an Ether one.
- UI cards (after the data cards): the tech-tree view of automations and cap steps; the next-unlock chip (card nextunlockchip); the cap card shows the next step (card playcapunlock).
- Tally retirement touches the tally strip, the ledger `spend` entries, the registry row and the docs that cite tally (docs/tally-strip.md, docs/unlock-ladder.md, docs/research/metacurrency-design.md); the GLOSSARY Tally entry needs a retired banner.
- At most 8 cards, data first (prebrief section 5).

### Gates and triggers
- **Tuning trigger:** feats, cap steps and prices are data. A value change needs only a card citing its evidence; a change of kind (grant or buy) or of a red line needs an ADR. A re-tune is due after the first real tester evening, or when a human playtest shows Andariel on Normal later than 12 h of play (2x the 6 h target).
- **U:** the app runs at one game minute per real minute (pace target assumes it).
- **U (inherited):** the Andariel and Baal kill words are not checked against a character that really killed them (docs/automation-unlocks.md).

### Parked
- Charters: a gold price or drop them (they were tally-priced).
- Pacts: a new payout instead of the tally multiplier.
- Marks and banking: retire them or convert to Ether.
- Gold and Ether prices of every buy row (gold side decided 2026-12-28, card pricerule; Ether prices still open).
- Hardcore as its own mode, a prestige reset, paid or tester-only unlocks, anything beyond Act 5 content (prebrief section 6).

## Sources
- [Prebrief](../grills/0007-unlock-ladder/prebrief.md); [outcome](../grills/0007-unlock-ladder/outcome.md).
- `data/unlocks/automations.json`, `data/unlocks/ladder.json`, `data/playcap/playcap.json`, [docs/automation-unlocks.md](../automation-unlocks.md), [docs/unlock-ladder.md](../unlock-ladder.md), [docs/playcap.md](../playcap.md), GLOSSARY.md (Mark, Tally, Ether, Charter, Pact) (V).
- ADR 0016, 0019, 0029, 0036, 0040; docs/decisions.md lines of 2026-11-30, 2026-12-17 and 2026-12-27 (V).
