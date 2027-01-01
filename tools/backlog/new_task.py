#!/usr/bin/env python3
"""Create a backlog task with our custom frontmatter keys.

`backlog task create` (1.55.3) cannot write card/owns/exclusive/contracts, and
check.py fails a task without `owns`. This wraps the CLI, inserts the keys into
the new file, then runs check.py. Stdlib only; run from the repo root.

  python3 -I tools/backlog/new_task.py "fixx: what" --card fixx --owns docs/fixx.md \
      --component bot --kind bug \
      [--owns more] [--exclusive instance:i2] [--contracts docs/contracts/x.md] \
      [-l T0|tester|d2d-skills|lane-ui|..] [-s Proposed] [--priority medium] [--assignee credit-runner] \
      (--milestone m-N|"title" | --no-milestone "reason") [--after <card>|TASK-5] [--verify live] [--lane next] [--due 2026-12-01] [--epic epic-act1] [--ac "step"]... [-d "why, then Done when"]
      [--branch agent/x] --serves player:<outcome>|evidence|infra|bot-pilot|upstream   # required from 2026-12-28 (check.SERVES_FROM)
      [--worker --live "what proves it live"]   # a worker's card by construction, see below

--worker writes the keys a worker card always needs (docs/backlog-howto.md, "For agents"): `branch:`, `verify: live`, ONE unticked
live-check box (after the --ac boxes) and a `live_check:` line from --live (required), `partial: true` with the standard partial_reason,
`result: 'not started: card only'`, `started: YYYY-MM-DD` (the creation day; finish.py refuses a result older than it without --note), and, when the branch prefix names no milestone and none is passed, `no_milestone:` with a standard
reason. tools/backlog/finish.py <n> then fills it at the end of the job. Without --worker nothing of this is written.

The id is the next free number across this checkout, origin/main and every other worktree, reserved under the git common dir
(tools/backlog/taskids.py); a reserved id of an abandoned branch is skipped, never reused, so gaps are fine.

`branch:` is written from the current git branch when it is agent/*, or from --branch. A harness worktree branch
(worktree-agent-...) is not the branch that merges, so nothing is written and a note asks for --branch. Several cards
may carry the same `branch:` (one branch, many cards, docs/backlog-howto.md): auto-done sets all of them Done.

Every new card names its milestone (one per initiative, docs/backlog-howto.md "Milestones: one per initiative"):
--worker also rewrites a `branch:` that names a lane base branch (agent/lane-*-base) or nothing to the current agent/* work branch.
--milestone takes an id (m-5) or a title ("Vault tabs"); without it the branch name picks one from
milestone_map.BRANCH_PREFIX, else the call stops with the list. --no-milestone REASON writes `no_milestone:` instead.

The closed label scheme (component, kind, d2d area, track, tier, modifier) is in
docs/backlog-howto.md and enforced by check.py. --component and --kind are inferred from --owns when omitted (stderr says so; the lane label too);
--priority defaults to medium, --assignee to credit-runner. The
description no longer carries a `Size:` line (owner decision 2026-12-03).
"""
import argparse
import datetime
import re
import subprocess
import sys
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
import check as scheme  # noqa: E402
import milestone_map  # noqa: E402
import taskids  # noqa: E402

HERE = Path(__file__).resolve().parent


def dq(v):
    """`v` as a double-quoted YAML scalar on one line."""
    return '"' + re.sub(r"\s*\n\s*", " ", str(v)).replace("\\", "\\\\").replace('"', '\\"') + '"'


def yaml_value(v):
    """`v` as a YAML scalar: plain when that is safe, double-quoted otherwise (': ' or ' #' inside, a leading
    indicator, quotes, a line break). An unquoted `result:` with ': ' in it made a card the CLI could not find."""
    v = str(v)
    plain = v == v.strip() and v and "\n" not in v and " #" not in v and scheme.scalar_error(v) is None and v[0] not in "\"'[{"
    return v if plain else dq(v)


# `backlog task create` runs `git log -- backlog` for every local and remote branch (config.yml check_active_branches and
# remote_operations) to find the next free id: with hundreds of branches that takes minutes, which looked like a hang.
CREATE_TIMEOUT = 240
CREATE_HANG = (f"new_task.py: `backlog task create` did not finish in {CREATE_TIMEOUT} s. Cause: the CLI scans every branch for task ids "
               "(backlog/config.yml check_active_branches, remote_operations). Prune old branches (git branch -D merged agent/*), or hand-write "
               "the card from backlog/tasks/task-1623*.md with a free id.\n")


