# Grill 0007 outcome: the unlock ladder and metaprogression

Session 2026-12-27, the owner as interviewee, grill agent. Result: [ADR 0046](../../adr/0046-unlock-ladder-and-metaprogression.md) (status proposed; the owner flips it). The owner asked for one question at a time after the first numbered round.

## Rounds (question, owner's answer)

1. Red lines (owner asked what "gating" means; explained): the ladder never locks survival and upkeep, skills, the view of gold and loot, first-session basics; no real money; never relocks. Yes.
2. Two currencies split by kind (feats for automation and cap, tally for views): owner changed it: drop tally, use in-game gold. Revised: per-hero upgrades cost gold, account-wide upgrades cost Ether, tally dropped entirely, stash upgrades cost gold (mimics other ARPGs).
2b. Feats only for automation and cap: owner changed it: feats unlock the ability to buy an automation, and some give it automatically; feats are the persistent achievements of the account.
2c. Feat model (grant rows: hero, then all heroes at 3, hardcore 2; buy rows: buyable on every hero once any hero has the feat, gold per hero, Ether per account; per-hero switch default On): yes.
3. Cap grows by grant rows on boss feats: 30, +30 per Normal act boss to 180, 6 h Baal Nightmare, 8 h Baal Hell ceiling: yes.
4. Four automations: quest auto-start, merc care (Andariel Normal) and auto-equip (Baal Nightmare) grants; vault tidy a buy opened by Andariel: yes, "all subject to balance change later".
5. Balance trigger (challenge of "later"): values are data, a card suffices; kind or red-line change needs an ADR; re-tune after the first tester evening or if Andariel takes over 2x the target: yes.
6. Pace: first unlock within 5 min; an unlock or gold buy per 30-min window through hour 3; Andariel at about 6 h of play; no whole-ladder target: yes.
7. Visibility: tech tree for automations and cap steps, teasers for senses and UI, chip shows the nearest rung or affordable buy: yes.
8. Deferred automations: buy rows (route picker, merc swap, auto-cube at Duriel; rotations at Mephisto; auto-gamble at Diablo; auto-imbue and auto-runewords at Baal Normal), difficulty step a grant at Baal of that difficulty: yes.
9. Death and retire: account progress never lost; a hero's own grants and gold buys end with a hardcore death or retire; hardcore counts 2: yes.

Tester evening (prebrief question 7): covered by rounds 6 and 7 (view rows and gold buys reachable; Andariel and later shown as goals).

Prebrief author's recommendation: the prebrief carried none.

## Parked
- Charters (tally-priced): gold price or drop.
- Pacts: payout other than the tally multiplier.
- Marks and banking: retire or convert to Ether.
- Gold and Ether prices of every buy row.
- Hardcore as its own mode, prestige reset, paid or tester-only unlocks, beyond Act 5 (prebrief).

## Gates
- U: the app runs at one game minute per real minute (pace target).
- U: Andariel and Baal kill words not checked on a real kill (inherited).

## Proposed cards (at most 8, data first)
1. playcap steps: `data/playcap/playcap.json` base 30 plus the feat step table; engine reads the account ledger.
2. automation kinds: `kind` and price fields in `data/unlocks/automations.json`; the four rows; quest auto-start data to Andariel.
3. gold and Ether spenders for the unlock engine (ADR 0029 path); ladder `tally_spend` rows to gold.
4. tally retirement: tally strip, ledger, registry, docs; Tally glossary banner (coordinator brief).
5. tech-tree view of automations and cap steps (ui lane, after the api wire card).
6. next-unlock chip reads the new rows (card nextunlockchip).
7. playcapunlock: cap card shows the next step.

## Glossary
Added: **Feat**. Proposed, not added (one entry per grill): a "retired" banner on **Tally**; **Grant row / Buy row**.
