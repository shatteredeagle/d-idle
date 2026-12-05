package dbusmini

import (
	"bufio"
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
)

// Error is a D-Bus error reply: returned by Call when the peer answers with one, and by a handler to send one.
type Error struct{ Name, Msg string }

func (e *Error) Error() string { return e.Name + ": " + e.Msg }

const (
	ErrFailed          = "org.freedesktop.DBus.Error.Failed"
	ErrInvalidArgs     = "org.freedesktop.DBus.Error.InvalidArgs"
	ErrUnknownMethod   = "org.freedesktop.DBus.Error.UnknownMethod"
	ErrUnknownObject   = "org.freedesktop.DBus.Error.UnknownObject"
	ErrUnknownIface    = "org.freedesktop.DBus.Error.UnknownInterface"
	ErrUnknownProperty = "org.freedesktop.DBus.Error.UnknownProperty"
	ErrServiceUnknown  = "org.freedesktop.DBus.Error.ServiceUnknown"
	ErrPropReadOnly    = "org.freedesktop.DBus.Error.PropertyReadOnly"
)

// Method is one exported method: In and Out are the signatures of its arguments and results.
type Method struct {
	In, Out string
	Fn      func(args []any) ([]any, error)
}

// Prop is one exported property. Set nil means read only.
type Prop struct {
	Sig string
	Get func() any
	Set func(any) error
}

// Iface is one exported interface. Signals maps a signal name to its signature (for the introspection only).
type Iface struct {
	Name    string
	Methods map[string]Method
	Props   map[string]Prop
	Signals map[string]string
}

// Conn is one connection to a bus.
type Conn struct {
	rwc     io.ReadWriteCloser
	wmu     sync.Mutex
	serial  atomic.Uint32
	name    string
	done    chan struct{}
	closing sync.Once

	mu      sync.Mutex
	pending map[uint32]chan *Message
	objects map[ObjectPath][]*Iface
	sigs    []func(*Message)
	sigq    chan *Message
	err     error
}

// SessionAddress is the address of the session bus: DBUS_SESSION_BUS_ADDRESS, else the systemd user socket when it
// exists, else "".
func SessionAddress(getenv func(string) string, uid int) string {
	if a := getenv("DBUS_SESSION_BUS_ADDRESS"); a != "" {
		return a
	}
	p := "/run/user/" + strconv.Itoa(uid) + "/bus"
	if fi, err := os.Stat(p); err == nil && fi.Mode()&os.ModeSocket != 0 {
		return "unix:path=" + p
	}
	return ""
}

// Dial connects to a bus address (unix:path=... or unix:abstract=..., first usable entry) and says hello.
func Dial(ctx context.Context, address string, uid int) (*Conn, error) {
	var last error = errors.New("dbus: no usable address")
	for _, ent := range strings.Split(address, ";") {
		kind, rest, _ := strings.Cut(ent, ":")
		if kind != "unix" {
			continue
		}
		var path string
		for _, kv := range strings.Split(rest, ",") {
			k, v, _ := strings.Cut(kv, "=")
			switch k {
			case "path":
				path = unescape(v)
			case "abstract":
				path = "@" + unescape(v)
			}
		}
		if path == "" {
			continue
		}
		var nd net.Dialer
		nc, err := nd.DialContext(ctx, "unix", path)
		if err != nil {
			last = err
			continue
		}
		c, err := NewConn(nc, uid)
		if err != nil {
			nc.Close()
			last = err
			continue
		}
		return c, nil
	}
	return nil, last
}

func unescape(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] == '%' && i+2 < len(s) {
			if n, err := strconv.ParseUint(s[i+1:i+3], 16, 8); err == nil {
				b.WriteByte(byte(n))
				i += 2
				continue
			}
		}
		b.WriteByte(s[i])
	}
	return b.String()
}