BRANCH = re.compile(r"agent/[A-Za-z0-9._-]+")

REPO = HERE.parents[1]
LANE_WORDS = {x[len("lane-"):] for x in scheme.CODE_LANES}


def _lanes_module():
    """tools/lanes/check.py (same module name as ours, so load it by path)."""
    import importlib.util
    spec = importlib.util.spec_from_file_location("lanes_check", REPO / "tools" / "lanes" / "check.py")
    m = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(m)
    return m


def lane_of_paths(paths, tsv=None):
    """-> set of lanes the paths belong to (tools/lanes/lanes.tsv, longest prefix wins); unknown paths are skipped."""
    try:
        m = _lanes_module()
        rules, _ = m.load(tsv or m.DEFAULT)
    except (OSError, ImportError, AttributeError):
        return set()
    return {lane for lane, _ in (m.match(p.rstrip("/") + ("/" if p.endswith("/") else ""), rules) for p in paths) if lane}


def infer_fields(owns, labels, component, kind, tsv=None):
    """Fill only what is missing. -> (labels, component, kind, notes). A lane label is added when the owns paths sit in ONE code lane
    (core counts only alone); component from the lane (docs/ -> docs, ops/board -> ops, else bot); kind chore for ops/docs, else feature."""
    labels, notes = list(labels), []
    lanes = lane_of_paths(owns, tsv)
    code = {x for x in lanes if "lane-" + x in scheme.CODE_LANES}
    if not any(x in scheme.CODE_LANES for x in labels):
        if len(code - {"core"}) == 1:
            labels.append("lane-" + next(iter(code - {"core"})))
            notes.append(f"inferred {labels[-1]} from --owns")
        elif code == {"core"}:
            labels.append("lane-core")
            notes.append("inferred lane-core from --owns")
        elif len(code) > 1:
            notes.append(f"--owns spans lanes {', '.join(sorted(code))}: no lane label inferred, pass -l lane-X or split the card")
    if component is None:
        if all(p.startswith("docs/") for p in owns):
            component = "docs"
        elif lanes and lanes <= {"ops", "board", "commons"}:
            component = "ops"
        elif lanes:
            component = "bot"
        if component:
            notes.append(f"inferred --component {component} from --owns")
    if kind is None and component:
        kind = "chore" if component in ("ops", "docs") else "feature"
        notes.append(f"inferred --kind {kind} (a default: pass --kind bug|probe|.. if it is not)")
    return labels, component, kind, notes


def banned_host_rx(scan_go=None):
    """The host-name classes of cmd/leakcheck/scan.go (domain, machine) as one regex, or None when the file is not there."""
    try:
        src = Path(scan_go or REPO / "cmd" / "leakcheck" / "scan.go").read_text()
    except OSError:
        return None
    pats = re.findall(r'\{"(?:domain|machine)", regexp\.MustCompile\(`([^`]*)`\)', src)
    try:
        return re.compile("|".join(f"(?:{p.removeprefix('(?i)')})" for p in pats), re.I) if pats else None
    except re.error:
        return None


def open_siblings(tasks_dir, branch, card):
    """Open cards (not Done) of ANOTHER card key that already carry `branch:` = branch."""
    out = []
    for f in sorted(Path(tasks_dir).glob("task-*.md")):
        fm = scheme.parse(f)
        if fm and fm.get("branch") == branch and fm.get("card") != card and str(fm.get("status", "")).lower() not in ("done", "archived"):
            out.append(fm.get("id", f.name).upper())
    return out


def current_branch(repo=HERE):
    r = subprocess.run(["git", "-C", str(repo), "rev-parse", "--abbrev-ref", "HEAD"], capture_output=True, text=True)
    return r.stdout.strip() if r.returncode == 0 else ""


BASE_BRANCH = re.compile(r"agent/lane-[A-Za-z0-9._-]*-base")


def is_work_branch(b):
    """agent/<name> that a worker commits on and the queue merges; a lane base branch is not one."""
    return bool(b) and bool(BRANCH.fullmatch(b)) and not BASE_BRANCH.fullmatch(b)


def work_branch(declared, current):
    """The `branch:` a worker card should carry: declared when it is already a work branch, else the current branch when that is one
    (a split card made on a lane base or a harness branch), else declared unchanged (nothing better is known)."""
    if is_work_branch(declared) or not is_work_branch(current):
        return declared
    return current


