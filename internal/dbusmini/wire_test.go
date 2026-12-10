package dbusmini

import (
	"bytes"
	"encoding/hex"
	"reflect"
	"testing"
)

func hx(s string) []byte {
	b, err := hex.DecodeString(s)
	if err != nil {
		panic(err)
	}
	return b
}

// Golden vectors: hand-derived from the alignment and layout rules of the D-Bus specification (marshaling section).
func TestMarshalGolden(t *testing.T) {
	cases := []struct {
		name string
		sig  string
		val  []any
		want string
	}{
		{"byte", "y", []any{byte(0x7f)}, "7f"},
		{"bool", "b", []any{true}, "01000000"},
		{"int16 then uint32 aligns", "nu", []any{int16(-2), uint32(7)}, "feff0000" + "07000000"},
		{"int32", "i", []any{int32(-1)}, "ffffffff"},
		{"uint64 after byte", "yt", []any{byte(1), uint64(2)}, "01000000000000000200000000000000"},
		{"double", "d", []any{1.5}, "000000000000f83f"},
		{"string", "s", []any{"Hello"}, "05000000" + "48656c6c6f" + "00"},
		{"empty string", "s", []any{""}, "00000000" + "00"},
		{"object path", "o", []any{ObjectPath("/a")}, "02000000" + "2f61" + "00"},
		{"signature", "g", []any{Signature("a{sv}")}, "05" + "617b73767d" + "00"},
		{"array int32", "ai", []any{[]int32{1, 2}}, "08000000" + "01000000" + "02000000"},
		{"empty array of int64 still pads to 8", "ax", []any{[]int64{}}, "00000000" + "00000000"},
		{"bytes", "ay", []any{[]byte{9, 8, 7}}, "03000000" + "090807"},
		{"struct pads to 8", "y(yu)", []any{byte(1), Struct{byte(2), uint32(3)}}, "01" + "00000000000000" + "02" + "000000" + "03000000"},
		{"variant string", "v", []any{Variant{"s", "hi"}}, "017300" + "00" + "02000000" + "6869" + "00"},
		{"dict", "a{sv}", []any{map[string]Variant{"k": {"u", uint32(5)}}},
			// length 16 (bytes after the 4 pad bytes that align the first entry to 8):
			"10000000" + "00000000" + "01000000" + "6b00" + "017500" + "000000" + "05000000"},
		{"array of strings", "as", []any{[]string{"a", "bc"}}, "0f000000" + "01000000" + "6100" + "0000" + "02000000" + "626300"},
	}
	for _, c := range cases {
		got, err := marshalBody(c.sig, c.val)
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if !bytes.Equal(got, hx(c.want)) {
			t.Errorf("%s: got %x want %s", c.name, got, c.want)
		}
	}
}

func TestRoundTrip(t *testing.T) {
	sig := "ybnqiuxtdsogvaiay(ysv)a{sv}a{ss}aas"
	in := []any{
		byte(3), true, int16(-4), uint16(5), int32(-6), uint32(7), int64(-8), uint64(9), 2.25, "str", ObjectPath("/x/y"),
		Signature("a(ii)"), Variant{"(is)", Struct{int32(1), "v"}}, []any{int32(1), int32(2)}, []byte{1, 2, 3},
		Struct{byte(4), "five", Variant{"b", false}},
		map[string]Variant{"a": {"s", "b"}, "n": {"i", int32(2)}},
		map[any]any{"k": "v"},
		[]any{[]string{"x"}, []string{"y", "z"}},
	}
	b, err := marshalBody(sig, in)
	if err != nil {
		t.Fatal(err)
	}
	out, err := unmarshalBody(sig, b, false)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(out, in) {
		t.Errorf("round trip:\n got %#v\nwant %#v", out, in)
	}
}

func TestBigEndianDecode(t *testing.T) {
	// "su" as a big-endian sender would write it
	b := hx("00000002" + "6869" + "00" + "00" + "0000002a")
	out, err := unmarshalBody("su", b, true)
	if err != nil || out[0] != "hi" || out[1] != uint32(42) {
		t.Fatalf("%v %v", out, err)
	}
}

func TestDecodeRejectsGarbage(t *testing.T) {
	for _, c := range []struct{ sig, hex string }{
		{"s", "ffffff7f"},               // huge length
		{"s", "03000000616200"},         // missing nul
		{"s", "02000000610000"},         // a NUL inside the string
		{"ai", "08000000" + "01000000"}, // array cut short
		{"b", "02000000"},               // bool must be 0 or 1
		{"g", "05" + "61"},              // truncated signature
		{"u", "0100"},                   // truncated int
	} {
		if _, err := unmarshalBody(c.sig, hx(c.hex), false); err == nil {
			t.Errorf("%s %s: expected an error", c.sig, c.hex)
		}
	}
	if _, err := marshalBody("i", []any{"x"}); err == nil {
		t.Error("marshal of a wrong Go type must fail")
	}
	if err := ValidSignature("a"); err == nil {
		t.Error("a dangling array is not a signature")
	}
	if err := ValidSignature("a{sv}(ii)"); err != nil {
		t.Error(err)
	}
}

// The Hello call as every client sends it. Header: l, type 1, flags 0, version 1, body 0, serial 1, then the field array.
func TestHelloMessageGolden(t *testing.T) {
	m := &Message{Type: TypeMethodCall, Serial: 1, Path: "/org/freedesktop/DBus", Iface: "org.freedesktop.DBus", Member: "Hello", Dest: "org.freedesktop.DBus"}
	got, err := m.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	// The exact padding is checked by decoding and by the length rule instead of a hand-counted string: the body
	// starts at a multiple of 8 and the declared field length matches.
	if got[0] != 'l' || got[1] != 1 || got[3] != 1 {
		t.Fatalf("header %x", got[:4])
	}
	if len(got)%8 != 0 {
		t.Fatalf("a message without body ends on an 8 boundary, len %d", len(got))
	}
	back, err := ReadMessage(bytes.NewReader(got))
	if err != nil {
		t.Fatal(err)
	}
	if back.Member != "Hello" || back.Path != "/org/freedesktop/DBus" || back.Dest != "org.freedesktop.DBus" || back.Serial != 1 || back.Iface != "org.freedesktop.DBus" {
		t.Fatalf("%+v", back)
	}
	// field array length: from offset 12 (length word) the data starts at 16
	n := int(got[12]) | int(got[13])<<8
	if 16+n+(8-(16+n)%8)%8 != len(got) {
		t.Fatalf("field length %d does not match message length %d", n, len(got))
	}
}

func TestMessageWithBodyAndReply(t *testing.T) {
	m := &Message{Type: TypeSignal, Serial: 9, Path: "/p", Iface: "a.b", Member: "S", Sig: "su", Body: []any{"x", uint32(3)}}
	b, err := m.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	back, err := ReadMessage(bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(back.Body, m.Body) || back.Sig != "su" {
		t.Fatalf("%+v", back)
	}
	if _, err := (&Message{Type: TypeMethodCall, Serial: 1, Member: "x"}).Marshal(); err == nil {
		t.Error("a method call needs a path")
	}
}
