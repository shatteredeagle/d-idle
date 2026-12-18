package d2dsrc

import (
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

// toAny rebuilds the old map[string]any view from the tape, to compare against encoding/json.
func toAny(d *doc, i int32) any {
	n := d.nodes[i]
	switch n.kind {
	case kBool:
		return n.a == 1
	case kNum:
		return math.Float64frombits(uint64(n.a)<<32 | uint64(n.b))
	case kStr:
		return d.text(n)
	case kArr:
		out := []any{}
		j := i + 1
		for c := n.a; c > 0; c-- {
			out = append(out, toAny(d, j))
			j = d.skip(j)
		}
		return out
	case kObj:
		out := map[string]any{}
		j := i + 1
		for c := n.a; c > 0; c-- {
			out[d.text(d.nodes[j])] = toAny(d, j+1) // later duplicates overwrite: last wins
			j = d.skip(j + 1)
		}
		return out
	}
	return nil
}

// The tape must read every document exactly as encoding/json into map[string]any did.
func TestParseObjMatchesEncodingJSON(t *testing.T) {
	good := []string{
		`{}`, `{"a":1}`, ` {"a" : [1, 2.5, -3e2, 0, -0, 1E+2], "b":{"c":null,"d":true,"e":false},"f":[]} `,
		`{"s":"plain","u":"caf\u00e9 \ud83d\ude00 \ud83d x \udc00","e":"a\"b\\c\/d\b\f\n\r\t","raw":"` + "caf\xc3\xa9 \xff\xfe bad" + `"}`,
		`{"k":1,"k":2,"k":{"x":[{"y":1},{"y":2}]}}`, `{"a\u0062":1,"ab":2}`,
		`{"big":123456789012345678,"small":1e-300,"nested":[[1,[2,[3]]],[]]}`,
		`{"items":[{"id":1,"flags":{"a":1}},3,{"id":2},null,"x"]}`,
	}
	for _, js := range good {
		var want map[string]any
		if err := json.Unmarshal([]byte(js), &want); err != nil {
			t.Fatalf("%q: reference rejects: %v", js, err)
		}
		o, err := parseObj([]byte(js))
		if err != nil {
			t.Fatalf("%q: %v", js, err)
		}
		if got := toAny(o.d, 0); !reflect.DeepEqual(got, any(want)) {
			t.Errorf("%q:\n got %#v\nwant %#v", js, got, want)
		}
	}
	bad := []string{``, `null`, `[]`, `1`, `"s"`, `{`, `{"a"}`, `{"a":}`, `{"a":1,}`, `{"a":01}`, `{"a":1} x`, `{"a":"\x"}`,
		`{"a":"\u12"}`, "{\"a\":\"\x01\"}", `{"a":1e}`, `{"a":-}`, `{"a":1e999}`, `{a:1}`, `{"a":tru}`}
	for _, js := range bad {
		var ref map[string]any
		refErr := json.Unmarshal([]byte(js), &ref)
		o, err := parseObj([]byte(js))
		if refErr != nil || ref == nil {
			if err == nil {
				t.Errorf("%q: accepted, reference refuses", js)
			}
			continue
		}
		_ = o
	}
}

// Typed accessors keep the old presence rules.
func TestObjAccessors(t *testing.T) {
	o, err := parseObj([]byte(`{"n":3,"s":"x","b":true,"z":null,"p":[4,9],"m":[1,"a"],"o":{"k":1},"l":[{"i":1},5,{"i":2}]}`))
	if err != nil {
		t.Fatal(err)
	}
	if v, ok := o.int("n"); !ok || v != 3 {
		t.Error("int")
	}
	if _, ok := o.int("s"); ok {
		t.Error("string read as int")
	}
	if _, ok := o.str("n"); ok {
		t.Error("number read as string")
	}
	if v, ok := o.bool("b"); !ok || !v {
		t.Error("bool")
	}
	if !o.has("z") || !o.sub("z").isNil() || !o.sub("missing").isNil() || o.has("missing") {
		t.Error("null and missing")
	}
	if c, m, ok := o.pair("p"); !ok || c != 4 || m != 9 {
		t.Error("pair")
	}
	if _, ok := o.ints("m"); ok {
		t.Error("mixed ints accepted")
	}
	if v, ok := o.sub("o").int("k"); !ok || v != 1 {
		t.Error("sub")
	}
	if l := o.list("l"); len(l) != 2 || func() int { v, _ := l[1].int("i"); return v }() != 2 {
		t.Errorf("list %v", len(l))
	}
	var zero obj
	if _, ok := zero.int("n"); ok || zero.has("n") || len(zero.list("l")) != 0 {
		t.Error("zero obj")
	}
}

// Every recorded dump (a late Sorceress, a Necromancer, mercenaries, items, quests) reads the same as encoding/json.
func TestParseObjRecordedDumps(t *testing.T) {
	files, _ := filepath.Glob("testdata/*.json")
	if len(files) == 0 {
		t.Fatal("no recorded dumps")
	}
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		var want map[string]any
		if err := json.Unmarshal(b, &want); err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		o, err := parseObj(b)
		if err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		if !reflect.DeepEqual(toAny(o.d, 0), any(want)) {
			t.Errorf("%s: tape differs from encoding/json", f)
		}
	}
}
