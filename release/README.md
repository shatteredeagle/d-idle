# release/

Inputs of `.github/workflows/didle-release.yml` (user steps: `docs/self-update-didle.md`).

- `fork-pins.json`: the d2d fork tag, its full commit, the fork CI run whose per-OS artifacts the workflow downloads, the binary and library names inside them. V (2026-12-02, re-pinned for 0.1.3: tag didle-line-20261203, run 46873038160): tag, commit, run id and artifact names `d2d-Linux` / `d2d-Windows` read with `gh api` and `git ls-remote`; the Windows file list matches the drill. V: the Linux NEEDED lists (readelf of d2d and the four libs; system_libs holds only libc, libm, libgcc_s, libstdc++, ld-linux, libcurl). Fork artifacts expire after 90 days: re-run the fork CI on the tag and update `run_id`.
- `fork-pins.json` also carries `linux_abi`: the glibc and libstdc++ ceiling and the system library allow-list the workflow checks the Linux `d2d` against (docs/self-update-didle.md, "Linux runtime requirements").
- `release.json`: per release, set in the commit the tag points at. `version` must equal the tag (`didle-v<version>`), `seq` rises by one at every release, `channel` is `rc` or `stable`.
- `licenses/`: the licence texts that go into the bundle (`GPL-3.0.txt` plus one file per shipped library). The workflow refuses an empty folder. The owner supplies and reviews them (licence checklist, docs/research/standalone-licence-checklist-2026-11-30.md).
