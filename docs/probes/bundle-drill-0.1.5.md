# Drill of the didle 0.1.5 Linux bundle (2026-12-07)

> status: current (card rel015). Local build of the Linux bundle at the rel015 notes commit `029b290e7` (code identical to what the release commit will carry; only this doc, the card and generated files differ), offline, no Diablo II game files. Same method as [the 0.1.3 drill](bundle-drill-0.1.3.md) but the bundle was built here with the release workflow's own steps, not downloaded: there is no tag yet, so no signed manifest, no GitHub draft and no Windows bundle. Tags: VERIFIED (seen) or UNVERIFIED. Plumbing only; nothing about gameplay.

## Summary

| Check | Result |
|---|---|
| Build | VERIFIED: fork artifact `d2d-Linux` of pinned run 46873038160 downloaded with `gh`; the three Go programs built with the workflow's ldflags (`CGO_ENABLED=0`, `-trimpath`); `cmd/didlepack --os linux` assembled the bundle and the tarball (`didle-0.1.5-linux-x86_64.tar.gz`, SHA-256 `58fd1460724895e2cd7a35bffc11a5330d94319f5d2028d1e80fe313766a07ed`, local build, not the release asset). |
| VERSION / `--version` | VERIFIED: line 1 `0.1.5`, then `d2d-commit cbd04ef7...` (equals `release/fork-pins.json`) and the bot commit; `didle --version` prints `didle 0.1.5 (bot commit 029b290e7...)`. |
| `--selftest-update 0.1.5` | VERIFIED: exit 0. |
| `--check` on an empty folder | VERIFIED: exit 64 with the plain message ("not a classic Diablo II folder"). |
| `d2d --help`, `bin/d2bot --help` | VERIFIED: exit 0 (no `DISPLAY`, `SDL_VIDEODRIVER=dummy`, empty `HOME`). |
| Linux ABI of `d2d/d2d` | VERIFIED (`readelf -V`, `objdump -T`): highest GLIBC_2.38, GLIBCXX_3.4.32; NEEDED libs are the shipped ones (SDL3, openal, z, bz2) plus the allow-listed system libs including libcurl. Floor stays glibc 2.38. |
| Licences | VERIFIED (`cmp`): all 13 files of `release/licenses/` (README.txt excluded by the workflow) are byte-equal in the bundle's `licenses/`, GPL-3.0 present. `SOURCE.txt` names tag `didle-v0.1.5` and the fork tag `didle-line-20261203`. |
| Layout | 23 files; no `.log`, `.sock` or `.key` files shipped. Running the launcher creates `data/` inside the bundle folder (expected). |

## Not done (UNVERIFIED)

- Windows bundle: not built or drilled here (the workflow builds it; it needs the fork's Windows artifact and a Windows PC for the launcher checks). The 0.1.3 drill is the last Windows drill.
- The signed `MANIFEST.json` and `SHA256SUMS` of the release: they exist only after the tag-triggered workflow and its `sign` approval. Re-run the 0.1.3-style download drill on the draft before pressing Publish.
- Any play with a real game folder, and a real update from 0.1.4 (0.1.4 cannot update itself to 0.1.5, see docs/design/update-path-2026-12-08.md: install by hand).
