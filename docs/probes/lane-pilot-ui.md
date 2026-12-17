# ui lane pilot: record for the go/no-go table

> status: record written 2026-12-17 from git, the CI run list, the merge queue store and the lane supervisor files, for card uipilot (TASK-74484). It states numbers and which criteria they meet; it gives NO go or no-go: the owner decides (proposal section 10, "who verifies"). Every figure carries a tag: VERIFIED (a command named beside it was run in this job and printed it) or UNVERIFIED (read from a note, or not derivable). A criterion that could not be measured is shown as UNKNOWN, which the proposal counts as no-go.

Source of the criteria: the "proved end to end" table in [lanes-proposal-2026-12-14.md](../research/lanes-proposal-2026-12-14.md), section 10 (eight criteria). Main at the time of writing: `f9e535548` (`git log -1 origin/main`).

## 0. Method and limits

- Window. The pilot cards are the cards whose front matter has a `lane-ui` label line AND whose `branch:` was merged to main as a first-parent merge commit on or after 2026-12-14 00:00 local. Command (VERIFIED): `git log origin/main --first-parent --since=2026-12-13T12:00 --reverse --format='%H|%cI|%P|%s'`, subjects matched against `Merge agent/<branch>`, joined to the cards by `branch:`. Result: **54 merge commits on 52 branches** (two branches merged twice: `agent/goldenslinux`, `agent/uiwirecheck-empty`).
- Lanes of a merge. For each merge the changed files are `git diff --name-only <first parent> <merge>`, each classified by `python3 -I tools/lanes/check.py --files <paths>` (the manifest on main). "ui touching" means at least one changed file is in the ui lane (VERIFIED). **48 of the 52 branches touch the ui lane**; the other 4 (`uiresp`, `uirespread`, `uiartsrc`, `uiherofit2`) are docs (commons) or card-only branches that carry the label; `uiwirecheck-empty` and `goldenslinux` have one card-only merge and one ui-touching merge. Rows without `ui` in the lanes column of the table show them.
- CI verdict per merge. No pilot merge commit has a CI run of its own: the queue pushes the merge plus generated commits, and `ci.yml` runs on the pushed head; 485 of 786 runs since 2026-12-14 were cancelled by a newer push (VERIFIED: `gh run list --workflow ci.yml --limit 1500 --created '>=2026-12-14' --json ...`). So the verdict recorded for a merge is its "covering run": the first run with a conclusion of success or failure whose head is the merge commit or a later first-parent commit. This is a derived mapping, not a per-merge check. The merge queue's own gate result is recorded separately in section 2.
- The `ui` job in `ci.yml` is `continue-on-error: true` and no job needs it (comment in `.github/workflows/ci.yml`, VERIFIED by reading it), so a red `ui` job leaves the run green. It was added on 2026-12-14 17:55 (`git log -- .github/workflows/ci.yml`).
- Pilot start. The ui lane file (`lanes/ui/CLAUDE.md`, card laneui) merged 2026-12-14 21:16 (row 3 below). The lane lead session ran under the lane supervisor from 2026-12-16 13:44 local (section 3, criterion 7). Both are inside the window above; which merge was produced by a lane session and which by a one-off worker is UNKNOWN (the merge commits do not record it).

## 1. Volume (acceptance criterion 1; table criterion 1)

Commands: see section 0 for the merge list; the table is that list joined to the cards, plus one CI run per row. Counts (VERIFIED):

| Figure | Value |
|---|---|
| Cards with a `lane-ui` label line whose `branch:` merged in the window (`backlog/tasks`, `backlog/completed`) | 66 cards on the 52 merged branches |
| Merge commits since 2026-12-14 00:00 | 54 |
| Branches touching the ui lane | 48 |
| Calendar days with at least one such merge | 4 (2026-12-14: 11, 2026-12-15: 4, 2026-12-16: 38, 2026-12-17: 1 so far, all merges of the 54) |
| First and last merge of the set | 2026-12-14 12:22 (`a27f90f38`) to 2026-12-17 00:23 (`9081e3926`), 60 hours |
| Covering CI run verdict | 54 of 54 `success`; 0 `failure` |

Twenty merged: met on any reading (48 branches touch ui; 52 carry the label). Three days: the merges span four calendar dates but 60 hours between the first and the last, so "at least three days" is met by dates and not by elapsed time; the owner reads which one is meant. The cards of the set are the 54 rows below.

### 1.1 Every pilot merge

