"""Shared waits for the headless page checks (card uicheckwait). Not a check itself (the name does not end in check.py).
Import from a check run with python3 -I (which drops the script directory from sys.path):
    sys.path.insert(0, os.path.dirname(os.path.abspath(__file__))); import uiwait
wait_ready(base): poll the viewer until its page and a JSON route answer 200 (60 s).
go(pg, url): goto with a retry on a refused connection, then settle(pg).
settle(pg): poll the page text until unchanged for 500 ms (max 5 s), so the page's own wording passes have run."""
import time, urllib.request

READY_PATHS = ("watch/policy", "api/hero", "api/hero/plan")


def _ok(url):
    try:
        with urllib.request.urlopen(url, timeout=3) as r:
            return r.status == 200
    except Exception:
        return False


def wait_ready(base, timeout=60.0):
    base = base.rstrip("/") + "/"
    end = time.monotonic() + timeout
    while True:
        if _ok(base + READY_PATHS[0]) and any(_ok(base + p) for p in READY_PATHS[1:]):
            return
        if time.monotonic() > end:
            raise SystemExit(f"viewer at {base} not ready after {timeout:.0f} s (no 200 from {', '.join(READY_PATHS)})")
        time.sleep(0.5)


def go(pg, url, tries=20):
    for i in range(tries):
        try:
            pg.goto(url, wait_until="load")
            break
        except Exception as e:
            if "ERR_CONNECTION" not in str(e) or i == tries - 1:
                raise
            time.sleep(1)
    settle(pg)


def settle(pg, quiet=0.5, limit=5.0):
    try:
        pg.wait_for_load_state("networkidle", timeout=int(limit * 1000))
    except Exception:
        pass
    end = time.monotonic() + limit
    last, since = None, time.monotonic()
    while time.monotonic() < end:
        t = pg.evaluate("document.body.innerText + '|' + document.body.getElementsByTagName('*').length")
        if t != last:
            last, since = t, time.monotonic()
        elif time.monotonic() - since >= quiet:
            return
        pg.wait_for_timeout(100)
