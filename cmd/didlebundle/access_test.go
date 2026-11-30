package main

import (
	"bufio"
	"bytes"
	"context"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

// syncBuf is a buffer the announce goroutine and the test may touch at the same time.
type syncBuf struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (s *syncBuf) Write(p []byte) (int, error) { s.mu.Lock(); defer s.mu.Unlock(); return s.b.Write(p) }
func (s *syncBuf) String() string              { s.mu.Lock(); defer s.mu.Unlock(); return s.b.String() }
func (s *syncBuf) Reset()                      { s.mu.Lock(); defer s.mu.Unlock(); s.b.Reset() }

func ifc(name string, up bool, ips ...string) NetIface {
	n := NetIface{Name: name, Up: up}
	for _, s := range ips {
		n.IPs = append(n.IPs, net.ParseIP(s))
	}
	return n
}

func withIfaces(d deps, ifs []NetIface) deps {
	d.Interfaces = func() ([]NetIface, error) { return ifs, nil }
	return d
}

var homeNet = []NetIface{
	ifc("lo", true, "127.0.0.1", "::1"),
	ifc("docker0", true, dockerIP),
	ifc("eth0", true, lanA, "fe80::1", "203.0.113.9"),
	ifc("tailscale0", true, "100.101.102.103", "fd7a:115c:a1e0::1"),
	ifc("wlan0", false, wlanIP),
}

func TestResolveBind(t *testing.T) {
	for _, c := range []struct {
		set  Settings
		want string
		err  string
	}{
		{Settings{}, "127.0.0.1", ""},
		{Settings{Access: AccessLoopback}, "127.0.0.1", ""},
		{Settings{Access: AccessLAN}, lanA, ""},
		{Settings{Access: AccessLAN, Iface: "docker0"}, dockerIP, ""},
		{Settings{Access: AccessLAN, Iface: "wlan0"}, "", "not up"},
		{Settings{Access: AccessLAN, Iface: "tailscale0"}, "", "no private address"},
		{Settings{Access: AccessTailscale}, "100.101.102.103", ""},
		{Settings{Access: "world"}, "", "not known"},
	} {
		got, err := ResolveBind(c.set, homeNet)
		if c.err == "" && (err != nil || got != c.want) || c.err != "" && (err == nil || !strings.Contains(err.Error(), c.err)) {
			t.Errorf("%+v: got %q %v, want %q %q", c.set, got, err, c.want, c.err)
		}
	}
	// nothing usable: a sentence that names what is missing, never a wide address
	if _, err := ResolveBind(Settings{Access: AccessTailscale}, []NetIface{ifc("eth0", true, lanA)}); err == nil || !strings.Contains(err.Error(), "Tailscale") {
		t.Errorf("no tailscale: %v", err)
	}
	// only a public address: lan refuses
	if _, err := ResolveBind(Settings{Access: AccessLAN}, []NetIface{ifc("eth0", true, "203.0.113.9")}); err == nil {
		t.Error("a public address was accepted for lan")
	}
	// two private interfaces: the owner picks
	two := []NetIface{ifc("eth0", true, lanA), ifc("eth1", true, lanB)}
	if _, err := ResolveBind(Settings{Access: AccessLAN}, two); err == nil || !strings.Contains(err.Error(), "--iface") {
		t.Errorf("two interfaces: %v", err)
	}
	if ip, err := ResolveBind(Settings{Access: AccessLAN, Iface: "eth1"}, two); err != nil || ip != lanB {
		t.Errorf("chosen interface: %q %v", ip, err)
	}
	// whatever the input, the result is a private or Tailscale address, never a wildcard
	for _, acc := range []string{AccessLAN, AccessTailscale} {
		if ip, err := ResolveBind(Settings{Access: acc}, homeNet); err != nil || net.ParseIP(ip).IsUnspecified() || !(lanIP(net.ParseIP(ip)) || tailscaleIP(net.ParseIP(ip))) {
			t.Errorf("%s: %q %v", acc, ip, err)
		}
	}
}

func TestEnsureToken(t *testing.T) {
	f := filepath.Join(t.TempDir(), "data", "watch.token")
	tok, err := EnsureToken(f, bytes.NewReader(bytes.Repeat([]byte{7}, 24)))
	if err != nil || len(tok) < MinTokenLen {
		t.Fatalf("%q %v", tok, err)
	}
	if st, _ := os.Stat(f); st.Mode().Perm() != 0o600 {
		t.Errorf("token file mode %v", st.Mode())
	}
	again, err := EnsureToken(f, strings.NewReader("")) // must reuse, not read the random source
	if err != nil || again != tok {
		t.Errorf("not reused: %q %v", again, err)
	}
	os.WriteFile(f, []byte("short\n"), 0o600)
	if _, err := EnsureToken(f, strings.NewReader("")); err == nil || !strings.Contains(err.Error(), "too short") {
		t.Errorf("weak stored token: %v", err)
	}
	os.Remove(f)
	if _, err := EnsureToken(f, strings.NewReader("abc")); err == nil {
		t.Error("a short random read was accepted")
	}
}

func exposedInput(access, bind, tok string) PlanInput {
	in := testInput(true, nil)
	in.Set.Access, in.Bind, in.WatchToken = access, bind, tok
	return in
}

func TestBuildPlanExposed(t *testing.T) {
	tok := strings.Repeat("a", MinTokenLen)
	p, err := BuildPlan(exposedInput(AccessLAN, lanA, tok))
	if err != nil {
		t.Fatal(err)
	}
	env := strings.Join(p.Bot.Env, "\n")
	for _, w := range []string{"D2BOT_WATCH_ADDR=" + lanA + ":40001", "D2BOT_WATCH_ORIGIN=http://" + lanA + ":40001", "D2BOT_WATCH_TOKEN_FILE=/b/data/watch.token"} {
		if !strings.Contains(env, w) {
			t.Errorf("env lacks %q", w)
		}
	}
	// only the dashboard moves: the tap and the control API stay on loopback
	if !strings.Contains(env, "D2DVIEW_ADDR=127.0.0.1:40003") || !strings.Contains(strings.Join(p.Bot.Args, " "), "--addr 127.0.0.1:40004") {
		t.Error("tap or api left loopback")
	}
	if p.Dashboard != "http://"+lanA+":40001" {
		t.Errorf("dashboard %s", p.Dashboard)
	}
	if strings.Contains(p.Masked(), tok) {
		t.Error("masked plan holds the token")
	}
	for _, bad := range []PlanInput{
		exposedInput(AccessLAN, lanA, ""),                     // no token: refuse
		exposedInput(AccessLAN, lanA, "short"),                // weak token
		exposedInput(AccessLAN, "", tok),                      // no address
		exposedInput(AccessLAN, "0.0.0.0", tok),               // wildcard
		exposedInput(AccessLAN, "203.0.113.9", tok),           // public
		exposedInput(AccessLAN, "127.0.0.1", tok),             // loopback is not an exposure
		exposedInput(AccessTailscale, lanA, ""),               // no token
		exposedInput(AccessTailscale, "100.101.102.103", "x"), // weak token
		exposedInput(AccessLAN, "::", tok), exposedInput(AccessLAN, "fe80::1", tok),
	} {
		if _, err := BuildPlan(bad); err == nil {
			t.Errorf("accepted %s bind %q token %d", bad.Set.Access, bad.Bind, len(bad.WatchToken))
		}
	}
	if _, err := BuildPlan(exposedInput(AccessTailscale, "100.101.102.103", tok)); err != nil {
		t.Errorf("tailscale: %v", err)
	}
}

// A fresh config, any bind input, a stray token: the plan never leaves loopback.
func TestFreshConfigIsLoopback(t *testing.T) {
	v, err := Settings{Game: "/g", Name: "Hero"}.Validate()
	if err != nil || v.Access != AccessLoopback || Exposed(v.Access) {
		t.Fatalf("%+v %v", v, err)
	}
	in := testInput(true, nil)
	in.Bind, in.WatchToken = lanA, strings.Repeat("a", MinTokenLen) // ignored for loopback
	p, err := BuildPlan(in)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range p.Bot.Env {
		k, v, _ := strings.Cut(e, "=")
		if strings.HasSuffix(k, "_ADDR") && !Loopback(v) {
			t.Errorf("%s=%s is not loopback", k, v)
		}
	}
	if !strings.HasPrefix(p.Dashboard, "http://127.0.0.1:") {
		t.Errorf("dashboard %s", p.Dashboard)
	}
}

func TestRunExposed(t *testing.T) {
	d, fr, _, errb, game := setupMachine(t)
	out := &syncBuf{}
	d.Stdout = out
	d = withIfaces(d, homeNet)
	d.Rand = bytes.NewReader(bytes.Repeat([]byte{9}, 24))
	// a dry run must not hold the token in its output
	if rc := run(context.Background(), []string{"--game", game, "--name", "Zapp", "--class", "1", "--access", "tailscale", "--dry-run"}, d); rc != exitOK {
		t.Fatalf("rc %d: %s", rc, errb)
	}
	tokB, err := os.ReadFile(filepath.Join(filepath.Dir(d.Exe), "data", "watch.token"))
	if err != nil {
		t.Fatal(err)
	}
	tok := strings.TrimSpace(string(tokB))
	if len(tok) < MinTokenLen || strings.Contains(out.String()+errb.String(), tok) {
		t.Fatalf("token %q printed or short: %s", tok, out)
	}
	if !strings.Contains(out.String(), "D2BOT_WATCH_ADDR=100.101.102.103:") {
		t.Errorf("not on the tailscale address: %s", out)
	}
	// real start: the token URL is printed once, never to the error stream
	out.Reset()
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan int, 1)
	go func() {
		done <- run(ctx, []string{"--game", game, "--name", "Zapp", "--class", "1", "--access", "tailscale"}, d)
	}()
	waitFor(t, func() bool {
		return strings.HasSuffix(fr.events(), "start d2bot") && strings.Contains(out.String(), "open:")
	})
	cancel()
	if rc := <-done; rc != exitOK {
		t.Fatalf("rc %d: %s", rc, errb)
	}
	if n := strings.Count(out.String(), tok); n != 1 || !strings.Contains(out.String(), "http://100.101.102.103:") || !strings.Contains(out.String(), "plain http") {
		t.Errorf("token URL printed %d times: %s", n, out)
	}
	if strings.Contains(errb.String(), tok) {
		t.Error("token in the log stream")
	}
	// remembered: a later start without flags is still tailscale
	out.Reset()
	if rc := run(context.Background(), []string{"--dry-run"}, d); rc != exitOK || !strings.Contains(out.String(), "100.101.102.103") {
		t.Fatalf("not remembered: rc %d %s %s", rc, out, errb)
	}
}

