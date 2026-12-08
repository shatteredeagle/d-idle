# Design review of the build pages, 2026-12-07

> status: review, no code changed. Wireframes (private artifact, before pictures beside each redesign): https://claude.ai/artifact/YTw7VLiGTVbce3LFP1tSzw . Method: `tools/uishots serve` on origin/main (ebda1f185), loopback only, Sorceress and Paladin fixtures, headless Chromium at 390 and 1280 px; pictures and DOM probe in `~/.cache/uiaudit/build-review/` (not committed). Tags: V = seen in a picture, the probe or a file; U = unverified. Nothing was seen on a live hero (U for all live behaviour).
> Scope: the plan step of Setup, the plan card on Policy, and Skills with its Tree, Points, Build and Loadout tabs. Already decided and not reopened: [ADR 0034](../adr/0034-no-live-questions.md), [ADR 0035](../adr/0035-one-system-mode-keyed-variables.md), [ui-inspiration-decisions-2026-12-06](../design/ui-inspiration-decisions-2026-12-06.md), [ui-audit-2026-12-07](ui-audit-2026-12-07.md).
> Fixture gaps, not product findings: the viewer has no `/api/plans` and no `/api/setup/gamecheck` (404; the Setup pictures feed the real catalogue rows through a browser route stub), skills are named S1.., and the header, Points and Loadout fixtures show three different heroes.

## Five-second test (V)

| Page | What a new player gets | Must decide | Cannot find |
|---|---|---|---|
| Setup, plan step | four near-identical cards and a preselected "My own points" | a plan for the whole hero from one sentence each | what a plan does in play, how far it reaches, how plans differ |
| Policy, plan card | name, style, a proof sentence | nothing | progress, a way to open or change the plan |
| Skills, Tree | a legend and thirty equal tiles, "unspent points: 2" | whether to spend by hand on a plan hero | which tiles the plan wants, which is next |
| Skills, Points and Build | disabled plus buttons with a developer sentence; state paragraph and star cards | Autopilot, Auto-spend, build, variant | the leveling table (three taps deep, "First 3 levels") |
| Skills, Loadout | "Following: Example", "Make it mine", lanes | whether to edit a rotation never explained | one sentence on how the hero fights |

## Top 12 problems, ranked

| # | Problem | Sev | Evidence (V) |
|---|---|---|---|
| 1 | No page shows the plan as a road: the table, the next point and the skills at 12/18/30 are only a collapsed "First 3 levels" inside Details | blocks | build-details-locked-paladin-390, `web/buildcards.js` variantNode |
| 2 | Setup preselects "My own points"; pressing Next gives a hero that banks points (against ADR 0034 item 3) | blocks | setup-plan-sorceress-390, `web/characters.js` (`plan: ''`) |
| 3 | Plan cards cannot be told apart: same style words, the same "Not measured on a played hero yet." on all, class name in every title | blocks | setup-plan-sorceress-390, setup-plan-paladin-390 |
| 4 | Star ratings, pros and cons on the Build tab (labelled Estimate, a different four rows per card) contradict decision 5 of 2026-12-06 | blocks | build-paladin-1280, build-details-sorceress-390 |
| 5 | Six words for one thing (plan, build, variant, plan table, table id, "the build says") and two switches for one (Autopilot on Points, Auto-spend on Build); "waiting for you" while autopilot is on | blocks | points-locked-paladin-390, build-locked-paladin-390 |
| 6 | Developer text: "Locked to paladin-normal30", "this backend has no stat verb: no backend is wired", "tuning knobs", "respec command of the game, which is not built yet", "Skill orders kept as data", "aim row if the skill has one, else the target's cell", "(account setting, off by default)" | confusing | points-sorceress-390, build-locked-sorceress-390, loadout-sorceress-1280 |
| 7 | The hero's state against the plan (on plan, held point, paused, blocked, off plan) has no fixed place; the shared header lost its band on these tabs | confusing | build-locked-paladin-390, first-skills-sorceress-390 |
| 8 | The Tree does not know the plan: no goal, no next mark; it invites hand spending; three trees stack to about 2,400 px on a phone | confusing | skills-sorceress-390 |
| 9 | Loadout opens as an expert editor, 3,100 to 3,300 px on a phone, 14 to 19 controls under 44 px, no plain summary | confusing | loadout-paladin-390, probe.json |
| 10 | Two risk dials: Policy Boldness and Loadout Survival (presets plus three sliders), against ADR 0034 item 5 | confusing | policy-sorceress-390, loadout-sorceress-1280 |
| 11 | Locked things: respec price without the gold balance or a button; "Apply: not yet earned" without a price; "tally" never explained and no balance | confusing | build-locked-sorceress-390, loadout-sorceress-390, policy-sorceress-390 |
| 12 | The community skill orders are one opaque "(experimental)" card per class for several selectable orders | polish | setup-plan-sorceress-1280, `internal/plandata/build-catalog.json` |

Also V: the Build tab's page title is "Points"; the Tree legend looks like checkboxes. Good and kept: stars had text equivalents, skill kinds carry a glyph as well as colour, no horizontal scroll at 390 px. Contrast was not measured (U).

## Redesign (wires in the artifact)

