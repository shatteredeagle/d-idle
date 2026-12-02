<p align="center"><img src="assets/branding/out/banner-1280x320.png" alt="d.idle" width="640"></p>

# d.idle

Chat and help: the [d.idle Discord](https://discord.gg/U2v9q4h5UH).

d.idle is an incremental, idle-style layer on top of classic **Diablo II: Lord of Destruction 1.14d** (offline single player).
A bot, written in Go (standard library only), plays one hero for you: it reads the game's memory, decides what to do
(level, quest, farm, shop, survive) and acts through the game's own input. You give orders and answer questions on a local
web page; the hero never waits for you. Automation is the progression: what the hero does by itself is earned, in tiers
(direction: [ADR 0016](docs/adr/0016-automation-ladder.md), [docs/decisions.md](docs/decisions.md), "Current truth").
The engine it runs on is **d2d**, an open-source reimplementation of the 1.14d engine; our fork of it is published as
[d2d-didle](https://github.com/shatteredeagle/d2d-didle) (GPL, annotated tags).

You bring your own Diablo II 1.14d game files. No game files are in this repository or in any download from it.

## Status: beta, read this first

- **Pre-release.** The first stand-alone bundles are published as a pre-release,
  [didle-v0.1.3](https://github.com/shatteredeagle/d-idle/releases/tag/didle-v0.1.3), for Linux and Windows. Expect rough edges.
- **What has been checked.** The bundle drill for 0.1.3 downloaded the release into an empty folder, checked the hashes, ran the
  launcher's own checks on Linux and Windows and compared the licence files ([docs/probes/bundle-drill-0.1.3.md](docs/probes/bundle-drill-0.1.3.md)).
  That drill did not play a hero with a real game folder, and a Windows machine without the Visual C++ runtime was not tested.
- **What the bot can play.** The longest unattended results are in early Normal Act 1 with a Sorceress; Acts 2 to 5, Nightmare,
  Hell and the other classes are code, offline simulations and short runs, not proven play. The evidence for every row is in
  [docs/capabilities.md](docs/capabilities.md); the generated project state is [docs/plan/STATUS.md](docs/plan/STATUS.md).
- **Skills.** Which skills work per class and build is tracked in the generated [skill proof matrix](docs/skill-proof-matrix.md);
  a skill is called proven only after a lab run on d2d with no memory writes after the start.
- **Fidelity.** d2d is not the original game. The gap is measured, not claimed closed ([docs/d2d-baselines-early.md](docs/d2d-baselines-early.md)).

## Install the stand-alone bundle (Linux, Windows)

One folder, no installer, no Docker. Download from the [release page](https://github.com/shatteredeagle/d-idle/releases/tag/didle-v0.1.3):

| File | What |
|---|---|
| `didle-<version>-linux-x86_64.tar.gz`, `didle-<version>-windows-x86_64.zip` | the bundles |
| `SHA256SUMS` | hashes of the files above |
| `MANIFEST.json`, `MANIFEST.json.sig` | the release manifest and its signature (checked by the updater) |
| `SOURCE.txt` | where the source of each shipped binary is |

1. Verify the download: put the files in one folder and run `sha256sum -c SHA256SUMS` (Linux) or compare `Get-FileHash` output with it (Windows).
   The manifest is signed with an Ed25519 release key; `didle --update` verifies that signature before it trusts anything
   (design: [docs/design/standalone-selfupdate-2026-12-01.md](docs/design/standalone-selfupdate-2026-12-01.md), section 4). A separate
   command for checking the signature by hand is not documented yet.
2. Unpack it anywhere. Open a terminal in the folder.
3. `./didle --check` (Windows: `didle.exe --check`) checks the bundle and your game folder and starts nothing.
4. `./didle` asks for your game folder, a hero name, a class and who may open the dashboard (default: this computer only),
   remembers the answers, and prints a local dashboard link that contains your access token. Do not share that link.

Full guide, with where files and saves live and the launcher's messages: [docs/standalone-quickstart.md](docs/standalone-quickstart.md)
(Windows notes: [docs/standalone-windows.md](docs/standalone-windows.md)). Hero saves on Windows go to `Documents\My Games\d2d`; back them up.

### Requirements

- **Your own Diablo II: Lord of Destruction at version 1.14d** (not Diablo II: Resurrected). A folder or a `.zip` of it. The launcher only reads it.
- **Linux (x86_64):** glibc 2.38 or newer and libstdc++ with GLIBCXX 3.4.32 or newer (read from the shipped files with `readelf`; not run on an
  older distribution) ([drill](docs/probes/bundle-drill-0.1.3.md), section 3). The release manifest's note says glibc 2.41; that is the build gate's ceiling, not the real floor.
- **Windows (x86_64):** the bundle ships the Visual C++ runtime DLLs it needs next to the engine. It ran on a PC that has the runtime installed;
  a PC without it is untested.
- Offline single player only. Nothing here talks to Battle.net.

### Updates are opt-in

didle never checks or downloads by itself. `didle --update --check` asks whether a newer release exists; `didle --update`
downloads, verifies signature, size and hash, stages the new version and asks before installing; `didle --rollback` goes back one
version. Your `data/` folder is never replaced. A once-per-start version check can be switched on in the settings
(`update_check`, default off), and `DIDLE_UPDATE=off` disables every outbound update call. Details: [docs/standalone-update.md](docs/standalone-update.md).

### Licence

GPL-3.0-or-later, same as d2d ([ADR 0010](docs/adr/0010-licence-same-as-d2d.md)); see `LICENSE`. Third-party code and provenance: `THIRD_PARTY.md`; bundle libraries: [docs/standalone-licences.md](docs/standalone-licences.md).
Diablo II is a trademark of Blizzard Entertainment. This project is not affiliated with or endorsed by Blizzard Entertainment. No warranty.
