#!/usr/bin/env python3
# Offline test for pprof_sidecar2.py (run: python3 -I tools/provingground/sidecar/test_sidecar.py). Fake HTTP listener, fake clock, no sleeps.
import importlib.util, os, subprocess, sys, tempfile, threading, unittest, glob, json
from http.server import BaseHTTPRequestHandler, HTTPServer

HERE = os.path.dirname(os.path.abspath(__file__))
spec = importlib.util.spec_from_file_location('sidecar', os.path.join(HERE, 'pprof_sidecar2.py'))
sc = importlib.util.module_from_spec(spec)
spec.loader.exec_module(sc)

CLOCK = {'t': 1000000.0}


class H(BaseHTTPRequestHandler):
    hits = []

    def log_message(self, *a):
        pass

    def _go(self, post):
        H.hits.append((self.command, self.path, CLOCK['t']))
        code, body = 200, b'ok'
        if self.path.startswith('/api/debug/cpuprofile?') and post:
            code = 202
        elif self.path.startswith('/api/debug/pprof/goroutine'):
            body = b'goroutine profile: total 7 @%d' % len(H.hits)
        self.send_response(code)
        self.end_headers()
        self.wfile.write(body)

    def do_GET(self):
        self._go(False)

    def do_POST(self):
        self._go(True)


