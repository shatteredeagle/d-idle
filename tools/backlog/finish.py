#!/usr/bin/env python3
"""Finish a worker card: fill result/evidence/verified, tick the non-live boxes, run the card-state check strictly.

  python3 -I tools/backlog/finish.py <task-number> --result "what is done, verified live or not" --evidence "commands run" \\
      [--verified offline|U] [--all-met] [--note TEXT] [--tick 1,2] [--repo DIR]

Writes only what check.py and cardstate.py already demand (they are unchanged):
  - `result:`, `evidence:` (one-line scalars) and `verified:` (offline by default; never `live`, a live proof is the live box).
  - ticks the NON-live boxes (all of them, or only --tick K,K). A live box (cardstate.LIVE_BOX) is never ticked and the
    `live_check:` line is never touched.
  - `partial: true` and its `partial_reason:` are removed only with --all-met, which also demands every non-live box ticked.
Refuses (exit 2, nothing written) when the card would end with every box ticked and no open live box (a card like that is the
hygiene ratchet's verify_all_ticked), or when --all-met is given while a non-live box stays open.
Also refuses (exit 2) when the card's `started:` date (new_task.py --worker) is later than today (a result older than its start: a
stale clock or a copied card) unless --note TEXT says why; the note is written as `finish_note:`.
Likewise (exit 2, same --note escape) when `result`/`evidence` text names a day (YYYY-MM-DD) earlier than the card's `started:` or the
day of the first commit of its `branch:` (git log origin/main..branch; skipped when the branch is missing or has no commits), or
when today is earlier than that first commit day. Days only; a missing date never fails.
Then it runs cardstate's per-card check in strict mode (exit 1 on any problem) and prints ONE line to paste into the report.
Before that it rewrites a `branch:` that is not a work branch (a lane base, a harness worktree branch, missing) to the branch
the worktree is on when that is a work branch (agent/<name>), so auto_done finds the card at merge; two split cards of one branch end
up with the same `branch:`. The rewrite is reported on stderr.
Standard library only.
"""
import argparse
import datetime
import re
import subprocess
import sys
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
import cardstate  # noqa: E402
import check as scheme  # noqa: E402
from new_task import current_branch, work_branch, yaml_value  # noqa: E402

HERE = Path(__file__).resolve().parent
BOX = re.compile(r"^- \[([ xX])\] (?:#(\d+) )?(.*)$")


def find_card(repo, n):
    hits = sorted((Path(repo) / "backlog" / "tasks").glob(f"task-{n} - *.md"))
    return hits[0] if hits else None


def set_key(fm, key, value):
    """Replace or add `key: value` in the frontmatter text `fm` (lines between the --- fences); a folded continuation is dropped."""
    lines = fm.split("\n")
    out, i, done = [], 0, False
    while i < len(lines):
        ln = lines[i]
        if re.match(rf"{key}:", ln):
            i += 1
            while i < len(lines) and lines[i].startswith((" ", "\t")):
                i += 1
            if value is not None and not done:
                out.append(f"{key}: {value}")
            done = True
            continue
        out.append(ln)
        i += 1
    if not done and value is not None:
        while out and out[-1] == "":
            out.pop()
        out.append(f"{key}: {value}")
    return "\n".join(out)


def rewrite_branch(text, current):
    """-> (new text, old branch or None when unchanged). Sets `branch:` to current when the card's is not a work branch."""
    m = re.match(r"---\n(.*?)\n---\n", text, re.S)
    if not m:
        return text, None
    b = re.search(r"^branch: *\"?([^\s\"]+)", m.group(1), re.M)
    old = b.group(1) if b else ""
    new = work_branch(old, current)
    if new == old:
        return text, None
    return "---\n" + set_key(m.group(1), "branch", new) + "\n---\n" + text[m.end():], old or "(none)"


def first_commit_day(repo, branch):
    """Day (YYYY-MM-DD) of the oldest commit of branch not on origin/main, or None when unknown."""
    try:
        r = subprocess.run(["git", "-C", str(repo), "log", "--reverse", "--format=%cs", f"origin/main..{branch}"],
                           capture_output=True, text=True, timeout=30)
    except (OSError, subprocess.SubprocessError):
        return None
    out = r.stdout.split() if r.returncode == 0 else []
    return out[0] if out else None


