# Failed merge queue entries: triage 2026-12-10

> status: point-in-time triage; the queue itself (`tools/mergeq.sh list`) is the live source.

Read-only: no entry was dropped or retried. Sources: `tools/mergeq.sh list` and `status` (V, run 2026-12-10 EST), `git log`/`git merge-base --is-ancestor` against origin/main at c12e4a539 (V). Dates EST.

## Result in one line

All 8 failed entries are stale or superseded. None holds work that is missing from main in a form worth re-queuing. Recommendation: drop all 8 (coordinator's call; the tool is `mergeq drop`).

## Potion test

`nice -n 19 go test -p 1 ./internal/loot -run TestPotionWantNormalManaHeavyColumns -count=1` in a throwaway worktree off origin/main: `ok` (V, run today). It does NOT fail on main. It failed on 12-02 in #1971/#1973 because the branch's own test (and main then) expected a different belt: main later changed the test in 10c5b7c17 "belt4: loot test follows the Paladin 4-healing belt below clvl 23; dedicated divergence test" (V, git log -S). So the cause was a table (belt layout) change, not a flaky test or a live regression. The old entries were gated against a main in which the test and belt disagreed.

## Per entry

| Entry | Branch | Date | Recorded reason | On main by another route? | Rec |
|---|---|---|---|---|---|
| #1767 | agent/backlogstates | 11-29 | non-additive conflict, 8 files (backlog/config.yml, board.py, check.py, ...) | Yes: agent/backlogstates2 merged ("Queued and Verify statuses, dependencies, Definition of Done defaults rebuilt on the milestone code", 02a5c5c1d) | drop (stale) |
| #1895 | agent/cardsweep3 | 11-30 | conflict docs/live-checks.md; cardstate WARN no card carries the branch | Yes: agent/cardsweep3b merged (merge dd7a78894, carries 89ad741b9 "cardsweep3: close sorcguides...") | drop (stale) |
| #1898 | agent/respec1 | 11-30 | conflict docs/design/respec-2026-11-30.md | Yes: agent/respec1b merged (821d7c941, "review fixes"); main also has later respecgate2 | drop (stale) |
| #1971 | agent/paldiffs | 12-02 | gate go-whole failed: TestPotionWantNormalManaHeavyColumns | Yes: palroute merged "own the carried paldiffs files" and "Merge agent/paldiffs into palroute"; the loot test was fixed by belt4 (10c5b7c17). Branch tip 2ba4846e8 (test encodes the v2 belt) is not an ancestor, but main's test is the newer one | drop (superseded) |
| #1973 | agent/paldiffs | 12-02 | same gate failure, retry | same as #1971 | drop (duplicate) |
| #2352 | agent/questgatefix | 12-07 | conflict docs/act4.md | Yes: agent/questgatefix merged (0a7d501dd, bbcf4dd79 "board gates match the game"). Old tip 2a928e0c1 is an "invdrink: card fixes" commit; invdrinkfix merged separately (ef114b675) | drop (stale) |
| #2673 | agent/gateglobs | 12-10 | conflict release/gates.json | Yes: agent/gateglobs merged afterwards (6f410135b, 98a726132 "card id TASK-28317", a2032d8cd "narrow G2 and G5 evidence globs"). The branch ref no longer exists locally | drop (stale) |
| #2684 | agent/g2rejudge | 12-10 | branch tip 66fcba676 is not the expected 6d0483e16 (tip moved after queuing) | Yes: tip 66fcba676 is an ancestor of origin/main; merged via 5857ebd54, 752e5eb80. Branch ref gone | drop (stale) |

## How checked

- Reason text: `cd ~/code/d2lod-ops && tools/mergeq.sh status` (gate logs are `~/.cache/d2-mergeq/last-fail-<n>.log`; not opened, the recorded excerpt names the test) (V).
- Other route: `git log origin/main --oneline --grep=<branch>` and `git merge-base --is-ancestor <tip> origin/main` (V). Where the original tip is not an ancestor, the successor branch (`<name>2`, `b`, or a merge-from-main) is what merged; I did not diff every file, so "work present" for #1971/#1973 and #2352 rests on the successor merges and commit messages (S), not a content diff.

## Open questions

- Queue entries keep a pre-pin gate check that reads these old failures; dropping them also clears that noise.
- #1971/#1973 tip 2ba4846e8 touches only internal/loot/loot_test.go; if anyone wants it, it is now obsolete against belt4.
