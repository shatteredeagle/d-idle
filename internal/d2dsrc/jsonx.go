package d2dsrc

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
	"unicode/utf16"
	"unicode/utf8"
)

// The dump is parsed into a flat tape of nodes instead of map[string]any: three allocations per dump
// (string, doc, tape) instead of one map and one boxed value per key (41 percent of the bytes and over half of the
// allocations of one snapshot read, docs/probes/d2bot-cpu-live-profile-2026-12-18.md). Strings are views of the
// source; only escaped or non-ASCII strings are decoded on access. The answers equal what encoding/json into
// map[string]any gave: numbers are float64, a duplicate key is last-wins, invalid UTF-8 reads as U+FFFD.

type nodeKind uint8

const (
	kNull nodeKind = iota
	kBool
	kNum
	kStr
	kArr
	kObj
)

// node is 12 bytes. kBool: a is 0 or 1. kNum: a and b are the float64 bits. kStr: a..b is the span in src, raw is
// set when it needs decoding. kArr and kObj: a is the element (pair) count, b the number of nodes that follow in the
// tape (the whole subtree), so the next sibling is i+1+b. The children of an object alternate key (kStr) and value.
type node struct {
	kind nodeKind
	raw  bool
	a, b uint32
}

type doc struct {
	src   string
	nodes []node
}

// obj is a handle on one value of a parsed dump with presence-aware accessors: a missing key is reported, never a
// zero. The dump schema is ours but d2d's fork may lag it, so every typed read says whether the key was there.
// The zero obj is "absent" (isNil): every accessor on it reports missing.
type obj struct {
	d *doc
	i int32
}

func (o obj) isNil() bool { return o.d == nil }

func (o obj) kind() nodeKind { return o.d.nodes[o.i].kind }

func parseObj(b []byte) (obj, error) { return parseObjString(string(b)) }

func parseObjString(s string) (obj, error) {
	d := &doc{src: s}
	hint := strings.Count(s, "{") + strings.Count(s, "[") + strings.Count(s, ",") + strings.Count(s, ":") + 1
	d.nodes = make([]node, 0, hint)
	p := parser{d: d}
	p.ws()
	if p.pos >= len(s) {
		return obj{}, fmt.Errorf("d2dsrc: dump is not a JSON object: %w", errors.New("empty"))
	}
	if err := p.value(0); err != nil {
		return obj{}, fmt.Errorf("d2dsrc: dump is not a JSON object: %w", err)
	}
	p.ws()
	if p.pos != len(s) {
		return obj{}, fmt.Errorf("d2dsrc: dump is not a JSON object: %w", errors.New("trailing data"))
	}
	switch d.nodes[0].kind {
	case kNull:
		return obj{}, fmt.Errorf("d2dsrc: dump is null")
	case kObj:
		return obj{d: d}, nil
	}
	return obj{}, fmt.Errorf("d2dsrc: dump is not a JSON object: %w", errors.New("not an object"))
}

type parser struct {
	d   *doc
	pos int
}

const maxDepth = 10000

func (p *parser) ws() {
	s := p.d.src
	for p.pos < len(s) {
		switch s[p.pos] {
		case ' ', '\t', '\r', '\n':
			p.pos++
		default:
			return
		}
	}
}

var errSyntax = errors.New("invalid JSON")

func (p *parser) value(depth int) error {
	if depth > maxDepth {
		return errors.New("nesting too deep")
	}
	s := p.d.src
	if p.pos >= len(s) {
		return errSyntax
	}
	switch c := s[p.pos]; {
	case c == '{':
		return p.object(depth)
	case c == '[':
		return p.array(depth)
	case c == '"':
		return p.str()
	case c == 't':
		return p.lit("true", node{kind: kBool, a: 1})
	case c == 'f':
		return p.lit("false", node{kind: kBool})
	case c == 'n':
		return p.lit("null", node{kind: kNull})
	case c == '-' || (c >= '0' && c <= '9'):
		return p.num()
	}
	return errSyntax
}

func (p *parser) lit(word string, n node) error {
	if !strings.HasPrefix(p.d.src[p.pos:], word) {
		return errSyntax
	}
	p.pos += len(word)
	p.d.nodes = append(p.d.nodes, n)
	return nil
}

func (p *parser) num() error {
	s := p.d.src
	st := p.pos
	i := st
	if s[i] == '-' {
		i++
	}
	if i >= len(s) {
		return errSyntax
	}
	if s[i] == '0' {
		i++
	} else if s[i] >= '1' && s[i] <= '9' {
		for i < len(s) && s[i] >= '0' && s[i] <= '9' {
			i++
		}
	} else {
		return errSyntax
	}
	if i < len(s) && s[i] == '.' {
		i++
		j := i
		for i < len(s) && s[i] >= '0' && s[i] <= '9' {
			i++
		}
		if i == j {
			return errSyntax
		}
	}
	if i < len(s) && (s[i] == 'e' || s[i] == 'E') {
		i++
		if i < len(s) && (s[i] == '+' || s[i] == '-') {
			i++
		}
		j := i
		for i < len(s) && s[i] >= '0' && s[i] <= '9' {
			i++
		}
		if i == j {
			return errSyntax
		}
	}
	f, err := strconv.ParseFloat(s[st:i], 64)
	if err != nil {
		return err
	}
	bits := math.Float64bits(f)
	p.pos = i
	p.d.nodes = append(p.d.nodes, node{kind: kNum, a: uint32(bits >> 32), b: uint32(bits)})
	return nil
}

