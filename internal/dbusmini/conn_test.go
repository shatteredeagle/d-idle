package dbusmini_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"d2lod-bot/internal/dbusmini"
	"d2lod-bot/internal/dbusmini/fakebus"
)

func pair(t *testing.T) (*fakebus.Bus, *dbusmini.Conn, *dbusmini.Conn) {
	t.Helper()
	b := fakebus.New()
	a, err := dbusmini.NewConn(b.Pipe(), 1000)
	if err != nil {
		t.Fatal(err)
	}
	c, err := dbusmini.NewConn(b.Pipe(), 1000)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { a.Close(); c.Close() })
	return b, a, c
}

func TestHandshakeSendsUIDAsHex(t *testing.T) {
	b, a, _ := pair(t)
	// "1000" in hex is 31303030
	if len(b.Auths) == 0 || b.Auths[0] != "AUTH EXTERNAL 31303030" {
		t.Fatalf("auth lines %q", b.Auths)
	}
	if !strings.HasPrefix(a.Name(), ":1.") {
		t.Fatalf("unique name %q", a.Name())
	}
}

func TestHandshakeRefused(t *testing.T) {
	b := fakebus.New()
	c := b.Pipe()
	// a client that does not authenticate with EXTERNAL gets nothing useful: NewConn on a closed pipe fails
	c.Close()
	if _, err := dbusmini.NewConn(c, 1); err == nil {
		t.Fatal("expected an error")
	}
}

func service(t *testing.T, c *dbusmini.Conn) {
	t.Helper()
	var val int32 = 5
	c.Export("/obj", &dbusmini.Iface{
		Name: "x.Test",
		Methods: map[string]dbusmini.Method{
			"Add":  {In: "ii", Out: "i", Fn: func(a []any) ([]any, error) { return []any{a[0].(int32) + a[1].(int32)}, nil }},
			"Fail": {Fn: func([]any) ([]any, error) { return nil, &dbusmini.Error{Name: "x.Test.Bad", Msg: "no"} }},
		},
		Props: map[string]dbusmini.Prop{
			"Val": {Sig: "i", Get: func() any { return val }, Set: func(v any) error { val = v.(int32); return nil }},
			"RO":  {Sig: "s", Get: func() any { return "ro" }},
		},
		Signals: map[string]string{"Ping": "s"},
	})
	if err := c.RequestName("x.Svc"); err != nil {
		t.Fatal(err)
	}
}

func TestCallsAndProperties(t *testing.T) {
	_, srv, cli := pair(t)
	service(t, srv)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	r, err := cli.Call(ctx, "x.Svc", "/obj", "x.Test", "Add", "ii", int32(2), int32(3))
	if err != nil || r.Body[0] != int32(5) {
		t.Fatalf("%v %v", r, err)
	}
	var de *dbusmini.Error
	if _, err := cli.Call(ctx, "x.Svc", "/obj", "x.Test", "Fail", ""); !errors.As(err, &de) || de.Name != "x.Test.Bad" {
		t.Fatalf("want x.Test.Bad, got %v", err)
	}
	if _, err := cli.Call(ctx, "x.Svc", "/obj", "x.Test", "Add", "s", "no"); !errors.As(err, &de) || de.Name != dbusmini.ErrInvalidArgs {
		t.Fatalf("wrong signature: %v", err)
	}
	if _, err := cli.Call(ctx, "x.Svc", "/nope", "x.Test", "Add", ""); !errors.As(err, &de) || de.Name != dbusmini.ErrUnknownObject {
		t.Fatalf("unknown object: %v", err)
	}
	if _, err := cli.Call(ctx, "x.Svc", "/obj", "x.Test", "Nope", ""); !errors.As(err, &de) || de.Name != dbusmini.ErrUnknownMethod {
		t.Fatalf("unknown method: %v", err)
	}
	if _, err := cli.Call(ctx, "x.Gone", "/obj", "x.Test", "Add", ""); !errors.As(err, &de) || de.Name != dbusmini.ErrServiceUnknown {
		t.Fatalf("unknown service: %v", err)
	}
	const props = "org.freedesktop.DBus.Properties"
	r, err = cli.Call(ctx, "x.Svc", "/obj", props, "Get", "ss", "x.Test", "Val")
	if err != nil || r.Body[0].(dbusmini.Variant).Val != int32(5) {
		t.Fatalf("Get: %v %v", r, err)
	}
	if _, err = cli.Call(ctx, "x.Svc", "/obj", props, "Set", "ssv", "x.Test", "Val", dbusmini.Variant{Sig: "i", Val: int32(9)}); err != nil {
		t.Fatal(err)
	}
	r, _ = cli.Call(ctx, "x.Svc", "/obj", props, "GetAll", "s", "x.Test")
	all := r.Body[0].(map[string]dbusmini.Variant)
	if all["Val"].Val != int32(9) || all["RO"].Val != "ro" {
		t.Fatalf("GetAll %v", all)
	}
	if _, err = cli.Call(ctx, "x.Svc", "/obj", props, "Set", "ssv", "x.Test", "RO", dbusmini.Variant{Sig: "s", Val: "x"}); !errors.As(err, &de) || de.Name != dbusmini.ErrPropReadOnly {
		t.Fatalf("read only: %v", err)
	}
	if _, err = cli.Call(ctx, "x.Svc", "/obj", props, "Get", "ss", "x.Test", "Zip"); !errors.As(err, &de) || de.Name != dbusmini.ErrUnknownProperty {
		t.Fatalf("unknown property: %v", err)
	}
	r, err = cli.Call(ctx, "x.Svc", "/obj", "org.freedesktop.DBus.Introspectable", "Introspect", "")
	xml := r.Body[0].(string)
	if err != nil || !strings.Contains(xml, `<method name="Add">`) || !strings.Contains(xml, `<property name="RO" type="s" access="read"/>`) || !strings.Contains(xml, `<signal name="Ping">`) {
		t.Fatalf("introspection: %v %s", err, xml)
	}
	r, _ = cli.Call(ctx, "x.Svc", "/", "org.freedesktop.DBus.Introspectable", "Introspect", "")
	if !strings.Contains(r.Body[0].(string), `<node name="obj"/>`) {
		t.Fatalf("the root lists its child: %s", r.Body[0])
	}
	if _, err = cli.Call(ctx, "x.Svc", "/obj", "org.freedesktop.DBus.Peer", "Ping", ""); err != nil {
		t.Fatal(err)
	}
}

