# 0.1.8 readiness: where it stands (2026-12-11)

> status: snapshot, docs only. Plan: [cut-0.1.8-plan](cut-0.1.8-plan-2026-12-10.md). Notes: [0.1.8 draft](../releases/0.1.8-draft.md). Gates: `release/gates.json`, [ADR 0037](../adr/0037-release-gates-and-night-window.md). Classic 1.14d. Times EST.
> Tags: V = read or run today (command named), S = from the coordinator queue log or another doc, not rechecked, U = judgment.

## 1. Merged vs pending

V: `go run ./cmd/effcfg --app --check` on origin/main (`4192adb35`) prints `bfaf8094fdc6` (the 0.1.8 hash holds). V: `git ls-remote --tags origin` ends at `didle-v0.1.6`; there is no 0.1.7 tag yet, and `release/release.json` is still the 0.1.6 rc.

| item | state | evidence |
|---|---|---|
| Group 1 branches (w-hop, w-act2/3/4/5 chains, w-seals, w-stairs, w-park, w-tidy1, w-nophone, w-dualwield, w-whywait, w-lastchar, w-hirereader, w-apiadd2 and the rest) | merged (S: queue log "Group 1 queue complete") | cut plan section 1 is stale on this |
| w-brcount (Blood Raven own-exit counting) | merged (S: #2914) | V: it is in the 0.1.8 draft as a PENDING MERGE comment that must now be removed |
| sockpath (short control socket path) | merged (S: #2916; V: `git log` shows its merge) | same PENDING MERGE comment to remove |
| leanloop (lean hero from clvl 13 reaches far-below areas) | merged (V: `git log origin/main` shows `6beffb219`, merge `a0bce2c6b`) | S: the fix is PARTIAL: roads to some areas still need a portal scroll, so a lean hero without a portal does not get Dark Wood; effect on XP rate unproven until a measured run |
| flakes (d2dview pacing test, sni test) | NOT merged (V: `agent/flakes` is 2 commits ahead of origin/main: `b228e6fda`, `bd8f04d94`; S: the agent was stopped partway on the 11:06 load order) | test-only; the whole-repo verify saw exactly these two fail under load 39 and pass alone (S) |
| docs: 0.1.8 draft notes | merged but stale | needs: remove two PENDING MERGE comments, add leanloop (player wording: lean hero farms far-below areas from clvl 13), re-state Known limits after the night |
| 0.1.9 farm band data fix (Tamoe + Pit 2) | held, hash-changing (`bfaf8094fdc6` to `49fee03806f0`) | S: owner 11:50, goes to the 0.1.9 stack |

Whole-main verification (S: `docs/probes/main-after-group1-final-2026-12-11.md`): vet pass, effcfg pass, hygiene pass, didlebundle and d2d-container pass with a long TMPDIR; race skipped (owed), the two flaky tests above. Ship digest main `391b18840c62` vs rc `96788aa88162` (report-only in 0.1.8).

## 2. Gate evidence for 0.1.8

`gates.json` has `soaked_version` "0.1.6" and `ship_digest_blocking: false` (V). The cut sets `soaked_version` to 0.1.8, so every 0.1.6/0.1.7 soak file stops matching and each gate needs new files.

| gate | what 0.1.8 needs | what exists | gap |
|---|---|---|---|
| G1 Andariel 8/10 per class, shipping engine | a table on the cut bytes, or a written waiver | Nothing for 0.1.8. The 0.1.7 table is MISSING too (S: gate check for v0.1.7). Last drain: 6 Sorceress seeds ended clvl 15-17 in town, 0 kills, none started an Andariel fight. S: corrected diagnosis (`recert-time-budget`): clvl 18 needed 344,008 XP; seeds were 12.8k to 14.6k short, because 575 minutes at clvl 13+ went to the Blood Moor lean loop at about 6 XP/min. The farm band is two levels early or wrong for the area (data fix is 0.1.9) | tonight's drain (3 Sorceress slots, 00:00 to 08:30) tests the Blood Raven and lean fixes on the shipped hash. Best case a PARTIAL (3 rows, one class), not MET. No Paladin rows planned (U) |
| G2 Linux 8 h soak (rc-bound plus stand-in) | files named `linux-soak-0.1.8-rc-bound-*` and `-standin-*` with `GATE G2: MET` | 0.1.7: shipped-config PASS, stand-in PARTIAL (S: both stand-in soaks aborted at the h6 tripwire "Blood Raven not dead after 21600s, clvl 11"; tripwires 1-7 and 9 pass) | re-test on the new main: tonight's Linux soak. Pass means the Blood Raven counting fix lets the stand-in clear the tripwire. U: it is the first real test of w-brcount; a miss stays a miss |
| G3 Mac 8 h soak, final bundle | `mac-soak-0.1.8-*` | 0.1.7: run C PASS partial logs, stand-in run aborted at h6 as above (S) | one Mac M4 soak tonight on the shipped bundle; whether the shipped-config and stand-in runs can overlap on one box is U; two nights if not. The Mac host was at load 18.9 on 10 cores (S) |
| G4 Windows smoke, 30 min | `windows-smoke-0.1.8-*` | none for 0.1.8 | needs a Windows machine and the built bundle. The lab Windows host's ssh key is denied (S: queue log: the key is denied, owner must fix). Either the owner restores that key, or the owner runs `tools/winsoak.sh smoke` on their own PC. Cannot start before the bundle exists |
| G5 update drill 0.1.7 to 0.1.8, real client | `update-drill-real-*` MET for the 0.1.8 pair | none; the 0.1.7 drill is itself still pending the owner (S: owner checklist `cut-0.1.7-owner-checklist-2026-12-11.md`) | needs the 0.1.7 stable cut and published, then a 0.1.8 draft or rc with assets; owner steps on a real client |
| G6 offline release-file tests | the two shell tests pass | cheap, V that they exist in `gates.json`; not re-run here | run at the cut |
| G7 Baal unlock | `GATE G7: MET` in every `baal-unlock-*` file | 0.1.7 file says MET for detection, restart not claimed (S) | w-baalrestart: not on main (cut plan section 2c); the draft says "restart past Baal is not live-verified". Owner go still open; without it G7 stays as 0.1.7 |
| G8 release notes | `docs/releases/0.1.8.md` | draft only | cleanup in section 1, plus the G5 line after the drill |

## 3. Realistic order

1. Owner runs the 0.1.7 update drill, then the 0.1.7 stable cut (write the waivers for G1, G2/G3 stand-in, G5 per the owner checklist). 0.1.8 cannot start its G5 until this is published.
2. Tonight (00:00 to 08:30 Sat): drain 3 Sorceress slots, Linux soak (shipped and stand-in if capacity allows), Mac soak, Linux `-race` after 08:30. Load budget: one heavy job at a time on the worker host, nice 19 (S: owner rule).
3. Morning: read the results against section 2. Merge flakes (cheap, test-only). Remove the PENDING MERGE comments, add leanloop to the notes.
4. If the stand-in clears Blood Raven and heroes reach clvl 18, a second night for a fuller G1 (Paladin rows). If they still stall, 0.1.8 goes out with G1 waived again (section 4).
5. Cut 0.1.8 from the pinned main (rc first, then stable; plan section 4), G4 on a Windows machine, G5 drill with the owner.
6. 0.1.9 stack after the cut, in the order of `stack-0.1.9-conflict-map-2026-12-11.md` (S: hash-changing; it merges only after 0.1.8 is tagged).

U: nothing in 0.1.8 is verified live past Act 2; the earlier "T/U only" tags in the draft stand.

## 4. Risks

- G1 may stay waived. Heroes that stall below clvl 18 never start Andariel, so a MET table is unlikely tonight. If tonight shows the same pattern, the owner will face a second waiver for G1 in the morning, with the farm-band fix known to be 0.1.9 (hash change). A waiver is not in ADR 0037 (S: waiver page notes this).
- The leanloop fix is partial and its XP effect unproven: it may not lift the stall.
- The stand-in G2/G3 may fail again at Blood Raven if w-brcount changes only the loop and the hero still cannot clear her at clvl 11.
- G4 has no machine path until a Windows key is restored.
- G5 depends on the 0.1.7 cut, which depends on the owner's drill: any slip moves the whole 0.1.8 schedule.
- Night capacity: shared box, owner plays games; the run is stopped if the owner is playing (S). A stopped night yields no evidence.
- Flaky tests under load (flakes unmerged) can fail merge-queue or whole-repo gates.
- Hash must stay `bfaf8094fdc6`; any late merge re-checks with `env -u D2BOT_RUN go run ./cmd/effcfg --app --check`.

## 5. Owner decisions pending

From the queue log (S unless stated):

1. 0.1.7: drill result, and confirm waivers for G1, G2/G3 stand-in and G5 (waiver page lists five).
2. Potion policy: option A (fewer heal-only portal trips) for 0.1.9? Options B (mana ceiling) and C (leave) exist; the proposal says option A is recommended and D3 stays untouched.
3. Minimum-life gate for the new farm band row (Tamoe + Pit 2, clvl 14-17): the proposed floors are 126 life (caster) and 168 (martial), 9x and 12x the clvl-14 value from a rule tagged U; the patch notes that no stronger rule exists. Policy question for 0.1.9.
4. Windows host ssh key (denied): owner must restore it, or run the smoke on the owner's own Windows PC.
5. w-baalrestart: owner go to ship it (changes every managed start of a hero past Baal), and whether a lab character-select drill earns G7 MET.
6. G1 for 0.1.8: after tonight, accept a PARTIAL or waive again, or hold the release for another night.
7. rc first or stable direct for 0.1.8 (plan section 5; recommendation rc first, U).
8. Still open from the board: 8-of-10 Earned vs Verified plus 7/10 fallback, accepting cheated Act 4 mechanics runs as mechanics-only, next class.