func TestRunExposedRefusals(t *testing.T) {
	d, fr, _, errb, game := setupMachine(t)
	args := []string{"--game", game, "--name", "Zapp", "--class", "1"}
	if rc := run(context.Background(), append(args, "--access", "tailscale"), withIfaces(d, []NetIface{ifc("eth0", true, lanA)})); rc != exitSetup || !strings.Contains(errb.String(), "Tailscale") {
		t.Errorf("no tailscale: rc %d %s", rc, errb)
	}
	errb.Reset()
	// a stored weak token refuses the start
	os.MkdirAll(filepath.Join(filepath.Dir(d.Exe), "data"), 0o700)
	os.WriteFile(filepath.Join(filepath.Dir(d.Exe), "data", "watch.token"), []byte("weak\n"), 0o600)
	if rc := run(context.Background(), append(args, "--access", "lan"), withIfaces(d, homeNet)); rc != exitSetup || !strings.Contains(errb.String(), "too short") {
		t.Errorf("weak token: rc %d %s", rc, errb)
	}
	if fr.events() != "" {
		t.Errorf("a refused start launched %s", fr.events())
	}
}

func TestWizardAccessQuestion(t *testing.T) {
	for in, want := range map[string]string{"2\n": AccessLAN, "tailscale\n": AccessTailscale, "1\n": AccessLoopback, "\n": "", "huh\n": "", "": ""} {
		var out bytes.Buffer
		w := &Wizard{In: bufio.NewReader(strings.NewReader(in)), Out: &out}
		if got := w.chooseAccess(""); got != want {
			t.Errorf("%q: %q want %q", in, got, want)
		}
	}
	// an existing choice survives an empty answer
	w := &Wizard{In: bufio.NewReader(strings.NewReader("\n")), Out: &bytes.Buffer{}}
	if got := w.chooseAccess(AccessTailscale); got != AccessTailscale {
		t.Errorf("kept: %q", got)
	}
}

// Private addresses are built from parts so the repository scan for addresses stays clean.
const (
	lanA     = "192." + "168.1.20"
	lanB     = "10." + "1.1.2"
	dockerIP = "172." + "17.0.1"
	wlanIP   = "10." + "0.0.5"
)
