package watch

import (
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"d2lod-bot/internal/lootrules"
	"d2lod-bot/internal/unlock"
)

func revealReq(h http.Handler, method, path, body string, hdr map[string]string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	for k, v := range hdr {
		r.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

// Card revealoverlay: with the shipped ladder the first drop with nowhere to go (or the first Andariel kill) opens the
// three vault rows, unlocks /api/lootfilter, writes the Chronicle lines and shows one pending overlay; the ack route
// marks it read, the state survives a reload of the hero's file, and nothing on the path reaches the bot.
func TestVaultRevealRoutes(t *testing.T) {
	lad, err := unlock.Shipped()
	if err != nil {
		t.Fatal(err)
	}
	lad.Regroup(true) // the grouped mode: one card "vault"; the default mode is TestVaultRevealSeparateAndMissRoute
	for _, trig := range []unlock.Event{{Type: unlock.EvSeen, Name: "vault_nowhere"}, {Type: unlock.EvBossKill, Name: "Andariel", Sub: "normal"}} {
		dir := t.TempDir()
		s, err := NewSim("paladin", 1)
		if err != nil {
			t.Fatal(err)
		}
		eng, err := unlock.Open(dir, "hero", lad, nil)
		if err != nil {
			t.Fatal(err)
		}
		f, err := NewFun(FunConfig{Hub: s.Hub, Unlock: eng})
		if err != nil {
			t.Fatal(err)
		}
		f.BindLootFilter(lootrules.OpenStore(filepath.Join(t.TempDir(), "lr.json"), []string{"Paladin"}))
		view := http.NewServeMux()
		f.mountView(view, s.Hub.ViewHandler())
		reached := 0 // every request the reveal routes did not answer falls through to the bot's own answer handler
		base := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { reached++; http.NotFound(w, r) })
		ans := f.wrapAnswer(base, AnswerOptions{Token: "tok", Origins: []string{"http://ok.test"}})
		auth := map[string]string{"Authorization": "Bearer tok"}

		get := func() string {
			w := artGet(view, "GET", RevealsRoute, nil)
			if w.Code != 200 {
				t.Fatalf("GET %s: %d", RevealsRoute, w.Code)
			}
			return w.Body.String()
		}
		if b := get(); !strings.Contains(b, `"pending":[]`) || !strings.Contains(b, `"seen":[]`) {
			t.Fatalf("before: %s", b)
		}
		if w := revealReq(ans, "POST", RevealsAckRoute, `{"id":"vault"}`, auth); w.Code != http.StatusConflict {
			t.Fatalf("ack before the reveal: %d %s", w.Code, w.Body)
		}
		f.Unlocks.Observe(trig)
		b := get()
		if !strings.Contains(b, `"pending":[{"id":"vault"`) || strings.Count(b, `"open":true`) != 3 {
			t.Fatalf("%s: pending: %s", trig.Type, b)
		}
		if w := artGet(view, "GET", "/api/lootfilter", nil); strings.Contains(w.Body.String(), `"locked":true`) {
			t.Fatalf("%s: the filter stayed locked: %s", trig.Type, w.Body)
		}
		story := 0
		for _, l := range s.Hub.Journal(0, "").Lines {
			if l.Kind == "story" && strings.HasPrefix(l.Text, "Unlocked: ") && !strings.Contains(l.Text, "Pacts") { // Andariel also opens the first Pacts
				story++
			}
		}
		if story != 3 {
			t.Fatalf("%s: %d Chronicle lines, want 3", trig.Type, story)
		}
		for _, c := range []struct {
			body string
			hdr  map[string]string
			code int
		}{
			{`{"id":"vault"}`, nil, http.StatusUnauthorized},
			{`{"id":"vault"}`, map[string]string{"Authorization": "Bearer tok", "Origin": "http://evil.test"}, http.StatusForbidden},
			{`{}`, auth, http.StatusBadRequest},
			{`{"id":"ghost"}`, auth, http.StatusNotFound},
		} {
			if w := revealReq(ans, "POST", RevealsAckRoute, c.body, c.hdr); w.Code != c.code {
				t.Errorf("ack %s: %d, want %d", c.body, w.Code, c.code)
			}
		}
		if w := revealReq(view, "POST", RevealsAckRoute, `{"id":"vault"}`, auth); w.Code == 200 {
			t.Fatal("the viewer must not take the ack route")
		}
		if w := revealReq(ans, "POST", RevealsAckRoute, `{"id":"vault"}`, auth); w.Code != 200 || !strings.Contains(w.Body.String(), `"marked":3`) {
			t.Fatalf("ack: %d %s", w.Code, w.Body)
		}
		if b := get(); !strings.Contains(b, `"pending":[]`) || !strings.Contains(b, `"seen":[{"id":"vault"`) {
			t.Fatalf("after ack: %s", b)
		}
		if reached != 0 {
			t.Fatalf("%d reveal requests reached the bot's answer handler", reached)
		}
		again, err := unlock.Open(dir, "hero", lad, nil)
		if err != nil {
			t.Fatal(err)
		}
		if ov := again.Overlays(); len(ov) != 1 || !ov[0].Acked {
			t.Fatalf("reload: %+v", ov)
		}
	}
}

// The default mode: three cards, one per ladder row, each acknowledged on its own; the miss payload of the opening
// event rides on every pending card (card revealanim), and an event without one sends no `miss` key.
func TestVaultRevealSeparateAndMissRoute(t *testing.T) {
	for _, withMiss := range []bool{true, false} {
		lad, err := unlock.Shipped()
		if err != nil {
			t.Fatal(err)
		}
		s, err := NewSim("paladin", 1)
		if err != nil {
			t.Fatal(err)
		}
		eng, err := unlock.Open(t.TempDir(), "hero", lad, nil)
		if err != nil {
			t.Fatal(err)
		}
		f, err := NewFun(FunConfig{Hub: s.Hub, Unlock: eng})
		if err != nil {
			t.Fatal(err)
		}
		view := http.NewServeMux()
		f.mountView(view, s.Hub.ViewHandler())
		ans := f.wrapAnswer(http.NotFoundHandler(), AnswerOptions{Token: "tok", Origins: []string{"http://ok.test"}})
		auth := map[string]string{"Authorization": "Bearer tok"}
		if withMiss {
			f.Unlocks.SeenMiss("vault_nowhere", unlock.Miss{Name: "Plate Mail", Quality: "rare", W: 2, H: 3, HasPos: true, X: 5, Y: 6})
		} else {
			f.Unlocks.Seen("vault_nowhere")
		}
		b := artGet(view, "GET", RevealsRoute, nil).Body.String()
		if strings.Count(b, `"anim":true`) != 3 || strings.Contains(b, `"id":"vault"`) {
			t.Fatalf("pending cards: %s", b)
		}
		if got := strings.Count(b, `"miss":{"v":1,"name":"Plate Mail","quality":"rare","w":2,"h":3,"hasPos":true`); (got == 3) != withMiss || (!withMiss && strings.Contains(b, `"miss"`)) {
			t.Fatalf("withMiss=%v: %s", withMiss, b)
		}
		if w := revealReq(ans, "POST", RevealsAckRoute, `{"id":"vaultshop"}`, auth); w.Code != 200 || !strings.Contains(w.Body.String(), `"marked":1`) {
			t.Fatalf("ack one card: %d %s", w.Code, w.Body)
		}
		b = artGet(view, "GET", RevealsRoute, nil).Body.String()
		if !strings.Contains(b, `"seen":[{"id":"vaultshop"`) || strings.Count(b, `"acked":false`) != 2 {
			t.Fatalf("after one ack: %s", b)
		}
	}
}

// The overlay script on a stub DOM (node): it draws the pending card with the stub text and the word-of-mouth sentence,
// posts only /api/reveals/ack (never a pause or any other route), never calls focus(), and the [?] control shows the
// acknowledged card again.
func TestRevealOverlayJS(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("no node")
	}
	js, err := webFS.ReadFile("web/panels/video/reveal.js")
	if err != nil {
		t.Fatal(err)
	}
	an, _ := webFS.ReadFile("web/panels/video/reveal-anim.js")
	if strings.Contains(string(an), "/api/") || strings.Contains(string(an), ".focus(") {
		t.Fatal("reveal-anim.js must not call the bot or take focus")
	}
	if strings.Contains(string(js), "/api/pause") || strings.Contains(string(js), ".focus(") {
		t.Fatal("reveal.js must not pause the bot or take focus")
	}
	dir := revealJSDir(t)
	if err := os.WriteFile(filepath.Join(dir, "run.mjs"), []byte(revealNodeTest), 0o600); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command(node, filepath.Join(dir, "run.mjs")).CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
}

