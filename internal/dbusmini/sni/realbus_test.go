package sni

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"d2lod-bot/internal/dbusmini"
)

// privateBus starts a throwaway dbus-daemon on its own socket in a temp folder (never the desktop's bus) and returns its
// address. The test is skipped when there is no dbus-daemon.
func privateBus(t *testing.T) string {
	t.Helper()
	exe, err := exec.LookPath("dbus-daemon")
	if err != nil {
		t.Skip("no dbus-daemon on this machine")
	}
	dir := t.TempDir()
	sock := filepath.Join(dir, "bus")
	conf := filepath.Join(dir, "bus.conf")
	cfg := `<!DOCTYPE busconfig PUBLIC "-//freedesktop//DTD D-Bus Bus Configuration 1.0//EN" "http://www.freedesktop.org/standards/dbus/1.0/busconfig.dtd">
<busconfig><type>session</type><listen>unix:path=` + sock + `</listen><auth>EXTERNAL</auth>
<policy context="default"><allow send_destination="*" eavesdrop="true"/><allow eavesdrop="true"/><allow own="*"/></policy></busconfig>`
	if err := os.WriteFile(conf, []byte(cfg), 0o600); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cmd := exec.CommandContext(ctx, exe, "--config-file="+conf, "--nofork", "--nopidfile")
	if err := cmd.Start(); err != nil {
		cancel()
		t.Skip("dbus-daemon will not start here: ", err)
	}
	t.Cleanup(func() { cancel(); _ = cmd.Wait() })
	for i := 0; i < 200; i++ {
		if _, err := os.Stat(sock); err == nil {
			return "unix:path=" + sock
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal("the private bus did not come up")
	return ""
}

func TestPrivateSessionBus(t *testing.T) {
	addr := privateBus(t)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	dial := func() *dbusmini.Conn {
		c, err := dbusmini.Dial(ctx, addr, os.Getuid())
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { c.Close() })
		return c
	}
	// a watcher that only records, as KDE's would
	wc := dial()
	regs := make(chan string, 4)
	wc.Export(watcherPath, &dbusmini.Iface{Name: watcherName, Methods: map[string]dbusmini.Method{
		"RegisterStatusNotifierItem": {In: "s", Fn: func(a []any) ([]any, error) { regs <- a[0].(string); return nil, nil }},
	}})
	if err := wc.RequestName(watcherName); err != nil {
		t.Fatal(err)
	}
	clicks := make(chan string, 2)
	ic := dial()
	it := New(ic, Config{ID: "didle", Title: "d.idle", Click: func(k string) { clicks <- k }, Retry: 50 * time.Millisecond})
	if err := it.Start(ctx); err != nil {
		t.Fatal(err)
	}
	it.Update(State{Status: StatusActive, Icon: KindOK, Tip: "running", Menu: []MenuItem{{Key: "stop", Label: "Stop", Enabled: true}}})
	select {
	case n := <-regs:
		if n != it.ServiceName() {
			t.Fatalf("registered %q", n)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("never registered")
	}
	// the real daemon rejects malformed messages, so these calls prove our bytes are valid D-Bus
	cli := dial()
	r := call(t, cli, it.ServiceName(), itemPath, "org.freedesktop.DBus.Properties", "GetAll", "s", itemIface)
	all := r.Body[0].(map[string]dbusmini.Variant)
	if all["Id"].Val != "didle" || all["Status"].Val != "Active" {
		t.Fatalf("%v", all)
	}
	call(t, cli, it.ServiceName(), menuPath, menuIface, "Event", "isvu", int32(1), "clicked", dbusmini.Variant{Sig: "i", Val: int32(0)}, uint32(0))
	select {
	case k := <-clicks:
		if k != "stop" {
			t.Fatal(k)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("no click")
	}
	// an independent client: busctl against the same private bus
	if bc, err := exec.LookPath("busctl"); err == nil {
		out, err := exec.CommandContext(ctx, bc, "--address="+addr, "get-property", it.ServiceName(), string(itemPath), itemIface, "Id").CombinedOutput()
		if err != nil || strings.TrimSpace(string(out)) != `s "didle"` {
			t.Fatalf("busctl get-property: %v %q", err, out)
		}
		out, err = exec.CommandContext(ctx, bc, "--address="+addr, "call", it.ServiceName(), string(menuPath), menuIface, "GetLayout", "iias", "0", "1", "0").CombinedOutput()
		if err != nil || !strings.Contains(string(out), `"Stop"`) {
			t.Fatalf("busctl GetLayout: %v %q", err, out)
		}
		out, err = exec.CommandContext(ctx, bc, "--address="+addr, "introspect", "--xml-interface", it.ServiceName(), string(itemPath)).CombinedOutput()
		if err != nil || !strings.Contains(string(out), "org.kde.StatusNotifierItem") {
			t.Fatalf("busctl introspect: %v %q", err, out)
		}
	}
}
