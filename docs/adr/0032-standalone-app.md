---
status: accepted
date: 2026-11-30
decision-makers: user
---
# 0032: d.idle ships as a stand-alone app; free Akara respec from plan data

> D7 (code signing) amended 2026-12-27 (owner): Windows builds are not Authenticode-signed until 1.0 (docs/decisions.md 2026-12-27 line). D3 publishes to the public fork d2d-didle; AGENTS.md calls the lab checkout and the forge remote the private fork. Respec items 12 and 13 amended 2026-12-08 (owner): a player-ordered plan switch spends the open free respec first, then gold.

Source: user, 2026-11-30 (popup answers on [standalone-app](../research/standalone-app-2026-11-30.md), [licence checklist](../research/standalone-licence-checklist-2026-11-30.md), [patch source](../research/patch-source-2026-11-30.md), [bundle](../standalone-bundle.md), [respec design](../design/respec-free-akara.md)).

Amends [ADR 0001](0001-container-end-goal-native-dev.md) (the end goal is a container: now one stand-alone app per OS, the container is a second packaging of the same launcher) and [ADR 0020](0020-proving-ground-and-stat-skill-agency.md) item 2, the line "Respec is a player event: the hero proposes it, the player decides" (see the respec section). Builds on [ADR 0003](0003-d2d-fork-private-gpl.md) (public fork) and [ADR 0010](0010-licence-same-as-d2d.md) without changing their text.

## Decision: stand-alone app

1. **D1 Shape.** The bundle is a Go launcher plus the fork's `d2d` as a separate child process over the control socket. No embedding, no cgo. The container stays, as a second packaging of the same launcher. Leaving Docker as the main route is high priority.
2. **D2 Order.** Linux first (portable folder), then Windows, macOS last.
3. **D3 Fork line.** The d2d fork line is published to the user's public fork (`d2d-didle`, remote `didlegh`) as new branches before the first bundle ships. Never force-push; never upstream without the user's go; source and an annotated tag come before any binary.
4. **D4 Patch.** An optional, user-clicked download of the official 1.14d patch from the vendor's server, offered only when the supplied game folder is older. The hash is mandatory. Never automatic, never Battle.net, we host no game files.
5. **D5 Window.** A local web dashboard now; a native-looking window shell later (maybe not Electron), not scheduled.
6. **D6 Exposure.** The dashboard binds loopback only by default. A built-in setting exposes it on LAN or Tailscale and requires a token.
7. **D7 Signing.** Code signing is deferred until the Windows build exists.
8. **D8 Licence checklist.** An agent drafts the GPL checklist; the user reviews it once before release.
9. **D9 Public fork.** `d2d-didle` is the public fork.
10. **D10 History.** The `Claude-Session` commit trailers stay (no history rewrite).
11. **Fork CI** is trimmed to Linux GCC, Windows MSVC x64 and macOS arm64, plus the changed-files check on push; the other jobs run by manual dispatch.

## Decision: respec

12. One free Akara respec per difficulty at each build's transition clvl, driven by plan data ([design](../design/respec-free-akara.md)).
13. **Respec design decision 4 (docs/design/respec-free-akara.md):** the bot respecs automatically ONLY with a locked build and Auto-spend on; otherwise it only proposes (a Needs-you question). This amends ADR 0020 item 2 only in the automatic case; for players who spend by hand the "player decides" line stands.

## Consequences

"Current truth" gets a bullet. The bundle, patch and licence work follow the research docs above; none of it changes the fidelity gates.
