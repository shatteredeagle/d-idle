// Package fakebus is an in-process stand-in for a D-Bus daemon, for tests: the EXTERNAL handshake, Hello, name
// ownership, and routing of calls by destination. Signals go to every other connection (match rules are accepted and
// ignored). It is not a security boundary and implements only what the tray tests need.
package fakebus

import (
	"bufio"
	"fmt"
	"io"
	"net"
	"strings"
	"sync"

	"d2lod-bot/internal/dbusmini"
)

type Bus struct {
	mu     sync.Mutex
	next   int
	conns  map[string]*client
	names  map[string]string // well-known name -> unique name
	Auths  []string          // the AUTH lines seen, for tests
	closed bool
}

type client struct {
	b    *Bus
	c    io.ReadWriteCloser
	wmu  sync.Mutex
	id   string
	hand bool
}

func New() *Bus { return &Bus{conns: map[string]*client{}, names: map[string]string{}} }

// Pipe returns the client side of a new connection served by the bus.
func (b *Bus) Pipe() net.Conn {
	cl, sv := net.Pipe()
	go b.Serve(sv)
	return cl
}

// ListenUnix serves a unix socket at path until the listener is closed.
func (b *Bus) ListenUnix(path string) (net.Listener, error) {
	l, err := net.Listen("unix", path)
	if err != nil {
		return nil, err
	}
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			go b.Serve(c)
		}
	}()
	return l, nil
}

// Owner returns the unique name that owns a well-known name.
func (b *Bus) Owner(name string) string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.names[name]
}

// DropName releases a well-known name as if its owner had gone (tests use it to make a watcher disappear).
func (b *Bus) DropName(name string) {
	b.mu.Lock()
	old := b.names[name]
	delete(b.names, name)
	b.mu.Unlock()
	if old != "" {
		b.nameChanged(name, old, "")
	}
}

func (cl *client) write(m *dbusmini.Message) {
	data, err := m.Marshal()
	if err != nil {
		return
	}
	cl.wmu.Lock()
	cl.c.Write(data)
	cl.wmu.Unlock()
}

func (b *Bus) nameChanged(name, old, new string) {
	m := &dbusmini.Message{Type: dbusmini.TypeSignal, Serial: 1, Path: "/org/freedesktop/DBus", Iface: "org.freedesktop.DBus",
		Member: "NameOwnerChanged", Sender: "org.freedesktop.DBus", Sig: "sss", Body: []any{name, old, new}}
	b.broadcast("", m)
}

func (b *Bus) broadcast(except string, m *dbusmini.Message) {
	b.mu.Lock()
	var cs []*client
	for id, c := range b.conns {
		if id != except && c.hand {
			cs = append(cs, c)
		}
	}
	b.mu.Unlock()
	for _, c := range cs {
		c.write(m)
	}
}

// Serve runs one connection to the end.
func (b *Bus) Serve(c io.ReadWriteCloser) {
	defer c.Close()
	br := bufio.NewReader(c)
	if z, err := br.ReadByte(); err != nil || z != 0 {
		return
	}
	line, err := br.ReadString('\n')
	if err != nil || !strings.HasPrefix(line, "AUTH EXTERNAL") {
		io.WriteString(c, "REJECTED EXTERNAL\r\n")
		return
	}
	b.mu.Lock()
	b.Auths = append(b.Auths, strings.TrimSpace(line))
	b.mu.Unlock()
	io.WriteString(c, "OK 0123456789abcdef0123456789abcdef\r\n")
	if l, err := br.ReadString('\n'); err != nil || strings.TrimSpace(l) != "BEGIN" {
		return
	}
	b.mu.Lock()
	b.next++
	cl := &client{b: b, c: c, id: fmt.Sprintf(":1.%d", b.next)}
	b.conns[cl.id] = cl
	b.mu.Unlock()
	defer func() {
		b.mu.Lock()
		delete(b.conns, cl.id)
		var lost []string
		for n, o := range b.names {
			if o == cl.id {
				lost = append(lost, n)
				delete(b.names, n)
			}
		}
		b.mu.Unlock()
		for _, n := range lost {
			b.nameChanged(n, cl.id, "")
		}
	}()
	for {
		m, err := dbusmini.ReadMessage(br)
		if err != nil {
			return
		}
		m.Sender = cl.id
		b.route(cl, m)
	}
}

func (b *Bus) route(cl *client, m *dbusmini.Message) {
	if m.Type == dbusmini.TypeSignal && m.Dest == "" {
		b.broadcast(cl.id, m)
		return
	}
	if m.Dest == "org.freedesktop.DBus" && m.Type == dbusmini.TypeMethodCall {
		b.self(cl, m)
		return
	}
	b.mu.Lock()
	to := m.Dest
	if o, ok := b.names[to]; ok {
		to = o
	}
	dst := b.conns[to]
	b.mu.Unlock()
	if dst == nil {
		if m.Type == dbusmini.TypeMethodCall {
			cl.write(&dbusmini.Message{Type: dbusmini.TypeError, Serial: 1, ReplySerial: m.Serial, Dest: cl.id, ErrName: dbusmini.ErrServiceUnknown, Sig: "s", Body: []any{"no such name " + m.Dest}})
		}
		return
	}
	dst.write(m)
}

func (b *Bus) self(cl *client, m *dbusmini.Message) {
	reply := func(sig string, body ...any) {
		cl.write(&dbusmini.Message{Type: dbusmini.TypeMethodReturn, Serial: 1, ReplySerial: m.Serial, Dest: cl.id, Sender: "org.freedesktop.DBus", Sig: sig, Body: body})
	}
	fail := func(name, msg string) {
		cl.write(&dbusmini.Message{Type: dbusmini.TypeError, Serial: 1, ReplySerial: m.Serial, Dest: cl.id, ErrName: name, Sig: "s", Body: []any{msg}})
	}
	str := func() string {
		if len(m.Body) > 0 {
			s, _ := m.Body[0].(string)
			return s
		}
		return ""
	}
	switch m.Member {
	case "Hello":
		b.mu.Lock()
		cl.hand = true
		b.mu.Unlock()
		reply("s", cl.id)
	case "RequestName":
		name := str()
		b.mu.Lock()
		owner, taken := b.names[name]
		if taken && owner != cl.id {
			b.mu.Unlock()
			reply("u", uint32(3)) // exists
			return
		}
		b.names[name] = cl.id
		b.mu.Unlock()
		reply("u", uint32(1))
		if !taken {
			b.nameChanged(name, "", cl.id)
		}
	case "AddMatch", "RemoveMatch":
		reply("")
	case "GetNameOwner":
		b.mu.Lock()
		o, ok := b.names[str()]
		_, isUnique := b.conns[str()]
		b.mu.Unlock()
		switch {
		case ok:
			reply("s", o)
		case isUnique:
			reply("s", str())
		default:
			fail("org.freedesktop.DBus.Error.NameHasNoOwner", str())
		}
	case "NameHasOwner":
		b.mu.Lock()
		_, ok := b.names[str()]
		b.mu.Unlock()
		reply("b", ok)
	default:
		fail(dbusmini.ErrUnknownMethod, m.Member)
	}
}