def pick_branch(explicit, current):
    """-> (branch to write or "", note for stderr or "")."""
    if explicit:
        return explicit, ""
    if BRANCH.fullmatch(current or ""):
        return current, ""
    if (current or "").startswith("worktree-"):
        return "", f"note: {current} is a harness worktree branch, not the branch that merges; no branch: written, pass --branch agent/<name>"
    return "", f"note: current branch {current or '?'} is not agent/*; no branch: written (pass --branch agent/<name> if the card belongs to one)"


def siblings(tasks_dir, branch):
    """Ids of the cards that already carry `branch:` = branch."""
    out = []
    for f in sorted(Path(tasks_dir).glob("task-*.md")):
        fm = scheme.parse(f)
        if fm and fm.get("branch") == branch:
            out.append(fm.get("id", f.name).upper())
    return out


def resolve_after(tasks_dir, refs):
    """Card keys or TASK-N -> task ids (for --after). -> (ids, unknown refs). A card key matches the `card:` key, else the title prefix."""
    by_id, by_card = {}, {}
    for f in sorted(Path(tasks_dir).glob("task-*.md")) if refs else []:
        fm = scheme.parse(f)
        if not fm:
            continue
        tid = fm.get("id", "").upper()
        by_id[tid] = tid
        for c in (fm.get("card"), fm.get("title", "").split(":", 1)[0].strip()):
            if c:
                by_card.setdefault(c, tid)
    ids, bad = [], []
    for r in refs:
        tid = by_id.get(r.upper()) or by_card.get(r)
        if tid:
            ids.append(tid) if tid not in ids else None
        else:
            bad.append(r)
    return ids, bad


WORKER_PARTIAL = "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
WORKER_RESULT = "not started: card only"
WORKER_NO_MS = "worker card: no initiative milestone fits the branch prefix"


def render_keys(card, owns, exclusive, contracts, lane=None, due=None, epic=None, ship=None, evidence=None, knob=None, branch=None,
                no_milestone=None, verify=None, wireframe=None, controls=False, fixes=None, worker_live=None, started=None, serves=None, verify_by=None):
    out = [f"card: {dq(card)}"]
    if serves:
        out.append(f"serves: {dq(serves)}")
    if no_milestone:
        out.append(f"no_milestone: {dq(no_milestone)}")
    if branch:
        out.append(f"branch: {branch}")
    for k, v in (("lane", lane), ("due", due), ("epic", epic), ("ship", ship), ("evidence", evidence), ("verify", verify), ("wireframe", wireframe), ("fixes", fixes)):
        if v:
            out.append(f"{k}: {yaml_value(v)}")
    if verify_by:
        out.append("verify_by:\n" + "\n".join(f"  - {dq(v)}" for v in verify_by))
    out.append("verified: U")  # live|offline|U; set when the card closes (check.py needs it with result: and evidence: in Verify/Done)
    if worker_live:
        out += [f"result: {dq(WORKER_RESULT)}", "partial: true", f"partial_reason: {dq(WORKER_PARTIAL)}", f"live_check: {dq(worker_live)}"]
        out.append(f"started: {started or datetime.date.today().isoformat()}")
    if controls:
        out.append("controls: TODO")  # skeleton: fill the 10 lines of docs/process/variable-control.md before the card closes
    for key, vals in (("owns", owns), ("exclusive", exclusive), ("contracts", contracts)):
        out.append(f"{key}: []" if not vals else f"{key}:\n" + "\n".join(f"  - {dq(v)}" for v in vals))
    if knob:
        out.append("knob:\n" + "\n".join(f"  - {dq(v)}" for v in knob))
    return "\n".join(out)


def insert_keys(text, keys):
    """Put `keys` just before the closing --- of the frontmatter."""
    m = re.match(r"(---\n.*?\n)(---\n)", text, re.S)
    if not m:
        raise ValueError("no frontmatter")
    if re.search(r"^(card|owns):", m.group(1), re.M):
        raise ValueError("custom keys already present")
    return m.group(1) + keys + "\n" + text[m.end(1):]


