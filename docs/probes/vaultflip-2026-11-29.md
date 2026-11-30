# Vault tabs flip with the vault cleared (2026-11-29)

User decision 2026-11-29: turn `loot.vaultTabs` on for the quest sandbox (alias `questy`) first, then the canary (alias `doofer`); the OLD vault is cleared (moved aside, not migrated) with a safety backup; a 2 h window with auto-revert on a hard breach each; the quest sandbox window must be clean before the canary starts. Times are EST. Release on both: rolling release 000989dc09e8 (has `ops vault clear`, V: the verb text is in the container's `d2bot ops` usage).

Command: `python3 tools/flip/flip.py <alias> loot.vaultTabs=1 --why 'vault tabs graduation' --window 2h --clear-vault --reflip` (`--reflip` because the ledger row is already `enabled` since the pal19 window; the row was not touched).

## Two tool bugs (1: fixed on main by branch flipprobe, 2: fixed here in tools/flip/vault_reset.py)

1. `probe_verb` judged the verb missing although the container had it (V: usage text read from the container). The transport keeps only the first 200 characters of stderr and its own header (it carries the working directory) filled them, so the refusal text never showed. The probe now folds stderr into stdout and swallows the exit code.
2. The first real run cleared the vault, started the container and then failed at the flip's baseline `ops status` because the bot's operator socket was not open yet (`docker exec true` already worked). The tool did its safety path as designed: `vaults/` restored from the backup, container started, no knob written (V: vault file back, window not opened). It now waits for the operator socket (`wait_operator`, bounded by the same ready limit) after the start. That attempt left `vault.cleared-<ts>` (20261130T010225Z) and the backup `d2play-rescue6-questy-20261130T010211Z` on the host.

## Questy (d2play-20261125q)

Flip: real run 20:03 EST (second attempt), window until 22:03 EST, tuning backup `bak-flip-20261130T010328Z`.
Backup: `~/d2play-rescue6-questy-20261130T010302Z/vaults/` (and the failed attempt's 20261130T010211Z); archive `/data/vaults/Questy/vault.cleared-20261130T010318Z/` (400 records, 400 live items cleared) in the volume.

Window checks (container healthy, 0 restarts since 20:03:37 EST start, 0 ERROR or SAVE FAILED lines since the window start, `ops vault check` on the new vault 0 findings, `/api/vault` answers 401 unauthenticated; the authenticated vault page was not loaded: no credentials used):

| EST | kills since start (xp rising) | result |
|---|---|---|
| 20:05 (2 min) | 19 | green |
| 20:14 (10 min) | 178 | green, new vault has log.jsonl |
| 20:34 (30 min) | 410 | green |
| 21:04 (60 min) | 785 | green |
| 21:21 | 976 | green |

Note: before the first item is stored the new vault dir is empty and `ops vault check` says `stat .../log.jsonl: no such file` (not a finding; it had log.jsonl from 20:14 on).
| 22:04 (window end) | 1605 | green; the watcher closed the window with no revert, `loot.vaultTabs` stays 1 in tuning |

Questy outcome: CLEAN (2 h, 0 restarts, 0 ERROR or SAVE FAILED, vault check 0 findings, 0 hard breaches). Writes after start: none by this tool apart from the flip itself. The canary waits for the coordinator's go.

## Doofer, the canary (d2play-20261108)

Flip: real run 22:07 EST (`--clear-vault --reflip`), window until 00:07 EST on 2026-11-30, tuning backup `bak-flip-20261130T030705Z`.
Backup: `~/d2play-rescue6-doofer-20261130T030644Z/vaults/`; archive `/data/vaults/Doofer/vault.cleared-20261130T030658Z/` in the volume (5 files, 6138 records, 400 live items cleared; the archive stayed beside the new `vault/` all window).

Window checks (read-only, through `labrun` docker; the container was never edited): container healthy, 0 restarts since its start at 22:07:12 EST, 0 `ERROR` and 0 `SAVE FAILED` lines in `docker logs --since 2026-11-30T03:07:10Z`, `d2bot ops vault check --dir /data/vaults/Doofer/vault` (docker exec of the sandbox's own binary) 0 findings, `/api/vault` on the dashboard port 401 unauthenticated (the authenticated page was not loaded: no credentials used).

| EST | log lines since start | lines mentioning kill | result |
|---|---|---|---|
| 22:08 (2 min, previous agent) | | | green |
| 22:12 (5 min) | 1505 | 148 | green |
| 22:37 (30 min) | 9081 | 911 | green |
| 23:07 (60 min) | 18399 | 1841 | green |
| 23:37 (90 min) | 27707 | 2869 | green |
| 00:08 (window end) | 37558 | 3935 | green; the window closed with no open window left and no revert, `loot.vaultTabs` stays 1 in tuning |

Doofer outcome: CLEAN (2 h, 0 restarts, 0 ERROR or SAVE FAILED, vault check 0 findings at every check, `/api/vault` 401, 0 hard breaches, old vault archived beside the new one). Writes after start: none by this tool apart from the flip itself.
