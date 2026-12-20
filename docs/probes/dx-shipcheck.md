# dx-shipcheck: where the d2d control socket lives and who can reach it in a shipped build

> status: record of card dxshipcheck (TASK-75132, plan item 15, risk R7 of docs/research/devctl-exit-plan-2026-12-19.md; owner pin D1: the product ships the control channel for now, this audit is its condition). Read-only audit of origin/main of 2026-12-19, no live run. Tags: V = verified by reading code or running a test here, S = secondary (a doc or comment said so), U = unverified.

## 1. Where the socket lives

| Build | Path | Created by | Dir mode |
|---|---|---|---|
| Bundle (launcher) | `$XDG_RUNTIME_DIR/didle-<hash>/d2d.sock` and `d2d.sock.ctl`; no XDG: `<tmp>/didle-<uid>/didle-<hash>/`; path too long: `/tmp/didle-<uid>/didle-<hash>/` (V `cmd/didlebundle/plan.go` RunDir) | the launcher: `os.MkdirAll(runDir/shots, 0700)` (V `main.go:444`) | 0700 only when it creates it (umask can only narrow it) |
| Container | `/run/d2d/d2d.sock` and `.ctl` (V `entrypoint.sh`, `Dockerfile.d2d`) | the image: `mkdir /run/d2d; chown d2; chmod 700` (V `Dockerfile.d2d:47`); the entrypoint repeated a bare `mkdir -p` | 0700 in the image; a mounted volume at `/run/d2d` keeps the host's mode (S) |
| d2bot alone (`--managed`, no launcher) | `<run dir>/d2d-<instance>.sock`, else `os.TempDir()` itself (V `cmd/d2bot/d2dbackend.go` d2dSock) | d2bot | not created by d2bot; the fallback is the shared temp dir |

- V Two sockets: d2d's own (`d2d.sock`, ONE client, the tap) and the tap's `d2d.sock.ctl` for the bot. The tap chmods its listeners 0600 (V `cmd/d2dview/mux.go:239`). The mode of d2d's own socket file is made by the fork's devctl code: U (not read here; a connect needs write on the file, so a 0600 file in a 0700 directory is the target).
- V Unix sockets only. The Go client dials `unix` only (`internal/d2dctl/client.go`, plan R7). No TCP listener for the channel anywhere in this repo; the dashboard (8891/8892), the tap (8893) and the bot API are separate loopback HTTP listeners with tokens.
- V Windows: not audited. The bundle uses the same RunDir under `%TEMP%` (per user); whether the engine's channel is a unix socket or a named pipe there is U (fork code).

## 2. Can the flag gate be reached in the shipped default?

- V The bundle starts d2d through d2bot `--d2d-args` with `--item-verbs --vault-verbs --vault-pay --read-combat` (`internal/apppreset.D2DArgs`, `plan.go`), and `Realtime: true` so no `--lockstep`. `--lab-verbs`, `--lockstep` (lab clock), `--respec-verb`, `--no-save` are never in the default (a drift test asserts it, `drift_test.go`).
- V `--devctl <path>` itself is always passed (`internal/d2dinput/lifecycle.go:93`, `entrypoint.sh` d2d mode): the channel exists in every shipped run; the gates only widen the verb set.
- V Reachable by the owner of the process, not by a remote party: `D2BOT_ARGS`, `D2D_ARGS` (container) and `d2bot --d2d-args` take extra d2d flags, so whoever starts the process can add `--lab-verbs`. That is the same trust as running the binary.
- V The container entrypoint also took `D2D_MODE=timescale:N` (`--time-scale`); no caller or test used it. Removed in this card (decision D7).

## 3. What an attacker on the same machine could do

Precondition: the attacker can connect to the socket, meaning the same user (nothing to defend: they can already ptrace or kill the game) or another user who can enter the socket directory and write the socket file.