Columns: merge commit (first-parent merge on main), branch, cards (TASK ids), lanes touched (`tools/lanes/check.py --files`), covering CI run id and its verdict, and the verdict of the `ui` job in that run (`gh run view <id> --json jobs`; `skipped` means the run's diff did not touch ui, `absent` means the job did not exist yet). VERIFIED for the merge, branch, cards, lanes and run ids; the run-to-merge mapping is derived (section 0).

| # | Merged (local) | Merge commit | Branch | Cards | Lanes touched | Covering CI run (id) | Run verdict | ui job |
|---|---|---|---|---|---|---|---|---|
| 1 | 2026-12-14 12:22 | a27f90f38 | agent/uilinux | 74457 | board+ui | 49347087415 | success | absent |
| 2 | 2026-12-14 20:07 | 6f5f2e3a3 | agent/vaultglow | 74462, 74461 | board+ui | 49435413865 | success | failure |
| 3 | 2026-12-14 21:16 | 2b32ce8e8 | agent/laneui | 74479 | board+commons+ops+ui | 49445393141 | success | failure |
| 4 | 2026-12-14 21:42 | 07f090d95 | agent/ui110a | 74513 | board+ui | 49449700564 | success | failure |
| 5 | 2026-12-14 22:06 | ba2042d32 | agent/uibuilddoc | 74518 | board+ui | 49452516260 | success | failure |
| 6 | 2026-12-14 22:07 | b822dbb3d | agent/uiwirecheck-empty | 74520 | board | 49452516260 | success | failure |
| 7 | 2026-12-14 22:10 | 336fc2d32 | agent/uiwirecheck | 74482 | board+ops+ui | 49453605414 | success | skipped |
| 8 | 2026-12-14 22:10 | 29a4c38e9 | agent/uitest23 | 74521 | board+ui | 49453605414 | success | skipped |
| 9 | 2026-12-14 22:10 | c2ea5ca5b | agent/uivaultclose | 74522 | board+ui | 49453605414 | success | skipped |
| 10 | 2026-12-14 22:31 | d2a75190f | agent/goldenslinux | 74523 | board | 49455740593 | success | skipped |
| 11 | 2026-12-14 23:09 | a34e7b19b | agent/goldenslinux | 74523 | board+ui | 49460809248 | success | skipped |
| 12 | 2026-12-15 00:37 | 7afc2e50d | agent/wirelines | 74538 | board+ui | 49472575919 | success | success |
| 13 | 2026-12-15 09:17 | c67695007 | agent/uiwirecheck-empty | 74520 | board+ui | 49560961618 | success | success |
| 14 | 2026-12-15 10:18 | 8a071c973 | agent/uinotice | 74558 | board+ui | 49575580879 | success | skipped |
| 15 | 2026-12-15 17:07 | cc066bcf7 | agent/uidocbuild | 74576 | board+ui | 49659538183 | success | success |
| 16 | 2026-12-16 12:19 | aa408f47b | agent/uiwords | 74627 | board+ui | 49857818959 | success | skipped |
| 17 | 2026-12-16 12:23 | ba083e553 | agent/uiresp | 74629 | board+commons | 49858953331 | success | skipped |
| 18 | 2026-12-16 12:52 | 5767ad006 | agent/uimercwords | 74639 | board+ui | 49864728073 | success | success |
| 19 | 2026-12-16 12:59 | 57f5a61f2 | agent/uiicon | 74625 | board+ui | 49866906147 | success | skipped |
| 20 | 2026-12-16 13:20 | 4689f6e17 | agent/uibuilds | 74630 | board+ui | 49871400439 | success | success |
| 21 | 2026-12-16 13:20 | 637a48fb5 | agent/uireplaychar | 74638 | board+ui | 49871400439 | success | success |
| 22 | 2026-12-16 13:41 | 41952f7a9 | agent/uiskills | 74649 | board+ui | 49876931539 | success | skipped |
| 23 | 2026-12-16 14:06 | f29b3d6c3 | agent/uigamelook | 74632 | board+ui | 49880581369 | success | success |
| 24 | 2026-12-16 14:07 | 6b0e49c16 | agent/uirespread | 74662 | board+commons | 49880581369 | success | success |
| 25 | 2026-12-16 14:18 | fd00f8be0 | agent/uirow20 | 74624 | board+ui | 49883056679 | success | success |
| 26 | 2026-12-16 14:30 | 277546d46 | agent/uireplaybuild | 74652 | board+ui | 49886493589 | success | success |
| 27 | 2026-12-16 14:56 | eea4c9247 | agent/uiresp2 | 74663 | board+ui | 49891589551 | success | skipped |
| 28 | 2026-12-16 15:08 | e892e4e4f | agent/uireplayskills | 74657 | board+ui | 49893264987 | success | success |
| 29 | 2026-12-16 15:18 | c1765eed6 | agent/uiresp3 | 74664 | board+ui | 49896262362 | success | success |
| 30 | 2026-12-16 15:25 | 5fa2d7fef | agent/mercfieldsui | 74645 | board+ui | 49897851447 | success | skipped |
| 31 | 2026-12-16 15:29 | 3d92a4db1 | agent/uiresp4 | 74665 | board+ui | 49897851447 | success | skipped |
| 32 | 2026-12-16 15:51 | db9596469 | agent/uiresp5 | 74666 | board+ui | 49902697740 | success | skipped |
| 33 | 2026-12-16 15:51 | fa70c6a3b | agent/uiresp7 | 74668 | board+ui | 49902697740 | success | skipped |
| 34 | 2026-12-16 15:58 | 4a235d66f | agent/uiresp6 | 74667 | board+ui | 49904503790 | success | success |
| 35 | 2026-12-16 15:58 | 5deebad4b | agent/uiresp8 | 74669 | board+ui | 49904503790 | success | success |
| 36 | 2026-12-16 16:21 | 92ab4b8b4 | agent/uiskilltabs | 74660 | board+ui | 49908196881 | success | success |
| 37 | 2026-12-16 16:21 | ec57a5c1a | agent/uiresp9 | 74670 | board+ui | 49908196881 | success | success |
| 38 | 2026-12-16 16:33 | 64b05ec3f | agent/uibuildsload | 74682 | board+ui | 49910361884 | success | skipped |
| 39 | 2026-12-16 16:50 | cabe0bba3 | agent/uiartsrc | 74633 | board+commons | 49914010568 | success | success |
| 40 | 2026-12-16 16:52 | 371f8a071 | agent/uiscrollcompact | 74683 | board+ui | 49914010568 | success | success |
| 41 | 2026-12-16 17:21 | b2a825a2b | agent/uishotwait | 74687 | board+ui | 49919971215 | success | success |
| 42 | 2026-12-16 17:21 | 368b338f0 | agent/uiartguard | 74689 | board+ui | 49919971215 | success | success |
| 43 | 2026-12-16 17:35 | fdc6a12c7 | agent/uirespbuilds | 74693 | board+ui | 49922364059 | success | success |
| 44 | 2026-12-16 17:48 | 9304282d6 | agent/uiarthero | 74691 | board+ui | 49924802802 | success | success |
| 45 | 2026-12-16 18:05 | 5e18c9177 | agent/uirespsections | 74695 | board+ui | 49927858393 | success | success |
| 46 | 2026-12-16 18:14 | 9a5e465de | agent/uiarthero2 | 74697 | board+ui | 49930742782 | success | skipped |
| 47 | 2026-12-16 18:43 | 58e0146e7 | agent/uiarthero3a | 74702 | board+ui | 49934393084 | success | success |
| 48 | 2026-12-16 19:30 | 52464f6ff | agent/uiarthero3 | 74704 | board+ui | 49942056054 | success | success |
| 49 | 2026-12-16 20:10 | 27a4ab85c | agent/uiarthero4 | 74707 | board+ui | 49948255127 | success | success |
| 50 | 2026-12-16 21:34 | 41b5671cd | agent/uicharsui2 | 74626 | board+ui | 49960521979 | success | success |
| 51 | 2026-12-16 21:45 | 80e648b74 | agent/uiherofit2 | 74623 | board | 49962997131 | success | failure |
| 52 | 2026-12-16 21:52 | 5f7c1f488 | agent/uireplaychunk | 74713 | board+ui | 49962997131 | success | failure |
| 53 | 2026-12-16 22:30 | ddc659075 | agent/uigatesbuilds | 74753 | board+ui | 49968993896 | success | skipped |
| 54 | 2026-12-17 00:23 | 9081e3926 | agent/herostatui | 74782 | board+ui | 49984065971 | success | failure |

## 2. The numbers of the go/no-go table (acceptance criterion 2)

### 2.1 Lane escapes (criterion 2: 0 branches outside ui, commons and their own card)

Command: for each of the 54 merges, `python3 -I tools/lanes/check.py --files <changed paths>` and the card check `check.card_warn()` imported from `tools/lanes/check.py` over the 66 pilot card files (VERIFIED).

- WARN "branch touches two code lanes besides core": **2**. Both are the pilot's own tooling: `agent/laneui` (the ui lane file, touches `lanes/` which the manifest puts in ops, plus ui) and `agent/uiwirecheck` (the wire check, touches `tools/` which is ops, plus ui). Row 3 and row 7.
- WARN "label lane-ui but owns: paths are in another lane" over the 66 card files: **0**.
- Branches that changed a path outside ui, commons and board (a card of their own counts as board): **2** (the same two). No pilot branch changed an api, bot, core, lab or ship path. Board paths (cards and the generated shared files) are counted as allowed, as the criterion's "their own card" implies; the two exceptions are ops paths.
- Whether those two count against criterion 2 depends on whether "the pilot's own tooling" is outside the rule: the card text (Description) says nothing outside `ui/` and the pilot's own tooling moves. Both are the tooling. Not decided here.

### 2.2 Cards that needed an api card first, and their wait (criterion 3)

Command: for each pilot card with `dependencies:`, the dependency card with a `lane-api` label and its branch's merge time (`git log` first-parent subjects), against the ui card's merge time. Timestamps are local; card creation is in UTC in the card and was converted. VERIFIED from the card files and `git log`.

| ui card | api card (branch) | api merged | ui merged | ui merge minus api merge |
|---|---|---|---|---|
| 74482 uiwirecheck | 74481 wirepin (`board-20261214b`) | 2026-12-14 22:53 | 2026-12-14 22:10 | -42 min (ui merged first) |
| 74520 uiwirecheck-empty | 74519 wirepin2 (`wirepin2work`) | 2026-12-15 00:13 | 2026-12-15 09:17 | 544 min |
| 74638 uireplaychar | 74636 uishotschar | 2026-12-16 12:55 | 2026-12-16 13:20 | 25 min |
| 74652 uireplaybuild | 74651 uishotsbuild | 2026-12-16 13:57 | 2026-12-16 14:30 | 34 min |
| 74657 uireplayskills | 74656 uishotsskills | 2026-12-16 14:56 | 2026-12-16 15:08 | 12 min |
| 74645 mercfieldsui | 74644 mercfieldsapi | 2026-12-16 14:30 | 2026-12-16 15:25 | 54 min |
| 74660 uiskilltabs | 74659 skilltabapi | 2026-12-16 15:33 | 2026-12-16 16:21 | 48 min |
| 74782 herostatui | 74781 herostatapi | 2026-12-16 23:50 | 2026-12-17 00:23 | 33 min |

- Cards that needed an api card first: **8** (7 of them merged after their api card; row 1 merged 42 minutes before its api dependency, so the listed dependency was not enforced for that pair). Median of the other seven: 34 minutes after the api merge; range 12 to 544 minutes (VERIFIED arithmetic on the table).
- "The wait" measured from the ui card's creation to the api card's merge (the time the ui card was blocked) is in the card files (`created_date`); it is not given here because card creation is the batch time, not the time the ui lane became ready: UNKNOWN as a wait.
- No ui branch edited an api path: the lanes column of the table shows no `api` on any ui-touching row (VERIFIED). The api cards (`herostatapi` and the others) are not in the pilot set.
- herostatui (74782) also waited on a bot card (74780 herostatbot, through 74781); that chain is bot, api, ui and is in the card files.

### 2.3 ui job verdicts (criterion 5)

Command: `gh run view <id> --json jobs --jq '.jobs[]|[.name,.conclusion]|@tsv'` for the 42 distinct covering runs of the 54 merges (VERIFIED). Of the 48 ui-touching merges' covering runs: `ui` job success 25, failure 6, skipped 16, absent (job not yet in `ci.yml`) 1. All 54 runs concluded `success` because the `ui` job is non-blocking. The 6 failures are on rows for `vaultglow`, `laneui`, `ui110a`, `uibuilddoc` (all 2026-12-14, the first day of the job and before the Linux goldens existed, card goldens-linux), `uireplaychunk` and `herostatui` (2026-12-16 and 2026-12-17). The cause of each failure was not read: UNKNOWN.

The criterion asks that the ui job ran on every pilot merge that touched `ui/` and that Go steps were skipped for ui-only diffs. The covering-run mapping cannot show that for each merge: 16 of 48 covering runs report the `ui` job skipped, which is what a later push without ui changes would show, but it is also what a missing ui run would look like. Per-merge: UNKNOWN. Go steps skipped for ui-only diffs: the `test` job succeeded in all 54 covering runs, so it did not fail, but whether it was skipped was not read: UNKNOWN.

The merge queue's own record for the 54 entries (`queue.jsonl` in the merge queue's store, read only): 54 `merged`, all with 1 attempt and exit 0; the CI field reads `green` 35, `green (via ...)` 2, `superseded` 17 (a newer push replaced that run, not a failure). VERIFIED by reading the store.

