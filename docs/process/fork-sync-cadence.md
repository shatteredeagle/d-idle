# Fork sync cadence

> status: current (card forksync, 2026-11-23; amended by card forksyncdoc 2026-11-29: rule 2 and the mechanics; amended by card forkrule 2026-12-08: rules 1, 2 and 6, user rule "there is no decision to switch, we need to rebase and switch as a rule"). Keeps the private d2d fork close to upstream so a rebase stays small. Patches never go into this repo (GPL, docs/decisions.md); this page lists them by branch and file area only. Since 2026-11-29 a round is a PATCH QUEUE replay: one commit per topic, cut from the deployed line and cherry-picked onto upstream main by a script in the ops repo (`tools/fork/rebase.sh`, runbook `docs/fork-rebase-runbook.md` there); "Mechanical rebase" below is the older merge method, kept for history.

## Rules

1. Rebase the fork onto upstream main on a TIME rule, not a commit count: at most every 5 days, hard cap 7 (a base 5 days old with anything behind makes a round due; owner 2026-12-22, applied from card forkcad TASK-75345; Superseded 2027-01-01: the earlier 2-day wording), and earlier when upstream merged one of OUR PRs (the merge brings our own commit back through upstream; carry it once, not twice). Upstream lands about 100 commits a day, so a count trigger is always true and is only a size guard (behind > 400). The hard cap of 7 days is the longest gap, not the target. "Stay close to upstream" (owner 2026-12-30) was the go for one rebase round, not a new cadence (audit answer Q14, accepted 2027-01-01).
2. A read-only drift check (`tools/fork-drift.sh` in the ops repo) runs daily at 05:30 New York time from a user timer on the head box: fetch plus `git merge-tree`, no build. It watches the DEPLOYED line, named in one ops-repo file (`tools/fork/current-line`, updated by the rollout at switch time; before 2026-11-29 it watched the newest `didle/rebase-*` branch and missed the integration line). It writes `fork-drift.json` and a one-line `fork-sync.json` (behind, days since the base, carried commits, conflict forecast, newer lines not yet deployed, `rebase_due`) in the status folder. `rebase_due` is the coordinator loop's trigger. The escalation (one line in the coordinator-loop list, never in the user's needs-you list) is raised only when a round is due AND (behind > 400, the base is 3 days old or older, or the forecast is expensive); the phone push only when the base is older than 4 days (these thresholds predate the 5-day cadence, rule 1; UNVERIFIED whether the ops timer values changed to 5 and 7 days). The line closes itself on the next clean run. If `current-line` is never updated after a switch, the check keeps measuring the old line and stays due: updating it is part of the rollout.
3. (Older merge method, history.) The integration branch is `didle/rebase-YYYYMMDD`: upstream main merged into the newest integration branch (which already contains every patch branch below). Never rewrite or force-push an existing branch; a new day is a new branch name. Push to the private remote the same day.
4. Conflicts: keep upstream's version wherever upstream already has the change; our lab hunks stay (`--lab-verbs`, `--vault-verbs`, `--item-verbs`, `--ladder-runewords` are gated; these are fork flags, and the bundle and the lab pass `--ladder-runewords`: owner 2027-01-01, ladder runewords ON everywhere).
5. Differential tests that fail after a merge because upstream behaviour changed are results: report them, do not hide them.
6. Flip gate (owner 2026-12-25): the d2ddet old-versus-new state-hash comparison on recorded pairs (14 in the handoff line; an earlier draft said 10 to 20, UNVERIFIED which count the owner set); an A2 full tier still runs in the background but does not block, at nice 0 on 2026-12-25 (owner popup that day: raise A2 priority rather than hold arms; a one-day resourcing choice, later A2 legs ran at nice 19 under the standing lab rule of 2027-01-01); A2 is a fork-line tier, not a hidden lab arm; a diff is bisected to its upstream commit first. Rebase AND switch are a standing rule (user, 2026-12-08), done by the coordinator and its agents without asking: no per-round go. The lab default flips to the new line only at a paired-batch boundary, never mid-batch. Sandbox containers are rolled one at a time (owner 2027-01-01: any hour, the night window is superseded), each with the previous image kept for rollback until the new one has run clean for a day (`d2dbot:devpN` loading, then creating or restarting the container, then `tools/fork/current-line` in the same ops commit). Still the user's go: any post to GitHub (issues, PRs, comments), tags and releases.
7. Keep each feature in small, separate commits (verbs, reads, vault pay, lab), so a conflict stays local to one area and a patch can be dropped when upstream takes its own version.

## Mechanical rebase

```
git worktree add <dir> -b didle/rebase-<date> <newest integration branch>
git merge upstream/main          # resolve per rule 4
git push <private remote> didle/rebase-<date>
FORK_DEVP=<N> fork-rebase-builder.sh build|test|image didle/rebase-<date>   # builder, one heavy job at a time
```

Run the regression set on the builder: levelmap, levelmonsters, levelobjects, combat_reads, input_items_diff, input_verbs, input_verbs2_diff, lab_verbs, vault_verbs, item_verbs, paygold, creditgold, itemprice, itemdecode (flaky), warptriggers, smoke_d2d.

## Patch inventory (S: read from the branch history 2026-11-23)

Every branch below descends from the previous integration branch and is contained in the newest one; the "area" is where its hunks live.

| Branch (private remote) | What | Files |
|---|---|---|
| lab and item verbs (rebase-20261113/15) | `--lab-verbs` debug verbs, item equip/move/identify/drop, gold, merc equip, dump stats/merc, labels, overlay dir, frame feed, cursor | apps/d2d (devctl, itemverbs, lab verbs), components/devctl, components/game, tests/*_d2d.py |
| vault-verbs, vault-spike | `--vault-verbs`: ground take, item vault, create (identified flag), item full | apps/d2d, tests/vault_verbs_d2d.py |
| input-verbs, input-verbs2 | cmd select/repair/menu, buy, sell, waypoint, portal, pickup as client messages | apps/d2d, tests/input_verbs*_d2d.py |
| input-items | item/identify/gold verbs promoted to ordinary input | apps/d2d, tests/input_items_diff_d2d.py |
| level-layout, level-monsters, level-objects | read-only `debug levelmap`, `levelmonsters`, objpresets | components/devctl, apps/d2d, tests/level*_d2d.py |
| combat-reads | `debug minions`, `skillstate`, `combatlog` and the combat journal | components/game (fight), components/devctl, tests/combat_reads_d2d.py |
| ladder-runewords | `--ladder-runewords` switch (fork flag default off; the bundle and the lab pass it, ON everywhere since 2027-01-01) | components/rules |
| paygold, vaultsell | `debug paygold`, `debug creditgold`, `item price` (`--vault-pay`) | apps/d2d, tests/paygold_d2d.py, creditgold, itemprice |
| warp-triggers | read-only `debug warptriggers` | apps/d2d, tests/warptriggers_d2d.py |
| recallsorc | item create takes the next free unit id | components/game, tests/vault_verbs_d2d.py |
| fork-only | window icon and Steam art, README, SPDX headers | assets/icon, README-DIDLE.md |

Conflict hotspots seen so far: `components/game/fight/tick.cpp` (combat journal and `debug_blow` next to upstream's comment rewrites) and `components/rules/rules.hpp` (the runeword row helpers).