// NewConn runs the EXTERNAL handshake for uid on rwc, starts the reader and calls Hello.
func NewConn(rwc io.ReadWriteCloser, uid int) (*Conn, error) {
	br := bufio.NewReader(rwc)
	id := hex.EncodeToString([]byte(strconv.Itoa(uid)))
	if _, err := io.WriteString(rwc, "\x00AUTH EXTERNAL "+id+"\r\n"); err != nil {
		return nil, err
	}
	line, err := br.ReadString('\n')
	if err != nil {
		return nil, fmt.Errorf("dbus: handshake: %w", err)
	}
	if !strings.HasPrefix(line, "OK ") && strings.TrimSpace(line) != "OK" {
		return nil, fmt.Errorf("dbus: handshake refused: %q", strings.TrimSpace(line))
	}
	if _, err := io.WriteString(rwc, "BEGIN\r\n"); err != nil {
		return nil, err
	}
	c := &Conn{rwc: rwc, done: make(chan struct{}), pending: map[uint32]chan *Message{}, objects: map[ObjectPath][]*Iface{}, sigq: make(chan *Message, 256)}
	go c.readLoop(br)
	go c.signalLoop()
	r, err := c.Call(context.Background(), "org.freedesktop.DBus", "/org/freedesktop/DBus", "org.freedesktop.DBus", "Hello", "")
	if err != nil {
		c.Close()
		return nil, err
	}
	if len(r.Body) != 1 {
		c.Close()
		return nil, errors.New("dbus: bad Hello reply")
	}
	c.name, _ = r.Body[0].(string)
	return c, nil
}

// Name is the unique name the bus gave this connection.
func (c *Conn) Name() string { return c.name }

// Done is closed when the connection ends.
func (c *Conn) Done() <-chan struct{} { return c.done }

// Err is why the connection ended (nil while open or after Close).
func (c *Conn) Err() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.err
}

func (c *Conn) Close() error {
	c.closing.Do(func() { close(c.done) })
	return c.rwc.Close()
}

func (c *Conn) fail(err error) {
	c.mu.Lock()
	if c.err == nil && !isClosed(c.done) {
		c.err = err
	}
	c.mu.Unlock()
	c.closing.Do(func() { close(c.done) })
	c.rwc.Close()
}

func isClosed(ch chan struct{}) bool {
	select {
	case <-ch:
		return true
	default:
		return false
	}
}

func (c *Conn) send(m *Message) error {
	if m.Serial == 0 {
		m.Serial = c.serial.Add(1)
	}
	b, err := m.Marshal()
	if err != nil {
		return err
	}
	c.wmu.Lock()
	defer c.wmu.Unlock()
	_, err = c.rwc.Write(b)
	return err
}

// Call sends a method call and waits for the reply. sig is the signature of args. A D-Bus error reply is returned as *Error.
func (c *Conn) Call(ctx context.Context, dest string, path ObjectPath, iface, member, sig string, args ...any) (*Message, error) {
	m := &Message{Type: TypeMethodCall, Dest: dest, Path: path, Iface: iface, Member: member, Sig: sig, Body: args}
	m.Serial = c.serial.Add(1)
	ch := make(chan *Message, 1)
	c.mu.Lock()
	if isClosed(c.done) {
		c.mu.Unlock()
		return nil, errors.New("dbus: connection closed")
	}
	c.pending[m.Serial] = ch
	c.mu.Unlock()
	drop := func() { c.mu.Lock(); delete(c.pending, m.Serial); c.mu.Unlock() }
	if err := c.send(m); err != nil {
		drop()
		return nil, err
	}
	select {
	case r := <-ch:
		if r.Type == TypeError {
			msg := ""
			if len(r.Body) > 0 {
				msg, _ = r.Body[0].(string)
			}
			return nil, &Error{r.ErrName, msg}
		}
		return r, nil
	case <-ctx.Done():
		drop()
		return nil, ctx.Err()
	case <-c.done:
		drop()
		return nil, errors.New("dbus: connection closed")
	}
}

// Emit sends a signal from an exported path.
func (c *Conn) Emit(path ObjectPath, iface, member, sig string, args ...any) error {
	return c.send(&Message{Type: TypeSignal, Path: path, Iface: iface, Member: member, Sig: sig, Body: args})
}