### 2.4 Main red minutes caused by a pilot merge (criterion 4)

Command: `gh run list --workflow ci.yml --limit 1500 --created '>=2026-12-14'`, conclusion `failure`, mapped to the first-parent commit of its head (VERIFIED). Four failed runs in the window, all in the `test` job: `f18bedd52` (areavault-knobs, 2026-12-14 19:57), `4bf936f65` and `2d53a94e8` (owner-applied workflow edits, 2026-12-15 18:22 and 18:51) and `20e3de7ef` (runnerharden, 2026-12-15 18:54). None of the four is a pilot merge or lies in a pilot merge's covering-run chain: the covering run of every one of the 54 pilot merges concluded success. Red minutes caused by a pilot merge: **0** (derived from the covering-run mapping; a failure masked by a cancelled run would not show). The failed `test` job ran 11 to 12 minutes in each of the four runs (job start to end); how long main stayed red by the merge queue's own marker was not read: UNKNOWN beyond the run list.

### 2.5 Throughput (criterion 8)

Command: all first-parent `Merge agent/*` commits per local date whose diff touches a ui-lane path (not only `lane-ui`-labelled ones), `git log origin/main --first-parent --merges --since=2026-12-11` plus `check.py` match per file (VERIFIED):

| Date | 12-11 | 12-12 | 12-13 | 12-14 | 12-15 | 12-16 | 12-17 (to 09:22) |
|---|---|---|---|---|---|---|---|
| ui-touching merges | 7 | 14 | 40 | 14 | 4 | 35 | 1 |

