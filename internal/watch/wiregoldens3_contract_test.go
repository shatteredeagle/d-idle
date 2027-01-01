package watch

import (
	"encoding/json"
	"net/http"
	"testing"

	"d2lod-bot/internal/selfupdate"
)

// Shape goldens, batch 3 (card wiregoldens3): the inventory POSTs, the vault pin and discard POSTs, two quest POSTs and the
// update action POSTs. Not covered: GET /api/inventory (the view is built by the desk in cmd/d2bot; watch tests only serve a
// fake). The inventory replies carry the desk's own `request` value, a fake here (U for the real shape); routes whose desk
// call returns no value (mark, unpin, cancel, sets/rename, sets/delete) answer {ok:true, request:null} and have no golden,
// because a null path says nothing.

func wg3Post(t *testing.T, h http.Handler, path, body string) []byte {
	t.Helper()
	w := invPost(h, path, body, map[string]string{"Authorization": "Bearer tok"})
	if w.Code != 200 {
		t.Fatalf("POST %s: %d %s", path, w.Code, w.Body)
	}
	return w.Body.Bytes()
}

// wg3Inv is the fake desk with the stash and gear parts, each returning an empty object: the real `request` value is the desk's own type (U), so only `request:object` is pinned.
type wg3Inv struct{ fakeInv }

func (f *wg3Inv) RequestStash(id uint32) (any, error) {
	return map[string]any{}, nil
}
func (f *wg3Inv) RequestTake(id uint32) (any, error) {
	return map[string]any{}, nil
}
func (f *wg3Inv) RequestGold(deposit bool, n int) (any, error) {
	return map[string]any{}, nil
}
func (f *wg3Inv) RequestUnequip(slot, target string) (any, error) {
	return map[string]any{}, nil
}
func (f *wg3Inv) RequestEquipFor(id uint32, slot, target string) (any, error) {
	return map[string]any{}, nil
}
func (f *wg3Inv) SaveSet(name, target string) (any, error) {
	return map[string]any{}, nil
}
func (f *wg3Inv) RenameSet(id, name string) error   { return nil }
func (f *wg3Inv) DeleteSet(id string) error         { return nil }
func (f *wg3Inv) PreviewSet(id string) (any, error) { return map[string]any{}, nil }
func (f *wg3Inv) ApplySet(id string) (any, error) {
	return map[string]any{}, nil
}
func (f *wg3Inv) CancelApply(group string) error { return nil }

// POST /api/inventory/<action>: the {ok, request} reply and the refusal.
func TestContractShapeInventoryPost(t *testing.T) {
	api := NewInvAPI()
	api.Bind(&wg3Inv{})
	h := api.PostHandler(AnswerOptions{Token: "tok"})
	for _, c := range []struct{ name, path, body string }{
		{"app-inventory-equip", "/api/inventory/equip", `{"id":1,"slot":"rhand"}`},
		{"app-inventory-trash", "/api/inventory/trash", `{"id":1,"confirm":true}`},
		{"app-inventory-stash", "/api/inventory/stash", `{"id":1}`},
		{"app-inventory-gold", "/api/inventory/gold", `{"op":"deposit","count":100}`},
		{"app-inventory-sets-save", "/api/inventory/sets/save", `{"name":"fire"}`},
	} {
		checkShape(t, c.name, wg3Post(t, h, c.path, c.body))
	}
	// a refusal: 409 {code, error}
	f := &wg3Inv{}
	f.err = refusal{"the hero is not in town"}
	api.Bind(f)
	w := invPost(h, "/api/inventory/equip", `{"id":1,"slot":"rhand"}`, map[string]string{"Authorization": "Bearer tok"})
	if w.Code != 409 {
		t.Fatalf("refusal: %d %s", w.Code, w.Body)
	}
	checkShape(t, "app-inventory-refusal", w.Body.Bytes())
}

// POST /api/vault/pin (all done, then one id missing so `failed` appears) and /api/vault/discard.
func TestContractShapeVaultPost(t *testing.T) {
	s := testVault(t, 10, 100)
	a := vaultAPI(s, true)
	_, v := getVault(t, a, "/api/vault?limit=5")
	post := func(route string, ids []string, confirm bool) []byte {
		b, _ := json.Marshal(vaultBody{IDs: ids, Confirm: confirm})
		w := invPost(a.PostHandler(AnswerOptions{}, route), route, string(b), nil)
		if w.Code != 200 {
			t.Fatalf("POST %s: %d %s", route, w.Code, w.Body)
		}
		return w.Body.Bytes()
	}
	ok := post(VaultPinRoute, []string{v.Items[0].ID}, false)
	partly := post(VaultPinRoute, []string{v.Items[1].ID, "v-missing"}, false)
	checkShapeUnion(t, "app-vault-pin", ok, partly)
	checkShape(t, "app-vault-discard", post(VaultDiscardRoute, []string{v.Items[2].ID}, true))
}

// POST /api/quests/<id>/start and /api/quests/mode.
func TestContractShapeQuestsPost(t *testing.T) {
	r := newQuestRig(t, "paladin", 6)
	start := r.do("/api/quests/den_of_evil/start", `{}`)
	if start.Code != 200 {
		t.Fatalf("start: %d %s", start.Code, start.Body)
	}
	checkShape(t, "app-quests-start", start.Body.Bytes())
	mode := r.do("/api/quests/mode", `{"mode":"farm"}`)
	if mode.Code != 200 {
		t.Fatalf("mode: %d %s", mode.Code, mode.Body)
	}
	checkShape(t, "app-quests-mode", mode.Body.Bytes())
}

// POST /api/update/apply, download, cancel, rollback, inbox and seen: the {ok, status} reply (the same for each).
func TestContractShapeUpdateActions(t *testing.T) {
	u := &fakeUpdater{status: selfupdate.Status{State: "ready", Running: "0.3.0", Available: &selfupdate.Available{Version: "0.4.0", Notes: "n"}}}
	_, ans := serveUpdate(t, "tok", u)
	do := func(path, body string) []byte {
		code, out := req(t, "POST", ans+path, "tok", body, nil)
		if code != 200 {
			t.Fatalf("%s: %d %s", path, code, out)
		}
		return []byte(out)
	}
	checkShape(t, "app-update-apply", do("/api/update/apply", `{"confirm":"0.4.0"}`))
	var bodies [][]byte
	for _, p := range []string{"download", "cancel", "rollback", "inbox", "seen"} {
		bodies = append(bodies, do("/api/update/"+p, `{}`))
	}
	checkShapeUnion(t, "app-update-action", bodies...)
	// a refusal: 409 {ok:false, code, error, status}
	// A fresh updater, not u.err = ...: the download handler's goroutine may still read u.err.
	_, ans2 := serveUpdate(t, "tok", &fakeUpdater{status: u.status, err: selfupdate.ErrNotReady})
	code, out := req(t, "POST", ans2+"/api/update/rollback", "tok", `{}`, nil)
	if code != 409 {
		t.Fatalf("refusal: %d %s", code, out)
	}
	checkShape(t, "app-update-refusal", []byte(out))
}
