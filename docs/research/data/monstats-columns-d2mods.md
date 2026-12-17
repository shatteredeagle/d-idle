# MonStats columns flagged by our audits: what the d2mods guide says

> status: research note, card `monguide` (TASK-2084), 2026-12-17. Docs only. Wording is mine; only short phrases are quoted.

## Scope and honest limits

- Guide: the d2mods.info knowledge base article for MonStats.txt (article a=360) and, for `mGH`, MonStats2 (a=359).
- There is no local copy of the guide text in this repo (checked: `docs/research/priorart/` holds only notes). This run tried to fetch a=360 again: the direct request returned a bot-check page and the fetch tool returned HTTP 403. I did not try mirrors. So nothing below was re-read this session.
- Tags: **V-prior** = a previous card fetched the raw page and recorded the statement (`docs/research/priorart/phrozenkb.md`, V there; `engine-knowledge-2026-12-05.md`, V there). I carry it forward without re-reading, so it is **UNVERIFIED** here. **S** = earlier summarising-fetch line (`reading-round2-2026-12-05.md`). **J** = my judgment. "absent" = the earlier readers recorded that the guide has no entry (this is a negative from notes, itself UNVERIFIED).
- The flagged list comes from `engine-knowledge-2026-12-05.md`, section 4 "Other columns the audits flagged unknown", plus the guide-related columns in `phrozenkb.md` Q2.

## Column table

| column | guide meaning | tag | source note |
|---|---|---|---|
| `aip1`..`aip5` (and `aip6`..`aip8` where present) | per-difficulty parameters, in percent, handed to the AI code; what each one means depends on the AI id and the guide defers to a separate "AI Compendium" | V-prior, UNVERIFIED here | phrozenkb Q2; engine-knowledge section 4 |
| `aidel` | per-difficulty delay between AI ticks; lower is faster swings and casts; some AIs add their own delays | V-prior, UNVERIFIED here | phrozenkb Q2 |
| `aidist` | distance at which the AI activates; blank means 35, called "about one screen" in "cells" (unit looser than our measured 35 subtiles) | V-prior, UNVERIFIED here | phrozenkb Q2 |
| `threat` | rank used by target choice; higher is targeted first (example: Maggot Egg for a mercenary) | V-prior, UNVERIFIED here (S in round 2) | phrozenkb Q2; round2 |
| `DamageRegen` | life per frame is the column times max life divided by 4096 | V-prior, UNVERIFIED here; agrees with the D2MOO formula in engine-knowledge section 4h | phrozenkb Q2 |
| `El1`, `Elmode`, `Elchance`, `Eldur`, `Elmin`, `Elmax` and the `El` type names | no guide text recorded for these in the notes; the type names come from D2MOO `D2Combat.h:13-26`, not the guide | absent (UNVERIFIED negative) | engine-knowledge section 4 |
| `srvmissile` | the guide does not mention the column; D2MOO reads `wSrvMissileA`/`B` of the skill row | absent | engine-knowledge section 4 |
| `ToBlock` | monsters are capped at 75 percent block | V-prior, UNVERIFIED here | phrozenkb Q2 |
| `NoShldBlock` | a monster without a block mode can still block when the flag is set | V-prior, UNVERIFIED here | phrozenkb Q2 |
| `Crit` | chance to double damage | V-prior, UNVERIFIED here | phrozenkb Q2 |
| `coldeffect` | lower value slows more and lengthens chill; 0 makes the unit unfreezable | V-prior, UNVERIFIED here | phrozenkb Q2 |
| `Boss` with `Level`, `Level(N)`, `Level(H)` | on Nightmare and Hell the level follows the area unless Boss is 1, then the three level columns win; bosses ignore stun and take half Crushing Blow; a super unique boss gets 3 more levels | V-prior (phrozenkb) and S (round 2), UNVERIFIED here | phrozenkb Q2; round2 |
| resistance columns | per difficulty; 100 or more is immunity; 5 points of reduction per 1 percent above 100 | S, UNVERIFIED here | round2 |
| `mGH` (MonStats2, a=359) | flags choose which modes exist; "instant recovery for 0" is an inference from no get-hit mode, not stated outright | V-prior for the flag list, J for the reading | phrozenkb Q2 |

## Meaning for the fidelity card

- The guide gives usable text for `aidist`, `aidel`, `threat`, `DamageRegen`, `ToBlock`, `NoShldBlock`, `Crit`, `coldeffect` and the Boss/level rule. It gives nothing usable for `aip1..aip8` (the meaning is per AI: D2MOO enums, d2-recon catalogue, card 2083), and "absent" for the El columns and `srvmissile`.
- Only `DamageRegen` has a second source (D2MOO). The rest rest on one page. J: before any of them backs a PR or a bot rule, check it against the MonStats table data in the MPQ and a game.exe read.

## Re-verification recipe (when the page is reachable)

Fetch a=360 and a=359 with a normal browser session and compare each row above; change the tag to V only for rows you read. A mirror or archive copy needs the owner's go (this run was denied that fetch).

## Sources read this run

`docs/research/priorart/engine-knowledge-2026-12-05.md` (sections 4h, "Other columns"), `docs/research/priorart/phrozenkb.md`, `docs/research/priorart/reading-round2-2026-12-05.md` (section 4). The d2mods pages themselves: not read (blocked).
