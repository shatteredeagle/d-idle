package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"d2lod-bot/internal/watch"
)

type fakeNotifyDesk struct {
	stored map[string]bool
	set    map[string]bool
}

func (f *fakeNotifyDesk) Events() map[string]bool { return f.stored }
func (f *fakeNotifyDesk) SetEvent(k string, on bool) error {
	f.set[k] = on
	return nil
}

func TestNotifyWire(t *testing.T) {
	if notifyAPI(nil) != nil {
		t.Fatal("nil desk must give no NotifyAPI (no route)")
	}
	d := &fakeNotifyDesk{stored: map[string]bool{}, set: map[string]bool{}}
	a := notifyAPI(d)

	rec := httptest.NewRecorder()
	a.Handler().ServeHTTP(rec, httptest.NewRequest("GET", watch.NotifyRoute, nil))
	var v watch.NotifyEventsView
	if err := json.Unmarshal(rec.Body.Bytes(), &v); err != nil || rec.Code != 200 || len(v.Events) != 3 {
		t.Fatalf("GET: %d %s", rec.Code, rec.Body)
	}
	for _, e := range v.Events {
		if !e.On {
			t.Errorf("%s defaults off, want on", e.ID)
		}
	}

	rec = httptest.NewRecorder()
	req := httptest.NewRequest("POST", watch.NotifyRoute, strings.NewReader(`{"kind":"vault-full","on":false}`))
	req.Header.Set("Content-Type", "application/json")
	a.PostHandler(watch.AnswerOptions{}).ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || d.set["vault-full"] != false || len(d.set) != 1 {
		t.Fatalf("POST: %d %s set=%v", rec.Code, rec.Body, d.set)
	}
}

func TestMemNotifyDeskDefaultsOn(t *testing.T) {
	d := newMemNotifyDesk()
	a := notifyAPI(d)
	_ = d.SetEvent("hero-died", false)
	rec := httptest.NewRecorder()
	a.Handler().ServeHTTP(rec, httptest.NewRequest("GET", watch.NotifyRoute, nil))
	var v watch.NotifyEventsView
	_ = json.Unmarshal(rec.Body.Bytes(), &v)
	if len(v.Events) != 3 || v.Events[0].On || !v.Events[1].On || !v.Events[2].On {
		t.Fatalf("%+v", v.Events)
	}
}