const revealNodeTest = `
import { mountReveal, splitReveals } from './reveal.mjs';
class El {
  constructor(tag) { this.tag = tag; this.children = []; this.attrs = {}; this.dataset = {}; this.hidden = false; this.textContent = ''; this.on = {}; }
  append(...c) { for (const x of c) { this.children.push(x); x.parent = this; } }
  removeChild(c) { this.children = this.children.filter((x) => x !== c); }
  get firstChild() { return this.children[0] || null; }
  get lastChild() { return this.children[this.children.length - 1] || null; }
  setAttribute(k, v) { this.attrs[k] = v; }
  addEventListener(k, f) { this.on[k] = f; }
  click() { this.on.click(); }
  focus() { throw new Error('focus taken'); }
  text() { return this.textContent + this.children.map((c) => c.text()).join(' '); }
  all(pred, out = []) { if (pred(this)) out.push(this); for (const c of this.children) c.all(pred, out); return out; }
}
const fail = (m) => { console.error(m); process.exit(1); };
const ov = { id: 'vault', title: 'Vault upgrades', lead: 'No room. Your hero found something.', how: 'It unlocks the first time your vault has no room for a drop, or when you kill Andariel.',
  show: '/watch/vault?shop=1', acked: false, entries: [{ id: 'vaultshop', title: 'Vault shop', text: 'Buy more tabs.' }, { id: 'lootfilter', title: 'Main tab filter', text: 'Set a filter.' }] };
const resp = { schema: 'watch.reveals/1', pending: [ov], seen: [] };
const posts = [], timers = [], went = [];
const ctx = {
  el: (t, c, x) => { const e = new El(t); e.className = c; if (x) e.textContent = x; return e; },
  get: (p) => { if (p !== '/api/reveals') fail('GET ' + p); return Promise.resolve(resp); },
  post: (p, b) => { posts.push([p, b]); return Promise.resolve({ ok: true, id: b.id, marked: 2 }); },
  later: (fn, ms) => timers.push(ms),
  toast: () => {},
};
const frame = new El('div'), bar = new El('div');
const r = mountReveal(ctx, frame, (b) => bar.append(b), (u) => went.push(u));
await new Promise((res) => setTimeout(res, 0));
if (r.layer.hidden) fail('pending card not shown');
const t = r.layer.text();
for (const w of ['No room.', 'Vault shop', 'Main tab filter', 'when you kill Andariel', 'Show me', 'Later']) if (!t.includes(w)) fail('card misses ' + w + ': ' + t);
if (r.layer.attrs['aria-live'] !== 'polite') fail('not announced politely');
if (r.help.hidden) fail('[?] hidden while a card is shown');
const btn = (label) => r.layer.all((e) => e.tag === 'button' && e.textContent === label)[0];
btn('Later').click();
await new Promise((res) => setTimeout(res, 0));
if (posts.length !== 1 || posts[0][0] !== '/api/reveals/ack' || posts[0][1].id !== 'vault') fail('posts ' + JSON.stringify(posts));
if (!r.layer.hidden) fail('card still shown after Later');
if (r.help.hidden) fail('[?] gone after the ack: the explanation must stay findable');
r.help.click();
if (r.layer.hidden || !r.layer.text().includes('Set a filter.') || !btn('Close')) fail('[?] does not show the card again');
btn('Close').click();
if (!r.layer.hidden) fail('Close left the card');
if (posts.length !== 1) fail('the [?] view posted');
// Show me acknowledges and then opens the vault page
const r2 = mountReveal(ctx, new El('div'), (b) => bar.append(b), (u) => went.push(u));
await new Promise((res) => setTimeout(res, 0));
r2.layer.all((e) => e.tag === 'button' && e.textContent === 'Show me')[0].click();
await new Promise((res) => setTimeout(res, 0));
if (went[0] !== '/watch/vault?shop=1' || posts.length !== 2) fail('Show me: ' + JSON.stringify(went) + ' ' + posts.length);
for (const [p] of posts) if (p !== '/api/reveals/ack') fail('posted ' + p);
if (splitReveals(null).pending.length || splitReveals({ schema: 'x', pending: [ov] }).pending.length) fail('split accepts junk');
`

