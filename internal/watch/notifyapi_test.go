package watch

import (
	"encoding/json"
	"errors"
	"net/http/httptest"
	"testing"

	"d2lod-bot/internal/vault"
)

// fakeNotify keeps the values in memory and, like the shipping desk, starts with nothing stored (every kind ON).
type fakeNotify struct {
	m   map[string]bool
	err error
}

func (f *fakeNotify) Events() map[string]bool { return f.m }
func (f *fakeNotify) SetEvent(k string, on bool) error {
	if f.err != nil {
		return f.err
	}
	f.m[k] = on
	return nil
}

func notifyGet(t *testing.T, a *NotifyAPI) (int, NotifyEventsView) {
	t.Helper()
	w := httptest.NewRecorder()
	a.Handler().ServeHTTP(w, httptest.NewRequest("GET", NotifyRoute, nil))
	var v NotifyEventsView
	json.Unmarshal(w.Body.Bytes(), &v)
	return w.Code, v
}

func notifyOn(v NotifyEventsView) map[string]bool {
	m := map[string]bool{}
	for _, e := range v.Events {
		m[e.ID] = e.On
	}
	return m
}

func TestNotifyDefaultsReadWriteAndGates(t *testing.T) {
	a := NewNotifyAPI()
	o := AnswerOptions{Token: "tok", Origins: []string{"http://ok.test"}}
	post := a.PostHandler(o)
	auth := map[string]string{"Authorization": "Bearer tok"}

	if code, _ := notifyGet(t, a); code != 503 {
		t.Errorf("GET unbound: %d", code)
	}
	if w := invPost(post, NotifyRoute, `{"kind":"vault-full","on":false}`, auth); w.Code != 503 {
		t.Errorf("POST unbound: %d", w.Code)
	}

	f := &fakeNotify{m: map[string]bool{}}
	a.Bind(f)
	code, v := notifyGet(t, a)
	got := notifyOn(v)
	if code != 200 || !v.OK || len(v.Events) != 3 || !got["hero-died"] || !got["needs-attention"] || !got["vault-full"] {
		t.Fatalf("defaults must be all ON: %d %+v", code, v)
	}
	w := invPost(post, NotifyRoute, `{"kind":"vault-full","on":false}`, auth)
	var rep NotifyEventsView
	json.Unmarshal(w.Body.Bytes(), &rep)
	if w.Code != 200 || notifyOn(rep)["vault-full"] || !notifyOn(rep)["hero-died"] || f.m["vault-full"] {
		t.Errorf("set off: %d %s", w.Code, w.Body)
	}
	if _, v = notifyGet(t, a); notifyOn(v)["vault-full"] || !notifyOn(v)["needs-attention"] {
		t.Errorf("GET reads the write back: %+v", v)
	}
	invPost(post, NotifyRoute, `{"kind":"vault-full","on":true}`, auth)
	if !f.m["vault-full"] {
		t.Errorf("set back on")
	}

	for name, c := range map[string]struct {
		body string
		hdr  map[string]string
		want int
	}{
		"no token":      {`{"kind":"hero-died","on":false}`, nil, 401},
		"foreign":       {`{"kind":"hero-died","on":false}`, map[string]string{"Authorization": "Bearer tok", "Origin": "http://evil.test"}, 403},
		"unknown kind":  {`{"kind":"crash","on":false}`, auth, 400},
		"empty kind":    {`{"on":false}`, auth, 400},
		"missing on":    {`{"kind":"hero-died"}`, auth, 400},
		"unknown field": {`{"kind":"hero-died","on":false,"x":1}`, auth, 400},
	} {
		if w := invPost(post, NotifyRoute, c.body, c.hdr); w.Code != c.want {
			t.Errorf("%s: %d", name, w.Code)
		}
	}
	if f.m["hero-died"] {
		t.Errorf("a refused POST wrote")
	}
	f.err = errors.New("disk full")
	if w := invPost(post, NotifyRoute, `{"kind":"hero-died","on":false}`, auth); w.Code != 500 {
		t.Errorf("save error: %d", w.Code)
	}
}

func TestGlanceVaultFull(t *testing.T) {
	for _, build := range []string{"sorceress", "paladin"} {
		for _, c := range []struct {
			n, capacity int
			want        bool
		}{{10, 100, false}, {99, 100, false}, {100, 100, true}} {
			h := newRig(t, build).sim.Hub
			if h.Glance().VaultFull {
				t.Fatalf("%s: unbound reader must read false", build)
			}
			api := vaultAPI(testVault(t, c.n, c.capacity), true)
			h.SetVaultFull(api.Full)
			if got := h.Glance().VaultFull; got != c.want {
				t.Errorf("%s %d/%d: vaultFull %v", build, c.n, c.capacity, got)
			}
		}
	}
	if NewVaultAPI().Full() {
		t.Errorf("a VaultAPI without a desk is not full")
	}
	api := NewVaultAPI()
	api.Bind(VaultDesk{Store: func() *vault.Store { return nil }})
	if api.Full() {
		t.Errorf("a VaultAPI without a store is not full")
	}
}

func TestContractShapesAppNotify(t *testing.T) {
	a := NewNotifyAPI()
	a.Bind(&fakeNotify{m: map[string]bool{}})
	w := httptest.NewRecorder()
	a.Handler().ServeHTTP(w, httptest.NewRequest("GET", NotifyRoute, nil))
	if w.Code != 200 {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
	checkApp(t, "notify", w.Body.Bytes())
}
