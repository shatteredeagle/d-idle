package watch

import (
	"encoding/json"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func TestCharactersRulesGolden(t *testing.T) {
	api := NewCharactersAPI() // no desk bound: the rules are static
	w := httptest.NewRecorder()
	api.RulesHandler().ServeHTTP(w, httptest.NewRequest("GET", CharactersRulesRoute, nil))
	if w.Code != 200 {
		t.Fatalf("GET %d %s", w.Code, w.Body)
	}
	charGolden(t, "rules", w.Body.String())
}

// The page, its script, styles and texts are served by the view handler, and the texts name every refusal code the
// backend can send (a code without a text would show the server's raw sentence).
func TestCharactersPageServedAndTexts(t *testing.T) {
	h := (&Hub{}).ViewHandler()
	for path, ctype := range map[string]string{
		"/watch/characters": "text/html", "/watch/characters.js": "text/javascript", "/watch/characters.css": "text/css", "/watch/characters.json": "application/json",
	} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != 200 || !strings.HasPrefix(w.Header().Get("Content-Type"), ctype) || w.Body.Len() == 0 {
			t.Errorf("%s: %d %q", path, w.Code, w.Header().Get("Content-Type"))
		}
	}
	var tx struct {
		Refusals map[string]string `json:"refusals"`
	}
	b, err := webFS.ReadFile("web/characters.json")
	if err != nil || json.Unmarshal(b, &tx) != nil {
		t.Fatal("characters.json unreadable")
	}
	re := regexp.MustCompile(`no\((?:http\.Status\w+|\d+), "([a-z_]+)"`)
	files, _ := filepath.Glob("../charsel/*.go")
	n := 0
	for _, f := range files {
		src, _ := os.ReadFile(f)
		for _, m := range re.FindAllStringSubmatch(string(src), -1) {
			n++
			if tx.Refusals[m[1]] == "" {
				t.Errorf("no text for the refusal code %q", m[1])
			}
		}
	}
	if n < 15 {
		t.Errorf("found only %d codes: the scan is wrong", n)
	}
	for file, want := range map[string]string{"web/nav.json": "characters-open", "web/panels/orders/panel.js": "/watch/characters"} { // the two entry points
		src, err := webFS.ReadFile(file)
		if err != nil || !strings.Contains(string(src), want) {
			t.Errorf("%s lacks the Characters entry %q", file, want)
		}
	}
	for _, c := range []string{"off", "origin", "token", "body"} { // the route gates
		if tx.Refusals[c] == "" {
			t.Errorf("no text for %q", c)
		}
	}
}

// characters.js in a stub DOM (node, skipped without it): the list, the confirm sheets, the typed name, the create rules,
// the read-back after a press, refusals that are never drawn as success, and the error states.
func TestCharactersUIJS(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("no node")
	}
	dir := t.TempDir()
	for _, n := range []string{"characters.js", "characters.json"} {
		b, err := webFS.ReadFile("web/" + n)
		if err != nil {
			t.Fatal(err)
		}
		name := n
		if n == "characters.js" {
			name = "characters.mjs"
		}
		os.WriteFile(filepath.Join(dir, name), b, 0o600)
	}
	rules, _ := os.ReadFile("testdata/characters/rules.json")
	os.WriteFile(filepath.Join(dir, "rules.json"), rules, 0o600)
	list, _ := os.ReadFile("testdata/characters/list-two-classes.json")
	os.WriteFile(filepath.Join(dir, "list.json"), list, 0o600)
	h := filepath.Join(dir, "h.mjs")
	os.WriteFile(h, []byte(charactersHarness), 0o600)
	b, err := exec.Command(node, h).CombinedOutput()
	if err != nil {
		t.Fatalf("node: %v\n%s", err, b)
	}
	var out map[string]any
	if err := json.Unmarshal(b[strings.Index(string(b), "{"):], &out); err != nil {
		t.Fatalf("%v\n%s", err, b)
	}
	if fails, _ := out["fails"].([]any); len(fails) > 0 {
		t.Fatalf("checks failed: %v", fails)
	}
}

