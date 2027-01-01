# Gate load cap: one whole-repo gate at a time, and the Go build cache heal

> status: current (card gatecap, TASK-76317). Tags: V verified (how), S secondary, U unverified. Nothing here was run on the worker host by the card's agent.

## Cause (2027-01-02, load 130)
- V (grep of the ops repo `tools/merge.sh`): `gate_labrun` runs `labrun $D2_LABRUN_HOST -- CMD` with no lock. Per merge it starts `go vet` plus `go test -short -p ${D2_GATE_P:-4} <scope>` (`go-whole`) AND, in parallel, `go test -race` (`go-race`), plus flake re-runs. Gates run before the merge lock, so several merges overlap.
- V (`tools/preflight-local.sh`): every agent's preflight runs the sentinel packages on the worker host (`go test -p 1`), unlocked. Agents also run whole-repo `go vet`/`go test` there by hand.
- U: about 21 concurrent builds shared one `GOCACHE`; the missing-file errors that failed wingate for winopen #4812 came from that cache. The exact trigger (concurrent trim vs. write, disk pressure, a killed build) is not established.

## The slot: `tools/gate-slot.sh`
`tools/gate-slot.sh [--name N] [--max-load 45] [--max-wait S] [--retry-cache] -- CMD...`
1. Takes an exclusive host-wide lock (`flock` on `${TMPDIR:-/tmp}/d2lod-gate-slot.lock`; a mkdir lock without flock, as on macOS). 
2. Holding it, waits until the 1-minute load average (`/proc/loadavg`, via `tools/lib/portable.sh`) is below 45, printing `gate-slot[N]: load L >= 45; waiting` each poll.
3. Runs CMD with the lock held. With `--retry-cache`, one re-run when the output matches the cache-damage signature (`could not import`, `invalid cache`, a missing `go-build/...` file). The signature lives once, in the script (`--match-cache-damage`); `tools/preflight-local.sh` uses it for its own retry.
- The lock wait and the load wait share one budget, `--max-wait` (default 7200 s). When it expires the script exits 75 with `gate-slot[N]: gave up ...` or `load L still >= 45 ...`. The ops patch teaches `gate_infra.py busy` these lines, so the queue holds the branch (environment) instead of failing it.
- The lock is per machine: run it ON the worker host (`labrun HOST -- tools/gate-slot.sh ... -- cmd`). `tools/preflight-local.sh` now wraps its sentinel step that way. Env for tests: `GATE_SLOT_LOCK`, `GATE_SLOT_LOADAVG`, `GATE_SLOT_POLL`.
- Manual whole-repo run: `labrun HOST -- tools/gate-slot.sh --name mine --retry-cache -- sh -c 'go vet ./... && go test -short -count=1 -p 4 ./...'`.
- Effect on one merge: `go-whole` and `go-race` no longer overlap (race waits for the slot). Slower per merge, bounded total load. `MERGEQ_GATE_SLOT=0` turns the wrapper off.
- V: `bash tools/gate-slot_test.sh` (two callers serialize, load wait with a fake loadavg file, both waits bounded, retry once, shellcheck).

## For callers (Orrery and other wrappers)
- Call: `tools/gate-slot.sh [--max-wait SECS] -- <cmd...>` (also `--name`, `--max-load`, `--retry-cache`); run it on the machine whose cores the job uses.
- stdout is the command's alone; every wrapper message goes to stderr. The command's exit code passes through, stdin reaches it.
- Exit 75 = gave up waiting (lock plus load budget exhausted), the command never ran; 2 = usage; 143 after a forwarded TERM. Default max wait 7200 s, override `--max-wait` or `GATE_SLOT_MAX_WAIT`.
- Lock file, fixed for every user of the host: `/tmp/d2lod-gate-slot.lock` (created mode 666; override `GATE_SLOT_LOCK` only in tests). Without `flock` a `<lock>.d` directory with the owner pid is used.
- Load: 1-minute load from `/proc/loadavg` (portable fallback on macOS), start only when it is below `GATE_SLOT_MAX_LOAD` (default 45, or `--max-load`).
- Process safety: the command runs in its own process group; SIGTERM, SIGINT and SIGHUP to the wrapper are forwarded to that group and the wrapper exits when it is gone, so a `systemd-run` scope or an outer deadline leaves nothing behind. The lock fd is closed for the command (only the wrapper holds it), so a leftover background child cannot keep the slot; the lock is released when the wrapper exits. V: `bash tools/gate-slot_test.sh`.

## Ops-repo patch (owner applies; not applied here)
`docs/process/gate-load-cap-patches/0001-gate-slot-merge-sh-gate-ci-env-gate-infra.patch`, from the ops repo root: `git apply --unidiff-zero --check <patch> && git apply --unidiff-zero <patch>` (zero-context diff, so no host name appears in the public tree). It changes `tools/gate-ci-env.sh` (new `GATE_SLOT` argv prefix; runs the script only if the synced tree has it), `tools/merge.sh` (`gate_labrun` wraps `go-whole` and `go-race`) and `tools/gate_infra.py` (slot timeouts count as busy). V: `git apply --unidiff-zero --check` passes on a pristine copy of the three files; `bash -n` of both shell files ok; the regex tested on sample lines. Not run in a real merge. The patch works for a gated tree only after this branch is on main (until then the prefix runs the command unwrapped).

## Cache damage: detect and heal (coordinator, on the worker host; the card agent ran none of it)
- Symptom: a gate log with `could not import`, `invalid cache`, or `.../go-build/xx/<hash>-d: no such file or directory`.
- Detect, read-only: `go env GOCACHE`, then `python3 -I tools/gocache-check.py` (lists action entries whose output file is gone, skips entries younger than `GOCACHE_CHECK_MIN_AGE`, default 900 s; exit 1 when it finds any). U: Go itself treats a missing output as a cache miss, and a first run on a healthy busy cache (the small box) listed about 100 such entries, so a small count is not damage. Only a failing build with the signature above is proof; the list is a hint and a size measure.
- Targeted heal (U, safe because Go rebuilds on a miss): with no gate running (hold the slot: `tools/gate-slot.sh --name heal -- python3 -I tools/gocache-check.py --delete`), the script deletes only the dangling action entries, never output files.
- Blunt heal: with no gate or agent build running, `go clean -cache` on the worker host (the next gate rebuilds everything; slower once). Use it when the targeted pass does not cure the signature, or when the gate log shows damage in many packages.
- Prevention: the slot serializes whole-repo gates; per-package work keeps `-p 1` and `nice 19`.