The proposal quotes 6, 14 and 32 for the three days before (tag S there); the command here gives 7, 14 and 40, mean 20.3; 70 % of that is 14.2. Pilot days: 14, 4 and 35 over 12-14 to 12-16 (mean 17.7, above 14.2); counting the partial 12-17 as a fourth day the mean is 13.5 (below 14.2). The result depends on the day count. Neutral: met on three full days, not met on four calendar days.

## 3. Lane session restarts and what they read (criteria 6 and 7)

Evidence available read-only: the supervisor's per-lane files in the coordinator's cache directory (`ui.boot.txt`, `ui.launches`, `ui.pid`) and the ui lane's handoff files (live file plus two rotated history files).

- `ui.boot.txt` (VERIFIED, read): the text every supervised start gives the lane session: read the lane handoff file and the board (`backlog task list -l lane-ui -s "To Do" --ready --plain`), then start the loop from the loop prompt file if it exists, else "per lanes/ui/CLAUDE.md". This is what a restart read by design.
- The ui handoff's rotated history contains one supervisor line, `supervisor(ui): start; fresh lane-ui in ...`, at 2026-12-16 18:44 UTC (13:44 local); `ui.boot.txt` itself is dated 2026-12-16 13:44:46. That is the only recorded supervisor start for ui: **1**.
- Handoff generations (VERIFIED, file timestamps): rotated history written 2026-12-16 19:58 and 22:18 local, live handoff last written 2026-12-17 09:08, whose header says the session is past the soft cap and a fresh one is due. The older history file is titled "second session; lane moves under the supervisor", so a first, unsupervised ui session existed before 2026-12-16.
- Counted restarts (supervisor starts or a documented fresh session resuming from the handoff): **UNKNOWN**. The launch counter files are empty (the counter is rolling per hour) and the supervisor log does not persist the restart events outside that one line. The handoff files suggest at least two session boundaries on 2026-12-16 to 2026-12-17 (the two rotations) but do not prove a restart happened at each, nor that each resumed without asking the owner anything: UNKNOWN for both.
- Criterion 6 (`/memory` shows `lanes/ui/CLAUDE.md` in every lane session, pasted into the record): not derivable from git or the files read; no paste exists in the handoff files: UNKNOWN.

