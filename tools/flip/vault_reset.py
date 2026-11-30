"""The vault clear of a flip (`flip.py ... --clear-vault`, card vaultclear). User decision 2026-11-29: when loot.vaultTabs is
turned on for a sandbox the OLD vault is cleared, not migrated.

The steps, all under the autodeploy lock (docs/vault.md, "Clearing the vault at the tabs flip"):
  preflight  a dry flip (every flip check), the knob is not on yet, the container's d2bot knows `ops vault clear`
  stop       docker stop (a stopped container is a consistent copy)
  backup     ~/d2play-rescue6-<alias>-<UTC ts>/ : the whole vaults/ tree, the .d2s files and savebackups, tuning.json,
             didle-state.json, container.txt; the file count of vaults/ is compared with the volume's
  clear      an ephemeral `docker run --rm` of the sandbox's own image with its data volume: `d2bot ops vault clear --confirm`
  start      docker start, then the normal flip (backup tuning, write the knob, restart, verify, open the window)
  failure    stop, put the vaults back from the backup (ephemeral run), start; the report names the backup

Nothing here talks to docker itself: every command goes through the `x` callable of flip.Sandbox (the same transport
prefix as every other flip command), so the tests drive it with a fake and a temp directory.
"""
import json
import os
import shlex
import time
from datetime import datetime, timezone

DATA = "/data"
SAVE_DIR = DATA + "/instances/main/d2d/config/d2d/save"
BACKUPS = DATA + "/instances/main/state/savebackups"
DIDLE_STATE = DATA + "/didle/state.json"
VAULTS = DATA + "/vaults"
KNOB = "loot.vaultTabs"
REASON = "vault tabs graduation"
LOCK_WAIT_S = 600


class ResetError(Exception):
    pass


def lock_path(env):
    return env.get("D2_FLIP_LOCK") or os.path.join(env.get("AD_STATE_DIR") or os.path.expanduser("~/.cache/d2-mergeq"), "autodeploy.lock")


def acquire(path, wait_s, sleep=time.sleep, fcntl_mod=None):
    """The autodeploy lock (flock, the file tools/autodeploy.py and the rollout scripts use). Waits up to wait_s, then refuses."""
    import fcntl
    fcntl = fcntl_mod or fcntl
    os.makedirs(os.path.dirname(path), exist_ok=True)
    f = open(path, "a+")
    waited = 0
    while True:
        try:
            fcntl.flock(f, fcntl.LOCK_EX | fcntl.LOCK_NB)
            return f
        except OSError:
            if waited >= wait_s:
                f.close()
                raise ResetError(f"the autodeploy lock {path} is held (a deploy or another flip runs); nothing was changed") from None
            sleep(5)
            waited += 5


def tabs_on(tuning_text):
    """True when the tuning file overrides loot.vaultTabs to a non-zero value."""
    try:
        v = json.loads(tuning_text)["data"]["overrides"].get(KNOB, 0) if tuning_text and tuning_text.strip() else 0
    except (ValueError, KeyError, TypeError, AttributeError):
        raise ResetError("tuning file unreadable: cannot tell whether loot.vaultTabs is already on") from None
    return bool(v)


