// Package dbusmini is a small D-Bus client over the standard library: the wire format (little endian out, both in),
// the EXTERNAL handshake, method calls, signals and exported objects with properties. It exists because the module
// takes no dependencies and the tray icon of the Linux desktop (StatusNotifierItem) speaks D-Bus. It does not do file
// descriptor passing, the older DBUS_COOKIE_SHA1 handshake, or a bus daemon (fakebus is a test double).
//
// Verified (V) against the specification examples in wire_test.go and against a real dbus-daemon in the sni package's
// private-bus test; not verified against a desktop.
package dbusmini

import (
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"reflect"
	"strings"
)

// ObjectPath, Signature and Variant are the D-Bus types that have no Go counterpart. Struct is a decoded (...) value; an
// encoder takes a Struct, a []any or a Go struct (fields in order).
type (
	ObjectPath string
	Signature  string
	Struct     []any
	Variant    struct {
		Sig string
		Val any
	}
)

const (
	maxArray = 1 << 26 // the specification's limit
	maxDepth = 32
)

func alignOf(c byte) int {
	switch c {
	case 'y', 'g', 'v':
		return 1
	case 'n', 'q':
		return 2
	case 'x', 't', 'd', '(', '{':
		return 8
	}
	return 4 // b i u s o a h
}

// typeLen is the length of the first complete type in sig.
func typeLen(sig string) (int, error) { return typeLenDepth(sig, 0) }

func typeLenDepth(sig string, depth int) (int, error) {
	if sig == "" {
		return 0, errors.New("dbus: empty signature")
	}
	if depth > maxDepth {
		return 0, errors.New("dbus: signature nests too deep")
	}
	switch c := sig[0]; c {
	case 'y', 'b', 'n', 'q', 'i', 'u', 'x', 't', 'd', 's', 'o', 'g', 'v', 'h':
		return 1, nil
	case 'a':
		n, err := typeLenDepth(sig[1:], depth+1)
		return n + 1, err
	case '(', '{':
		end := byte(')')
		if c == '{' {
			end = '}'
		}
		pos := 1
		for {
			if pos >= len(sig) {
				return 0, fmt.Errorf("dbus: unterminated %q in signature %q", c, sig)
			}
			if sig[pos] == end {
				if pos == 1 && c == '(' {
					return 0, errors.New("dbus: empty struct")
				}
				return pos + 1, nil
			}
			n, err := typeLenDepth(sig[pos:], depth+1)
			if err != nil {
				return 0, err
			}
			pos += n
		}
	}
	return 0, fmt.Errorf("dbus: bad type code %q", sig[0])
}

// ValidSignature reports whether sig is a sequence of complete types.
func ValidSignature(sig string) error {
	for sig != "" {
		n, err := typeLen(sig)
		if err != nil {
			return err
		}
		sig = sig[n:]
	}
	return nil
}

// SplitSignature returns the complete types of sig.
func SplitSignature(sig string) ([]string, error) {
	var out []string
	for sig != "" {
		n, err := typeLen(sig)
		if err != nil {
			return nil, err
		}
		out = append(out, sig[:n])
		sig = sig[n:]
	}
	return out, nil
}

// ---- encoding ----

type encoder struct {
	buf   []byte
	start int // alignment is relative to the start of the message, which this buffer is offset by
}

func (e *encoder) pos() int { return len(e.buf) + e.start }

func (e *encoder) align(n int) {
	for e.pos()%n != 0 {
		e.buf = append(e.buf, 0)
	}
}

func (e *encoder) u32(v uint32) {
	e.align(4)
	e.buf = binary.LittleEndian.AppendUint32(e.buf, v)
}

func marshalBody(sig string, vals []any) ([]byte, error) { return marshalAt(sig, vals, 0) }

func marshalAt(sig string, vals []any, start int) ([]byte, error) {
	types, err := SplitSignature(sig)
	if err != nil {
		return nil, err
	}
	if len(types) != len(vals) {
		return nil, fmt.Errorf("dbus: signature %q wants %d values, got %d", sig, len(types), len(vals))
	}
	e := &encoder{start: start}
	for i, t := range types {
		if err := e.value(t, vals[i], 0); err != nil {
			return nil, err
		}
	}
	return e.buf, nil
}

