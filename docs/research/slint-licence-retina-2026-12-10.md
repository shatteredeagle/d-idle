# Slint risks: licence fit and 2x (Retina) software-render cost

> status: research note, 2026-12-10, card slint-risk-49400. Classic d.idle bake-off follow-up to `docs/research/bake-off-comparison-2026-12-10.md` risks 3 and the Retina question. TECHNICAL SUMMARY, NOT LEGAL ADVICE: put question 1 into the owner's legal-note process (`docs/research/legal-note.md`) before any release that links Slint. Tags: V = fetched or measured this run (source named), S = secondary, U = unverified or from memory.

## 1. Licence

### The three options (V: https://github.com/slint-ui/slint/blob/master/LICENSE.md, FAQ.md, LICENSES/LicenseRef-Slint-Royalty-free-2.0.md, read 2026-12-10)

All 13 slint crates used by the bake-off (`slint`, `i-slint-core`, `i-slint-renderer-software`, `slint-build`, ...; version 1.19.1) declare `GPL-3.0-only OR LicenseRef-Slint-Royalty-free-2.0 OR LicenseRef-Slint-Software-3.0` (V: `cargo metadata` in the scratch). The user picks ANY one.

| Option | Terms | Fit for d.idle |
|---|---|---|
| GPLv3 (`GPL-3.0-only`) | free, desktop, mobile, web and embedded; the product as a whole must be GPL; your own files may stay under any GPL-compatible licence (FAQ, V) | best: d.idle is already GPL, no attribution widget, no seat or royalty |
| Royalty-free Desktop, Mobile and Web Applications Licence 2.0 | free for proprietary desktop/mobile/web apps; condition: show the `AboutSlint` widget in an About dialog reachable from the top-level menu (or Splash Screen), OR show the Slint badge on a public page where the binaries are downloaded; no embedded systems; may not expose Slint's APIs; keep licence notices (V) | works but pointless for a GPL project; it only adds an attribution duty |
| Commercial (Slint Software Licence 3.0) | paid seats; royalties for embedded; free for non-commercial, personal and open-source royalty (V: https://slint.dev/terms-and-conditions) | not needed |

Note the commercial text itself says: where it does not apply, "you may use the Software under either the GNU General Public License, version 3 or the Slint Royalty-free ... License" (V, same page).

### Can a GPL-3.0-only Slint binary ship in a GPL-3.0-or-later bundle?

Facts: d.idle is `GPL-3.0-or-later` (V: `docs/adr/0010-licence-same-as-d2d.md`, memory d2-repo-going-public); the repo LICENSE is the GPLv3 text (V: head of `LICENSE`). Slint's own FAQ (V): linking Slint GPLv3 does not force your source files to be GPLv3, they may be any GPL-compatible licence, but "the work as a whole must be licensed under the GPL"; the combined product is conveyed under GPLv3.

My reading (U: GPLv3 section 13 and the FSF FAQ from memory; gnu.org returned 403 to curl, so not re-fetched): a `-only` GPLv3 library combined with `-or-later` code is conveyed under GPLv3 as a whole. Consequences:
- The d.idle files keep their `GPL-3.0-or-later` headers and remain or-later on their own. Anyone who takes only d.idle's code (without Slint) may still apply GPLv3 or any later version.
- The combined binary/work (d.idle UI + Slint) is GPLv3 only: a downstream recipient cannot upgrade that combination to GPLv4 by using the "or later" option alone, because the Slint part does not carry it. Recipients can still replace Slint or wait for Slint to relicense. This is the usual "-only wins on the combination" effect (U).
- No conflict for distribution: the dmg/zip/installer ships GPLv3 text (the packager already adds `licenses/GPL-3.0.txt`, V: `cmd/` packaging code greps) and corresponding source offer (`SOURCE.txt`). Add Slint's source pointer (crates.io version 1.19.1 plus the lockfile) and the Slint copyright notices to `licenses/`.
- Architecture helps: the bake-off UI is a separate process talking HTTP to the bot (U, `bake-off-comparison` risk 3). A separate program is likely not a combined work at all, so the bot itself would be untouched; only the UI binary is GPLv3-only.

### Distribution restrictions that matter for the Electron-free bundle
- None found for dmg, zip, installer or in-app update under the GPL option (V: LICENSE.md and FAQ list no distribution-channel limits; GPL option covers desktop and embedded alike).
- Under the royalty-free option the About dialog or download-page badge is mandatory (V). The bake-off used 'std-widgets'; `AboutSlint` ships with it, so the cost would be one dialog.
- Third-party crates are MIT/Apache/BSD/Unicode/Zlib/BSL (V: licence tally of the 492 crates in the bake-off lockfile); all GPLv3-compatible (U). The 1 `GPL-3.0-only` crate in the tally is the bake-off app itself. Font files bundled with the UI need their own notices (OFL texts), as for any option.
- Contributors to Slint submit under MIT-0 (V); irrelevant to us.

### Recommendation (one sentence)
Use the GPLv3 option, state in `licenses/` that the UI binary is combined under GPL-3.0 only while d.idle's own files stay GPL-3.0-or-later, and ask the owner's legal-note process to confirm that reading before the first release (fallback: the royalty-free option with an `AboutSlint` dialog).

## 2. Retina cost (V: measured 2026-12-10)

Setup: the bake-off app (`~/scratch/bake-slint/app`, Slint 1.19.1, software renderer, release build, headless) copied to `app2`; only change: `SCALE` env, `WindowEvent::ScaleFactorChanged(scale)` plus a window of 1280x800 logical times scale in physical pixels. Linux x86-64 worker, `nice -n 19`, load average 19 at start (loaded host: compare ratios, not absolutes). Each case run twice. The raster is a full repaint of every pixel (`RepaintBufferType::NewBuffer`). Fixture: the same `hero.json` and `vault.json` as the 1x bake-off.

| View | Size | first frame (layout + full raster) | total process (fill + frame + PNG) | peak RSS | PNG bytes |
|---|---|---|---|---|---|
| Live 1x | 1280x800 | 16.6 to 18.8 ms | 61 to 68 ms | 29.5 MB | 213,339 |
| Live 2x | 2560x1600 | 39.5 to 42.8 ms | 89 to 91 ms | 51.2 MB | 510,478 |
| Vault 1x | 1280x800 | 15.1 to 16.6 ms | 57 to 62 ms | 30.0 MB | n/a (same run style) |
| Vault 2x | 2560x1600 | 40.0 to 43.5 ms | 93 ms | 51.6 MB | n/a |

- Cost of 4x the pixels: first frame about 2.5x (16.6 to 42), peak RSS about 1.7x (+22 MB; the buffer is 16.4 MB at 2x, 4.1 MB at 1x). Per-frame scroll cost was not re-measured (BENCH_SCROLL); at the bake-off's 9.2 ms/frame (loaded Linux) a 2.5x factor would be about 23 ms, still within a 30 fps budget on this loaded host but over a 60 fps budget (U: extrapolation, not measured; run `BENCH_SCROLL=1 SCALE=2` to check before relying on it). The Mac M4 was 2.95 ms/frame at 1x, so about 7 ms at 2x (U).
- Determinism: both views, both scales, two runs each: sha256 of the PNG identical (V: Live 1x `76c9bb9f...3d48b` equals the bake-off Live hash; Live 2x `73d1e45a...b30b896`; Vault 1x `2def800d...`; Vault 2x `63ee3e7c...c49f`). The 1x output is byte-equal to the earlier `out/live.png` (V: cmp).
- The cross-platform caveat from the bake-off still applies: Linux and Mac differ by 1 level on 20 pixels of vector icons in the Vault at 1x (V: bake-off `results.tsv`); not re-checked at 2x (Mac not used).
- Not measured: a real Retina window under the winit backend (the headless path draws the same pixels; the window build uses a different surface), FemtoVG at 2x, GPU (Skia is in the lockfile but unused).

Scratch kept at `~/scratch/bake-slint/{app2,target2,o2}` (not in the repo; app2 is the change quoted above).

## 3. Open questions
1. Legal: is the combination reading above right, and does the packager need a Slint section in `SOURCE.txt`? (owner's legal-note process; not decided here.)
2. Does the 2x scroll frame stay under budget on the M4 (the target machine)? One run of `BENCH_SCROLL=1 SCALE=2` on the lab Mac answers it.