class VaultReset:
    def __init__(self, x, container, alias, binpath, env, out=print, now=None, sleep=time.sleep):
        self.x, self.c, self.alias, self.bin, self.out, self.sleep = x, container, alias or container, binpath, out, sleep
        self.now = now or (lambda: datetime.now(timezone.utc))
        self.stamp = self.now().strftime("%Y%m%dT%H%M%SZ")
        self.root = env.get("D2_FLIP_RESCUE_ROOT", "$HOME")
        self.dest = f"{self.root}/d2play-rescue6-{self.alias}-{self.stamp}"
        self.tuning = env.get("D2_FLIP_TUNING", DATA + "/instances/main/state/tuning.json").format(instance=container)
        self.image = self.volume = self.user = ""
        self.heroes = []
        self.stopped = False
        self.clearing = False  # set once the first clear ran: only then is there anything to put back

    def sh(self, script, timeout=300):
        return self.x(["sh", "-c", script], timeout=timeout)

    # --- facts ---------------------------------------------------------------------------------------
    def discover(self):
        fmt = ('{{.Config.Image}}|{{range .Mounts}}{{if eq .Destination "/data"}}{{.Name}}{{end}}{{end}}|{{.Config.User}}')
        self.image, self.volume, self.user = self.x(["docker", "inspect", "--format", fmt, self.c], timeout=30).strip().split("|")
        if not self.image or not self.volume:
            raise ResetError(f"{self.c}: no image or no named data volume mounted at /data (got image={self.image!r} volume={self.volume!r})")
        ls = self.x(["docker", "exec", self.c, "ls", "-1", VAULTS], timeout=30)
        self.heroes = [h for h in ls.split() if ".cleared-" not in h]
        if not self.heroes:
            raise ResetError(f"{self.c}: {VAULTS} has no hero directory")

    def probe_verb(self):
        """The container's d2bot must know the verb: run it without --confirm, which it refuses with code 2 and says so."""
        try:
            out = self.x(["docker", "exec", self.c, self.bin, "ops", "vault", "clear", "--dir", f"{VAULTS}/{self.heroes[0]}/vault", "--reason", "probe"], timeout=30)
        except Exception as e:  # a refusal exits non-zero; the transport turns that into an error text
            out = str(e)
        if "refusing without --confirm" not in out:
            raise ResetError(f"{self.bin} in {self.c} has no `ops vault clear` (release too old: update the sandbox first)")

    def plan(self):
        n = len(self.heroes)
        return [
            f"preflight: dry flip, {KNOB} not on yet, `{self.bin} ops vault clear` known to the container",
            f"stop {self.c}",
            f"backup to {self.dest}/ : vaults/ ({n} hero dir), .d2s files and savebackups, tuning.json, didle-state.json, container.txt; vault file count checked",
            f"clear: docker run --rm {self.image or '<image>'} with volume {self.volume or '<data volume>'}: d2bot ops vault clear --confirm --reason '{REASON}' for {', '.join(self.heroes) or '<heroes>'}",
            f"start {self.c}, then the normal flip (backup tuning, knob, restart, verify, window); a failure puts vaults/ back from the backup",
        ]

    # --- steps ---------------------------------------------------------------------------------------
    def stop(self):
        self.stopped = True  # also when the stop errors: its state is then unknown and the failure path starts it
        self.x(["docker", "stop", "-t", "60", self.c], timeout=120)

    def start(self):
        self.x(["docker", "start", self.c], timeout=120)
        self.stopped = False

    def _run(self, inner, mounts=""):
        user = f"--user {shlex.quote(self.user)} " if self.user else ""
        return (f"docker run --rm {user}--cap-drop ALL --security-opt no-new-privileges -v {shlex.quote(self.volume)}:{DATA} {mounts}"
                f"--entrypoint sh {shlex.quote(self.image)} -c {shlex.quote(inner)}")

    def backup(self):
        d = self.dest
        self.sh(f'mkdir -p "{d}/vaults" && [ -d "{d}" ]')
        self.x(["sh", "-c", f'docker cp {shlex.quote(self.c + ":" + VAULTS + "/.")} "{d}/vaults/"'], timeout=600)
        self.x(["sh", "-c", f'docker cp {shlex.quote(self.c + ":" + SAVE_DIR + "/.")} "{d}/"'], timeout=300)
        for src, name in ((BACKUPS + "/.", ""), (self.tuning, "tuning.json"), (DIDLE_STATE, "didle-state.json")):
            try:  # best effort: a sandbox that never saved has no savebackups
                self.sh(f'docker cp {shlex.quote(self.c + ":" + src)} "{d}/{name}"')
            except Exception as e:
                self.out(f"backup: {src} skipped ({e})")
        self.sh(f'printf "%s\\n" {shlex.quote(self.c + " " + self.image + " " + self.volume)} > "{d}/container.txt"')
        have = int(self.sh(f'find "{d}/vaults" -type f | wc -l').strip() or 0)
        want = int(self.sh(self._run(f"find {VAULTS} -type f | wc -l")).strip() or 0)
        if have != want:
            raise ResetError(f"backup check failed: {have} vault files in {d}, {want} in the volume")
        return have

    def clear(self):
        self.clearing = True
        for h in self.heroes:
            cmd = f"{shlex.quote(self.bin)} ops vault clear --dir {VAULTS}/{shlex.quote(h)}/vault --reason {shlex.quote(REASON)} --confirm"
            out = self.sh(self._run(cmd))
            self.out(f"clear {h}: {out.strip()[:300]}")

    def restore(self):
        """Put the vault trees back from the backup (the container must be stopped; this stops it first)."""
        if not self.stopped:
            self.stop()
        mounts = f"-v {self.dest}:/backup:ro "
        inner = "set -e; " + "; ".join(
            f"rm -rf {VAULTS}/{shlex.quote(h)}/vault && cp -a /backup/vaults/{shlex.quote(h)}/vault {VAULTS}/{shlex.quote(h)}/vault" for h in self.heroes)
        self.sh(self._run(inner, mounts))
        self.start()