func intOf(v any) (int64, bool) {
	rv := reflect.ValueOf(v)
	switch rv.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return rv.Int(), true
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		u := rv.Uint()
		if u > math.MaxInt64 {
			return 0, false
		}
		return int64(u), true
	}
	return 0, false
}

func (e *encoder) value(t string, v any, depth int) error {
	if depth > maxDepth {
		return errors.New("dbus: value nests too deep")
	}
	bad := func() error { return fmt.Errorf("dbus: cannot encode %T as %q", v, t) }
	switch t[0] {
	case 'y', 'n', 'q', 'i', 'u', 'x', 't':
		n, ok := intOf(v)
		if !ok {
			return bad()
		}
		size := map[byte]int{'y': 1, 'n': 2, 'q': 2, 'i': 4, 'u': 4, 'x': 8, 't': 8}[t[0]]
		if t[0] == 't' || t[0] == 'u' || t[0] == 'q' || t[0] == 'y' {
			if n < 0 {
				return bad()
			}
		}
		e.align(size)
		switch size {
		case 1:
			e.buf = append(e.buf, byte(n))
		case 2:
			e.buf = binary.LittleEndian.AppendUint16(e.buf, uint16(n))
		case 4:
			e.buf = binary.LittleEndian.AppendUint32(e.buf, uint32(n))
		case 8:
			e.buf = binary.LittleEndian.AppendUint64(e.buf, uint64(n))
		}
	case 'b':
		b, ok := v.(bool)
		if !ok {
			return bad()
		}
		x := uint32(0)
		if b {
			x = 1
		}
		e.u32(x)
	case 'd':
		f, ok := v.(float64)
		if !ok {
			return bad()
		}
		e.align(8)
		e.buf = binary.LittleEndian.AppendUint64(e.buf, math.Float64bits(f))
	case 's', 'o':
		var s string
		switch x := v.(type) {
		case string:
			s = x
		case ObjectPath:
			s = string(x)
		default:
			return bad()
		}
		if strings.IndexByte(s, 0) >= 0 {
			return errors.New("dbus: string with a NUL byte")
		}
		e.u32(uint32(len(s)))
		e.buf = append(e.buf, s...)
		e.buf = append(e.buf, 0)
	case 'g':
		var s string
		switch x := v.(type) {
		case string:
			s = x
		case Signature:
			s = string(x)
		default:
			return bad()
		}
		if len(s) > 255 {
			return errors.New("dbus: signature too long")
		}
		e.buf = append(e.buf, byte(len(s)))
		e.buf = append(e.buf, s...)
		e.buf = append(e.buf, 0)
	case 'v':
		x, ok := v.(Variant)
		if !ok {
			return bad()
		}
		if n, err := typeLen(x.Sig); err != nil || n != len(x.Sig) {
			return fmt.Errorf("dbus: variant signature %q is not one complete type", x.Sig)
		}
		e.buf = append(e.buf, byte(len(x.Sig)))
		e.buf = append(e.buf, x.Sig...)
		e.buf = append(e.buf, 0)
		return e.value(x.Sig, x.Val, depth+1)
	case 'a':
		return e.array(t[1:], v, depth)
	case '(':
		return e.structure(t[1:len(t)-1], v, depth)
	default:
		return bad()
	}
	return nil
}

func (e *encoder) array(elem string, v any, depth int) error {
	e.u32(0)
	lenAt := len(e.buf) - 4
	e.align(alignOf(elem[0]))
	first := len(e.buf)
	rv := reflect.ValueOf(v)
	switch {
	case elem[0] == '{':
		if rv.Kind() != reflect.Map {
			return fmt.Errorf("dbus: cannot encode %T as a dictionary", v)
		}
		kt, err := typeLen(elem[1:])
		if err != nil {
			return err
		}
		keys := rv.MapKeys()
		// a stable order keeps the bytes (and the golden tests) deterministic
		strs := make([]string, len(keys))
		for i, k := range keys {
			strs[i] = fmt.Sprint(k.Interface())
		}
		order := make([]int, len(keys))
		for i := range order {
			order[i] = i
		}
		sortBy(order, strs)
		for _, i := range order {
			e.align(8)
			if err := e.value(elem[1:1+kt], keys[i].Interface(), depth+1); err != nil {
				return err
			}
			if err := e.value(elem[1+kt:len(elem)-1], rv.MapIndex(keys[i]).Interface(), depth+1); err != nil {
				return err
			}
		}
	case rv.Kind() == reflect.Slice || rv.Kind() == reflect.Array:
		for i := 0; i < rv.Len(); i++ {
			if err := e.value(elem, rv.Index(i).Interface(), depth+1); err != nil {
				return err
			}
		}
	default:
		return fmt.Errorf("dbus: cannot encode %T as an array", v)
	}
	n := len(e.buf) - first
	if n > maxArray {
		return errors.New("dbus: array too long")
	}
	binary.LittleEndian.PutUint32(e.buf[lenAt:], uint32(n))
	return nil
}

