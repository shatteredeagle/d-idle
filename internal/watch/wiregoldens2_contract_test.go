package watch

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"d2lod-bot/internal/selfupdate"
	"d2lod-bot/internal/support"
	"d2lod-bot/internal/vaultcube"
)

// Shape goldens, batch 2 (card wiregoldens2): the vault shop, cube and recipes routes, the support routes and the update
// POST replies, none of which had a shape test. Not covered: GET /api/inventory (its view is built by the desk in cmd/d2bot;
// the watch tests only serve a fake) and the /api/inventory and /api/vault POSTs whose replies are the bot's own types.

func wg2Get(t *testing.T, h http.Handler, path string) []byte {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	if rec.Code != 200 {
		t.Fatalf("GET %s: %d %s", path, rec.Code, rec.Body)
	}
	return rec.Body.Bytes()
}

func wg2Post(t *testing.T, h http.Handler, path, body string) []byte {
	t.Helper()
	rec := invPost(h, path, body, map[string]string{"Authorization": "Bearer tok"})
	if rec.Code != 200 {
		t.Fatalf("POST %s: %d %s", path, rec.Code, rec.Body)
	}
	return rec.Body.Bytes()
}

// GET /api/vault/shop locked and open; POST buy of a tab.
func TestContractShapeVaultShop(t *testing.T) {
	open := false
	api, _, _ := shopFixture(t, 4000, &open)
	locked := wg2Get(t, api.Handler(), VaultShopRoute)
	open = true
	opened := wg2Get(t, api.Handler(), VaultShopRoute)
	checkShapeUnion(t, "app-vault-shop", locked, opened)
	checkShape(t, "app-vault-shop-buy", wg2Post(t, api.PostHandler(AnswerOptions{}), VaultShopRoute, `{"buy":"tab","key":"a1"}`))
}

// wg2Cube is the fake desk with the order's raws filled, as the real desk's are, so no null path enters the golden.
type wg2Cube struct{ *cubeFakeDesk }

func (c wg2Cube) Combine(ctx context.Context, r vaultcube.Request) (*vaultcube.Order, error) {
	o, err := c.cubeFakeDesk.Combine(ctx, r)
	o.Raws = []string{"raw"}
	return o, err
}

// GET /api/vault/cube: not owned and owned with a last order; POST combine.
func TestContractShapeVaultCube(t *testing.T) {
	api := NewVaultCubeAPI()
	api.Bind(&cubeFakeDesk{view: vaultcube.View{Code: "nocube", Why: "no cube", MaxInputs: 12, Cols: 3, Rows: 4, Slots: []vaultcube.SlotView{}}})
	none := wg2Get(t, api.Handler(), VaultCubeRoute)
	api.Bind(wg2Cube{&cubeFakeDesk{view: vaultcube.View{Owned: true, MaxInputs: 12, Cols: 3, Rows: 4, CVer: 2,
		Order: &vaultcube.Order{Key: "k", ID: "vc-k", Inputs: []string{"v-a"}, Raws: []string{"raw"}, State: vaultcube.Done},
		Slots: []vaultcube.SlotView{{Code: "r01", Name: "El Rune", Quality: 2}}}}})
	checkShapeUnion(t, "app-vault-cube", none, wg2Get(t, api.Handler(), VaultCubeRoute))
	checkShape(t, "app-vault-cube-combine", wg2Post(t, api.PostHandler(AnswerOptions{}), VaultCubeRoute, `{"ids":["v-a"],"key":"k"}`))
}

// GET /api/vault/recipes: nothing discovered and one discovered recipe.
func TestContractShapeVaultRecipes(t *testing.T) {
	var bodies [][]byte
	for _, discover := range []bool{false, true} {
		s, b := recipeService(t, "Sorc", true)
		if discover {
			s.Discovered("Sorc", b.Recipes[0].ID)
		}
		a := NewVaultRecipesAPI()
		a.Bind(s)
		bodies = append(bodies, wg2Get(t, a.Handler(), VaultRecipesRoute))
	}
	checkShapeUnion(t, "app-vault-recipes", bodies...)
}

// GET /api/support (status), POST /api/support/bundle (the preview), GET /api/support/file and POST /api/support/send.
func TestContractShapeSupport(t *testing.T) {
	api, _, o, done := supportRig(t, []support.Input{{Name: "log.txt", Data: []byte("started\nok\n")}},
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write([]byte(`{"code":"ABCD2345"}`)) }))
	defer done()
	checkShape(t, "app-support", wg2Get(t, api.Handler(), SupportRoute))
	prev := wg2Post(t, api.BundleHandler(o), SupportBundleRoute, `{}`)
	checkShape(t, "app-support-bundle", prev)
	var p struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(prev, &p); err != nil || p.ID == "" {
		t.Fatalf("no bundle id: %v %s", err, prev)
	}
	checkShape(t, "app-support-file", wg2Get(t, api.Handler(), SupportFileRoute+"?id="+p.ID+"&name=log.txt&page=0"))
	checkShape(t, "app-support-send", wg2Post(t, api.SendHandler(o), SupportSendRoute, `{"id":"`+p.ID+`"}`))
}

// POST /api/update/check and /api/update/setting: the {ok, ...} replies.
func TestContractShapeUpdatePost(t *testing.T) {
	u := &settingsUpdater{fakeUpdater: fakeUpdater{status: selfupdate.Status{State: "ready"}}, avail: true}
	_, ans := serveUpdate(t, "tok", u)
	for _, c := range []struct{ name, path, body string }{
		{"app-update-check", "/api/update/check", `{}`},
		{"app-update-setting", "/api/update/setting", `{"check_on_start":false}`},
	} {
		code, body := req(t, "POST", ans+c.path, "tok", c.body, nil)
		if code != 200 {
			t.Fatalf("%s: %d %s", c.path, code, body)
		}
		checkShape(t, c.name, []byte(body))
	}
}
