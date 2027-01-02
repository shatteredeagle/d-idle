---
id: lab-rules
goal: rule
status: in-force
enforced_by:
  - tools/capacity.sh
  - tools/d2dslot.sh
  - internal/cheat
---
# Lab rules contract

## Purpose
The rules for running d2d, the private lockstep fork and live games without agents colliding, leaking secrets or breaking the GPL boundary. Source: AGENTS.md (games, secrets, honesty), docs/decisions.md 2026-10-30, docs/d2d-soak.md section 1, docs/d2d-fork.md, docs/d2d-container/README.md (GPL notes). The d2d lab doc (docs/d2d-lab.md) is owned by the d2dlab change.

> status: reconciled 2026-11-04 against docs/process/spec-ledger-20261104.md; pending deltas: none

## Requirements

### Requirement: d2d slot pool
The d2d lab lock SHALL be a pool of 4 slots (slot 0 is the legacy `/tmp/d2d-lab.lock`); a run holds exactly one slot, only while a d2d runs, taken through `tools/d2dslot.sh run`; legacy single-lock holders occupy slot 0. Hidden d2d only; original-game rules are unchanged and the `pgrep -x d2d` refusal no longer applies. Source: user decision 2026-10-30; V live (tools/d2dslot-test.sh).

#### Scenario: Lock held
- **WHEN** another agent holds `/tmp/d2d-lab.lock` (slot 0)
- **THEN** the run takes the next free slot, or exits 75 when none is free within its wait

#### Scenario: Four runs
- **WHEN** four agents call `tools/d2dslot.sh run` at once
- **THEN** each gets a different slot, its own socket under `~/d2d-lab/slots/<n>/` and its own ports

> Note 2027-01-01 (owner, Q16): the pool of 4 slots is a machine guard of `tools/d2dslot.sh`, not a policy; see the Q16 note under Safety limits for lab runs. Prose note only; the requirement text and its Source line are unchanged.

#### Scenario: All slots held
- **WHEN** a fifth run asks for a slot and none frees within its wait time
- **THEN** it exits 75 and starts no d2d

#### Scenario: Legacy holder
- **WHEN** a script still runs `flock /tmp/d2d-lab.lock`
- **THEN** it occupies slot 0 and the pool hands out only slots 1 to 3

### Requirement: Private sockets
Each bot or tool MUST drive its own d2d on its own socket (`<run dir>/d2d-<instance>.sock`), never `~/d2d-lab/fork/d2d.sock` and never a d2d it did not start (no authentication, one client). Source: docs/d2d-wire.md socket safety; docs/d2d-spike.md (control socket owner-only).

#### Scenario: Shared socket path
- **WHEN** a bot is configured with the shared fork socket path
- **THEN** it is refused unless `--d2d-attach` is given

### Requirement: Lab binary protection
The lab binary (`~/d2d-lab/fork/bin/d2d.lab`) SHALL be read-only and never overwritten; new builds get a new name with sha256 and provenance next to them. Source: docs/d2d-lab.md (branch d2dlab, V read at 91606cc).

#### Scenario: Rebuild
- **WHEN** the fork is rebuilt
- **THEN** the old binary file is unchanged and the new one has its own provenance file

### Requirement: Fork on the forge the same day
Every patch to the private d2d fork or lab patch set MUST be committed and pushed to the forge `<owner>/d2d-fork` the same day it is made, and a doc may rely only on a commit hash reachable from a remote. Source: AGENTS.md fork-push rule (coordinator rule 2026-10-30 after patches lived only on an unpushed fork branch; U whether the user restated it).

#### Scenario: New lab patch
- **WHEN** an agent adds a verb to the fork
- **THEN** the commit is on `<owner>/d2d-fork` before the agent reports

### Requirement: GPL separation
d2d code and text MUST NOT be copied into this repository (summaries with file-path citations only); the bot talks to d2d only over its socket as a separate program; the fork stays private and nothing ships or is distributed until a GPL reviewer is named by the user. Source: docs/decisions.md 2026-10-30 rule 3 and user answers.

> Amended 2026-11-07 (owner, decisions.md Current truth, Fork bullet; ADR 0003 amended): the d.idle fork is published as the public GitHub fork `d2d-didle` (GPL-3.0-or-later, lab and cheat verbs flag-gated and off, no game data); the forge repo stays the private dev remote; the GPL source is public before binaries. The clause "the fork stays private and nothing ships or is distributed until a GPL reviewer is named" is history. Prose note only; the Source line is unchanged.

#### Scenario: Patch file
- **WHEN** a change produces a C++ patch
- **THEN** it lives only in the private fork, not in this repo

### Requirement: No GitHub writes without the user's go
Nothing SHALL be posted, pushed or opened on GitHub (issues, PRs, comments upstream) without the user's explicit go in that conversation; drafts stay in the repo for review. Source: docs/d2d-fork.md (draft upstream issue "for the user to review, nothing was posted").

> Note 2027-01-02: exceptions by owner decision: the decomp lane's standing go for contract-passing packs and resolving CodeRabbit on our upstream PRs (upstream-pr contract); ScenarioRunner program posts still need the owner's go per post. Prose note only.

#### Scenario: Upstream PR ready
- **WHEN** an upstream PR branch is finished
- **THEN** the agent reports it and waits for the user's go

### Requirement: No secrets
No CD key, password, token or credential SHALL be written to the repo, a log, a card or a report; `worker-sudo` is used only through `tools/live.sh` for the ptrace setcap. Source: AGENTS.md.

#### Scenario: Debug output
- **WHEN** a script prints its environment
- **THEN** credentials are redacted or not printed at all