func sortBy(idx []int, keys []string) {
	for i := 1; i < len(idx); i++ {
		for j := i; j > 0 && keys[idx[j]] < keys[idx[j-1]]; j-- {
			idx[j], idx[j-1] = idx[j-1], idx[j]
		}
	}
}

func (e *encoder) structure(fields string, v any, depth int) error {
	e.align(8)
	types, err := SplitSignature(fields)
	if err != nil {
		return err
	}
	var vals []any
	switch x := v.(type) {
	case Struct:
		vals = x
	case []any:
		vals = x
	default:
		rv := reflect.ValueOf(v)
		if rv.Kind() != reflect.Struct {
			return fmt.Errorf("dbus: cannot encode %T as a struct", v)
		}
		for i := 0; i < rv.NumField(); i++ {
			vals = append(vals, rv.Field(i).Interface())
		}
	}
	if len(vals) != len(types) {
		return fmt.Errorf("dbus: struct (%s) wants %d fields, got %d", fields, len(types), len(vals))
	}
	for i, t := range types {
		if err := e.value(t, vals[i], depth+1); err != nil {
			return err
		}
	}
	return nil
}

// ---- decoding ----

type decoder struct {
	buf   []byte
	pos   int
	big   bool
	start int // offset of buf[0] within the message, for alignment
}

var errShort = errors.New("dbus: message too short")

func (d *decoder) align(n int) error {
	for (d.pos+d.start)%n != 0 {
		if d.pos >= len(d.buf) {
			return errShort
		}
		if d.buf[d.pos] != 0 {
			return errors.New("dbus: padding is not zero")
		}
		d.pos++
	}
	return nil
}

func (d *decoder) take(n int) ([]byte, error) {
	if n < 0 || d.pos+n > len(d.buf) {
		return nil, errShort
	}
	b := d.buf[d.pos : d.pos+n]
	d.pos += n
	return b, nil
}

func (d *decoder) u32() (uint32, error) {
	if err := d.align(4); err != nil {
		return 0, err
	}
	b, err := d.take(4)
	if err != nil {
		return 0, err
	}
	if d.big {
		return binary.BigEndian.Uint32(b), nil
	}
	return binary.LittleEndian.Uint32(b), nil
}

func unmarshalBody(sig string, b []byte, big bool) ([]any, error) { return unmarshalAt(sig, b, big, 0) }