- S Shipped verb set: 105 of the 131 verbs in `data/d2dverbs/verbs.json` are marked shipped: 78 need no flag, 11 `--vault-verbs`, 9 `--item-verbs`, 4 `--vault-pay`, 3 `--read-combat`. The other 26 need `--lab-verbs` (20), `--lockstep` (5) or `--respec-verb` (1) and are off.
- S With the 105: move, click, key, rclick, text and menu input (drive the game as the player); all `cmd ...` actions (skills, use, pickup, belt, interact, resurrect); `quit` and `save` (end or save the session); `screenshot`, `framefeed`, `dump ...` and `debug ...` reads (full state of the hero, map, monsters, items, inventory); `item ...` writes (create, drop, equip, socket, move, identify, personalize, vault), `gold`, `buy`, `sell`, `debug creditgold`, `debug paygold`, `debug respecgold` (gold and item changes inside the hero's own save). The maintainer's page says the channel "can drive input, dump state, and in principle write files" with no auth (plan section 6).
- U The gated `--lab-verbs` set (teleport-style and state-writing verbs) is off by default and not reachable without the launch flag; which verbs a deployed binary really answers is card dxwirelive's box.
- Effects stay inside the game and its save folder: the verbs are game verbs, not shell. No verb here runs a program (U for the fork's "write files" remark: it was not audited).
- Another machine: not reachable, because the channel has no network listener (V section 1).

## 4. Mitigations that exist, and the gaps

| Mitigation | Bundle | Container |
|---|---|---|
| Unix socket, no TCP | V | V |
| Tap sockets 0600 | V | V |
| Socket dir 0700 | V only when the launcher creates it; a pre-existing wider dir (a name in shared `/tmp` taken before the first start) is reused as is: GAP | V in the image (`chmod 700 /run/d2d`); the entrypoint now repeats it for a mounted dir (this card) |
| Owner check of the dir | no: GAP | image user only (S) |
| d2bot alone falls back to `os.TempDir()` | GAP (a socket directly in a shared `/tmp`, mode of the file only) | n/a |

The container and bundle default paths are private. The real gaps are narrow: (a) a pre-existing, wider or foreign-owned runtime dir under `/tmp` on a shared Unix machine, (b) `d2bot` run alone with no `--d2d-sock` and no run dir, (c) U: d2d's own socket file mode.

## 5. What this card changed

- Container: `entrypoint.sh` runs `chmod 700` on the socket directory after `mkdir -p` (V by reading; not run, no container here), and the `timescale:*` arm and its usage and error text are gone (D7).
- Bundle: `cmd/didlebundle/enginecheck.go` adds `EnsureSocketDir` and `CheckSocketDir` (create 0700, refuse a symlink or a dir with group or other bits; no check on Windows). V by `go test -p 1 -run TestEnsureSocketDir ./cmd/didlebundle`. They are NOT yet called: `main.go` is outside this card's `owns:`.

## 6. Follow-up card text (not done here)

1. lane ship, owns `cmd/didlebundle/main.go`: replace `os.MkdirAll(filepath.Join(runDir, "shots"), 0o700)` (line 444) by `EnsureSocketDir(runDir)` then the `shots` mkdir; a refusal exits with `exitSetup` and the message of `CheckSocketDir`. Add an owner check (`Stat_t.Uid == os.Getuid()`) in a `!windows` file.
2. lane bot, owns `cmd/d2bot/d2dbackend.go`: when `--d2d-sock` is unset and the run dir is empty, create `<tmp>/d2bot-<uid>` at 0700 instead of putting the socket directly in the temp dir.
3. Acceptance criterion 1 of the card (caps check at start refusing when a shipped verb is missing) is not done here: it needs a caps parse in the launcher path and the verb map as data; its own card, after dxwirelive says what a deployed binary answers.
4. Docs that still list `timescale:N` (this card does not own them): `docs/d2d-container/README.md` lines 31 and 88, `docs/d2d-container/design.md` lines 116 and 122, `docs/d2d-container-bot.md` line 15, `docs/d2d-container/my-d2dbot.xml.draft` line 31.