def unfold_title(text):
    """The CLI writes a long title as a folded `title: >-` block; check.py and
    greps want one line. Rewrite it as one single-quoted line."""
    m = re.match(r"(---\nid: [^\n]*\n)title: >-\n((?:  [^\n]*\n)+)", text)
    if not m:
        return text
    title = " ".join(x.strip() for x in m.group(2).splitlines()).replace("'", "''")
    return m.group(1) + "title: '" + title + "'\n" + text[m.end():]


def created_path(output):
    m = re.search(r"^File: (.+)$", output, re.M)
    if not m:
        raise ValueError("cannot find the created file in the CLI output")
    return Path(m.group(1).strip())


def renumber(path, n):
    """Give the card the allocated id n (id line and file name); -> the new path."""
    m = taskids.NAME.match(path.name)
    text = path.read_text()
    if not m or int(m.group(1)) == n:
        return path
    text = re.sub(r"^id: TASK-\d+", f"id: TASK-{n}", text, count=1, flags=re.M)
    new = path.with_name(f"task-{n} - {m.group(2)}.md")
    if new.exists():
        raise ValueError(f"{new} exists")
    path.write_text(text)
    path.rename(new)
    return new


def resolve_milestone(want, branch, ms_dir):
    """-> (milestone id, "") or (None, error). want: an id or a title (any case); None: the branch map's default."""
    names = milestone_map.load_milestones(ms_dir)
    if want:
        for mid, title in names.items():
            if want.lower() in (mid.lower(), title.lower()):
                return mid, ""
        return None, f"unknown milestone {want!r}; known: " + ", ".join(f"{i} {t}" for i, t in names.items())
    title = milestone_map.for_branch(branch)
    for mid, t in names.items():
        if title and t == title:
            return mid, ""
    return None, ("--milestone m-N (or a title) is required, or --no-milestone REASON; known: "
                  + ", ".join(f"{i} {t}" for i, t in names.items()))