// OnSignal registers fn for every signal this connection receives (after AddMatch). Handlers run one at a time, in order.
func (c *Conn) OnSignal(fn func(*Message)) {
	c.mu.Lock()
	c.sigs = append(c.sigs, fn)
	c.mu.Unlock()
}

// AddMatch asks the bus to route the signals of a match rule here.
func (c *Conn) AddMatch(rule string) error {
	_, err := c.Call(context.Background(), "org.freedesktop.DBus", "/org/freedesktop/DBus", "org.freedesktop.DBus", "AddMatch", "s", rule)
	return err
}

// RequestName takes a well-known name; it fails when someone else owns it.
func (c *Conn) RequestName(name string) error {
	r, err := c.Call(context.Background(), "org.freedesktop.DBus", "/org/freedesktop/DBus", "org.freedesktop.DBus", "RequestName", "su", name, uint32(0))
	if err != nil {
		return err
	}
	if len(r.Body) == 1 {
		if code, _ := r.Body[0].(uint32); code == 1 || code == 4 {
			return nil
		}
	}
	return fmt.Errorf("dbus: the name %s is taken", name)
}

// NameOwner returns the owner of a well-known name, "" when nobody has it.
func (c *Conn) NameOwner(ctx context.Context, name string) (string, error) {
	r, err := c.Call(ctx, "org.freedesktop.DBus", "/org/freedesktop/DBus", "org.freedesktop.DBus", "GetNameOwner", "s", name)
	var de *Error
	if errors.As(err, &de) && de.Name == "org.freedesktop.DBus.Error.NameHasNoOwner" {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	s, _ := r.Body[0].(string)
	return s, nil
}

// Export publishes interfaces at path (replacing an earlier export there). Properties, Introspectable and Peer are added.
func (c *Conn) Export(path ObjectPath, ifaces ...*Iface) {
	c.mu.Lock()
	c.objects[path] = ifaces
	c.mu.Unlock()
}

func (c *Conn) Unexport(path ObjectPath) {
	c.mu.Lock()
	delete(c.objects, path)
	c.mu.Unlock()
}

// EmitPropertiesChanged sends org.freedesktop.DBus.Properties.PropertiesChanged for iface at path.
func (c *Conn) EmitPropertiesChanged(path ObjectPath, iface string, changed map[string]Variant) error {
	return c.Emit(path, "org.freedesktop.DBus.Properties", "PropertiesChanged", "sa{sv}as", iface, changed, []string{})
}

func (c *Conn) readLoop(br *bufio.Reader) {
	for {
		m, err := ReadMessage(br)
		if err != nil {
			c.fail(err)
			return
		}
		switch m.Type {
		case TypeMethodReturn, TypeError:
			c.mu.Lock()
			ch := c.pending[m.ReplySerial]
			delete(c.pending, m.ReplySerial)
			c.mu.Unlock()
			if ch != nil {
				ch <- m
			}
		case TypeSignal:
			select {
			case c.sigq <- m:
			default: // a slow handler loses signals rather than stopping the reader
			}
		case TypeMethodCall:
			go c.serve(m)
		}
	}
}

func (c *Conn) signalLoop() {
	for {
		select {
		case m := <-c.sigq:
			c.mu.Lock()
			hs := append([]func(*Message){}, c.sigs...)
			c.mu.Unlock()
			for _, h := range hs {
				h(m)
			}
		case <-c.done:
			return
		}
	}
}

func (c *Conn) reply(m *Message, sig string, body []any) {
	if m.Flags&FlagNoReply != 0 {
		return
	}
	if err := c.send(&Message{Type: TypeMethodReturn, ReplySerial: m.Serial, Dest: m.Sender, Sig: sig, Body: body}); err != nil {
		// an unencodable result is a bug in the handler: tell the caller rather than leave it waiting
		c.replyErr(m, &Error{ErrFailed, err.Error()})
	}
}

func (c *Conn) replyErr(m *Message, e *Error) {
	if m.Flags&FlagNoReply != 0 {
		return
	}
	_ = c.send(&Message{Type: TypeError, ReplySerial: m.Serial, Dest: m.Sender, ErrName: e.Name, Sig: "s", Body: []any{e.Msg}})
}

func asError(err error) *Error {
	var de *Error
	if errors.As(err, &de) {
		return de
	}
	return &Error{ErrFailed, err.Error()}
}

func (c *Conn) serve(m *Message) {
	c.mu.Lock()
	ifaces, ok := c.objects[m.Path]
	// a path that only has children is still introspectable
	hasKids := false
	for p := range c.objects {
		if strings.HasPrefix(string(p), strings.TrimSuffix(string(m.Path), "/")+"/") {
			hasKids = true
		}
	}
	c.mu.Unlock()
	if !ok && !(hasKids && m.Iface == "org.freedesktop.DBus.Introspectable") {
		c.replyErr(m, &Error{ErrUnknownObject, "no object at " + string(m.Path)})
		return
	}
	switch m.Iface {
	case "org.freedesktop.DBus.Peer":
		if m.Member == "Ping" {
			c.reply(m, "", nil)
			return
		}
	case "org.freedesktop.DBus.Introspectable":
		if m.Member == "Introspect" {
			c.reply(m, "s", []any{c.introspect(m.Path, ifaces)})
			return
		}
	case "org.freedesktop.DBus.Properties":
		c.serveProps(m, ifaces)
		return
	}
	for _, in := range ifaces {
		if m.Iface != "" && in.Name != m.Iface {
			continue
		}
		meth, ok := in.Methods[m.Member]
		if !ok {
			continue
		}
		if m.Sig != meth.In {
			c.replyErr(m, &Error{ErrInvalidArgs, fmt.Sprintf("%s wants (%s), got (%s)", m.Member, meth.In, m.Sig)})
			return
		}
		out, err := meth.Fn(m.Body)
		if err != nil {
			c.replyErr(m, asError(err))
			return
		}
		c.reply(m, meth.Out, out)
		return
	}
	c.replyErr(m, &Error{ErrUnknownMethod, "no method " + m.Member})
}

func findIface(ifaces []*Iface, name string) *Iface {
	for _, in := range ifaces {
		if in.Name == name {
			return in
		}
	}
	return nil
}

func (c *Conn) serveProps(m *Message, ifaces []*Iface) {
	arg := func(i int) string {
		if i < len(m.Body) {
			s, _ := m.Body[i].(string)
			return s
		}
		return ""
	}
	switch m.Member {
	case "Get", "Set":
		if (m.Member == "Get" && m.Sig != "ss") || (m.Member == "Set" && m.Sig != "ssv") {
			c.replyErr(m, &Error{ErrInvalidArgs, "bad arguments"})
			return
		}
		in := findIface(ifaces, arg(0))
		if in == nil {
			c.replyErr(m, &Error{ErrUnknownIface, arg(0)})
			return
		}
		p, ok := in.Props[arg(1)]
		if !ok {
			c.replyErr(m, &Error{ErrUnknownProperty, arg(1)})
			return
		}
		if m.Member == "Get" {
			c.reply(m, "v", []any{Variant{p.Sig, p.Get()}})
			return
		}
		v := m.Body[2].(Variant)
		if p.Set == nil {
			c.replyErr(m, &Error{ErrPropReadOnly, arg(1)})
			return
		}
		if v.Sig != p.Sig {
			c.replyErr(m, &Error{ErrInvalidArgs, "property " + arg(1) + " is " + p.Sig})
			return
		}
		if err := p.Set(v.Val); err != nil {
			c.replyErr(m, asError(err))
			return
		}
		c.reply(m, "", nil)
	case "GetAll":
		if m.Sig != "s" {
			c.replyErr(m, &Error{ErrInvalidArgs, "bad arguments"})
			return
		}
		in := findIface(ifaces, arg(0))
		if in == nil {
			c.replyErr(m, &Error{ErrUnknownIface, arg(0)})
			return
		}
		all := map[string]Variant{}
		for n, p := range in.Props {
			all[n] = Variant{p.Sig, p.Get()}
		}
		c.reply(m, "a{sv}", []any{all})
	default:
		c.replyErr(m, &Error{ErrUnknownMethod, m.Member})
	}
}