Skills becomes three tabs: **Plan** (new, default; Points and Build fold into it), **Tree**, **Fighting** (today's Loadout). One strip, the plan band (plan name, one of five states, level meter, next point), opens all three and the Policy card.

1. **Setup, plan step.** First vetted plan selected; short names; three "You will see" lines from the plan's own table at 12, 18 and 30; plan length and planned re-spends as chips; proof chip with states that differ; a compare table of facts; community orders folded; "No plan" last with its consequence.
2. **Plan tab.** Band; the road (past folded, you are here, next four, milestones, end of table and what follows); "Waiting on you" for held points; attributes as one row; other plans with the price of changing beside the gold balance. No stars.
3. **Tree.** Band; tree switcher with the game's tree names; "On my plan" filter; tiles with "now of goal", the next point marked, lock level in words; a sheet that says when the plan spends there; a spend button only when spending by hand.
4. **Fighting.** Three or four sentences on how the hero fights; greyed skills with a reason; scenario buttons; the editor behind one button; Survival removed from this page.
5. **Policy plan card.** The band plus "Open plan"; locked options show price and balance.

## Versus the field (ideas only; GPL sources not copied)

Read on 2026-12-07 unless marked. Maxroll D2 leveling guides: phases by level range with fixed blocks and the re-spend as its own step (take: the road, milestones, a visible re-spend; leave: gear checklists and prose). Maxroll D4 leveling guide: steps named by their trigger level. Maxroll Last Epoch list: tag chips and filters, no tiers on cards. Path of Building: readme read; specs, compare and node power from memory (U); take: mark the next point. Kolbot AutoBuild: a build is a level-keyed table (we have one and hide it). Kolbot-SoloPlay and SoloLeveling: the player names only the final build, phases are fixed. Not fetched (U): the Maxroll planners, Koolo (the 2026-12-06 note stands), in-game Last Epoch and Diablo IV screens.

## Backend data missing

| Endpoint | Missing |
|---|---|
| `GET /api/plans` | `shortName`, `group` (vetted, community), `default`, `milestones[] {clvl, text}`, `fromLevel`, `toLevel`, `continues`, `respecs[]`, `proof {state, text}`, `held[]`, community `orders[] {id, name, phase, switchAt}`, compare facts |
| `GET /api/hero/build` | `status` (on-plan, held, paused, off-plan, no-plan, blocked) with `reason`, `position {level, from, to}`, `next {clvl, skills, stats}`, `road[]`, `handoff {atLevel, label}`, a player-word `state.label` (never a table id), `respec.gold`, `respec.affordable`, `waiting` as code plus text |
| `GET /api/skills` | tree `name`, node `plan {goal, nextAt, next}`, `usable`, `desc` |
| `GET /api/hero/points` | `why` in player words or a code; one switch shared with `/api/hero/build/autospend` |
| `GET /api/loadout` | `summary[]`, per greyed slot `availableAt` or a reason code, `origin` plan or own, advisor `unlock {price, have}` |
| `GET /api/policy` | plan `status`, `position`, `next`, `href`; `tally {have}` |
| `tools/uishots` | fixtures for `/api/plans` and `/api/setup/gamecheck`, real skill names, one hero per class, held-point and off-plan states |

`/api/hero/plan` is the shadow rotation planner (`internal/watch/planapi.go`), so the road belongs on `/api/hero/build`.

## Build order (proposal; sizes are estimates, U)

| Order | Card | What | Hours | Owns |
|---|---|---|---|---|
| 1 | planfacts | plan facts in the catalogue and on `/api/plans`; Setup fixtures | 6 | `internal/plandata/catalog.go`, `build-catalog.json`, new `planfacts.go`; `internal/watch/setupapi.go`; new `tools/uishots/fixtures_setup.go` |
| 2 | planroad | status, position, next, road, handoff, gold on `/api/hero/build`; player words; one Auto-spend switch | 8 | `internal/points/autoalloc.go`, `plan.go`, `sheet.go`, `desk.go`, new `road.go`; `internal/watch/pointsapi.go`; `tools/uishots/fixtures_builds.go` |
| 3 | uisetupplan | page 1 | 4 | `internal/watch/web/characters.js`, `characters.css`, `characters.json` |
| 4 | uiplanpage | page 2, the plan band script, sub-tabs Plan, Tree, Fighting | 10 | `internal/watch/web/points.js`, `points.css`, `buildcards.js`, new `planband.js`; `internal/watch/pointsui.go`; `internal/points/buildcards.go`; `web/nav.json` |
| 5 | uitreeplan | page 3 | 6 | `internal/watch/web/skills.js`, `skills.css`; `internal/watch/skillsapi.go`, `skillsui.go`; `tools/uishots/fixtures_skills.go` |
| 6 | uifighting | page 4 | 8 | `internal/watch/web/loadout*.js`, `loadout.css`; `internal/watch/loadoutapi.go`, `loadoutpanels.go`, `loadoutui.go`; `tools/uishots/fixtures_loadout*.go` |
| 7 | uipolicyplan | page 5 | 3 | `internal/watch/policysheet.go` |

About 45 agent-hours. Cards 1 and 2 first; 3 to 7 in parallel after them. Cards 5 to 7 only load `planband.js`.

## Decisions for the owner

1. **Default pick at the plan step.** Recommendation: the first vetted plan (furthest proof, catalogue order on ties); "No plan" last.
2. **May a plan card say what the hero does at 12, 18 and 30?** Recommendation: yes, as "You will see" lines in on-screen words; skill names only on the road once the hero plays.
3. **How the community (SoloLeveling) orders appear.** Recommendation: a folded group under the vetted plans, each order by name with its phases and "not tested by us"; never preselected.
4. **Do stars, pros and cons leave the Build tab?** Recommendation: yes, now; the data stays in the catalogue and a rating returns only as a measured proof row.
5. **One risk dial or two?** Recommendation: Policy Boldness only; the Survival block leaves the Fighting page.

## Not done

No live run, no contrast or screen-reader pass, no click through the Choose confirm sheet (the capture missed it), prior-art pages listed above as not fetched.