def wait_operator(flipper, sb, sleep, limit=None):
    """`docker exec true` answers before the bot has opened its operator socket; the flip's baseline `ops status` needs it.
    Polls `sb.status()` every 5 s up to the flipper's ready limit (a sandbox without status, the test fake, is ready)."""
    st = getattr(sb, "status", None)
    limit = limit if limit is not None else getattr(flipper, "ready_s", 240)
    waited = 0
    while st:
        try:
            st()
            return
        except Exception as e:
            if waited >= limit:
                raise ResetError(f"the bot's operator socket never answered after {waited}s: {e}") from None
        sleep(5)
        waited += 5


def run(flipper, make_sandbox, instance, knobs, why, window_s, alias, env, force_clear=False, out=print, sleep=time.sleep, lockf=None):
    """The whole sequence. `flipper` is the real Flipper (its wait_ready and flip are reused), `make_sandbox(instance)` the
    sandbox that has `_x`. Returns the flip window. Raises ResetError or FlipError; on a failure after the stop the vault is
    restored and the container started again before the error propagates."""
    if not instance or instance.startswith("-"):
        raise ResetError("--clear-vault needs an explicit sandbox name")
    if KNOB not in knobs or not knobs[KNOB]:
        raise ResetError(f"--clear-vault goes with turning {KNOB} on ({KNOB}=1)")
    sb = make_sandbox(instance)
    vr = VaultReset(sb._x, sb.instance, alias, sb.bin, env, out=out, sleep=sleep)
    sb.probe()
    if tabs_on(sb.read_tuning()) and not force_clear:
        raise ResetError(f"{sb.instance} already has {KNOB} on: its vault is the tabs vault; --force-clear to wipe it anyway")
    vr.discover()
    vr.probe_verb()
    # every flip check, no write (the real flip below cannot then fail on a precondition after the vault is gone)
    type(flipper)(make_sandbox, flipper.store, flipper.ledger, clock=flipper.clock, sleep=sleep, out=lambda *_: None, env=flipper.env,
            dry_run=True, reflip=flipper.reflip).flip(instance, knobs, why, window_s)
    for i, line in enumerate(vr.plan(), 1):
        out(f"{'DRY-RUN ' if flipper.dry else ''}step {i}: {line}")
    if flipper.dry:
        out("DRY-RUN nothing written, nothing stopped")
        return None
    own = lockf is None
    lockf = lockf or acquire(lock_path(env), LOCK_WAIT_S, sleep)
    try:
        try:
            vr.stop()
            n = vr.backup()
            out(f"backup {vr.dest}: {n} vault file(s) checked against the volume")
            vr.clear()
            vr.start()
            flipper.wait_ready(sb)
            wait_operator(flipper, sb, sleep)
            return flipper.flip(instance, knobs, why, window_s)
        except Exception as e:
            out(f"VAULT CLEAR FAILED {sb.instance}: {e}; " + (f"restoring vaults/ from {vr.dest}" if vr.clearing else "the vault was not touched"))
            try:
                if vr.clearing:
                    vr.restore()
                elif vr.stopped:
                    vr.start()
            except Exception as e2:
                raise ResetError(f"{e}; AND the restore failed ({e2}): the backup is {vr.dest}, the container may be stopped") from e
            raise ResetError(f"{e}; " + (f"vaults/ restored from {vr.dest}, " if vr.clearing else "vault untouched, ") + "container started") from e
    finally:
        if own:
            lockf.close()
