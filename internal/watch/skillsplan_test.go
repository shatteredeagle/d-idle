package watch

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// The Tree tab knows the plan (card uitreeplan): skills.js in a stub DOM (node, skipped without it). The road of GET /api/hero/build
// (the plan band's own fetch is the only source, one request) marks the skills of the plan done, next or later with a word, the
// plan's main tree comes first, the tabs choose one tree, "On my plan" quiets the others, and the spend line says who spends. Without a
// road nothing is marked. A hand-spend hero (Auto-spend off, allocate on) gets the press-to-spend tiles and no question sheet.
func TestSkillsJSPlanMarks(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("no node")
	}
	js, _ := webFS.ReadFile("web/skills.js")
	nodeJSON := func(id int, name string, base, req int, state, kind string, canAdd bool) string {
		b, _ := json.Marshal(map[string]any{"id": id, "name": name, "x": 0, "y": 0, "w": 64, "h": 64, "state": state, "base": base, "maxLevel": 20, "level": base, "reqLevel": req, "kind": kind, "canAdd": canAdd})
		return string(b)
	}
	view := `{"available":true,"class":"Sorceress","level":5,"unspent":1,"spent":2,"allocate":ALLOC,"trees":[` +
		`{"tab":1,"spent":0,"w":300,"h":504,"nodes":[` + nodeJSON(1, "Fire Bolt", 0, 1, "learnable", "active", true) + `]},` +
		`{"tab":2,"spent":2,"w":300,"h":504,"nodes":[` + nodeJSON(2, "Ice Bolt", 1, 1, "learned", "active", true) + `,` + nodeJSON(3, "Frost Nova", 0, 4, "learnable", "active", true) + `]},` +
		`{"tab":3,"spent":0,"w":300,"h":504,"nodes":[` + nodeJSON(4, "Blizzard", 0, 24, "locked", "active", false) + `]}]}`
	road := `{"plan":"Cold","status":{"code":"on_plan","label":"On plan"},"meter":{"level":5},"autoSpend":{"on":ON},"road":[` +
		`{"clvl":2,"state":"done","skills":["Ice Bolt +1"]},{"clvl":4,"state":"current","skills":["Frost Nova +2"]},{"clvl":6,"state":"ahead","skills":["Ice Bolt +2"]}],` +
		`"next":{"clvl":4,"skills":["Frost Nova +2"]}}`
	harness := `
var store={}, ROAD=` + "`" + strings.Replace(road, "ON", "true", 1) + "`" + `, VIEW=` + "`" + strings.Replace(view, "ALLOC", "false", 1) + "`" + `;
function mk(t){var e={tag:t,children:[],attrs:{},hidden:false,className:'',_text:'',listeners:{},style:{setProperty:function(){}},
 get textContent(){return this._text;}, set textContent(v){this._text=v;this.children=[];},
 get firstChild(){return this.children[0]||null;},
 appendChild:function(c){this.children.push(c);return c;},removeChild:function(c){this.children=this.children.filter(function(x){return x!==c;});},
 remove:function(){},setAttribute:function(k,v){this.attrs[k]=String(v);},getAttribute:function(k){return k in this.attrs?this.attrs[k]:null;},
 removeAttribute:function(k){delete this.attrs[k];},addEventListener:function(n,f){this.listeners[n]=f;}};return e;}
var ids={msg:mk('p'),summeta:mk('span'),trees:mk('div'),kindbar:mk('div'),planbar:mk('div'),treetabs:mk('div'),spendline:mk('p'),band:mk('div')};
global.document={getElementById:function(i){return ids[i]||null;},createElement:mk,createElementNS:function(n,t){return mk(t);},addEventListener:function(){},
 querySelectorAll:function(){return [];},body:mk('body'),documentElement:{clientWidth:400}};
var bandFetch=null;
global.window={innerHeight:800,dPlanBand:{mount:function(host,o){bandFetch=o.fetch;return o.fetch('/api/hero/build',{});}}};
global.Image=function(){return mk('img');};
global.localStorage={getItem:function(k){return k in store?store[k]:null;},setItem:function(k,v){store[k]=v;}};
global.location={protocol:'http:',hostname:'h'};
var POLL=null;global.setInterval=function(f){POLL=f;};
global.fetch=function(u){
 if(u==='/api/hero/build'){var body=ROAD===null?'{}':'{"road":'+ROAD+'}';return Promise.resolve({ok:true,status:200,clone:function(){return {json:function(){return Promise.resolve(JSON.parse(body));}};},json:function(){return Promise.resolve(JSON.parse(body));}});}
 return Promise.resolve({ok:true,status:200,text:function(){return Promise.resolve(VIEW);}});};
` + string(js) + `
function all(e,o){o=o||[];o.push(e);e.children.forEach(function(c){all(c,o);});return o;}
function cls(e,c){return (' '+e.className+' ').indexOf(' '+c+' ')>=0;}
function tick(){return new Promise(function(r){setTimeout(r,20);});}
function snap(){
 var cards=ids.trees.children.filter(function(e){return cls(e,'sk-card');});
 var tiles=all(ids.trees).filter(function(e){return cls(e,'sk-tile');});
 return {order:cards.map(function(c){return c.children[0].children[0].textContent;}),on:cards.map(function(c){return c.attrs['data-on'];}),main:cards.map(function(c){return c.attrs['data-main']||'';}),
  tabs:ids.treetabs.children.map(function(b){return {sel:b.attrs['aria-selected'],txt:b.children.map(function(x){return x.textContent;}).join('|')};}),
  tiles:tiles.map(function(t){var pm=all(t).filter(function(e){return cls(e,'sk-pm');}),lv=all(t).filter(function(e){return cls(e,'sk-lv');});
   return {id:t.attrs['data-id'],plan:t.attrs['data-plan']||'',quiet:t.attrs['data-quiet']||'',act:t.attrs['data-act']||'',pm:pm.length?pm[0].textContent:'',lv:lv.length?lv[0].textContent:'',label:t.attrs['aria-label']};}),
  chips:ids.planbar.children.map(function(c){return c.children.map(function(x){return x.textContent;}).join(' ')+':'+c.attrs['aria-pressed'];}),barHidden:ids.planbar.hidden,
  line:ids.spendline.textContent,meta:ids.summeta.textContent};
}
(async function(){
 var out={};
 await tick(); await tick(); out.plan=snap();
 ids.planbar.children[1].listeners.click(); out.all=snap(); ids.planbar.children[0].listeners.click();
 ids.treetabs.children[1].listeners.click(); out.tab2=snap();
 // the road goes away (no hero): nothing is marked
 ROAD=null; await bandFetch('/api/hero/build',{}); await tick(); out.none=snap();
 // Auto-spend off with the allocate flag on: the player spends by hand
 VIEW=VIEW.replace('"allocate":false','"allocate":true'); ROAD=` + "`" + strings.Replace(road, "ON", "false", 1) + "`" + `; await bandFetch('/api/hero/build',{}); POLL(); await tick(); await tick(); out.hand=snap();
 console.log(JSON.stringify(out));
})();`
	f := filepath.Join(t.TempDir(), "h.js")
	os.WriteFile(f, []byte(harness), 0o600)
	b, err := exec.Command(node, f).CombinedOutput()
	if err != nil {
		t.Fatalf("%v: %s", err, b)
	}
	type tile struct{ ID, Plan, Quiet, Act, Pm, Lv, Label string }
	type snapT struct {
		Order, On, Main []string
		Tabs            []struct{ Sel, Txt string }
		Tiles           []tile
		Chips           []string
		BarHidden       bool
		Line, Meta      string
	}
	var out map[string]snapT
	if err := json.Unmarshal(b, &out); err != nil {
		t.Fatalf("%v: %s", err, b)
	}
	tl := func(s snapT, id string) tile {
		for _, x := range s.Tiles {
			if x.ID == id {
				return x
			}
		}
		t.Fatalf("no tile %s in %+v", id, s.Tiles)
		return tile{}
	}
	p := out["plan"]
	if strings.Join(p.Order, ",") != "Tree 2,Tree 1,Tree 3" || strings.Join(p.Main, ",") != "1,," {
		t.Errorf("the plan's main tree must come first and be flagged: %+v", p)
	}
	if strings.Join(p.On, ",") != "1,0,0" || len(p.Tabs) != 3 || p.Tabs[0].Sel != "true" || p.Tabs[0].Txt != "Tree 2|Plan's main" || p.Tabs[1].Txt != "Tree 1|0 points" {
		t.Errorf("one tree on, the tabs name them: %+v", p)
	}
	if x := tl(p, "2"); x.Plan != "later" || x.Pm != "Later" || x.Lv != "1 of 3" {
		t.Errorf("Ice Bolt is later, 1 of 3 (1 done + 2 later): %+v", x)
	}
	if x := tl(p, "3"); x.Plan != "next" || x.Pm != "Next" || x.Lv != "0 of 2" || !strings.Contains(x.Label, "next point") {
		t.Errorf("Frost Nova is the next point: %+v", x)
	}
	if x := tl(p, "1"); x.Plan != "off" || x.Quiet != "1" || x.Pm != "" || !strings.Contains(x.Label, "not on your plan") {
		t.Errorf("Fire Bolt is off the plan, quiet, no mark: %+v", x)
	}
	if x := tl(p, "4"); x.Pm != "Level 24" || x.Quiet != "1" {
		t.Errorf("a locked skill says its level in words: %+v", x)
	}
	if x := tl(p, "3"); x.Quiet != "" {
		t.Errorf("a skill on the plan is not quiet: %+v", x)
	}
	if strings.Join(p.Chips, ",") != "On my plan 2:true,All 4:false" || p.BarHidden {
		t.Errorf("plan chips: %+v", p.Chips)
	}
	if p.Line != "The bot spends your skill points for you, following your plan." {
		t.Errorf("spend line with Auto-spend on: %q", p.Line)
	}
	if x := tl(p, "3"); x.Act != "" {
		t.Errorf("no press-to-spend while the bot spends: %+v", x)
	}
	if a := out["all"]; tl(a, "1").Quiet != "" || a.Chips[1] != "All 4:true" {
		t.Errorf("All shows every skill at full strength: %+v", a)
	}
	if s := out["tab2"]; strings.Join(s.On, ",") != "0,1,0" || s.Tabs[1].Sel != "true" {
		t.Errorf("a tab shows its tree only: %+v", s)
	}
	n := out["none"]
	if !n.BarHidden || len(n.Chips) != 0 || strings.Join(n.Main, ",") != ",," || strings.Join(n.Order, ",") != "Tree 1,Tree 2,Tree 3" {
		t.Errorf("no road: no marks, no plan chips, the game's order: %+v", n)
	}
	for _, x := range n.Tiles {
		if x.Plan != "" {
			t.Errorf("no road, no mark: %+v", x)
		}
	}
	h := out["hand"]
	if x := tl(h, "3"); x.Act != "1" {
		t.Errorf("Auto-spend off with the flag on: the next skill takes a press: %+v", x)
	}
	if !strings.HasPrefix(h.Line, "Auto-spend is off. Press a skill") {
		t.Errorf("spend line by hand: %q", h.Line)
	}
}

// The page loads the plan band (loaded, not copied) and the rules of the Plan page that style it, and writes nothing inline.
func TestSkillsPageLoadsPlanBand(t *testing.T) {
	for _, want := range []string{`/watch/planband.js`, `/watch/points.css`, `id="band"`, `id="treetabs"`, `role="tablist"`, `id="spendline"`, `id="planbar"`} {
		if !strings.Contains(skillsPage, want) {
			t.Errorf("skills page lacks %s", want)
		}
	}
	js, _ := webFS.ReadFile("web/skills.js")
	if strings.Contains(string(js), "dSheet") {
		t.Error("the Tree tab asks no questions: no confirm sheet")
	}
	if strings.Contains(string(js), "function planBandNode") || strings.Contains(string(js), "pb-state") {
		t.Error("the band is drawn by planband.js, not copied")
	}
}