def main(argv, run=subprocess.run, git_branch=current_branch, tasks_dir=HERE.parents[1] / "backlog" / "tasks", milestones_dir=None, alloc=taskids.allocate, today=datetime.date.today):
    ap = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    ap.add_argument("title")
    ap.add_argument("--card", required=True)
    ap.add_argument("--owns", action="append", required=True)
    ap.add_argument("--exclusive", action="append", default=[])
    ap.add_argument("--contracts", action="append", default=[])
    ap.add_argument("--component", help="one of " + ", ".join(sorted(scheme.COMPONENTS)) + " (inferred from --owns when omitted)")
    ap.add_argument("--kind", help="one of " + ", ".join(sorted(scheme.KINDS)) + " (inferred when omitted)")
    ap.add_argument("-l", "--label", action="append", default=[], help="extra labels: d2d-* area, track, tier, soak, parked, code lane (lane-ui, lane-api, ..: docs/backlog-howto.md, Code lanes)")
    ap.add_argument("-s", "--status", default="Proposed")
    ap.add_argument("--priority", default="medium", choices=sorted(scheme.PRIORITIES))
    ap.add_argument("--assignee", default="credit-runner", choices=sorted(scheme.ASSIGNEES))
    ap.add_argument("--size", default="M", choices=["S", "M", "L"], help=argparse.SUPPRESS)  # accepted and ignored: no Size line since 2026-12-03
    ms = ap.add_mutually_exclusive_group()
    ms.add_argument("--milestone", help="id (m-5) or title; default from the branch name (milestone_map.BRANCH_PREFIX)")
    ms.add_argument("--no-milestone", metavar="REASON", help="no milestone fits: say why (written as no_milestone:)")
    ap.add_argument("--dep", "--depends", "--after", action="append", default=[],
                    help="native dependencies: card keys or TASK-N that must be Done or Verify first (board.py lists the card as blocked until then)")
    ap.add_argument("--verify", choices=sorted(scheme.VERIFY), help="live: merged work goes to Verify (not Done) until someone checks it live")
    ap.add_argument("--verify-by", action="append", default=[], metavar="METHOD",
                    help="how the card is proven, one or two times (docs/process/verify-methods.md section C): none, unit-only, drill:<id>, live-arm, ...; required with --worker and --verify live")
    ap.add_argument("--wireframe", help="https URL of the published Artifact mockup (UI cards; docs/backlog-howto.md, Wireframes) or n/a")
    ap.add_argument("--lane", default="next", choices=sorted(scheme.LANES), help="planning lane (default next)")
    ap.add_argument("--due", help="YYYY-MM-DD")
    ap.add_argument("--epic", help="parent epic card id")
    ap.add_argument("--ship", choices=sorted(scheme.SHIP), help="on (default path, needs --evidence) or dark (needs --knob and its ledger row); docs/process/fast-lane.md")
    ap.add_argument("--evidence", help="ship on: the log line, scenario or drill the canary window judges the change by")
    ap.add_argument("--knob", action="append", default=[], help="ship dark: the default-0 knob(s) with a row in data/darklaunch/")
    ap.add_argument("--fixes", choices=["main-red"], help="only on a card whose branch fixes a red main: the merge queue --fix-red lane requires it")
    ap.add_argument("--branch", help="agent/<name> the card merges with (default: the current git branch when it is agent/*)")
    ap.add_argument("--serves", help="who the card serves: player:<outcome>, " + ", ".join(sorted(scheme.SERVES_FIXED)) + f" (required from {scheme.SERVES_FROM})")
    ap.add_argument("--ac", action="append", default=[])
    ap.add_argument("--worker", action="store_true", help="worker card by construction: verify live, one live-check box, partial, result 'not started' (needs --live)")
    ap.add_argument("--live", help="--worker: what proves the change live (becomes live_check: and the one live-check box)")
    ap.add_argument("-d", "--description")
    a = ap.parse_args(argv)
    for flag, val, allowed in (("--component", a.component, scheme.COMPONENTS), ("--kind", a.kind, scheme.KINDS)):
        if val is not None and val not in allowed:
            hint = f" ({val} is a lane: use -l lane-{val.removeprefix('lane-')})" if val.removeprefix("lane-") in LANE_WORDS and val not in allowed else ""
            ap.error(f"{flag} {val!r} is not one of {sorted(allowed)}{hint}")
    bare = [x for x in a.label if x in LANE_WORDS and x not in (scheme.COMPONENTS | scheme.KINDS)]
    if bare:
        ap.error(f"-l {bare[0]}: the lane label is lane-{bare[0]}")
    if a.worker and not (a.live or "").strip():
        ap.error("--worker needs --live TEXT (what proves the change live, e.g. 'the next 5 queue adds ...')")
    bad = [w for w in map(scheme.verify_by_bad, a.verify_by) if w]
    if bad or len(a.verify_by) > 2:
        ap.error(bad[0] if bad else "--verify-by takes at most two values")
    if (a.worker or a.verify == "live") and not a.verify_by:
        ap.error("--worker and --verify live need --verify-by METHOD (docs/process/verify-methods.md section C; e.g. drill:<scenario id>, unit-only, live-arm)")
    if a.live and not a.worker:
        ap.error("--live is only for --worker")
    if a.worker and a.verify not in (None, "live"):
        ap.error("--worker means verify: live")
    if a.serves is None and today().isoformat() < scheme.SERVES_FROM:
        sys.stderr.write("warning: no --serves (required from " + scheme.SERVES_FROM + "): player:<outcome>, " + ", ".join(sorted(scheme.SERVES_FIXED)) + "\n")
    if a.serves is None and today().isoformat() >= scheme.SERVES_FROM:
        ap.error("--serves is required for new cards: player:<outcome> (non-empty text after the colon), " + ", ".join(sorted(scheme.SERVES_FIXED)))
    if a.serves is not None and scheme.serves_error(a.serves):
        ap.error("--serves " + scheme.serves_error(a.serves))
    a.label, a.component, a.kind, inferred = infer_fields(a.owns, a.label, a.component, a.kind)
    for n in inferred:
        sys.stderr.write("note: " + n + "\n")
    extra = [x for x in a.label if x not in scheme.KNOWN]
    if extra:
        ap.error(f"unknown label(s) {extra}; the closed set is in docs/backlog-howto.md (component and kind have their own flags)")
    if set(a.label) & (scheme.COMPONENTS | scheme.KINDS):
        ap.error("component and kind go in --component and --kind, not -l")
    if not a.component or not a.kind:
        ap.error("--component and --kind are required: could not infer them from --owns")
    if a.lane in ("parked", "waiting-owner"):
        ap.error(f"lane {a.lane} needs a lane_note: create the card with lane next, then add the lane and lane_note lines by hand")
    if a.wireframe and a.wireframe != "n/a" and not a.wireframe.startswith("https://"):
        ap.error("--wireframe takes an https URL or n/a")
    if a.ship == "on" and not a.evidence:
        ap.error("--ship on needs --evidence (the log line, scenario or drill the canary judges it by)")
    if a.ship == "dark" and not a.knob:
        ap.error("--ship dark needs --knob")
    if a.branch and not BRANCH.fullmatch(a.branch):
        ap.error(f"--branch must look like agent/<name>, not {a.branch!r}")
    hostrx = banned_host_rx()
    if hostrx:
        for what, val in (("card", a.card), ("branch", a.branch or ""), ("title", a.title)):
            if hostrx.search(val):
                sys.stderr.write(f"warning: the {what} name contains a private host-name token; leakcheck fails the public repo on it (use a role word such as 'worker host')\n")
    deps, unknown = resolve_after(tasks_dir, a.dep)
    if unknown:
        ap.error(f"--after/--dep {unknown}: no card key or task id like that in {tasks_dir}")
    if deps:
        sys.stderr.write(f"warning: dependencies {', '.join(deps)} die when the root card closes (the merge fold sets it Done and hygiene then reports dead_dependency); "
                         "the queue drops them at the fold, so put the order in lane_note text, not only in dependencies:\n")
    branch, note = pick_branch(a.branch, "" if a.branch else git_branch())
    if note:
        sys.stderr.write(note + "\n")
    if a.worker:
        fixed = work_branch(branch, git_branch())
        if fixed != branch:
            sys.stderr.write(f"note: --worker: branch: {branch or '(none)'} is not a work branch; writing {fixed} (the current branch)\n")
            branch = fixed
    milestone = None
    no_ms = a.no_milestone
    if not no_ms:
        milestone, err = resolve_milestone(a.milestone, branch, milestones_dir or Path(tasks_dir).parent / "milestones")
        if err and a.worker and not a.milestone:
            no_ms, milestone = WORKER_NO_MS, None
        elif err:
            ap.error(err)
    clash = open_siblings(tasks_dir, branch, a.card) if branch else []
    if clash:
        sys.stderr.write(f"warning: branch key {branch} is already used by open card(s) {', '.join(clash)}; two cards on one branch merge and close together: pass --branch agent/<other> if that is not meant\n")
    shared = siblings(tasks_dir, branch) if branch else []
    if shared:
        sys.stderr.write(f"note: {branch} already carries {', '.join(shared)}; this card joins that branch group (all are set Done at merge)\n")
    # The CLI numbers from its own checkout; take a reserved id that is free in every worktree and origin/main instead.
    new_id = alloc(Path(tasks_dir).resolve().parents[1])
    cmd = ["backlog", "task", "create", a.title, "-s", a.status, "--plain", "-a", a.assignee]
    for x in [a.component, a.kind] + a.label:
        cmd += ["-l", x]
    for x in deps:
        cmd += ["--dep", x]
    if milestone:
        cmd += ["--milestone", milestone]
    for x in a.ac + ([f"Live check: {a.live.strip()} (live check)"] if a.worker else []):
        cmd += ["--ac", x]
    cmd += ["--priority", a.priority]
    cmd += ["-d", a.description or "Why: TODO. Done when: TODO."]
    try:
        r = run(cmd, capture_output=True, text=True, timeout=CREATE_TIMEOUT)
    except subprocess.TimeoutExpired:
        sys.stderr.write(CREATE_HANG)
        return 1
    if r.returncode != 0:
        sys.stderr.write(r.stdout + r.stderr)
        return 1
    path = created_path(r.stdout)
    if new_id:
        path = renumber(path, new_id)
    path.write_text(unfold_title(insert_keys(path.read_text(), render_keys(a.card, a.owns, a.exclusive, a.contracts, a.lane, a.due, a.epic, a.ship, a.evidence, a.knob, branch,
                                                                       no_ms, "live" if a.worker else a.verify, a.wireframe, fixes=a.fixes,
                                                                       worker_live=(a.live.strip() if a.worker else None), started=today().isoformat(), serves=a.serves and a.serves.strip(), verify_by=a.verify_by,
                                                                       controls=bool(({a.kind} | set(a.label)) & (scheme.CONTROL_KINDS | {"gate"}))))))
    bad = scheme.yaml_findings(scheme.front_matter(path) or "")
    if bad:
        sys.stderr.write(f"{path}: front matter is not valid YAML: {bad}\n")
        return 1
    print(path)
    return run([sys.executable, "-I", str(HERE / "check.py")]).returncode


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
