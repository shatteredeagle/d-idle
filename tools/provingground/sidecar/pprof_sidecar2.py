#!/usr/bin/env python3
# CPU-profile + stall-dump sidecar for one andyrecert arm (D2BOT_PPROF_HTTP=1 arms only; needs the pprofroutes tip).
# Usage: SIDECAR_BASE=<dir holding the arm dirs> pprof_sidecar2.py ARM
# - SIDECAR_BASE is required (no default night dir); the arm dir is $SIDECAR_BASE/ARM and must exist.
# - reads the answer listener address from the arm's bot.log line 'ladder on ... "answer":"127.0.0.1:PORT"'
# - at ~60 virtual minutes (tick vtMs): cpuprofile (30 s) + allocs + heap into <arm>/pprof/.
# - on a stall trigger ('invariant mode-no-exit', 'campaign stalled', a 'for=' stall over 1216 s, or 30 virtual
#   minutes with kills and xp unchanged; at most one episode per 600 s) it writes, in order:
#   stall-counters (before), stall-status (before), goroutine dump 1 (debug=2), 30 s later goroutine dump 2,
#   stall-status (after), stall-counters (after), then a stall cpuprofile. The counters are the step and dump
#   rows of the last d2dtrace line of the bot log. The last 3 of each stall artefact are kept.
# - run-dir guard: a non-empty <arm>/pprof is renamed to pprof-r1, -r2, ... first (same rule as andyrecert.sh).
# - exits when the arm dir gets results.json. Token: <data dir>/wtoken beside the arm's data dir, else env D2BOT_WATCH_TOKEN.
import sys, os, re, time, glob, urllib.request, urllib.error

STALL_GAP_S = 30  # between the two goroutine dumps (card dumpinstr 75438 #1)
ARM_RE = re.compile(r'^[A-Za-z0-9][A-Za-z0-9._-]*$')


