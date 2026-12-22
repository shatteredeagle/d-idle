# Merge lock age cap and needs-you line (design note and patch spec)

> status: PROPOSAL, 2026-12-21 (card lockcap, TASK-75326). Nothing here is applied: the code is in the private ops repo (`tools/mergeq.py`), the coordinator applies the patch. Tags: V = read in the ops checkout (file:function), S = secondary (REVIEW-procq-2 finding 4), U = unverified.

## 1. Problem
`lock_owner_dead()` returns `(False, pid)` whenever it cannot judge, so `clear_dead_lock()` never removes such a lock and nothing tells the owner (V: mergeq.py `lock_owner_dead`, `clear_dead_lock`). `cmd_list` / `cmd_status` only print "merge lock held (...)" (V: `lock_owner`). A stuck lock holds the queue for an unbounded time. Metric: hours a stuck lock stays unnoticed; target at most cap + one worker cycle.

## 2. Locks the worker cannot judge (V, each is a `return False` branch of `lock_owner_dead`)
1. No pid file, or an unreadable or malformed one (legacy lock made by the old `mkdir` takers).
2. pid file written in another PID namespace or on another host (fields 4 and 5 differ from `_ns_id()` / `_host()`).
3. `/proc/<pid>` exists but its start time is unreadable (`pid_start` returns "").
4. Owner dead but a member of its process group (field 3) still runs: judged "children still running", so kept. This is correct for a live job; it is unjudgeable only once it is old.
A lock whose owner is alive and recent is not in scope; it is the normal case. A dead-owner lock with an empty group is cleared today and stays so.

## 3. Design
- Age: `time.time() - os.stat(LOCK).st_mtime` (the lock dir is created at take time; the pid file write does not change an existing dir's identity but does change mtime, so use the mtime of the pid file when present, else the dir: `age = now - max-free: min(mtime(dir), mtime(pid))`, i.e. the OLDER of the two, which is the take time). Cap `MERGEQ_LOCK_AGE_CAP` (seconds, default 2700 = 45 min, tunable like `MERGEQ_HOLD_ALERT_AFTER`). A merge that legitimately runs longer than the cap with a live, judgeable owner is NOT alerted: the alert fires only when the lock is still held after `clear_dead_lock` returned False AND the reason is one of the four above (judgeable-alive owners are excluded by checking `lock_owner_dead` reason, see 4).
- Once only: remember the lock identity (`st_ino`, `st_mtime_ns` of the dir) in a module variable `_LOCK_ALERTED`; log and alert one time per identity; a new lock or a cleared lock resets it. The needs-you id is `mergeq-lock-stuck` (stable, so `needs-you.sh add` is idempotent); it is closed with `_needs_you("done", "mergeq-lock-stuck", "lock released")` when the lock is gone or cleared.
- Never auto-remove: the worker only reports. Removing a lock whose group still runs would let two merges push at once.
- Where: called right after `clear_dead_lock("loop")` in the worker loop (mergeq.py ~2339), so detection is within one cycle (V: the loop calls `touch_heartbeat()` and `clear_dead_lock("loop")` each pass). Also callable from `cmd_status` for display ("merge lock held 62 min, unjudgeable: <reason>").

## 4. Patch spec (mergeq.py, not applied)
1. Change `lock_owner_dead` to return a third value, or add `lock_judgement(lock=None) -> (state, pid, why)` where state is "dead", "alive" or "unjudgeable" and `why` is one of `no-pid-file`, `foreign-ns-or-host`, `proc-unreadable`, `pgid-members`. `lock_owner_dead` stays as a wrapper (`state == "dead"`) so existing callers and `tools/tests/test_procq.py` do not change. "alive" is only the case where the pid start time matches.
2. Add `LOCK_AGE_CAP = float(os.environ.get("MERGEQ_LOCK_AGE_CAP", "2700"))` next to `HOLD_ALERT_AFTER`.
3. Add `check_lock_age()`:
   - no lock dir: reset `_LOCK_ALERTED`, `_needs_you("done", "mergeq-lock-stuck", ...)` if an alert was open, return.
   - `state, pid, why = lock_judgement()`; return unless `state == "unjudgeable"`; compute age as in section 3; return if `age < LOCK_AGE_CAP` or identity already in `_LOCK_ALERTED`.
   - Text: owner text = `lock_owner()` (second line of `owner`, cut to 120 chars), `pid`, the pgid from the pid file field 3, and `pgid_members(pgid, exclude=(os.getpid(),))` (cap the list at 10 pids). `log(...)` once and `_needs_you("add", "mergeq-lock-stuck", "soon", "merge lock held %d min, unjudgeable (%s): owner '%s' pid %d pgid %s members %s. Manual step: check the members are empty (ps -o pid,cmd -p ...), then rmdir %s" % (...)[:300], "see ~/.cache/d2-mergeq/worker.log")`. Use `alert_owner` only if a phone push is wanted; the card asks for the needs-you line, so call `_needs_you` directly and keep push out.
   - Add the identity to `_LOCK_ALERTED`; `event("alert", what="merge-lock-stuck", pid=pid, why=why)`.
4. Call `check_lock_age()` after `clear_dead_lock("loop")` in the worker loop, wrapped in try/except that logs (the check must never stop the loop). Add the line to `cmd_status`.

## 5. Tests to add (tools/tests/test_procq.py style; set `MERGEQ_LOCK` to a tmp dir, `MERGEQ_LOCK_AGE_CAP` small, `os.utime` to age the dir, monkeypatch `_needs_you` to record calls)
1. Aged lock, no pid file: one `add` call naming the owner text; a second `check_lock_age()` call adds none (once only).
2. Aged lock, pid file with a foreign namespace field: one call, text contains `foreign-ns-or-host`, the pid and the pgid.
3. Aged lock, owner dead, a child process alive in the group (spawn `sleep` in a new session): one call listing that child pid; after the child is killed `clear_dead_lock` removes the lock and `check_lock_age` sends `done`.
4. Young lock (age below cap), unjudgeable: no call.
5. Aged lock with a live judgeable owner (own pid, matching start time): no call.
6. Lock replaced by a new one (new inode) after an alert: a second alert is allowed.
7. `needs-you.sh` failing (rc 1): logged once, no exception, loop continues.
8. Existing `test_procq.py` cases pass unchanged (wrapper).

## 6. Live check (open; needs the worker host)
Create a lock dir with no pid file, `touch -d '-50 min'` it, run one worker cycle; expect exactly one `mergeq-lock-stuck` line in `docs/needs-you.md` with owner text, pid and pgid members, none on the next cycle; remove the lock dir and expect the line closed. Review at 14 days: count of lines filed, and the longest age at which a lock was found.
