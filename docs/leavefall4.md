# leavefall4: why crowd episodes stay 0.4 to 0.7 per vh

> status: card leavefall4, log read offline (V), one label fix merged not verified live; the lab re-read is the live check.

## Read (V: the three sorc-b Fire Ball arm logs, pin e7c2c537ca, seeds 129557 to 129559, virtual hours from the `minute` line age)
- 39 `combat leave-episode` lines in 81.3 vh: 19/28.4, 10/27.5, 10/25.4 vh = 0.7/0.4/0.4 per vh. Deaths in the same arms: 40/36/25.
- Unit: `leave-fall to=none` lines equal episodes in every arm (episodes are more than 30 s apart), so the leavefall2 throttle and the leavefall3 counter read the same events. The unit is not the problem. The old pin (f72e6fe6d2, 2026-12-24) already had the leave-fall line at the 3 s gap, so its 0.1 to 0.4 per vh (leavefall2 card) is a count of raw lines, an upper bound of its episodes. The card text and the brief disagree on which pin had the 0.5 to 1.2; the card's order (old 0.1 to 0.4, new 0.5 to 1.2 at the 3 s gap) matches the logs.
- Behaviour: all 39 episodes are identical in kind: `from=crowd-abandon`, `canRetreat=false`, `hasPortal=true`, and in every one the portal guard refused the cast ("expected damage ... reaches N (50% of life)", `combat escape blocked`). Life at the episode: 27 to 73 percent, median 41 to 45, adjacent median 4 to 6.
- Why no action: 35 of 39 had no healing potion in the belt (`potion: not drinking because no healing potion in the belt`, belt hp=0 rv=0), 1 was a potion cooldown, 3 not classified (the reason line fell outside 12 lines). Nothing was ready to drink, no step existed and the cast was refused: the only rung left is to keep fighting. What followed (U, loose look-ahead of 3000 log lines): a potion drunk in 33, a portal cast in 3, nothing in 3; the reason for a drink after an empty-belt line (pack potion, resupply) was not traced.
- Each episode is one verdict per crowd, not a repeated one (the 10 s quiet rule merges ticks). There is no repeated no-action verdict left to fix. A behaviour change would have to avoid the crowd or stall the fight; the owner rule (death is inevitable) rules that out.

## Potion-not-drunk-for-crowd (5.8/4.3/3.6 per vh)
- Root cause (V, log read plus code read): `drinkSkipReason` labelled every crowd verdict "chose crowd-abandon/retreat first", also with an empty belt. Seed 129557: 165 lines, 115 of them with belt hp=0 (92 abandon, 22 retreat, 1 with rejuv only), 50 with a healing potion in the belt. Seeds 129558/9: 117 and 91 lines, of which 16 and 19 (retreat) or 2 (abandon) had a potion in the belt.
- Fix: the empty-belt and cooldown reasons are decided first, so the line now says "no healing potion in the belt" or "potion cooldown" when the drink was never an option. The line "chose X first" then means a real drink-against-leave disagreement. No log throttling, no behaviour change. Numbers on these logs if recounted with the new label: about 1.8, 0.6 and 0.75 per vh (U, estimated from belt hp in the old lines; the lab re-read confirms).

## Proposal for the owner (not applied)
- Gate 2 compares episodes of the new pin with raw 3 s-gap lines of the old pin. Count both with the episode rule (re-read an old-pin sorc-b group with `leave-episode` emulated from the `leave-fall to=none` lines, 10 s quiet), or accept that crowd episodes with an empty belt are the belt supply, not a verdict bug. Episodes track potion supply (35 of 39 empty belt) and the manatrip cards, not the leave verdict.
- Count only disagreement lines where the belt held a healing potion ("chose ... first"), now what that label means.

## Lab re-read (not run here)
`python3 -I ~/.cache/tick/fable24-read.py` on a new sorc-b Fire Ball group of 3 seeds: expect `disagree/vh` to fall to roughly 0.6 to 1.8; episodes/vh unchanged (no behaviour change).