### Requirement: Safety limits for lab runs
> Note 2027-01-01 (owner, Q16; the canonical note of this file): the load-45 refusal below is a machine guard, not a load policy; lab arms have no load gate; the worker host is open all day, hidden, at nice 19 (so read "niced (10)" below as nice 19), through any load, stopping only for a game or the owner at the desktop (decisions.md section 2027-01-01); exception (owner 2026-12-26 to 12-29): measured arms finish through a game once they run under Orrery, and arms through Orrery need the owner's go (decisions.md 2027-01-02, late-recorded section). Prose note only.

Lab runs SHALL be niced (10), refuse above load 45 or under 15 GB free disk, and leave no d2d process behind. New live work MUST also pass the floating capacity rule: `tools/capacity.sh --add <cores>` must not print `NO` (predicted idle+nice >= 25 %, iowait < 40 %, 5 minute average); there is no fixed Game.exe or d2d count, and offline and bug-fix work is not capped. Source: docs/d2d-soak.md section 1 (V); docs/process/worker-capacity.md.

> Note 2027-01-01 (owner, Q16): OPEN whether `capacity.sh` still gates new live work; Q16 keeps only the coordinator's worker-pull caps and the CPU reserve, so read the `tools/capacity.sh --add` sentence above as advice until the owner says. Prose note only.

#### Scenario: Run ends
- **WHEN** a seed finishes or its wall limit is hit
- **THEN** d2d is quit, the process group is killed and `pgrep -x d2d` is empty

#### Scenario: Quiet machine, third instance
- **WHEN** two Game.exe are running, the 5 minute average idle+nice is 60 % and a d2d run costing 0.9 cores is requested on 16 cores
- **THEN** `tools/capacity.sh --add 0.9` prints OK and the run starts without asking anyone

#### Scenario: Busy machine
- **WHEN** the predicted idle+nice after the added cost is under 25 %
- **THEN** the verdict is NO and the live work waits or is made smaller

### Requirement: Big run warning
A BIG RUN (more than one new game or d2d instance at once, over 2 cores for over 30 minutes, or any multi-hour soak) SHALL be announced by the coordinator in chat and MUST start after 5 minutes unless the user replied hold or no; silence means go. The dispatch agent re-checks `tools/capacity.sh` before starting and aborts only on NO. Other work SHALL NOT wait for the user. Source: user decision 2026-10-30.

> Superseded 2027-01-01 (owner, Q16): the big-run announcement rule goes (see the Q16 note under Safety limits). The coordinator's worker-pull caps and the CPU reserve stay as resource management. Prose note only; the requirement and its Source line are unchanged until the owner approves a contract edit.

#### Scenario: Silence
- **WHEN** the warning was sent and 5 minutes pass without a reply
- **THEN** the run starts, after a final capacity check that is not NO

#### Scenario: Hold
- **WHEN** the user replies "hold" within 5 minutes
- **THEN** the run does not start until the user says go

#### Scenario: Small run
- **WHEN** a single d2d run of 0.9 cores for 20 minutes is requested
- **THEN** it is not a big run, no warning is sent and only the capacity check applies

### Requirement: Memory access
Reading game memory SHALL always be allowed; writing SHALL be allowed only for SETUP, INSTRUMENTATION, DIAGNOSIS and FIXTURE capture, through the logged tool (`internal/cheat` / `cmd/d2cheat` or a declared instrumentation module) with a reason and a ledger entry. Source: user decision 2026-11-02, ADR 0014; docs/cheats.md. Reconciled 2026-11-04 (source: 2026-11-01-memrules).

#### Scenario: Ad-hoc write
- **WHEN** code or an agent writes game memory outside the logged tool or declared module
- **THEN** it violates the rule and the result is not used

#### Scenario: Injected code
- **WHEN** a hook or DLL is injected into the game process
- **THEN** it is INSTRUMENTATION only, has the user's go for that hook set, is documented and logged

### Requirement: Crutch rule
In a measured run (gate, soak, baseline, fidelity) the bot MUST act only through the real input channel and nothing SHALL write gameplay state (life, mana, position, items, monsters, gold, XP, skills, RNG state) after the run start marker. Source: ADR 0014; docs/cheats.md. Reconciled 2026-11-04 (source: 2026-11-01-memrules).

#### Scenario: Setup before start
- **WHEN** a character gets level or gold writes before `d2cheat runstart <run>`
- **THEN** they are declared in the run record and the run may still count where the spec allows a generated setup (GLOSSARY Generated)

#### Scenario: Write after start
- **WHEN** `d2cheat ledger --since-run <run>` reports `writes after start: 1` or more
- **THEN** the run is reported as CHEATED and counted toward no gate, baseline or verdict

#### Scenario: Missing marker
- **WHEN** the run has no start marker in the ledger
- **THEN** the command fails and the record cannot claim `writes after start: 0`

### Requirement: Cheated runs and the writes line
A run with a gameplay-affecting write after its start, or whose bot path needs a write to proceed, SHALL be reported as CHEATED and SHALL NOT count toward a gate, baseline or verdict; each soak or gate record SHALL carry `writes after start: N` from `d2cheat ledger --since-run <run>`. Source: ADR 0014; docs/cheats.md. Reconciled 2026-11-04 (source: 2026-11-01-memrules).

> Note 2027-01-01 (owner, CHEATED split): CHEATED also covers an impossible setup and a setup that handed over the quantity under test; the write-after-start case in this requirement and its scenarios is the TAMPERED half (GLOSSARY). Prose note only; the requirement text and Source are unchanged.

#### Scenario: Records
- **WHEN** a soak or gate record is written
- **THEN** it contains the line `writes after start: N` taken from the ledger

## Pending deltas (not in force)
None. No open card carries a lab-rules delta (ledger 2026-11-04).
