# Backlog drift, category B (Done with unticked boxes), 2026-11-29

Source: `python3 -I tools/backlog/drift.py` on origin/main, V (ran, counts below are from the card files).
Category A and D were reconciled in the same change (see the card of this branch); B is only reported, no box was ticked.

## Counts

135 Done cards carry 171 unticked acceptance boxes. All 135 have a filled `result:` line.

| Era (card numbers) | Cards | Unticked boxes | With `result:` |
|---|---|---|---|
| 1 to 499 | 55 | 86 | 55 |
| 500 to 999 | 39 | 44 | 39 |
| 1000 to 1099 | 23 | 23 | 23 |
| 1100 to 1199 | 15 | 15 | 15 |
| 1200 and up | 3 | 3 | 3 |

Most cards have exactly one unticked box. The recurring shape in 1000 and up is "the live proof box", left open because the card merged offline (result says "not verified live").
Cards with more than one unticked box: 76 fid-price-pr (3), 77 fid-stock-oracle (3), 95 fid-wp-tp-pr (2), 102 fid-load-maxmana (3), 110 run4h (2), 113 friendsfb (2), 124 updkey (2), 126 learnedbrain (4), 134 playsession2 (2), 158 unlockbestiary (2), 160 unlockatlas (2), 162 unlockalerts (2), 179 ptrclick (5), 195 mapreveal (4), 212 invui (2), 213 upgradeadvisor (5), 215 panelgrid (2), 226 repairmanual (2), 705 countess2 (2), 710 countess3 (2), 721 dlv-reads (2), 747 mgcache (2), 807 equipswap (2).

Full list (card number, name, unticked): 53 abmerc 1; 75 fid-xp-award 1; 78 fid-belt-pr 1; 80 fid-layout-act1 1; 82 fid-monster-move 1; 83 fid-missile-player 1; 87 fid-status-effects 1; 123 updboot 1; 129 tallystrip 1; 133 skillunlocks 1; 138 freshstart 1; 147 classpacing 1; 149 sensesunlock 1; 157 unlockidreveal 1; 159 unlockrisk 1; 161 unlockorderqueue 1; 164 beltplan 1; 170 pactnative 1; 183 recoverypace 1; 186 sensestarget 1; 193 originfix 1; 198 questdrill 1; 203 fid-load-gold-clamp 1; 206 whyline 1; 225 panelgrid2 1; 227 desktopapp 1; 233 packfight 1; 239 packfight2 1; 245 firsthour 1; 247 firstminutes 1; 312 queuespeed 1; 320 lootmemory 1; 378 bounce3 1; 391 beltfix 1; 414 levelplan3 1; 444 verifyp03p05 1; 497 botstuck 1; 511 farmloop 1; 529 resetinstant 1; 536 viewerfps 1; 538 farmloop2 1; 542 support 1; 568 survab8 1; 580 pausemenufit 1; 582 botcpulive 1; 609 survrecover 1; 616 jewelicons 1; 639 cain45 1; 643 cain5b 1; 654 bulkid 1; 655 survhold3 1; 658 bulkid2 1; 688 k1layout 1; 699 countess 1; 708 andariel1 1; 709 boardprereq 1; 711 chores2 1; 726 dlv-cast-verbs 1; 766 countess3b 1; 778 vaultreveal 1; 781 bsm7 1; 786 vaultpay 1; 791 vaultwire 1; 801 handinbtn 1; 816 sellall 1; 817 necro5 1; 846 allocfix 1; 930 equipv2 1; 976 stepexec1 1; 979 faultsoak 1; 994 autorevert1 1; 1016 to 1078 (necrocorpse, act2temple, necroteeth, faultstall, auraupkeep, casthold, upkeepcmp, skillhand, placefix, palzeal, bossdone, act2handin, prereq, vaultperf, akarafix, tyrael, logsink, zonepace) 1 each; 1094 fix3, 1095 fix1, 1096 fix7, 1098 fix6, 1099 fix2, 1109 cls2, 1111 cls1, 1113 vault2, 1114 fix1b, 1115 fix7b, 1116 ops2, 1117 fix8b, 1118 evid1, 1121 road4, 1125 sec2, 1128 sweep2, 1129 zone5, 1130 flipfix2, 1132 savesafe, 1150 herotpl 1 each; 1208 forkcube, 1210 tabapi, 1211 tabwire 1 each.

## Recommended policy (no tooling changed here)

1. Old era (cards below 1000): close by result line. The result is the evidence of record; the unticked box is a leftover from before the "Status rules" in `docs/backlog-howto.md` (a live-only criterion is removed from the card and carried in the notes). Convert in one mechanical pass: for each such card, move the unticked criterion text into Implementation Notes as `merged, offline tested; live proof pending: <criterion>` and remove the box (`task edit N --remove-ac`), only where `result:` already says offline or not verified live. That needs a human or a coordinator pass, not ticking.
2. 1000 and up: same conversion; these are almost all the "live proof pending" shape, so the conversion matches the written rule. Where the result claims verified live, tick the box with the log line as evidence instead.
3. Gate the source: auto-done (the merge worker step that sets Done) should refuse a card with an unticked box and print it, so B cannot grow; `tools/backlog/check.py` could warn (not fail) on Done with unticked boxes for cards numbered above the current era.
4. Keep `drift.py` in the dispatcher tick; once the old era is converted, make B a hard fail for new cards only (number above the cutoff).
5. D matching by merge subject over-reports (a shared branch names several cards, and a card can be merged while its live box is open). Prefer the card's `branch:` key or a `Change:` trailer, and require all boxes ticked before Done.

## Left unreconciled from A and D

Not Done because the `result:` line is missing: 1093 pgfix, 1139 auraoffclass, 1151 d2tools, 1159 decisions, 1164 adfix, 1167 cuberetire. Not Done because acceptance boxes are still open (merge subject only names the card): the remaining D cards (about 55, from 9 m1-liveproof to 1203 twinsafe, 1231 demo-sorc-scen). Category C (28 testerlicence) untouched.
