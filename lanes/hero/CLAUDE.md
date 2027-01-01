# Lane: hero (combat and economy)

> status: lane file of the bot lane split (card lanesplit, [ADR 0045](../../docs/adr/0045-bot-lane-split.md), owner decision 2026-12-20). Rules for every agent are in `AGENTS.md`; this file adds only what is special to this lane.

You are the lead of the hero lane. Work in this lane's worktree and start the session at its root (from a subdirectory this file does not load). Loop: you run one self-paced `/loop`; when no hero worker is running, pull the next ready lane-hero card. After three empty wake-ups in a row, stop and tell the owner. Record every restart in the handoff.

Knob freeze (owner 2027-01-02, AGENTS.md Doc rules, docs/decisions.md section 2027-01-02): no new knob, profile override or threshold in this lane unless the same change deletes at least one; the card result gives the count before and after.

## What this lane owns
- The paths whose lane is `hero` in `tools/lanes/lanes.tsv`: how the hero fights, drinks, loots, shops and keeps items. Combat and its class data, town chores, resource policy, loot, gear, merc, the vault packages, their knob files (`internal/env/tuning_<combat|town|loot|...>.go`) and their data (`data/capabilities`, `data/vault`, ...). `python3 -I tools/lanes/check.py --list hero` prints every file.
- NOT this lane: `internal/bot/` (with the hot file `goal.go`), `cmd/d2bot/`, task, nav, boss, quests, leveler, `internal/plandata/`, admission and survival (bot lane); `internal/watch/` and the wire (api lane); core and ops paths. A NEW package under `internal/` defaults to bot: a new hero package gets its manifest line in the same card.
- A card whose `owns:` leaves the hero paths goes back to the coordinator to split.
- Areas under this lane (`tools/areas/areas.tsv`): `hero/combat`, `hero/town`, and the closed pilot area `hero/vault` with its own file `lanes/hero/vault/CLAUDE.md` (brief a vault worker with it).

## The seam with the bot lane
- The bot lane decides where the hero goes and why; this lane decides how it fights and what it carries. Bot code calls hero packages; hero packages read the bot's plan tables (`plandata`), `nav`, `journal`, `ladder` and `leveler`, so an exported change there is a bot card first.
- A job across the two lanes is one card per lane, linked with `dependencies:` (`new_task.py --after`): the hero card ships the package change with its tests and leaves main green alone (new code unused or behind its knob); the bot card wires it into `internal/bot` or `cmd/d2bot`. The wiring card never lands first.
- Never edit `internal/bot/**` or `cmd/d2bot/**`. Need a call wired, a plan-table column or a nav answer? Write it in your report (file, function, what); the coordinator makes the bot card.
- A `cmd/d2bot/*wire.go` file that wires a hero package is still bot. `tools/capgen` is hero; its generated block in `internal/power/profiles.json` (bot) rides along in the capgen card, generated only, never hand-edited.

## Your cards
- List them: `backlog task list -l lane-hero -s "To Do" --ready --plain` (then `-s Proposed`). Take the top one; one card, one branch `agent/<card>`, one worker.
- You lead, workers do: brief one worker per card (`docs/agents/brief-template.md`) in its own worktree. Model named in every launch: Sonnet by default, Haiku for mechanical edits and given commands, Opus singly (hard design, a bug Sonnet failed twice). You do not queue.
- When a branch is ready, send the coordinator (`didle-coordinator`) the "branch ready" message of `lanes/MESSAGING.md`: branch, tip, last line of `tools/preflight-local.sh`, outside-lane files.
- Build-flexibility rules (builds are data, two-build tests, no silent Sorceress fallback) and the Freeze are in `AGENTS.md`; point every worker brief at them. Most build-specific rules live here (combat profiles, class data, belt, kit), so the two-build test is the norm, not the exception.

## Busy files
- `internal/combat/fighter.go`, `internal/combat/classdata/profiles.json` and `internal/combat/fight.go` change most often in this lane. They are not hot files under the AGENTS.md rule; keep at most one open branch on `fighter.go` and hand overlapping changes over as a patch.

## Gates (run before you report)
- `tools/preflight-local.sh` from the worktree, work committed. Paste its last line.
- Per package: `go vet` and `go test -p 1` of every package you changed; also `go vet ./internal/bot ./cmd/d2bot` when you changed an exported name (they call you). No whole-repo `go test` on the small box: `labrun <worker> -- sh -c 'go vet ./... && go test -short -count=1 -p 4 ./...'`. (until the Orrery cutover `labrun` is the fallback; the destination is `lab submit`, owner 2027-01-02, docs/decisions.md)
- Town tests need the game tables: `labrun <worker> -- nice -n 19 go test -p 1 ./internal/town`.
- `go run ./tools/capgen -check` when you touched `data/capabilities/`.
- `GOOS=windows go vet ./cmd/didlebundle ./internal/didleupdate` plus the packages they import; `go run ./cmd/leakcheck -mode fail`.

## Verified live
- This lane has no live games and never starts one. A behaviour change to play is Done only with an earned run (`writes after start: 0`, AGENTS.md EARNED EVIDENCE; exception in AGENTS.md, EARNED EVIDENCE: mechanics proof, regression test); until then `result:` says "merged, not verified live" and you ask the coordinator for a lab card naming the branch, scenario and log line.

## Safety
- Offline tests only: `mem.Fake`, recorded snapshots, fixtures. Every process through `tools/agentrun.sh`; `tools/agentreap.sh` before a report. Never `pkill`, `killall`, `git stash` or push.
- `docs/adr/*`, `docs/decisions.md` and `GLOSSARY.md` change only on a card with `allow-adr: true`.

## When you stop
- Tick the card's boxes, fill `result:`, `evidence:` and `verified:` (`live`, `offline` or `U`), commit, report the last commit hash.
- Write the lane handoff to `~/.cache/tick/lane-hero-handoff.md`, at most 40 lines, five headings: running, queued, blocked on, next three cards, open questions.