class T(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.mkdtemp()
        self.srv = HTTPServer(('127.0.0.1', 0), H)
        threading.Thread(target=self.srv.serve_forever, daemon=True).start()
        H.hits = []
        self.sleeps = []
        self.arm = 'ARM1'
        self.armdir = os.path.join(self.tmp, self.arm)
        self.out = self.armdir + '/level1/out'
        os.makedirs(self.out)
        self.log = self.out + '/x.bot.log'
        open(self.log, 'w').write('{"msg":"ladder on","dir":"%s/data/x","answer":"127.0.0.1:%d"}\n'
                                  % (self.tmp, self.srv.server_port))

    def tearDown(self):
        self.srv.shutdown()

    def sleep(self, s):
        self.sleeps.append(s)
        CLOCK['t'] += s

    def mk(self):
        return sc.Sidecar(self.arm, self.tmp, sleep=self.sleep, clock=lambda: CLOCK['t'])

    def append(self, *lines):
        with open(self.log, 'a') as f:
            for l in lines:
                f.write(l + '\n')

    def names(self):
        return sorted(os.path.basename(p) for p in glob.glob(self.armdir + '/pprof/*'))

    def test_stall_trigger_two_dumps_30s_apart(self):
        d2 = ('{"msg":"d2dtrace","virtual":604000000000,"verbs":"\\nstep             n=4745    mean=2.3ms\\n'
              'dump             n=10994   mean=280us\\nping n=5"}')
        tick = '{"msg":"tick","kills":3,"xp":9,"vtMs":120000,"life":55}'
        s = self.mk()
        self.append(d2, tick, '{"msg":"invariant mode-no-exit"}')
        self.assertFalse(s.step())
        gor = [h for h in H.hits if 'goroutine?debug=2' in h[1]]
        self.assertEqual(len(gor), 2)
        self.assertEqual(gor[1][2] - gor[0][2], 30)
        self.assertIn(30, self.sleeps)
        n = self.names()
        for pre in ('stall-goroutine1', 'stall-goroutine2', 'stall-status-before', 'stall-status-after',
                    'stall-counters-before', 'stall-counters-after'):
            self.assertEqual(len([x for x in n if x.startswith(pre + '-')]), 1, (pre, n))
        self.assertTrue(any(x.startswith('cpu-stall-') for x in n))
        cb = open(glob.glob(self.armdir + '/pprof/stall-counters-before-*')[0]).read()
        self.assertIn('step n=4745', cb)
        self.assertIn('dump n=10994', cb)
        st = open(glob.glob(self.armdir + '/pprof/stall-status-after-*')[0]).read()
        self.assertIn('"life":55', st)
        # same episode again inside 600 s: no second pair
        self.append('{"msg":"invariant mode-no-exit"}')
        s.step()
        self.assertEqual(len([h for h in H.hits if 'goroutine?debug=2' in h[1]]), 2)

    def test_for_stall_over_1216(self):
        s = self.mk()
        self.append('x for=1217s without progress')
        s.step()
        self.assertEqual(len([h for h in H.hits if 'goroutine?debug=2' in h[1]]), 2)

    def test_for_stall_under_1216_no_trigger(self):
        s = self.mk()
        self.append('x for=1216s without progress')
        s.step()
        self.assertEqual(H.hits, [])

    def test_thirty_virtual_minutes_without_progress(self):
        s = self.mk()
        self.append('{"msg":"tick","kills":1,"xp":1,"vtMs":1000}', '{"msg":"tick","kills":1,"xp":1,"vtMs":1900000}')
        s.step()
        self.assertEqual(len([h for h in H.hits if 'goroutine?debug=2' in h[1]]), 2)

    def test_no_trigger_only_periodic_cpuprofile(self):
        s = self.mk()
        self.append('{"msg":"tick","kills":1,"xp":1,"vtMs":1000}')
        s.step()
        self.assertEqual(H.hits, [])
        self.append('{"msg":"tick","kills":2,"xp":2,"vtMs":3700000}')
        s.step()
        n = self.names()
        self.assertTrue(any(x.startswith('cpu-t60-') for x in n), n)
        self.assertFalse([x for x in n if x.startswith('stall')], n)
        self.assertFalse([h for h in H.hits if 'goroutine' in h[1]])

    def test_level_layout_finds_log_and_results(self):
        sd = self.mk()
        self.assertEqual(sd.botlog(), self.log)
        self.assertFalse(sd.done())
        open(self.out + '/results.json', 'w').write('{}')
        self.assertTrue(sd.done())

    def test_wired_layout_base_out(self):
        for name in ('level.fresh-andariel-sorc-b-6114', 'act2v.sorceress.r1.fresh-6738'):
            base = os.path.join(self.tmp, 'W-' + name)
            out = base + '/out'
            os.makedirs(out)
            open(out + '/a.bot.log', 'w').write('x\n')
            os.makedirs(base + '/pprof-r1/out')
            open(base + '/pprof-r1/out/results.json', 'w').write('{}')
            sd = sc.Sidecar(os.path.basename(base), self.tmp, sleep=self.sleep, clock=lambda: CLOCK['t'])
            self.assertEqual(sd.botlog(), out + '/a.bot.log')
            self.assertFalse(sd.done())
            open(out + '/results.json', 'w').write('{}')
            self.assertTrue(sd.done())

    def test_run_dir_guard_renames_nonempty(self):
        os.makedirs(self.armdir + '/pprof')
        open(self.armdir + '/pprof/old.txt', 'w').write('evidence')
        self.mk()
        self.assertTrue(os.path.exists(self.armdir + '/pprof-r1/old.txt'))
        self.assertEqual(os.listdir(self.armdir + '/pprof'), [])
        os.rename(self.armdir + '/pprof', self.armdir + '/pprof-gone')
        os.makedirs(self.armdir + '/pprof')
        open(self.armdir + '/pprof/b.txt', 'w').write('2')
        self.mk()
        self.assertTrue(os.path.exists(self.armdir + '/pprof-r2/b.txt'))

    def test_guard_refuses_missing_or_bad_arm(self):
        with self.assertRaises(SystemExit):
            sc.Sidecar('nope', self.tmp)
        with self.assertRaises(SystemExit):
            sc.Sidecar('../' + self.arm, self.tmp)
        with self.assertRaises(SystemExit):
            sc.Sidecar(self.arm, '')

    def test_sidecar_base_env(self):
        r = subprocess.run([sys.executable, '-I', os.path.join(HERE, 'pprof_sidecar2.py'), self.arm],
                           env={'SIDECAR_BASE': self.tmp + '/other'}, capture_output=True, text=True)
        self.assertNotEqual(r.returncode, 0)
        self.assertIn('other/%s does not exist' % self.arm, r.stderr)
        r = subprocess.run([sys.executable, '-I', os.path.join(HERE, 'pprof_sidecar2.py'), self.arm],
                           env={}, capture_output=True, text=True)
        self.assertIn('SIDECAR_BASE is not set', r.stderr)
        # honoured: finished arm exits 0 and creates pprof under the base
        open(self.out + '/results.json', 'w').write('{}')
        r = subprocess.run([sys.executable, '-I', os.path.join(HERE, 'pprof_sidecar2.py'), self.arm],
                           env={'SIDECAR_BASE': self.tmp}, capture_output=True, text=True)
        self.assertEqual(r.returncode, 0, r.stderr)
        self.assertTrue(os.path.isdir(self.armdir + '/pprof'))


if __name__ == '__main__':
    unittest.main()
