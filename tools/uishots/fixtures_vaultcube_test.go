package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

// The cube states answer the cube their comment says; every other state answers like a bot without a cube.
func TestVaultCubeFixtures(t *testing.T) {
	m := http.NewServeMux()
	mountVaultCube(m)
	for _, c := range []struct {
		mode  string
		code  int
		slots int
	}{{"tabs-cube", 200, 0}, {"tabs-cube-open", 200, 3}, {"tabs", 503, 0}} {
		w := httptest.NewRecorder()
		m.ServeHTTP(w, httptest.NewRequest("GET", "/api/vault/cube?vault="+c.mode, nil))
		var v struct {
			Owned bool              `json:"owned"`
			Cols  int               `json:"cols"`
			Slots []json.RawMessage `json:"slots"`
		}
		_ = json.Unmarshal(w.Body.Bytes(), &v)
		if w.Code != c.code || (c.code == 200 && (!v.Owned || v.Cols != 3 || len(v.Slots) != c.slots)) {
			t.Fatalf("%s: %d %s", c.mode, w.Code, w.Body)
		}
	}
	w := httptest.NewRecorder()
	m.ServeHTTP(w, httptest.NewRequest("GET", "/watch/vault-cube.js", nil))
	if w.Code != 200 {
		t.Fatalf("module: %d", w.Code)
	}
}