def finish(text, result, evidence, verified, all_met, only, note=None, today=None, first_commit=None):
    """-> (new text, ticked box numbers, error). error is a message for exit 2."""
    m = re.match(r"---\n(.*?)\n---\n", text, re.S)
    ac = re.search(r"(<!-- AC:BEGIN -->\n)(.*?)(<!-- AC:END -->)", text, re.S)
    if not m or not ac:
        return text, [], "no frontmatter or no acceptance block"
    lines = ac.group(2).split("\n")
    ticked, open_live, open_other = [], 0, 0
    for k, ln in enumerate(lines):
        b = BOX.match(ln)
        if not b:
            continue
        num = int(b.group(2) or sum(1 for x in lines[:k + 1] if BOX.match(x)))
        live = bool(cardstate.LIVE_BOX.search(b.group(3)))
        if b.group(1) != " ":
            continue
        if live:
            open_live += 1
        elif only is None or num in only:
            lines[k] = f"- [x] {ln[6:]}"
            ticked.append(num)
        else:
            open_other += 1
    if not open_live:
        return text, [], "the card would end with every box ticked and no open live box (verify_all_ticked); add the live-check box first (new_task.py --worker --live) and tick nothing live"
    if all_met and open_other:
        return text, [], f"--all-met given but {open_other} non-live box(es) stay open"
    st = re.search(r"^started: *(\d{4}-\d{2}-\d{2})\s*$", m.group(1), re.M)
    if st and st.group(1) > (today or datetime.date.today()).isoformat() and not note:
        return text, [], f"the card says started: {st.group(1)}, later than today; pass --note TEXT saying why the result is older than the start"
    today_s = (today or datetime.date.today()).isoformat()
    floor = max([d for d in (st and st.group(1), first_commit) if d], default=None)
    if floor and not note:
        early = sorted(d for d in set(re.findall(r"\d{4}-\d{2}-\d{2}", result + " " + evidence)) if d < floor)
        if early:
            return text, [], f"result/evidence names {early[0]}, earlier than the card's start or first commit ({floor}); pass --note TEXT saying why"
        if first_commit and today_s < first_commit:
            return text, [], f"today ({today_s}) is earlier than the branch's first commit ({first_commit}); pass --note TEXT saying why"
    fm = set_key(m.group(1), "result", yaml_value(result))
    fm = set_key(fm, "evidence", yaml_value(evidence))
    fm = set_key(fm, "verified", verified)
    if note and (st or first_commit):
        fm = set_key(fm, "finish_note", yaml_value(note))
    if all_met:
        fm = set_key(set_key(fm, "partial", None), "partial_reason", None)
    new_ac = ac.group(1) + "\n".join(lines) + ac.group(3)
    body = text[m.end():]
    body = body[:ac.start() - m.end()] + new_ac + body[ac.end() - m.end():]
    return "---\n" + fm + "\n---\n" + body, ticked, ""


def main(argv=None):
    ap = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    ap.add_argument("number", type=int)
    ap.add_argument("--result", required=True)
    ap.add_argument("--evidence", required=True)
    ap.add_argument("--verified", choices=["offline", "U"], default="offline")
    ap.add_argument("--all-met", action="store_true", help="every non-live criterion is met: drop partial: and partial_reason:")
    ap.add_argument("--tick", help="comma list of box numbers to tick (default: every open non-live box)")
    ap.add_argument("--note", help="why the result is older than the card's started: date (required only then)")
    ap.add_argument("--repo", default=str(HERE.parents[1]))
    a = ap.parse_args(argv)
    f = find_card(a.repo, a.number)
    if not f:
        print(f"finish: no card task-{a.number} under {a.repo}/backlog/tasks", file=sys.stderr)
        return 1
    only = {int(x) for x in a.tick.split(",") if x.strip()} if a.tick else None
    text, old_branch = rewrite_branch(f.read_text(), current_branch(a.repo))
    br = re.search(r"^branch: *\"?([^\s\"]+)", text, re.M)
    fc = first_commit_day(a.repo, br.group(1)) if br else None
    new, ticked, err = finish(text, a.result.strip(), a.evidence.strip(), a.verified, a.all_met, only,
                              (a.note or "").strip() or None, None, fc)
    if err:
        print(f"finish: refused (nothing written): {err}", file=sys.stderr)
        return 2
    f.write_text(new)
    if old_branch:
        print(f"finish: branch: {old_branch} was not a work branch, rewritten to {re.search(r'^branch: *(\S+)', new, re.M).group(1)}", file=sys.stderr)
    fm = scheme.parse(f)
    probs = cardstate.problems(f, fm) + [p for p in scheme.yaml_findings(scheme.front_matter(f) or "")]
    for p in probs:
        print("FAIL cardstate: " + p)
    if probs:
        return 1
    bx = cardstate.boxes(new)
    state = "partial" if fm.get("partial", "").lower() == "true" else "complete"
    print(f"cardstate strict ok: {fm['id'].upper()} {state}, boxes {sum(1 for ok, _ in bx if ok)}/{len(bx)} ticked "
          f"(ticked {','.join(map(str, ticked)) or 'none'}), live box open, verified: {a.verified}")
    return 0


if __name__ == "__main__":
    sys.exit(main())