## 4. check.py and lanegraph for the pilot window (acceptance criterion 3)

Commands (VERIFIED, run in this job on `f9e535548`): `python3 -I tools/lanes/check.py` (exit 0, every tracked file has a lane, no WARN on the clean tree); `python3 -I docs/research/lane-drafts/lanegraph.py --manifest tools/lanes/lanes.tsv --since 2026-12-14` and the same with `--since 2026-11-14` as the baseline the proposal used. The lanegraph tool is the proposal's draft; it is read-only. Run with the real manifest, `files no rule matches: 0`.

Pilot window (2026-12-14 onward, whole repo, not only the pilot branches):

| Measure | Pilot window | Since 2026-11-14 (baseline) |
|---|---|---|
| Branches merged, one lane or a lane plus core | 140 | 1,270 (1,193 + 77) |
| Branches touching two or more code lanes besides core | 14 | 386 |
| Code branches | 154 | 1,656 |
| ui branches that stay inside the ui lane | 50 of 53 | 108 of 123 |
| api branches that stay inside the api lane | 13 of 16 | 138 of 333 |
| bot branches that stay inside the bot lane | 26 of 31 | 599 of 905 |
| Split-needing combinations, the largest | ops+ship 5, ops+ui 3, api+bot 2 | api+bot 146, bot+lab 96, ops+ship 27 |
| Commits touching two code lanes | 12 (api+bot 1) | 449 (api+bot 201) |

