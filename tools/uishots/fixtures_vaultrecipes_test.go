package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// The recipe book fixture serves both states through the real API: locked has no Can make now flag, open has it, and a
// hidden recipe never carries its ingredients.
func TestVaultRecipesFixture(t *testing.T) {
	m := http.NewServeMux()
	mountVaultRecipes(m)
	get := func(q string) string {
		rec := httptest.NewRecorder()
		m.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/vault/recipes"+q, nil))
		if rec.Code != 200 {
			t.Fatalf("%s: %d %s", q, rec.Code, rec.Body)
		}
		return rec.Body.String()
	}
	locked, open := get("?recipes=locked"), get("?recipes=open")
	if !strings.Contains(locked, `"open":false`) || strings.Contains(locked, "can_make") {
		t.Errorf("locked: %s", locked)
	}
	if !strings.Contains(open, `"open":true`) || !strings.Contains(open, "You hold everything it needs") || strings.Contains(open, "3 small beta") {
		t.Errorf("open: %s", open)
	}
	rec := httptest.NewRecorder()
	m.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/watch/vault-recipes-preview", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "vault-recipes.js") {
		t.Errorf("preview page: %d", rec.Code)
	}
}
