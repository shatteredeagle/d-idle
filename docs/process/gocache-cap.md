# Go build cache cap on the worker host

> status: current (TASK-76157). Script: `tools/ci/gocache_cap.sh`, test: `tools/ci/gocache_cap_test.sh`.

The Go build cache (`go env GOCACHE`, default `$HOME/.cache/go-build`) regrows from 0 to about 20G in about 2 h of gate builds and has passed 50G; lab arms pause at 52G free-disk pressure. A user timer runs the script; above the threshold, with no gate and no Go process running, it runs `go clean -cache`.

## Behaviour (V: offline test with stubbed go/du/pgrep, `bash tools/ci/gocache_cap_test.sh`)
- Threshold `GOCACHE_CAP_BYTES` (bytes or K/M/G/T suffix), default 30G. Dir from `GOCACHE`, else `go env GOCACHE`, else `$HOME/.cache/go-build`.
- Only `du -sb` of that one dir and `go clean -cache`. No `find`, no scan of `/` or `/mnt`; nothing else is touched. Refuses `/` and `$HOME`. A missing dir logs a skip and exits 0.
- Skips (never cleans) when the merge gate lock `/tmp/d2lod-merge.lock` exists (merge.sh holds it as a mkdir lock for the whole gate; U: path read from the ops merge script, overridable with `GOCACHE_CAP_GATE_LOCK`), or when `pgrep -f` finds `go build|test|vet|install|run|list|generate`, `compile`, `link`, `cgo`, `vet` or `asm` of any user (`GOCACHE_CAP_PGREP_RE`). When `pgrep` itself is unsure it counts as not running; a stale lock dir only delays the clean, which is the safe side.
- `--dry-run` logs what it would do and cleans nothing. One log line per run, UTC timestamp, to stdout (journal under systemd). Exit 0 on all normal outcomes, 1 if `go clean -cache` fails.
- Cost: one clean makes the next gate build cold (minutes); keep the timer at a few runs per day.

## Install (owner, on the worker host, as the build user; not installed by the agent)
```
install -d ~/.config/systemd/user ~/bin
install -m 755 <repo>/tools/ci/gocache_cap.sh ~/bin/gocache_cap.sh
cat > ~/.config/systemd/user/gocache-cap.service <<'U'
[Unit]
Description=Cap the Go build cache

[Service]
Type=oneshot
Environment=GOCACHE_CAP_BYTES=30G
Environment=PATH=%h/.local/bin:/usr/local/go/bin:/usr/local/bin:/usr/bin:/bin
Nice=19
IOSchedulingClass=idle
ExecStart=%h/bin/gocache_cap.sh
U
cat > ~/.config/systemd/user/gocache-cap.timer <<'U'
[Unit]
Description=Cap the Go build cache every 30 minutes

[Timer]
OnBootSec=10min
OnUnitActiveSec=30min
Persistent=true

[Install]
WantedBy=timers.target
U
systemctl --user daemon-reload
~/bin/gocache_cap.sh --dry-run          # check: logs size and gate state
systemctl --user enable --now gocache-cap.timer
journalctl --user -u gocache-cap.service -n 20
```
Register the timer with `labctl add` (owner value from `labctl owners`).

## Rollback
```
systemctl --user disable --now gocache-cap.timer
rm ~/.config/systemd/user/gocache-cap.{service,timer} ~/bin/gocache_cap.sh
systemctl --user daemon-reload
labctl rm <entry>
```

## Ops hook ideas (not done here; ops repo is out of scope)
- merge.sh could also touch a `go-active` marker, or the gate could call `gocache_cap.sh` itself between batches, which is the safest moment to clean.
- A `df` based trigger (clean when free disk < N) would suit lab arms better than a fixed size.

## Live check (open)
On the worker host: unit installed, a dry run logs size and gate state, and a real run above threshold clears the cache.