const charactersHarness = `
import { readFileSync } from 'fs';
const here = (f) => new URL(f, import.meta.url);
import { mountCharacters, checkName, when, strip, fmt, refusalText } from './characters.mjs';
const T = JSON.parse(readFileSync(here('./characters.json'), 'utf8')), RULES = JSON.parse(readFileSync(here('./rules.json'), 'utf8')), LIST = JSON.parse(readFileSync(here('./list.json'), 'utf8'));
const fails = [];
const ok = (c, m) => { if (!c) fails.push(m); };
const mk = (tag) => { const n = { tag, children: [], hidden: false, className: '', textContent: '', dataset: {}, attrs: {}, listeners: {}, disabled: false, value: '', checked: false, id: '',
  classList: { add(c) { n.className += ' ' + c; } },
  append(...c) { n.children.push(...c); }, appendChild(c) { n.children.push(c); return c; }, replaceChildren(...c) { n.children = c; }, setAttribute(k, v) { n.attrs[k] = v; },
  addEventListener(e, f) { (n.listeners[e] = n.listeners[e] || []).push(f); }, focus() { doc.activeElement = n; }, contains() { return false; }, click() { return fire(n, 'click'); } };
  return n; };
const doc = { activeElement: null, body: mk('body'), createElement: mk, addEventListener() {}, listeners: {} };
const fire = async (n, e, arg) => { for (const f of n.listeners[e] || []) await f(arg || { key: '', preventDefault() {}, target: n }); await tick(); };
const tick = () => new Promise((r) => setTimeout(r, 5));
const all = (e, o = []) => { o.push(e); (e.children || []).forEach((c) => all(c, o)); return o; };
const find = (k) => all(doc.body).find((n) => n.dataset && n.dataset.key === k);
const texts = () => all(doc.body).filter((n) => !n.hidden).map((n) => n.textContent).filter(Boolean);
const has = (s) => texts().some((t) => t.includes(s));

// pure parts
ok(checkName('', RULES, [], T).level === 'hint', 'empty name is a hint');
ok(checkName('A', RULES, [], T).text.startsWith('Too short'), 'short');
ok(checkName('Abcdefghijklmnop', RULES, [], T).text.startsWith('Too long'), 'long');
ok(checkName('Ab1', RULES, [], T).text === T.nameChars, 'chars');
ok(checkName('-Ab', RULES, [], T).text === T.nameSep && checkName('A-b-c', RULES, [], T).text === T.nameSep, 'separators');
ok(checkName('A-b', RULES, [], T).ok, 'one separator is fine');
ok(checkName('zapp', RULES, LIST.characters, T).text.includes('already exists'), 'duplicate ignores case');
ok(when('2026-11-15T09:00:00Z', Date.parse('2026-11-15T12:00:00Z')) === '3 h ago' && when('', 0) === '', 'when');
ok(strip(null, { to: 'Zapp', at: 0 }, 1000, T).text.startsWith('Starting Zapp'), 'strip waits for the bot');
ok(strip(null, { to: 'Zapp', at: 0 }, 5 * 60 * 1000, T).failed, 'strip gives up');
ok(refusalText({ code: 'exists', error: 'raw' }, T) === T.refusals.exists && refusalText({ code: 'zzz', error: 'raw' }, T) === 'raw' && refusalText(null, T) === T.noAnswer, 'refusal text');

// the page against a fake bot
let view = JSON.parse(JSON.stringify(LIST)), posts = [], reply = null, getFail = null, rules = RULES, clock = Date.parse('2026-11-15T12:00:00Z');
const mkSee = (a, b, c) => [{ clvl: 12, text: a }, { clvl: 18, text: b }, { clvl: 30, text: c }];
const PLANS = {
  paladin: { schema: 'watch.setup.plans/1', class: 'paladin', default: 'paladin-normal30-v2', plans: [
    { id: 'paladin-normal30-v2', name: 'Paladin Hammerdin', shortName: 'Hammerdin', class: 'paladin', group: 'vetted', default: true, identity: 'The magic-hammer Paladin.', playStyle: 'Fights up close with hammers that circle the hero.', proof: '',
      facts: { shortName: 'Hammerdin', sentence: 'The magic-hammer Paladin.', playsLike: 'Fights up close with hammers that circle the hero.', youWillSee: mkSee('Around level 12 the hero is hitting hard with a blow.', 'By level 18 the hero strikes in quick flurries.', 'By level 30 the hero swings hammers that spiral around it.'), fromLevel: 1, toLevel: 30, continuesTo: 90, respecs: [19], proof: { state: 'untested', text: '' } } },
    { id: 'paladin_zeal', name: 'Paladin Zealot', shortName: 'Zealot', class: 'paladin', group: 'vetted', default: false, identity: 'Fights up close.', playStyle: 'Fights in melee and keeps swinging.', proof: 'Measured on played heroes.',
      facts: { shortName: 'Zealot', sentence: 'Melee Paladin that holds Zeal.', playsLike: 'Fights in melee and keeps swinging.', youWillSee: mkSee('Around level 12 the hero swings fast.', 'By level 18 the hero swings faster.', 'By level 30 the hero hits in flurries.'), fromLevel: 1, toLevel: 30, respecs: [], proof: { state: 'measured', text: 'Killed the act boss on a played hero.' } } }],
    community: [
    { id: 'sololeveling_paladin_start', buildId: 'sololeveling_paladin', name: 'Opening order, Holy Fire and Zeal', description: 'Tested once: 8 of 8 boss kills at level 18.', group: 'community', facts: null },
    { id: 'sololeveling_paladin_smiter', buildId: 'sololeveling_paladin', name: 'Smite order from level 2', description: 'Smite first, Holy Bolt next.', group: 'community', facts: null }] },
  sorceress: { schema: 'watch.setup.plans/1', class: 'sorceress', default: 'sorceress_normal30', plans: [
    { id: 'sorceress_normal30', name: 'Sorceress Blizzard', shortName: 'Blizzard', class: 'sorceress', group: 'vetted', default: true, identity: 'Teleporting cold caster.', playStyle: 'Fights from range and teleports between packs.', proof: '',
      facts: { shortName: 'Blizzard', sentence: 'Teleporting cold caster.', playsLike: 'Fights from range and teleports between packs.', youWillSee: mkSee('a', 'b', 'c'), fromLevel: 1, toLevel: 30, respecs: [], proof: { state: 'untested', text: '' } } }], community: [] } };
let gc = { schema: 'watch.setup.gamecheck/1', installed: true, ready: true, found: true, version: '1.14d', verdict: 'ok', summary: 'The game files are in place.', fix: '', problems: [] };
const gets = [];
let updOn = false;
const get = async (p) => { gets.push(p); if (p === '/api/characters/rules') return rules; if (p === '/api/setup/gamecheck') return gc; if (p === '/api/update/settings') return { available: true, check_on_start: updOn }; if (p.startsWith('/api/plans?class=')) return PLANS[p.split('=')[1]] || { code: 'bad_class', error: 'no class' }; return getFail || view; };
const post = async (p, b) => { posts.push(p + ' ' + JSON.stringify(b)); return typeof reply === 'function' ? reply(p, b) : reply; };
const later = (f) => { later.q.push(f); }; later.q = [];
const page = mountCharacters({ doc, get, post, later, texts: T, now: () => clock });
await page.start(); await tick();

ok(all(doc.body).filter((n) => n.className === 'cs-card' || n.className.startsWith('cs-card')).length === 3, 'two heroes and the new tile');
ok(!!find('badge-active') && !find('switch-Holy') && !find('switch-Zapp').disabled, 'active badge, no switch on the active hero');
ok(has('Level 24 Paladin') && has('Playing now: Holy') && has('Nothing deleted'), 'card text');

// switch: the sheet words, then the press, then the strip from the read-back
await find('switch-Zapp').click();
const sheet = all(doc.body).find((n) => n.id === 'cs-sheet');
ok(!sheet.hidden && has('Leave the game now and start Zapp? The current hero is saved.') && doc.activeElement === find('sheet-go'), 'switch sheet words and focus');
reply = { ok: false, code: 'no_supervisor', error: 'raw' };
await find('sheet-go').click();
ok(!sheet.hidden && has(T.refusals.no_supervisor) && !has('Switching to Zapp'), 'a refusal stays in the sheet and is not a success');
reply = { schema: 'watch.characters.result/1', action: 'switch', name: 'Zapp' };
view = Object.assign(JSON.parse(JSON.stringify(LIST)), { switch: { from: 'Holy', to: 'Zapp', since: 'x' } });
await find('sheet-go').click();
ok(sheet.hidden && !find('strip').hidden && find('strip').textContent.startsWith('Switching to Zapp'), 'strip while switching');
ok(find('switch-Zapp').disabled && find('delete-Zapp').disabled, 'no second press while switching');
ok(later.q.length > 0, 'the strip polls');
view = Object.assign(JSON.parse(JSON.stringify(LIST)), { active: 'Zapp' }); view.characters[0].active = false; view.characters[1].active = true;
while (later.q.length) later.q.shift()(); await tick(); await tick();
ok(find('strip').hidden && has('Now playing Zapp.'), 'strip gone, done note from the read-back');
getFail = null; view = JSON.parse(JSON.stringify(LIST)); await page.refresh();

// a hero the game has not saved yet (card uichars): "Creating" while the switch runs and after it, until the first save lists it
{
  const base = JSON.parse(JSON.stringify(LIST));
  view = Object.assign(JSON.parse(JSON.stringify(base)), { switch: { from: 'Holy', to: 'Newbie', creating: true, since: 'x' } });
  await page.refresh();
  ok(!!find('char-pending-Newbie') && has('Creating Newbie... it appears in this list after the game saves.'), 'a row for the hero being created, with the plain line');
  ok(!find('char-pending-Newbie').children.some((n) => n.className === 'cs-acts'), 'the pending row has no Delete or Switch (nothing to act on yet)');
  view = Object.assign(JSON.parse(JSON.stringify(base)), { active: 'Newbie' });
  view.characters[0].active = false;
  await page.refresh();
  ok(!!find('char-pending-Newbie') && has('not saved yet'), 'after the switch the playing hero is still shown until its first save');
  view = JSON.parse(JSON.stringify(base)); view.characters.push({ name: 'Newbie', class: 'paladin', className: 'Paladin', level: 1, hardcore: false, expansion: true, lastPlayed: '2025-11-15T09:46:40Z', active: false, archived: [] });
  await page.refresh();
  ok(!find('char-pending-Newbie') && !!find('switch-Newbie'), 'once the save lists it the pending row is gone');
  // an orphan: a parked folder with no .d2s
  view = Object.assign(JSON.parse(JSON.stringify(base)), { unsaved: ['Ghost', 'Zapp'] });
  await page.refresh();
  ok(!!find('char-unsaved-Ghost') && has('The game has not saved this hero yet.') && !find('char-unsaved-Zapp'), 'an orphan folder is shown as not saved yet; a saved name is not');
  ok(!find('delete-Ghost'), 'an orphan has nothing to delete');
  // the empty state is not drawn over a waiting hero
  view = { schema: 'watch.characters/1', active: 'Newbie', caps: LIST.caps, characters: [], deleted: [] };
  await page.refresh();
  ok(!!find('char-pending-Newbie') && !has(T.emptyTitle), 'no empty-state panel while a hero waits for its first save');
  view = JSON.parse(JSON.stringify(LIST)); await page.refresh();
}

// delete: the active hero is refused with the reason, no API call
posts = [];
await find('delete-Holy').click();
ok(has('The hero in the game is never deleted') && !find('sheet-go') && posts.length === 0, 'active hero: reason, no go');
await find('sheet-cancel').click();
ok(sheet.hidden && doc.activeElement === find('delete-Holy'), 'focus returns to the opener');
// delete: the typed name
await find('delete-Zapp').click();
const typed = all(doc.body).find((n) => n.id === 'cs-typed');
ok(has('characters-archive/Zapp/') && find('sheet-go').disabled && doc.activeElement === typed, 'type-the-name sheet starts off');
typed.value = 'zapp'; await fire(typed, 'input'); ok(find('sheet-go').disabled, 'wrong case keeps it off');
typed.value = 'Zapp'; await fire(typed, 'input'); ok(!find('sheet-go').disabled, 'exact name turns it on');
reply = { ok: false, code: 'confirm_mismatch', error: 'raw' };
await find('sheet-go').click();
ok(!sheet.hidden && has(T.refusals.confirm_mismatch) && !has('is deleted'), 'refused delete is no success');
reply = { schema: 'watch.characters.result/1', action: 'delete', name: 'Zapp', archive: 'Zapp@20261115T120000Z' };
view = JSON.parse(JSON.stringify(LIST)); view.characters.pop(); view.deleted = [{ id: 'Zapp@20261115T120000Z', name: 'Zapp', class: 'sorceress', level: 9, archivedAt: '2026-11-15T12:00:00Z' }];
await find('sheet-go').click();
ok(sheet.hidden && has('Zapp is deleted. Archived as Zapp@20261115T120000Z') && !!find('deleted-Zapp@20261115T120000Z') && has('Level 9 Sorceress, deleted just now'), 'deleted and listed under Deleted');
ok(posts[posts.length - 1] === '/api/characters/delete {"name":"Zapp","confirm":"Zapp"}', 'delete body');
// the bot says done but the list disagrees
view.characters.push(LIST.characters[1]); await page.refresh();
reply = { schema: 'watch.characters.result/1', action: 'delete', name: 'Zapp' };
await find('delete-Zapp').click(); const t2 = all(doc.body).find((n) => n.id === 'cs-typed'); t2.value = 'Zapp'; await fire(t2, 'input'); await find('sheet-go').click();
ok(has('is still listed'), 'read-back catches a delete that did not happen');
// restore
posts = [];
view = JSON.parse(JSON.stringify(LIST)); view.characters.pop(); view.deleted = [{ id: 'Zapp@20261115T120000Z', name: 'Zapp', class: 'sorceress', level: 9, archivedAt: '2026-11-15T12:00:00Z' }];
await page.refresh();
await find('restore-Zapp@20261115T120000Z').click();
ok(has('Restore Zapp?') && has('It is not started'), 'restore sheet');
reply = { schema: 'watch.characters.result/1', action: 'restore', name: 'Zapp' }; view = JSON.parse(JSON.stringify(LIST));
await find('sheet-go').click();
ok(posts[0] === '/api/characters/restore {"archive":"Zapp@20261115T120000Z"}' && has('Zapp is back in the list'), 'restore posted and read back');

// setup (card uisetup): six steps in place of the list, one button per step, the rules from the API
posts = [];
view = JSON.parse(JSON.stringify(LIST)); await page.refresh();
await find('new-top').click();
const nxt = () => find('setup-next');
const stepOf = () => page.setupEl.dataset.step;
ok(stepOf() === 'game' && has('Step 1 of 6: the game') && has(T.gameOk) && !nxt().disabled && doc.activeElement.id === 'cs-setup-h', 'step 1: game ready, focus on the heading');
ok(page.main.hidden && !page.setupEl.hidden, 'the list gives way to the setup page');
await nxt().click();
const nm = all(doc.body).find((n) => n.id === 'cs-name');
ok(stepOf() === 'name' && doc.activeElement === nm && nxt().disabled, 'step 2: name field focused, Next off');
nm.value = 'Zapp'; await fire(nm, 'input'); ok(nxt().disabled && has('already exists'), 'duplicate named in words');
nm.value = 'Newb'; await fire(nm, 'input'); ok(!nxt().disabled, 'valid name');
await fire(nm, 'keydown', { key: 'Enter', preventDefault() {} });
const radios = () => all(doc.body).filter((n) => n.type === 'radio');
ok(stepOf() === 'class' && radios().length === RULES.classes.length && nxt().disabled, 'step 3: classes from the table, Next off until one is picked');
const paladin = radios().find((r) => r.value === 'paladin'); paladin.checked = true; await fire(paladin, 'change');
ok(!nxt().disabled, 'class picked');
await nxt().click();
ok(gets.includes('/api/setup/gamecheck') && gets.includes('/api/plans?class=paladin') && !gets.includes('/api/hero/build'), 'step 1 reads the game check, step 4 reads the plans of the chosen class');
ok(stepOf() === 'plan' && has('Hammerdin') && has('The magic-hammer Paladin.') && has('Fights up close with hammers that circle the hero.') && has('Zealot') && has(T.planOwn) && !has('Blizzard'), 'step 4: only this class plans, short names, sentence and how it plays');
const planRadios = () => radios().filter((r) => r.name === 'cs-plan');
const checkedPlan = () => planRadios().filter((r) => r.checked).map((r) => r.value);
ok(checkedPlan().length === 1 && checkedPlan()[0] === 'paladin-normal30-v2' && !nxt().disabled, 'the first vetted plan is preselected on arrival, Next is on');
ok(planRadios()[planRadios().length - 1].value === '' && !planRadios()[planRadios().length - 1].checked, 'No plan is the last radio and not preselected');
ok(has(T.planSuggested) && has(T.planSee) && has('By level 30 the hero swings hammers that spiral around it.') && has('Covers levels 1 to 30, then goes on to level 90') && has('Re-spends its points once, at level 19'), 'you will see lines and plan chips');
ok(has('Killed the act boss on a played hero.') && !has(T.planUnmeasured) && !has('Not measured'), 'a measured proof is shown, no unmeasured line on a card');
const det = all(doc.body).find((n) => n.tag === 'details' || n.className === 'cs-comm');
ok(!!det && !det.open && has('Community orders (2)') && has('Not tested by us') && has('Smite order from level 2') && !planRadios().some((r) => /^sololeveling/.test(r.value) && r.checked), 'community orders are folded, named and never preselected');
ok(!all(doc.body).some((n) => /\bstars?\b|rating/i.test(n.textContent || '')), 'no ratings on a plan card');
const hammerR = radios().find((r) => r.value === 'paladin_zeal'); hammerR.checked = true; await fire(hammerR, 'change');
const hammer = radios().find((r) => r.value === 'paladin-normal30-v2'); hammer.checked = true; await fire(hammer, 'change');
await nxt().click();
const sw = () => all(doc.body).find((n) => n.dataset && n.dataset.key === 'setup-update-auto');
ok(stepOf() === 'updates' && has('Step 5 of 6: updates') && has('shows GitHub your internet address') && has('If you skip this step it stays off') && !!sw() && !sw().checked && !!find('setup-update-check') && !nxt().disabled, 'step 5: updates explained in words, the switch starts off, Check now offered, Next on (skipping keeps it off)');
ok(gets.includes('/api/update/settings') && !posts.some((p) => p.startsWith('/api/update/')), 'the switch is read from the server and nothing is posted by arriving or skipping');
reply = { ok: true }; sw().checked = true; await fire(sw(), 'change'); await tick();
ok(posts[posts.length - 1] === '/api/update/setting {"check_on_start":true}' && sw().checked && has('Update check on start is on.'), 'the switch posts the same setting Settings uses and shows it on');
reply = { ok: false, error: 'refused' }; sw().checked = false; await fire(sw(), 'change'); await tick();
ok(sw().checked && has('refused'), 'a refused change puts the switch back and says why');
reply = { ok: true, status: { state: 'idle' } }; await find('setup-update-check').click(); await tick();
ok(posts[posts.length - 1] === '/api/update/check {}' && has('You are up to date.'), 'Check now posts the check and says the result');
reply = { ok: true }; sw().checked = false; await fire(sw(), 'change'); await tick();
await nxt().click();
const hard = radios().find((r) => r.value === 'hard');
ok(stepOf() === 'mode' && hard.disabled && has('Hardcore is not available yet.') && has(T.modeSame) && has('Start Newb') && has('Hammerdin'), 'step 5: mode stated plainly, hardcore off, summary');
posts = [];
reply = { schema: 'watch.characters.result/1', action: 'create', name: 'Newb' };
view = Object.assign(JSON.parse(JSON.stringify(LIST)), { switch: { from: 'Holy', to: 'Newb', creating: true, since: 'x' } });
await nxt().click();
ok(posts.length === 1 && posts[0] === '/api/characters {"name":"Newb","class":"paladin","plan":"paladin-normal30-v2","hardcore":false}' && find('strip').textContent.startsWith('Creating Newb') && !page.main.hidden && page.setupEl.hidden, 'create body carries the plan, hardcore stays off, creating strip, list back');
// a class other than the one playing shows its own plans
posts = []; view = JSON.parse(JSON.stringify(LIST)); page.state.pend = null; await page.refresh();
await find('new-top').click(); await nxt().click();
const nmS = all(doc.body).find((n) => n.id === 'cs-name'); nmS.value = 'Sorcy'; await fire(nmS, 'input'); await nxt().click();
const sorc = radios().find((r) => r.value === 'sorceress'); sorc.checked = true; await fire(sorc, 'change'); await nxt().click();
ok(stepOf() === 'plan' && has('Blizzard') && has('Fights from range and teleports between packs.') && !has('Hammerdin') && checkedPlan()[0] === 'sorceress_normal30' && !all(doc.body).some((n) => n.className === 'cs-comm'), 'a class that is not playing shows its own plans, the default preselected, no community group when there is none');
await find('setup-back').click(); await find('setup-back').click(); await find('setup-back').click(); await find('setup-back').click();
page.closeSetup();
// a refusal keeps the setup page and says why; Back and Escape work
view = JSON.parse(JSON.stringify(LIST)); page.state.pend = null; await page.refresh();
await find('new-top').click(); await nxt().click();
const nm2 = all(doc.body).find((n) => n.id === 'cs-name'); nm2.value = 'Newc'; await fire(nm2, 'input'); await nxt().click();
await find('setup-back').click(); ok(stepOf() === 'name', 'Back goes one step');
await fire(page.setupEl, 'keydown', { key: 'Escape', preventDefault() {} });
ok(page.setupEl.hidden && !page.main.hidden && doc.activeElement === find('new-top'), 'Escape leaves the setup page and returns focus');
// a game that is not ready says so in plain words and blocks Next
view = Object.assign(JSON.parse(JSON.stringify(LIST)), { caps: { create: false, switch: false, delete: true, restore: true, why: 'a measured run is in progress (D2BOT_RUN)' } });
await page.refresh(); page.openSetup(find('new-top')); await tick();
ok(nxt().disabled && has('Creating a hero is off: a measured run') && !!find('setup-recheck'), 'problem in words, check again offered, no Next');
page.closeSetup();
// the game files: a missing file is said in words, no path, Next stays off
view = JSON.parse(JSON.stringify(LIST)); await page.refresh();
gc = { schema: 'watch.setup.gamecheck/1', installed: true, ready: false, found: true, version: 'unverified', verdict: 'incomplete', summary: 'Some game files are missing.', fix: 'Reinstall the game.', problems: [{ name: 'd2data.mpq', state: 'missing', why: 'the game data' }] };
page.openSetup(find('new-top')); await tick(); await tick();
ok(nxt().disabled && has('Some game files are missing.') && has('d2data.mpq is missing: the game data') && !!find('setup-recheck'), 'game files problem in plain words, no Next');
gc = Object.assign({}, gc, { ready: true, problems: [] }); await find('setup-recheck').click(); await tick();
ok(!nxt().disabled && has(T.gameOk), 'check again reads the game check again');
page.closeSetup();
// no create when the backend cannot
await page.refresh();
// no create when the backend cannot
view = Object.assign(JSON.parse(JSON.stringify(LIST)), { caps: { create: false, switch: false, delete: true, restore: true, why: 'a measured run is in progress (D2BOT_RUN)' } });
await page.refresh();
ok(find('new-top').disabled && find('switch-Zapp').disabled && has('Switching is off: a measured run is in progress (D2BOT_RUN).'), 'caps.why in words, buttons off');
// error states
getFail = { code: 'off', error: 'characters are not available' }; view = null; page.state.view = null; await page.refresh();
ok(has('Character management needs the bot under its own supervisor') && has('docs/charselect.md') && !find('retry'), 'off state names the doc, no retry');
getFail = { code: 'no_save_dir', error: 'x' }; await page.refresh(); ok(has('No saves yet') && !!find('retry'), 'no save folder');
getFail = null; view = { schema: 'watch.characters/1', active: '', caps: { create: true, switch: true, delete: true, restore: true }, characters: [], deleted: [] };
await page.refresh(); ok(has('No saved heroes') && !!find('new-tile-btn'), 'empty list');
getFail = { }; page.state.view = null; view = null; getFail = null; const g2 = get; 
// the Setup page opens by itself only after a list call that answered with no hero (release bug 0.1.5: a hero existed but
// its save folder was not found, the list said no_save_dir, and Setup must not offer to make a new hero over it)
const fresh = async (listReply, openNew) => {
  const d2 = { activeElement: null, body: mk('body'), createElement: mk, addEventListener() {}, listeners: {} };
  const g = async (p) => { if (p === '/api/characters/rules') return RULES; if (p === '/api/setup/gamecheck') return gc; if (p.startsWith('/api/plans?class=')) return PLANS[p.split('=')[1]]; return listReply; };
  const pg = mountCharacters({ doc: d2, get: g, post, later: () => {}, texts: T, now: () => clock, openNew });
  await pg.start(); await tick();
  const vis = all(d2.body).filter((n) => !n.hidden).map((n) => n.textContent).filter(Boolean);
  return { pg, retry: !!all(d2.body).find((n) => n.dataset && n.dataset.key === 'retry'), has: (x) => vis.some((t) => t.includes(x)) };
};
const EMPTY = { schema: 'watch.characters/1', active: '', caps: { create: true, switch: true, delete: true, restore: true }, characters: [], deleted: [] };
for (const openNew of [false, true]) {
  let r = await fresh({ code: 'no_save_dir', error: 'the save folder is not known yet' }, openNew);
  ok(r.pg.setupEl.hidden && !r.pg.main.hidden && r.retry && r.has('No saves yet'), 'no_save_dir shows the retry, not Setup (new=' + openNew + ')');
  r = await fresh(null, openNew);
  ok(r.pg.setupEl.hidden && r.retry, 'no answer shows the retry, not Setup (new=' + openNew + ')');
  r = await fresh({ code: 'list_failed', error: 'x' }, openNew);
  ok(r.pg.setupEl.hidden, 'a failed list does not open Setup (new=' + openNew + ')');
}
let r1 = await fresh(EMPTY, false);
ok(!r1.pg.setupEl.hidden && r1.pg.main.hidden, 'an answered empty list opens Setup by itself');
r1 = await fresh(LIST, false);
ok(r1.pg.setupEl.hidden, 'a list with heroes does not open Setup');
r1 = await fresh(LIST, true);
ok(!r1.pg.setupEl.hidden, '?new=1 opens Setup over an answered list');
console.log(JSON.stringify({ fails }));
`