func unmarshalAt(sig string, b []byte, big bool, start int) ([]any, error) {
	types, err := SplitSignature(sig)
	if err != nil {
		return nil, err
	}
	d := &decoder{buf: b, big: big, start: start}
	out := make([]any, 0, len(types))
	for _, t := range types {
		v, err := d.value(t, 0)
		if err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, nil
}

func (d *decoder) value(t string, depth int) (any, error) {
	if depth > maxDepth {
		return nil, errors.New("dbus: value nests too deep")
	}
	order := binary.ByteOrder(binary.LittleEndian)
	if d.big {
		order = binary.BigEndian
	}
	switch t[0] {
	case 'y':
		b, err := d.take(1)
		if err != nil {
			return nil, err
		}
		return b[0], nil
	case 'b':
		n, err := d.u32()
		if err != nil {
			return nil, err
		}
		if n > 1 {
			return nil, errors.New("dbus: bad boolean")
		}
		return n == 1, nil
	case 'n', 'q':
		if err := d.align(2); err != nil {
			return nil, err
		}
		b, err := d.take(2)
		if err != nil {
			return nil, err
		}
		if t[0] == 'n' {
			return int16(order.Uint16(b)), nil
		}
		return order.Uint16(b), nil
	case 'i', 'u':
		n, err := d.u32()
		if err != nil {
			return nil, err
		}
		if t[0] == 'i' {
			return int32(n), nil
		}
		return n, nil
	case 'x', 't', 'd':
		if err := d.align(8); err != nil {
			return nil, err
		}
		b, err := d.take(8)
		if err != nil {
			return nil, err
		}
		n := order.Uint64(b)
		switch t[0] {
		case 'x':
			return int64(n), nil
		case 'd':
			return math.Float64frombits(n), nil
		}
		return n, nil
	case 's', 'o':
		n, err := d.u32()
		if err != nil {
			return nil, err
		}
		if n > maxArray {
			return nil, errors.New("dbus: string too long")
		}
		b, err := d.take(int(n) + 1)
		if err != nil {
			return nil, err
		}
		if b[n] != 0 || strings.IndexByte(string(b[:n]), 0) >= 0 {
			return nil, errors.New("dbus: bad string terminator")
		}
		if t[0] == 'o' {
			return ObjectPath(b[:n]), nil
		}
		return string(b[:n]), nil
	case 'g':
		b, err := d.take(1)
		if err != nil {
			return nil, err
		}
		s, err := d.take(int(b[0]) + 1)
		if err != nil {
			return nil, err
		}
		if s[b[0]] != 0 {
			return nil, errors.New("dbus: bad signature terminator")
		}
		return Signature(s[:b[0]]), nil
	case 'v':
		sig, err := d.value("g", depth+1)
		if err != nil {
			return nil, err
		}
		s := string(sig.(Signature))
		if n, err := typeLen(s); err != nil || n != len(s) {
			return nil, fmt.Errorf("dbus: variant signature %q is not one complete type", s)
		}
		v, err := d.value(s, depth+1)
		if err != nil {
			return nil, err
		}
		return Variant{s, v}, nil
	case 'a':
		return d.array(t[1:], depth)
	case '(':
		if err := d.align(8); err != nil {
			return nil, err
		}
		types, err := SplitSignature(t[1 : len(t)-1])
		if err != nil {
			return nil, err
		}
		out := make(Struct, 0, len(types))
		for _, ft := range types {
			v, err := d.value(ft, depth+1)
			if err != nil {
				return nil, err
			}
			out = append(out, v)
		}
		return out, nil
	}
	return nil, fmt.Errorf("dbus: cannot decode type %q", t)
}

func (d *decoder) array(elem string, depth int) (any, error) {
	n, err := d.u32()
	if err != nil {
		return nil, err
	}
	if n > maxArray {
		return nil, errors.New("dbus: array too long")
	}
	if err := d.align(alignOf(elem[0])); err != nil {
		return nil, err
	}
	if d.pos+int(n) > len(d.buf) {
		return nil, errShort
	}
	end := d.pos + int(n)
	switch {
	case elem == "y":
		b, _ := d.take(int(n))
		return append([]byte(nil), b...), nil
	case elem[0] == '{':
		kt, err := typeLen(elem[1:])
		if err != nil {
			return nil, err
		}
		vt := elem[1+kt : len(elem)-1]
		sv := elem[1:1+kt] == "s" && vt == "v"
		ms, ma := map[string]Variant{}, map[any]any{}
		for d.pos < end {
			if err := d.align(8); err != nil {
				return nil, err
			}
			k, err := d.value(elem[1:1+kt], depth+1)
			if err != nil {
				return nil, err
			}
			v, err := d.value(vt, depth+1)
			if err != nil {
				return nil, err
			}
			if sv {
				ms[k.(string)] = v.(Variant)
			} else {
				ma[k] = v
			}
		}
		if d.pos != end {
			return nil, errors.New("dbus: dictionary overruns its length")
		}
		if sv {
			return ms, nil
		}
		return ma, nil
	}
	out := []any{}
	for d.pos < end {
		v, err := d.value(elem, depth+1)
		if err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	if d.pos != end {
		return nil, errors.New("dbus: array overruns its length")
	}
	if elem == "s" {
		ss := make([]string, len(out))
		for i, v := range out {
			ss[i] = v.(string)
		}
		return ss, nil
	}
	return out, nil
}