// revealJSDir writes the overlay module and its animation module as node modules into a temp dir (the page imports them
// as ./reveal-anim.js) and returns it.
func revealJSDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	for src, dst := range map[string]string{"reveal.js": "reveal.mjs", "reveal-anim.js": "reveal-anim.mjs"} {
		b, err := webFS.ReadFile("web/panels/video/" + src)
		if err != nil {
			t.Fatal(err)
		}
		b = []byte(strings.Replace(string(b), "'./reveal-anim.js'", "'./reveal-anim.mjs'", 1))
		if err := os.WriteFile(filepath.Join(dir, dst), b, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// The animation under node with a fake clock (card revealanim): each stage, reduced motion, skip with Esc, Later, Show me,
// the hidden tab, several pending cards in turn, ack once, replay saving nothing, the grouped card and the older payload.
func TestRevealAnimationJS(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("no node")
	}
	dir := revealJSDir(t)
	b, err := os.ReadFile("testdata/reveal_anim.mjs")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "run.mjs"), b, 0o600); err != nil {
		t.Fatal(err)
	}
	out, err := exec.Command(node, filepath.Join(dir, "run.mjs")).CombinedOutput()
	if err != nil {
		t.Fatalf("node: %v\n%s", err, out)
	}
}

// The animation layer's stylesheet is served next to the other page stylesheets and the module asks for it by that path.
func TestRevealFxStylesheetServed(t *testing.T) {
	r := newRig(t, "sorceress")
	w := httptest.NewRecorder()
	r.sim.Hub.ViewHandler().ServeHTTP(w, httptest.NewRequest("GET", "/watch/reveal-fx.css", nil))
	if w.Code != 200 || !strings.HasPrefix(w.Header().Get("Content-Type"), "text/css") || !strings.Contains(w.Body.String(), ".reveal-fx") {
		t.Fatalf("GET /watch/reveal-fx.css: %d %q", w.Code, w.Header().Get("Content-Type"))
	}
	an, _ := webFS.ReadFile("web/panels/video/reveal-anim.js")
	if !strings.Contains(string(an), "'/watch/reveal-fx.css'") {
		t.Fatal("reveal-anim.js does not load its stylesheet")
	}
}