func TestSignalsAndNameOwner(t *testing.T) {
	b, srv, cli := pair(t)
	got := make(chan *dbusmini.Message, 4)
	cli.OnSignal(func(m *dbusmini.Message) { got <- m })
	if err := cli.AddMatch("type='signal'"); err != nil {
		t.Fatal(err)
	}
	if err := srv.RequestName("x.Svc"); err != nil {
		t.Fatal(err)
	}
	if err := srv.Emit("/o", "x.I", "Hi", "s", "there"); err != nil {
		t.Fatal(err)
	}
	var sawHi, sawName bool
	for i := 0; i < 2; i++ {
		select {
		case m := <-got:
			sawHi = sawHi || m.Member == "Hi" && m.Body[0] == "there"
			sawName = sawName || m.Member == "NameOwnerChanged" && m.Body[0] == "x.Svc" && m.Body[2] == srv.Name()
		case <-time.After(5 * time.Second):
			t.Fatal("no signal")
		}
	}
	if !sawHi || !sawName {
		t.Fatalf("hi %v name %v", sawHi, sawName)
	}
	o, err := cli.NameOwner(context.Background(), "x.Svc")
	if err != nil || o != srv.Name() {
		t.Fatalf("%q %v", o, err)
	}
	b.DropName("x.Svc")
	if o, _ := cli.NameOwner(context.Background(), "x.Svc"); o != "" {
		t.Fatalf("still owned by %q", o)
	}
	if err := cli.RequestName("x.Svc"); err != nil {
		t.Fatal(err)
	}
	if err := srv.RequestName("x.Svc"); err == nil {
		t.Fatal("a second owner must be refused")
	}
}

func TestCallEndsWhenTheConnectionDies(t *testing.T) {
	_, srv, cli := pair(t)
	srv.Export("/o", &dbusmini.Iface{Name: "x.I", Methods: map[string]dbusmini.Method{"Hang": {Fn: func([]any) ([]any, error) { select {} }}}})
	srv.RequestName("x.Svc")
	go func() { time.Sleep(50 * time.Millisecond); cli.Close() }()
	if _, err := cli.Call(context.Background(), "x.Svc", "/o", "x.I", "Hang", ""); err == nil {
		t.Fatal("expected an error")
	}
	select {
	case <-cli.Done():
	default:
		t.Fatal("Done must be closed")
	}
}

func TestSessionAddress(t *testing.T) {
	env := func(k string) string {
		if k == "DBUS_SESSION_BUS_ADDRESS" {
			return "unix:path=/x"
		}
		return ""
	}
	if dbusmini.SessionAddress(env, 1) != "unix:path=/x" {
		t.Fatal("env wins")
	}
	if dbusmini.SessionAddress(func(string) string { return "" }, 999999) != "" {
		t.Fatal("no bus, no address")
	}
}
