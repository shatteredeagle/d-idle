package main

import (
	"context"
	"fmt"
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

// A call with `until` is repeated until the field has the value, and the reply kept is the one that satisfied it
// (card vaultnowhere: a reveal is read when it happened, not at a clock time that a fast host never reaches).
func TestRunAPICallsUntil(t *testing.T) {
	old := apiPollEvery
	apiPollEvery = 5 * time.Millisecond
	defer func() { apiPollEvery = old }()
	var mu sync.Mutex
	n := 0
	view := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		n++
		open := n >= 4
		mu.Unlock()
		fmt.Fprintf(w, `{"locked":%v}`, !open)
	}))
	defer view.Close()
	calls := []scenario.APICall{
		{Path: "/api/vault/shop", Method: "GET", Listener: "view", Until: "locked", UntilEquals: false, WithinS: 5},
		{Path: "/api/vault/shop", Method: "GET", Listener: "view", Until: "nope", UntilEquals: true, WithinS: 1},
	}
	var log strings.Builder
	reps := runAPICalls(context.Background(), view.URL, view.URL, "tok", calls, nil, &log)
	if len(reps) != 2 || reps[0].Status != 200 || !strings.Contains(string(reps[0].Body), `"locked":false`) {
		t.Fatalf("replies %+v", reps)
	}
	mu.Lock()
	defer mu.Unlock()
	if n < 4 {
		t.Fatalf("asked %d times, want the repeats until open", n)
	}
	if (scenario.APICall{Until: "a", UntilEquals: float64(2)}).Satisfied([]byte(`{"a":1}`)) || !(scenario.APICall{}).Satisfied(nil) {
		t.Fatal("Satisfied")
	}
}
