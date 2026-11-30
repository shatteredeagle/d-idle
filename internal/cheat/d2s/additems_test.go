package d2s

import "testing"

func TestEncodeSimple(t *testing.T) {
	b, err := EncodeSimple(SimpleItem{Code: "r14", Col: 3, Row: 1, Pane: 1}, 101)
	if err != nil {
		t.Fatal(err)
	}
	if len(b) != 14 || b[0] != 'J' || b[1] != 'M' {
		t.Fatalf("len %d % x", len(b), b)
	}
	r := &bitR{b: b}
	r.get(16)
	if fl := r.get(32); fl != 1<<4|1<<21|1<<23 {
		t.Fatalf("flags %x", fl)
	}
	if v := r.get(10); v != 101 {
		t.Fatalf("version %d", v)
	}
	r.get(3 + 4)
	if c, rw, p := r.get(4), r.get(4), r.get(3); c != 3 || rw != 1 || p != 1 {
		t.Fatalf("pos %d %d %d", c, rw, p)
	}
	for _, want := range "r14 " {
		if got := byte(r.get(8)); got != byte(want) {
			t.Fatalf("code char %c", got)
		}
	}
}