class Sidecar:
    def __init__(self, arm, base, tok='', sleep=time.sleep, clock=time.time):
        if not ARM_RE.match(arm or ''):
            raise SystemExit('sidecar: bad arm name %r' % arm)
        if not base:
            raise SystemExit('sidecar: SIDECAR_BASE is not set')
        self.arm = arm
        self.base = os.path.join(os.path.expanduser(base), arm)
        if not os.path.isdir(self.base):
            raise SystemExit('sidecar: arm dir %s does not exist' % self.base)
        self.tok = tok
        self.sleep = sleep
        self.clock = clock
        self.pdir = self.base + '/pprof'
        self.guard()
        self.addr = None
        self.did60 = False
        self.seen_stall = None
        self.tail = 0
        self.lastchg = {'k': None, 'vt': 0}

    def log(self, m):
        print(time.strftime('%H:%M:%S'), m, flush=True)

    def guard(self):
        if os.path.isdir(self.pdir) and os.listdir(self.pdir):
            n = 1
            while os.path.exists('%s-r%d' % (self.pdir, n)):
                n += 1
            os.rename(self.pdir, '%s-r%d' % (self.pdir, n))
            self.log('%s was not empty, kept as %s-r%d' % (self.pdir, self.pdir, n))
        os.makedirs(self.pdir, exist_ok=True)

    def rowfiles(self, pat):
        # wired layout: base is the run dir (base/out/); older layout: base/<row>/out/. pprof* never hold out/
        g = glob.glob(self.base + '/out/' + pat) + glob.glob(self.base + '/*/out/' + pat)
        return sorted(f for f in g if not os.path.basename(os.path.dirname(os.path.dirname(f))).startswith('pprof'))

    def botlog(self):
        g = self.rowfiles('*.bot.log')
        return g[0] if g else None

    def done(self):
        return bool(self.rowfiles('results.json'))

    def call(self, path, post=False):
        req = urllib.request.Request('http://%s%s' % (self.addr, path), method='POST' if post else 'GET',
                                     data=b'' if post else None)
        if self.tok:
            req.add_header('Authorization', 'Bearer ' + self.tok)
        try:
            with urllib.request.urlopen(req, timeout=20) as r:
                return r.status, r.read()
        except urllib.error.HTTPError as e:
            return e.code, e.read()
        except Exception as e:
            return 0, str(e).encode()

    def stamp(self):
        return time.strftime('%H%M%S', time.gmtime(self.clock()))

    def save(self, route, tag, ext):
        c, b = self.call(route)
        if c != 200:
            self.log('GET %s -> %s' % (route, c))
            return None
        p = '%s/%s-%s.%s' % (self.pdir, tag, self.stamp(), ext)
        open(p, 'wb').write(b)
        self.log('saved %s %d bytes' % (p, len(b)))
        return p

    def status_line(self, f):
        # never empty, never truncated: widen the window until a tick (else a minute line) is found
        for win in (400000, 2000000, 8000000, 64000000):
            last = None
            try:
                with open(f, 'rb') as h:
                    h.seek(max(os.path.getsize(f) - win, 0))
                    for l in h.read().decode(errors='replace').splitlines():
                        if '"msg":"tick"' in l or (last is None and '"msg":"minute"' in l):
                            last = l
            except Exception as e:
                last = 'read error %s' % e
            if last:
                return last
        return 'no tick or minute line found'

    def counters(self, f):
        # the step and dump rows of the last d2dtrace line (n= is the cumulative call count)
        last = None
        try:
            with open(f, 'rb') as h:
                h.seek(max(os.path.getsize(f) - 2000000, 0))
                for l in h.read().decode(errors='replace').splitlines():
                    if '"msg":"d2dtrace"' in l:
                        last = l
        except Exception as e:
            return 'read error %s' % e
        if not last:
            return 'no d2dtrace line'
        out = []
        for verb in ('step', 'dump'):
            m = re.search(r'\\n%s\s+n=(\d+)' % verb, last)
            out.append('%s n=%s' % (verb, m.group(1) if m else '?'))
        m = re.search(r'"virtual":(\d+)', last)
        return ' '.join(out) + (' virtual_ns=' + m.group(1) if m else '')

    def note(self, name, text):
        open('%s/%s-%s.txt' % (self.pdir, name, self.stamp()), 'w').write(text + '\n')

    def stuck30(self, chunk):
        # 30 virtual minutes with kills and xp unchanged (catches stalls with no mode-no-exit hit)
        for l in chunk.splitlines():
            if '"msg":"tick"' not in l:
                continue
            m = re.search(r'"kills":(\d+),"xp":(\d+).*"vtMs":(\d+)', l)
            if not m:
                continue
            k = (m.group(1), m.group(2))
            vt = int(m.group(3))
            if self.lastchg['k'] != k:
                self.lastchg['k'] = k
                self.lastchg['vt'] = vt
            elif vt - self.lastchg['vt'] >= 30 * 60 * 1000:
                return True
        return False

    def stall(self, f):
        self.note('stall-counters-before', self.counters(f))
        self.note('stall-status-before', self.status_line(f))
        self.save('/api/debug/pprof/goroutine?debug=2', 'stall-goroutine1', 'txt')
        self.sleep(STALL_GAP_S)
        self.save('/api/debug/pprof/goroutine?debug=2', 'stall-goroutine2', 'txt')
        self.note('stall-status-after', self.status_line(f))
        self.note('stall-counters-after', self.counters(f))
        for pat in ('goroutine1', 'goroutine2', 'status-before', 'status-after', 'counters-before', 'counters-after'):
            for old in sorted(glob.glob('%s/stall-%s-*' % (self.pdir, pat)))[:-3]:
                os.remove(old)

    def take(self, tag):
        c, b = self.call('/api/debug/cpuprofile?secs=30', True)
        if c != 202:
            self.log('start failed %s %s' % (c, b[:100]))
            return False
        self.sleep(33)
        for _ in range(10):
            c, b = self.call('/api/debug/cpuprofile/file')
            if c == 200:
                break
            self.sleep(3)
        if c != 200:
            self.log('fetch failed %s' % c)
            return False
        p = '%s/cpu-%s-%s.pprof' % (self.pdir, tag, self.stamp())
        open(p, 'wb').write(b)
        self.log('saved %s %d bytes' % (p, len(b)))
        for old in sorted(glob.glob(self.pdir + '/cpu-stall-*.pprof'))[:-3]:
            os.remove(old)
        return True

    def find_addr(self, f):
        with open(f, errors='replace') as h:
            for l in h:
                m = re.search(r'"msg":"ladder on".*"dir":"([^"]+)".*"answer":"([^"]+)"', l)
                if m:
                    self.addr = m.group(2)
                    self.log('answer ' + self.addr)
                    tf = m.group(1).split('/data/')[0] + '/data/wtoken'
                    try:
                        self.tok = open(tf).read().strip()
                        self.log('token file %s len %d' % (tf, len(self.tok)))
                    except Exception as e:
                        self.log('token file unreadable %s' % e)
                    return

    def step(self):
        """One pass over the new bot.log bytes. Returns True when the arm is finished."""
        if self.done():
            return True
        f = self.botlog()
        if not f:
            return False
        sz = os.path.getsize(f)
        if self.addr is None:
            self.find_addr(f)
        if self.addr:
            with open(f, 'rb') as h:
                h.seek(max(self.tail, 0))
                chunk = h.read().decode(errors='replace')
                self.tail = sz
            vts = re.findall(r'"vtMs":(\d+)', chunk)
            if vts and not self.did60 and int(vts[-1]) >= 60 * 60 * 1000:
                self.did60 = True
                self.log('60 virtual min reached')
                self.take('t60')
                self.save('/api/debug/pprof/allocs', 'allocs-t60', 'pb.gz')
                self.save('/api/debug/pprof/heap', 'heap-t60', 'pb.gz')
            trig = ('invariant mode-no-exit' in chunk or 'campaign stalled' in chunk or self.stuck30(chunk)
                    or any(int(x) > 1216 for x in re.findall(r'for=(\d+)s without progress', chunk)))
            if trig and (self.seen_stall is None or self.clock() - self.seen_stall > 600):
                self.seen_stall = self.clock()
                self.log('stall trigger')
                self.stall(f)
                self.take('stall')
        return False


def main(argv, env):
    if len(argv) != 2:
        raise SystemExit('usage: SIDECAR_BASE=DIR pprof_sidecar2.py ARM')
    sc = Sidecar(argv[1], env.get('SIDECAR_BASE', ''), env.get('D2BOT_WATCH_TOKEN', ''))
    while not sc.step():
        sc.sleep(3)
    sc.log('arm finished, sidecar exits')


if __name__ == '__main__':
    main(sys.argv, os.environ)