// The plan step speaks to a player (card uisetupplan): the plan texts carry no question, no developer word, no rating, and
// the two lines that must not come back on every card ("Not measured on a played hero yet." and a preselected "My own points").
func TestCharactersPlanStepWords(t *testing.T) {
	b, err := webFS.ReadFile("web/characters.json")
	if err != nil {
		t.Fatal(err)
	}
	var tx map[string]json.RawMessage
	if json.Unmarshal(b, &tx) != nil {
		t.Fatal("characters.json unreadable")
	}
	bad := regexp.MustCompile(`(?i)\?|_|\btables?\b|\bbuild\b|\bvariants?\b|auto-?spend|\bapi\b|\bjson\b|\bclvl\b|\bstars?\b|rating|pros|cons|\bbackend\b`)
	keys := []string{"planSuggested", "planSee", "planRuns", "planRunsOn", "planRespecOne", "planRespecMany", "planUnmeasured", "planLoading", "planCommunity", "planCommunityNote", "planOwn", "planOwnSub", "planNone", "planNoAnswer"}
	for _, k := range keys {
		var s string
		if json.Unmarshal(tx[k], &s) != nil || s == "" {
			t.Errorf("text %q is missing", k)
			continue
		}
		if bad.MatchString(s) {
			t.Errorf("text %q is not for a player: %q", k, s)
		}
	}
	var st map[string]json.RawMessage
	json.Unmarshal(tx["steps"], &st)
	var plan struct {
		Intro string `json:"intro"`
	}
	json.Unmarshal(st["plan"], &plan)
	if plan.Intro == "" || bad.MatchString(plan.Intro) || !strings.Contains(plan.Intro, "plan is") {
		t.Errorf("the what-is-a-plan line is missing or not plain: %q", plan.Intro)
	}
	if _, ok := tx["planNotMeasured"]; ok {
		t.Error("planNotMeasured came back: an identical proof line on every card is noise")
	}
	var own string
	json.Unmarshal(tx["planOwn"], &own)
	if own != "No plan" {
		t.Errorf("the last option is called %q, want No plan", own)
	}
	js, _ := webFS.ReadFile("web/characters.js")
	if strings.Contains(string(js), "plan: ''") && !strings.Contains(string(js), "chosen: false") {
		t.Error("the plan step preselects no plan")
	}
	if !strings.Contains(string(js), "post: o.id,") {
		t.Error("a community order must be created with its own order id, not its build id")
	}
}
