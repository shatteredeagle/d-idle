package watch

import (
	"net/http"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"d2lod-bot/internal/appetite"
	"d2lod-bot/internal/lootrules"
	"d2lod-bot/internal/unlock"
)

// Card tabwire: Fun mounts /api/lootfilter (viewer GET, answer PUT) and /api/appetite once bound; the filter stays locked
// until the ladder opens its row, and a ladder without the row keeps it locked.
func TestFunMountsLootFilterAndAppetite(t *testing.T) {
	lad, err := unlock.Parse([]byte(`{"schema":"unlock.ladder/1","entries":[{"id":"lootfilter","group":"ui",` +
		`"trigger":{"kind":"seen","args":{"what":"vault_nowhere"}},"reveal":{"title":"Loot filter","text":"T","teaser":"???"}}]}`))
	if err != nil {
		t.Fatal(err)
	}
	for _, withRow := range []bool{false, true} {
		s, err := NewSim("sorceress", 1)
		if err != nil {
			t.Fatal(err)
		}
		cfg := FunConfig{Hub: s.Hub}
		if withRow {
			eng, err := unlock.Open(t.TempDir(), "sorceress", lad, nil)
			if err != nil {
				t.Fatal(err)
			}
			cfg.Unlock = eng
		}
		f, err := NewFun(cfg)
		if err != nil {
			t.Fatal(err)
		}
		mount := func() *http.ServeMux {
			m := http.NewServeMux()
			f.mountView(m, s.Hub.ViewHandler())
			return m
		}
		if w := artGet(mount(), "GET", "/api/lootfilter", nil); w.Code != 404 {
			t.Errorf("unbound filter: %d", w.Code)
		}
		if w := artGet(mount(), "GET", AppetiteRoute, nil); w.Code != 404 {
			t.Errorf("unbound appetite: %d", w.Code)
		}
		f.BindLootFilter(lootrules.OpenStore(filepath.Join(t.TempDir(), "lr.json"), []string{"Sorceress"}))
		band, err := appetite.New(appetite.Default())
		if err != nil {
			t.Fatal(err)
		}
		band.Update(time.Unix(100, 0), 0, appetite.Costs{})
		f.BindAppetite(band)
		m := mount()
		if w := artGet(m, "GET", "/api/lootfilter", nil); w.Code != 200 || !strings.Contains(w.Body.String(), `"locked":true`) {
			t.Errorf("row %v: locked by default: %d %s", withRow, w.Code, w.Body)
		}
		if w := artGet(m, "GET", AppetiteRoute, nil); w.Code != 200 || !strings.Contains(w.Body.String(), "hungry") {
			t.Errorf("appetite: %d %s", w.Code, w.Body)
		}
		opts := AnswerOptions{Token: "tok", Origins: []string{"http://ok.test"}}
		ans := f.wrapAnswer(http.NotFoundHandler(), opts)
		put := `{"seq":1,"filter":{"v":1,"on":true}}`
		if w := lfReq(ans, "PUT", put, map[string]string{"Authorization": "Bearer tok"}); w.Code != 403 {
			t.Errorf("row %v: the answer listener has the PUT and refuses it while locked: %d %s", withRow, w.Code, w.Body)
		}
		if !withRow {
			continue
		}
		f.Unlocks.Seen("vault_nowhere")
		if w := artGet(mount(), "GET", "/api/lootfilter", nil); w.Code != 200 || strings.Contains(w.Body.String(), `"locked":true`) {
			t.Errorf("revealed: %d %s", w.Code, w.Body)
		}
		if w := lfReq(ans, "PUT", put, map[string]string{"Authorization": "Bearer tok"}); w.Code != 200 {
			t.Errorf("revealed PUT: %d %s", w.Code, w.Body)
		}
	}
}
