# Why the portal cast guard refuses (threatobs, refuselog arm)

> status: research note, hero lane, 2026-12-25. Author: lane-hero lead. Tags: V = read from a log line or code in this worktree, U = not verified.

## Question
Card threatobs (75267) gates "portal casts refused under 2 per vh"; the arms showed 30 to 49 episodes per vh. The refusal line did not say whether the observed-damage cap (`CastGuard.incoming()`, `internal/resource/castguard.go`) was in effect. Card refuselog (75781) added `obsKnown`, `obsDps`, `static`, `exposureSec` and `lifeFrac` to the line (log only).

## Rule the guard applies (V, castguard.go)
`incoming = min(static, obsDps)` once a hit has been seen (`ObsKnown`); refuse when `incoming x exposureSec >= lifeFrac x life`. With `exposureSec` 6 and `lifeFrac` 0.5 the guard refuses at `obsDps >= life / 12`, not at `life / 6`. The logged `static` is the estimate before the cap, not the value tested.

## Evidence (V)
Lab arm log, night 2026-12-24 AF, `level.fresh-andariel-sorc-b`, seed 6113 (Fire Ball table), earned run of the refuselog branch. I did not open the Nova arm log.
- 730 "portal cast refused" lines carry the new fields; `obsKnown` is true on all of them, `lifeFrac` 0.5, `exposureSec` 6.
- In 730 of 730 the logged "expected damage N over 6.0 s" equals `obsDps x exposureSec` (within the integer rounding of `obsDps`). Example: expected 23 with `obsDps` 3 and `static` 432, life 31, limit 16. The cap is in effect on every refusal.
- Median life at refusal is 47.5; life is 60 or less on 479 of 730 lines. Refusals are a low-max-life hero taking a real 3 to 4 life per second.
- The lab reading of "obsDps at or above life/6 on 19 percent (Fire Ball) and 12 percent (Nova)" compared against the wrong threshold (life/6 instead of life/12), so it understated how often the observed rate alone reaches the limit.

## Conclusion
The refusals are observed exposure, not the static prior. There is nothing to bound; a "known observation outranks the static estimate" change is already the code. The Nova arm is not read here (U).

## Options (all existing knobs, none built; the first is the owner's choice of 2026-12-25)
1. Measure the real cast plus walk time (drill R3, a lab job). `bot.portalCastMs` and `bot.portalWalkMs` are 3000 each and documented as generous upper bounds (U); a shorter measured exposure shrinks `obsDps x exposureSec` directly.
2. Lower `bot.portalLifePct` (50 today): more casts allowed at low life, more risk of dying on the walk. Owner call.
3. Redefine the gate: count refusals only at life 60 or more, or per episode with life. Owner call; the gate text is in the threatobs card.

LEAVEFALL (cards 75265, 75461) stays gated on the outcome: each of its logged lines is a hero with a portal in the pack whose cast the guard refused.