- The api number: 13 of 16 api-touching branches stayed inside api, 3 did not (VERIFIED, lanegraph section 6). The proposal's reason for the pilot to re-measure the api and bot seam (section 3, "10 of 14 branches touching `internal/watch` Go were api only") is met by this: api and bot together appear in 2 branches (api+bot=2) in the window, against 146 in the 30-day baseline. The window is short and ui-heavy (the ui lane and its api sibling were the active ones), so the drop is partly a change in what was worked on: UNVERIFIED as a cause.
- The bot number: 26 of 31 bot-touching branches stayed inside bot; one bot+lab, one bot+ops and one bot+ops+ship combination.
- Import edges (lanegraph sections 2 and 3): 10 layering violations among `internal/` packages, the same ten as the proposal's draft (`bot -> api` 3, `bot -> lab` 2, `ship -> api` 2, `lab -> ship`, `ship -> bot`, `api -> ship` 1 each); ui has 0 Go edges in either direction (VERIFIED, unchanged).

## 5. Summary against the eight criteria (neutral; no go or no-go)

| # | Criterion | Number found | Status |
|---|---|---|---|
| 1 | Volume: 20 lane-ui cards merged over at least 3 days | 52 branches, 54 merges, 48 touching ui; 4 calendar dates, 60 hours first to last | Met on count; days met by date, not by elapsed hours |
| 2 | Lane escapes: 0 outside ui, commons and the card | 2 branches, both the pilot's own tooling (ops paths); 0 card-label warnings | Not met on a strict reading; met if pilot tooling is exempt (owner reads) |
| 3 | Wire link: at least 1 ui card waited on an api card, both merged, no ui branch edited an api path | 8 pairs; 7 merged after their api card (12 to 544 min), 1 before; 0 ui branches changed an api path | Met |
| 4 | Main green: 0 minutes red from a pilot merge | 0 pilot merges in a failed run chain; 4 unrelated failed runs | Met by the run list; queue-side red minutes not read |
| 5 | CI: ui job ran on every ui-touching pilot merge; Go steps skipped for ui-only diffs; verdicts recorded | verdicts recorded for 48 (25 success, 6 failure, 16 skipped, 1 absent); per-merge run not provable | Unknown for the per-merge claim; verdicts recorded |
| 6 | The lane file loads (`/memory` pasted) | none found | Unknown |
| 7 | Restart: at least two, resumed without asking the owner | 1 supervisor start recorded; at least 2 handoff rotations | Unknown |
| 8 | Throughput: not below 70 % of 12-11 to 12-13 mean (14.2 a day) | 14, 4, 35 (mean 17.7 over three full days); 13.5 over four dates | Met on three days, not on four dates |

Per the proposal, a criterion that was not measured counts as no-go; criteria 5, 6 and 7 are the ones not measured. The independent read by a reviewer agent and the owner's reading come after this record.

## 6. What this record did not derive

- Which pilot merges were produced by a lane session: not in the commits.
- Counted lane session restarts and what each read: only the supervisor's boot text and one start line exist.
- `/memory` evidence for the lane file: not written down anywhere read.
- Per-merge `ui` job result: the queue pushes a head that is not the merge commit and newer pushes cancelled 485 of 786 runs.
- The cause of the six red `ui` jobs.
- Red-main minutes by the queue's own marker (only the CI run list was read).