// Card revealonce: POST /api/reveals/ack {kind:"seen"} marks the intro played without acknowledging; typed errors, the
// same gate, idempotent, and a body without kind (an older page) still acknowledges.
func TestRevealIntroSeenRoute(t *testing.T) {
	lad, err := unlock.Shipped()
	if err != nil {
		t.Fatal(err)
	}
	s, err := NewSim("paladin", 1)
	if err != nil {
		t.Fatal(err)
	}
	eng, err := unlock.Open(t.TempDir(), "hero", lad, nil)
	if err != nil {
		t.Fatal(err)
	}
	f, err := NewFun(FunConfig{Hub: s.Hub, Unlock: eng})
	if err != nil {
		t.Fatal(err)
	}
	view := http.NewServeMux()
	f.mountView(view, s.Hub.ViewHandler())
	ans := f.wrapAnswer(http.NotFoundHandler(), AnswerOptions{Token: "tok", Origins: []string{"http://ok.test"}})
	auth := map[string]string{"Authorization": "Bearer tok"}
	post := func(body string, hdr map[string]string) *httptest.ResponseRecorder {
		return revealReq(ans, "POST", RevealsAckRoute, body, hdr)
	}
	if w := post(`{"id":"vaultshop","kind":"seen"}`, auth); w.Code != http.StatusConflict {
		t.Fatalf("seen before the reveal: %d %s", w.Code, w.Body)
	}
	f.Unlocks.Seen("vault_nowhere")
	for _, c := range []struct {
		body string
		hdr  map[string]string
		code int
	}{
		{`{"id":"vaultshop","kind":"seen"}`, nil, http.StatusUnauthorized},
		{`{"id":"ghost","kind":"seen"}`, auth, http.StatusNotFound},
		{`{"id":"vaultshop","kind":"bogus"}`, auth, http.StatusBadRequest},
	} {
		if w := post(c.body, c.hdr); w.Code != c.code {
			t.Errorf("%s: %d, want %d", c.body, w.Code, c.code)
		}
	}
	for i, want := range []string{`"marked":1`, `"marked":0`} { // idempotent
		if w := post(`{"id":"vaultshop","kind":"seen"}`, auth); w.Code != 200 || !strings.Contains(w.Body.String(), want) || !strings.Contains(w.Body.String(), `"kind":"seen"`) {
			t.Fatalf("seen #%d: %d %s", i, w.Code, w.Body)
		}
	}
	b := artGet(view, "GET", RevealsRoute, nil).Body.String()
	if strings.Count(b, `"acked":false`) != 3 || strings.Count(b, `"intro_seen":true`) != 1 || !strings.Contains(b, `"pending":[{"id":"vaultshop"`) {
		t.Fatalf("seen must not acknowledge, and marks only that row: %s", b)
	}
	if w := post(`{"id":"vaultshop"}`, auth); w.Code != 200 || !strings.Contains(w.Body.String(), `"kind":"ack"`) {
		t.Fatalf("plain ack: %d %s", w.Code, w.Body)
	}
	if b := artGet(view, "GET", RevealsRoute, nil).Body.String(); strings.Count(b, `"acked":false`) != 2 {
		t.Fatalf("after the ack: %s", b)
	}
}