func (p *parser) str() error {
	s := p.d.src
	i := p.pos + 1
	st := i
	raw := false
	for i < len(s) {
		c := s[i]
		switch {
		case c == '"':
			p.d.nodes = append(p.d.nodes, node{kind: kStr, raw: raw, a: uint32(st), b: uint32(i)})
			p.pos = i + 1
			return nil
		case c == '\\':
			raw = true
			i++
			if i >= len(s) {
				return errSyntax
			}
			switch s[i] {
			case '"', '\\', '/', 'b', 'f', 'n', 'r', 't':
				i++
			case 'u':
				if i+4 >= len(s) {
					return errSyntax
				}
				for _, h := range []byte(s[i+1 : i+5]) {
					if !(h >= '0' && h <= '9' || h >= 'a' && h <= 'f' || h >= 'A' && h <= 'F') {
						return errSyntax
					}
				}
				i += 5
			default:
				return errSyntax
			}
		case c < 0x20:
			return errSyntax
		case c >= 0x80:
			raw = true
			i++
		default:
			i++
		}
	}
	return errSyntax
}

func (p *parser) array(depth int) error {
	idx := len(p.d.nodes)
	p.d.nodes = append(p.d.nodes, node{kind: kArr})
	p.pos++
	p.ws()
	n := 0
	if p.pos < len(p.d.src) && p.d.src[p.pos] == ']' {
		p.pos++
	} else {
		for {
			p.ws()
			if err := p.value(depth + 1); err != nil {
				return err
			}
			n++
			p.ws()
			if p.pos >= len(p.d.src) {
				return errSyntax
			}
			c := p.d.src[p.pos]
			p.pos++
			if c == ']' {
				break
			}
			if c != ',' {
				return errSyntax
			}
		}
	}
	p.d.nodes[idx].a = uint32(n)
	p.d.nodes[idx].b = uint32(len(p.d.nodes) - idx - 1)
	return nil
}

func (p *parser) object(depth int) error {
	idx := len(p.d.nodes)
	p.d.nodes = append(p.d.nodes, node{kind: kObj})
	p.pos++
	p.ws()
	n := 0
	if p.pos < len(p.d.src) && p.d.src[p.pos] == '}' {
		p.pos++
	} else {
		for {
			p.ws()
			if p.pos >= len(p.d.src) || p.d.src[p.pos] != '"' {
				return errSyntax
			}
			if err := p.str(); err != nil {
				return err
			}
			p.ws()
			if p.pos >= len(p.d.src) || p.d.src[p.pos] != ':' {
				return errSyntax
			}
			p.pos++
			p.ws()
			if err := p.value(depth + 1); err != nil {
				return err
			}
			n++
			p.ws()
			if p.pos >= len(p.d.src) {
				return errSyntax
			}
			c := p.d.src[p.pos]
			p.pos++
			if c == '}' {
				break
			}
			if c != ',' {
				return errSyntax
			}
		}
	}
	p.d.nodes[idx].a = uint32(n)
	p.d.nodes[idx].b = uint32(len(p.d.nodes) - idx - 1)
	return nil
}

// skip is the index of the node after the subtree rooted at i.
func (d *doc) skip(i int32) int32 {
	n := d.nodes[i]
	if n.kind == kArr || n.kind == kObj {
		return i + 1 + int32(n.b)
	}
	return i + 1
}

// text is the decoded string of a kStr node, as encoding/json gives it.
func (d *doc) text(n node) string {
	s := d.src[n.a:n.b]
	if !n.raw {
		return s
	}
	return unquote(s)
}

// unquote decodes the body of a JSON string (escapes and invalid UTF-8 as U+FFFD, like encoding/json).
func unquote(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); {
		c := s[i]
		switch {
		case c == '\\':
			i++
			switch s[i] {
			case 'b':
				b.WriteByte('\b')
			case 'f':
				b.WriteByte('\f')
			case 'n':
				b.WriteByte('\n')
			case 'r':
				b.WriteByte('\r')
			case 't':
				b.WriteByte('\t')
			case 'u':
				r := hex4(s[i+1 : i+5])
				i += 4
				if utf16.IsSurrogate(r) {
					r2 := rune(-1)
					if i+6 < len(s)+0 && s[i+1] == '\\' && s[i+2] == 'u' {
						r2 = hex4(s[i+3 : i+7])
					}
					if dec := utf16.DecodeRune(r, r2); dec != utf8.RuneError {
						r = dec
						i += 6
					} else {
						r = utf8.RuneError
					}
				}
				b.WriteRune(r)
			default: // " \ /
				b.WriteByte(s[i])
			}
			i++
		case c < utf8.RuneSelf:
			b.WriteByte(c)
			i++
		default:
			r, size := utf8.DecodeRuneInString(s[i:])
			b.WriteRune(r) // RuneError for an invalid byte, one per byte
			i += size
		}
	}
	return b.String()
}

