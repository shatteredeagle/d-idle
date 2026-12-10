"""Import today's phase-2 queue and finished rows without touching the live runs (docs/process/lab-driver.md section 6).

Reads (never writes) the old driver's queue.txt, state/*.state|tries|pid|m4 and sum/p2-ROW-SEED/results.json. Writes only into the new
--state dir: queue.txt (arm derived from the row-name suffix when it is an arm of arms.json), state.json with the finished rows as
done plus their bound results. Rows that are live in the old driver are left QUEUED here and listed: start the new driver only when
they are done (or stop them yourself), or the new driver would start a second copy.
"""
import json
import os

import core


def main(a):
    old, sumd = a.old_state, a.old_sum
    arms = json.load(open(a.arms)) if a.arms else {}
    rows = []
    for line in open(os.path.join(old, "queue.txt")):
        f = line.split()
        if len(f) < 3:
            continue
        arm = next((n for n in arms if f[0].endswith("-" + n)), "control")
        rows.append(core.Row(f[0], f[1], int(f[2]), arm))
    os.makedirs(a.state, exist_ok=True)
    state, live = {"jobs": {}, "results": [], "paused": False}, []
    st = os.path.join(old, "state")
    m4jobs = {}   # M4 results are in sum/<job id>; the old driver.log names them: "done m4 KEY JOB"
    try:
        for line in open(os.path.join(old, "driver.log"), errors="replace"):
            w = line.split()
            if "done" in w and "m4" in w and len(w) > w.index("m4") + 2:
                m4jobs[w[w.index("m4") + 1]] = w[w.index("m4") + 2]
    except OSError:
        pass
    for r in rows:
        k = r.key
        j = {"state": "queued", "tries": 0, "ttl_kills": 0}
        for suffix, field in ((".tries", "tries"), (".ttlkills", "ttl_kills")):
            try:
                j[field] = int(open(os.path.join(st, k + suffix)).read())
            except (OSError, ValueError):
                pass
        try:   # the old driver skipped a row at 3 tries and marked a third TTL kill 'ttlgiveup'; keep both decisions
            old_state = open(os.path.join(st, k + ".state")).read().strip()
        except OSError:
            old_state = ""
        if old_state == "ttlgiveup" or j["tries"] >= core.DEFAULTS["max_infra_tries"]:
            j["state"] = "giveup"
        jobdir = m4jobs.get(k) or f"p2-{r.row}-{r.seed}"
        res = os.path.join(sumd, jobdir, "results.json")
        if os.path.exists(res):
            rec, problem = core.bind(r, "m4" if k in m4jobs else "worker", json.load(open(res)))
            if rec:
                rec["job"] = jobdir
                state["results"].append(rec)
                j["state"] = "done"
            else:
                print(f"skip {k}: {problem}")
        elif os.path.exists(os.path.join(st, k + ".pid")) or os.path.exists(os.path.join(st, k + ".m4")):
            live.append(k)
        state["jobs"][k] = j
    with open(os.path.join(a.state, "queue.txt"), "w") as f:
        f.write("".join(f"{r.row} {r.cls} {r.seed}" + (f" {r.arm}" if r.arm != "control" else "") + "\n" for r in rows))
    json.dump(state, open(os.path.join(a.state, "state.json"), "w"), indent=1, sort_keys=True)
    json.dump(state["results"], open(os.path.join(a.state, "results.json"), "w"), indent=1)
    done = sum(1 for j in state["jobs"].values() if j["state"] == "done")
    print(f"{len(rows)} rows, {done} done with bound results, {len(live)} live in the old driver (left queued here): {', '.join(live) or '-'}")
    return 0
