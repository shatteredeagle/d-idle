package watch

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"d2lod-bot/internal/d2dctl"
	"d2lod-bot/internal/vaultcube"
)

type cubeFakeDesk struct {
	view vaultcube.View
	ans  map[string]error // by key
}

func (f *cubeFakeDesk) View() vaultcube.View { return f.view }

func (f *cubeFakeDesk) Combine(_ context.Context, r vaultcube.Request) (*vaultcube.Order, error) {
	err := f.ans[r.Key]
	o := &vaultcube.Order{Key: r.Key, ID: "vc-" + r.Key, Inputs: r.IDs, State: vaultcube.Done, Already: r.Key == "again"}
	if err != nil {
		o.State = vaultcube.Failed
	}
	return o, err
}

func cubePost(t *testing.T, h http.Handler, body string) (int, VaultCubeReply) {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, VaultCubeRoute, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	var rep VaultCubeReply
	if err := json.Unmarshal(rec.Body.Bytes(), &rep); err != nil {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}
	return rec.Code, rep
}

func TestVaultCubeAPI(t *testing.T) {
	api := NewVaultCubeAPI()
	post := api.PostHandler(AnswerOptions{})
	if code, rep := cubePost(t, post, `{"ids":["v-a"],"key":"k"}`); code != http.StatusServiceUnavailable || rep.Code != "off" {
		t.Fatalf("unbound: %d %+v", code, rep)
	}
	desk := &cubeFakeDesk{view: vaultcube.View{Owned: true, MaxInputs: 12}, ans: map[string]error{
		"rnd":  &vaultcube.Error{Code: vaultcube.ErrCannotYet.Code, Text: d2dctl.CubeCannotYet},
		"none": &vaultcube.Error{Code: vaultcube.ErrNoCube.Code, Text: "no cube"},
		"bad":  &vaultcube.Error{Code: vaultcube.ErrInput.Code, Text: "busy"},
	}}
	api.Bind(desk)

	rec := httptest.NewRecorder()
	api.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, VaultCubeRoute, nil))
	var v vaultcube.View
	if rec.Code != 200 || json.Unmarshal(rec.Body.Bytes(), &v) != nil || !v.Owned || v.MaxInputs != 12 {
		t.Fatalf("GET %d %s", rec.Code, rec.Body.String())
	}
	for _, c := range []struct {
		key  string
		code int
		ok   bool
		want string
	}{
		{"k1", 200, true, ""},
		{"again", 200, true, ""},
		{"rnd", 200, false, vaultcube.ErrCannotYet.Code},
		{"none", 403, false, vaultcube.ErrNoCube.Code},
		{"bad", 400, false, vaultcube.ErrInput.Code},
	} {
		code, rep := cubePost(t, post, `{"ids":["v-a","v-b","v-c"],"key":"`+c.key+`"}`)
		if code != c.code || rep.OK != c.ok || rep.Code != c.want || rep.Order == nil || rep.Already != (c.key == "again") {
			t.Fatalf("%s: %d %+v", c.key, code, rep)
		}
		if c.key == "rnd" && rep.Error != d2dctl.CubeCannotYet {
			t.Fatalf("random row text %q", rep.Error)
		}
	}
}

type cubeSlotDesk struct {
	cubeFakeDesk
	got []vaultcube.Request
}

func (f *cubeSlotDesk) Slots(r vaultcube.Request) (vaultcube.View, error) {
	f.got = append(f.got, r)
	if r.CVer != f.view.CVer {
		return vaultcube.View{}, &vaultcube.Error{Code: vaultcube.ErrStale.Code, Text: "the cube changed: look again"}
	}
	f.view.CVer++
	if r.Op == vaultcube.OpPut {
		f.view.Slots = append(f.view.Slots, vaultcube.SlotView{Slot: vaultcube.Slot{ID: r.Put[0].ID, W: 1, H: 1}})
	} else {
		f.view.Slots = nil
	}
	return f.view, nil
}

// Card vaultcubedrawer: put and take ride the same POST (answer listener), answer the cube, and refuse typed; a desk
// without the slot side answers off; a Combine body never reaches Slots.
func TestVaultCubeAPISlots(t *testing.T) {
	api := NewVaultCubeAPI()
	post := api.PostHandler(AnswerOptions{})
	api.Bind(&cubeFakeDesk{view: vaultcube.View{Owned: true}})
	if code, rep := cubePost(t, post, `{"op":"put","put":[{"id":"v-a"}]}`); code != http.StatusServiceUnavailable || rep.Code != "off" {
		t.Fatalf("no slot side: %d %+v", code, rep)
	}
	d := &cubeSlotDesk{cubeFakeDesk: cubeFakeDesk{view: vaultcube.View{Owned: true, Cols: 3, Rows: 4}}}
	api.Bind(d)
	code, rep := cubePost(t, post, `{"op":"put","cver":0,"put":[{"id":"v-a","x":1,"y":2}]}`)
	if code != 200 || !rep.OK || rep.Cube == nil || rep.Cube.CVer != 1 || len(rep.Cube.Slots) != 1 || rep.Order != nil {
		t.Fatalf("put: %d %+v", code, rep)
	}
	if p := d.got[0].Put[0]; p.X == nil || *p.X != 1 || *p.Y != 2 {
		t.Fatalf("put decoded %+v", p)
	}
	code, rep = cubePost(t, post, `{"op":"take","cver":0,"take":["v-a"]}`)
	if code != http.StatusConflict || rep.Code != vaultcube.ErrStale.Code || rep.Cube == nil || rep.Cube.CVer != 1 {
		t.Fatalf("stale take: %d %+v", code, rep)
	}
	if code, rep = cubePost(t, post, `{"op":"take","cver":1,"take":["v-a"]}`); code != 200 || len(rep.Cube.Slots) != 0 {
		t.Fatalf("take: %d %+v", code, rep)
	}
	n := len(d.got)
	if code, _ := cubePost(t, post, `{"ids":["v-a"],"key":"k9"}`); code != 200 || len(d.got) != n {
		t.Fatalf("a Combine reached Slots: %d", code)
	}
}
