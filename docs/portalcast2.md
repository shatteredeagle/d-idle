# Portal cast refusals 2.2-3.3 per vh: what is inside the guard (card portalcast2)

> status: research note, hero lane, 2027-01-01. Tags: V = read from the arm logs or code, S = secondary, U = unverified. Offline; no code changed.

## Data (V)
Arms `exp-fable-sorcb-2027-01-01`, 3 Fire Ball seeds 129557/8/9 of `level.fresh-andariel-sorc-b`, pin e7c2c537ca, virtual 28.46 / 27.47 / 25.41 h. `portal cast refused` lines 93 / 78 / 56 = 3.27 / 2.84 / 2.20 per vh. The lines carry `exposureSec` 4 (mode 0, 2000+2000 ms), `lifeFrac` 0.5, `obsKnown` true.

## Repeats or real (V)
- Already one line per episode: `noteCastRefused` (`internal/combat/fighter.go`) logs once per 5 s quiet gap and reports the suppressed rest in `prevRepeats` (360 / 328 / 202 hidden). Distinct fights (journal `fight` id) 92/93, 76/78, 56/56: 224 of 227 lines are a different fight. Same-fight repeats: 3 lines. Fight+guard emitter double lines within 2 s wall: 5. So dedup has nothing left to remove (about 2 percent).
- The verdict is acted on: the next safety decision after the line is `crowd-abandon` on 194 of 227 (85 percent), `town-portal` 6, 1 `DIED`, 26 none within 60 log lines. The line counts "base rule wanted a portal and the guard turned it into a walk-away", so most counted refusals are a hero that did leave by walking. The refusal path in the arms is mostly the no-potion branch (`!heal && !rejuv && HasPortal`, `safety.go`), which has no blocked check in decideBase (U for the split; the sampled line had belt hp=0).
- The cap is stale nowhere: `static` exceeds 20x `obsDps` on 218 of 227; the guard already tests `min(static, obsDps)`. Median life at refusal 37-42, obsDps median 7-8 (window HitWindow 5 s, gross loss, at least 1 s span).

## Terms against a measurement
Exposure 4.0 s sits above the measured whole-trip p75 3.5 s (median 2.6 s; S, safereplay-2026-12-18 Table 2) and double counts click+walk as cast+walk (docs/portalcast.md). Nothing in these arms measures a trip (no trip-time line), so no term is shown wrong here beyond that.

## Options and numbers (replayed from the lines, rounding of integer obsDps gives noise of about 6 lines per arm; the current rule "allows" 7/6/6, so read differences)
| rule | allowed of 93/78/56 | refusals per vh (3 arms) |
|---|---|---|
| now: 4.0 s, 50% | 7/6/6 (rounding) | 3.27 / 2.84 / 2.20 |
| 3.5 s (p75, mode 3 exposure), 50% | 29/18/24 | 2.25 / 2.18 / 1.26 |
| 4.0 s, 60% | 35/23/25 | 2.04 / 2.00 / 1.22 |
| 3.5 s, 60% | 46/31/33 | 1.65 / 1.71 / 0.91 |
Survival proxy (U, weak): `character died` within 1 s wall (about 14 virtual s) after a would-be-allowed line: 3.5 s/50%: 1/1/0 of 29/18/24; 3.5 s/60%: 1/1/0 of 46/31/33. That is a time coincidence, not attribution; no trip outcome is logged for a refused cast.

## Proposal (owner decision, bot lane patch; not applied)
1. `bot.portalTripMs` 3500 used by mode 0 (retire cast+walk sum) or promote `bot.castGuardMode` 3: gets two of three arms under 2, the third at 2.2. It equals the measured p75, so it is a measurement, not a label.
2. Adding `bot.portalLifePct` 60 brings all three under 2 (1.65/1.71/0.91) but loosens the life line; owner call.
3. Or count gate 3 per episode that ends without leaving (15 percent here): redefinition, owner call.
4. Lab re-read: a sorc-b group at the chosen setting, refusals per vh plus deaths within 5 virtual s of an allowed cast (needs a trip outcome line; card for the lab).

Guard code unchanged: no repeat, no wrong term and no stale cap was found inside it.