func hex4(s string) rune {
	var r rune
	for i := 0; i < 4; i++ {
		c := s[i]
		switch {
		case c >= '0' && c <= '9':
			c -= '0'
		case c >= 'a' && c <= 'f':
			c = c - 'a' + 10
		default:
			c = c - 'A' + 10
		}
		r = r<<4 | rune(c)
	}
	return r
}

// get is the value under key k (last one wins on a duplicate), absent when o is not an object or has no k.
func (o obj) get(k string) obj {
	if o.d == nil || o.kind() != kObj {
		return obj{}
	}
	d := o.d
	i := o.i + 1
	found := int32(-1)
	for n := d.nodes[o.i].a; n > 0; n-- {
		key := d.nodes[i]
		if key.raw {
			if d.text(key) == k {
				found = i + 1
			}
		} else if d.src[key.a:key.b] == k {
			found = i + 1
		}
		i = d.skip(i + 1)
	}
	if found < 0 {
		return obj{}
	}
	return obj{d, found}
}

// has reports whether the key is present, whatever its value (a null counts).
func (o obj) has(k string) bool { return !o.get(k).isNil() }

// sub is the object under k; absent for a missing key, null or another type.
func (o obj) sub(k string) obj {
	v := o.get(k)
	if v.d == nil || v.kind() != kObj {
		return obj{}
	}
	return v
}

func (o obj) num(k string) (float64, bool) { return o.get(k).self() }

// self reads o itself as a number.
func (o obj) self() (float64, bool) {
	if o.d == nil || o.kind() != kNum {
		return 0, false
	}
	n := o.d.nodes[o.i]
	f := math.Float64frombits(uint64(n.a)<<32 | uint64(n.b))
	if math.IsNaN(f) || math.IsInf(f, 0) {
		return 0, false
	}
	return f, true
}

func (o obj) int(k string) (int, bool) {
	f, ok := o.num(k)
	return int(f), ok
}

func (o obj) str(k string) (string, bool) {
	v := o.get(k)
	if v.d == nil || v.kind() != kStr {
		return "", false
	}
	return v.d.text(v.d.nodes[v.i]), true
}

func (o obj) bool(k string) (bool, bool) {
	v := o.get(k)
	if v.d == nil || v.kind() != kBool {
		return false, false
	}
	return v.d.nodes[v.i].a == 1, true
}

// arrLen is the length of o read as an array.
func (o obj) arrLen() (int, bool) {
	if o.d == nil || o.kind() != kArr {
		return 0, false
	}
	return int(o.d.nodes[o.i].a), true
}

// elem is element j of o read as an array (absent when out of range).
func (o obj) elem(j int) obj {
	n, ok := o.arrLen()
	if !ok || j < 0 || j >= n {
		return obj{}
	}
	i := o.i + 1
	for ; j > 0; j-- {
		i = o.d.skip(i)
	}
	return obj{o.d, i}
}

// selfInts reads o as an array of numbers; ok is false when any element is not a number.
func (o obj) selfInts() ([]int, bool) {
	n, ok := o.arrLen()
	if !ok {
		return nil, false
	}
	out := make([]int, n)
	i := o.i + 1
	for j := range out {
		nd := o.d.nodes[i]
		if nd.kind != kNum {
			return nil, false
		}
		out[j] = int(math.Float64frombits(uint64(nd.a)<<32 | uint64(nd.b)))
		i++
	}
	return out, true
}

// ints reads an array of numbers; ok is false when any element is not a number.
func (o obj) ints(k string) ([]int, bool) { return o.get(k).selfInts() }

// pair reads a [cur, max] array.
func (o obj) pair(k string) (cur, max int, ok bool) {
	p, ok := o.ints(k)
	if !ok || len(p) != 2 {
		return 0, 0, false
	}
	return p[0], p[1], true
}

// list is the object elements of the array under k (other elements are skipped, as before).
func (o obj) list(k string) []obj {
	v := o.get(k)
	n, ok := v.arrLen()
	if !ok {
		return []obj{}
	}
	out := make([]obj, 0, n)
	i := v.i + 1
	for ; n > 0; n-- {
		if v.d.nodes[i].kind == kObj {
			out = append(out, obj{v.d, i})
		}
		i = v.d.skip(i)
	}
	return out
}
