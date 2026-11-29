package main

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"d2lod-bot/internal/scenario"
)

// A GET with listener "view" goes to the viewer listener, a POST to the answer listener, and {{vault.ver}} is the
// `tabs.version` of GET /api/vault read when the call is made (a number in the body).
func TestAPICallsListenerAndVaultVersion(t *testing.T) {
	var mu sync.Mutex
	var got []string
	rec := func(who string) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			b, _ := io.ReadAll(r.Body)
			mu.Lock()
			got = append(got, who+" "+r.Method+" "+r.URL.Path+" "+strings.TrimSpace(string(b)))
			mu.Unlock()
			if r.URL.Path == "/api/vault" {
				io.WriteString(w, `{"tabs":{"version":42}}`)
				return
			}
			io.WriteString(w, `{"ok":true}`)
		})
	}
	ans, view := httptest.NewServer(rec("answer")), httptest.NewServer(rec("view"))
	defer ans.Close()
	defer view.Close()
	calls := []scenario.APICall{
		{Path: "/api/vault/shop", Method: "GET", Listener: "view"},
		{Path: "/api/vault/move", Body: map[string]any{"ver": "{{vault.ver}}", "moves": []any{}}},
	}
	var log strings.Builder
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	reps := runAPICalls(ctx, ans.URL, view.URL, "tok", calls, nil, &log)
	mu.Lock()
	defer mu.Unlock()
	want := []string{`view GET /api/vault/shop null`, `view GET /api/vault `, `answer POST /api/vault/move {"moves":[],"ver":42}`}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("sent\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	if len(reps) != 2 || reps[0].Status != 200 || reps[1].Status != 200 {
		t.Fatalf("replies %+v", reps)
	}
}
