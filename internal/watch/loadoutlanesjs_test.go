package watch

import (
	"encoding/json"
	"os/exec"
	"strings"
	"testing"
)

// loadoutlanes.js in a stub DOM (node, skipped without it) for a Paladin and a Sorceress: rows grouped by lane; a
// reorder by the grip with fake pointer events, by Alt+arrow keys and by the buttons stays inside the lane; remove;
// the word chips and the picker with its three word states; the amount of a word shown in words, locked, earned, and
// hidden on an older bot.
func TestLoadoutLanesJS(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("no node")
	}
	js, _ := webFS.ReadFile("web/loadoutlanes.js")
	cases := []struct {
		class string
		rows  string // skill, lane, label
		moved string // the cast lane after dragging the first row to the third place
		fit   string // the label the words fit
	}{
		{"paladin", `[["Zeal","cast","Attack"],["Might","aura","Aura"],["Holy Bolt","cast","Attack"],["Smite","cast","Attack"],["Holy Fire","aura","Aura"]]`, "Holy Bolt,Smite,Zeal", "Attack"},
		{"sorceress", `[["Ice Bolt","cast","Attack"],["Frozen Armor","cast","Keep up"],["Frost Nova","cast","Attack"],["Charged Bolt","cast","Attack"]]`, "Frozen Armor,Frost Nova,Ice Bolt,Charged Bolt", "Attack"},
	}
	for _, tc := range cases {
		t.Run(tc.class, func(t *testing.T) {
			harness := `
function mk(t){var e={tag:t,children:[],attrs:{},hidden:false,className:'',_text:'',listeners:{},disabled:false,value:'',type:'',parentNode:null,focused:false,
 get textContent(){return this._text+this.children.map(function(c){return c.textContent;}).join('');}, set textContent(v){this._text=String(v);this.children=[];},
 get firstChild(){return this.children[0]||null;},
 appendChild:function(c){c.parentNode=this;this.children.push(c);return c;},removeChild:function(c){this.children=this.children.filter(function(x){return x!==c;});},
 setAttribute:function(k,v){this.attrs[k]=String(v);},getAttribute:function(k){return k in this.attrs?this.attrs[k]:null;},removeAttribute:function(k){delete this.attrs[k];},
 addEventListener:function(n,f){this.listeners[n]=f;}, focus:function(){focused=this;}, setPointerCapture:function(){},
 getBoundingClientRect:function(){var i=this.parentNode?this.parentNode.children.indexOf(this):0;return {top:i*50,bottom:i*50+40};}};return e;}
var focused=null;
global.document={createElement:mk};
global.window={};
` + string(js) + `
var CLASS='` + tc.class + `', ROWS=` + tc.rows + `;
var rows=ROWS.map(function(r){return {skill:r[0],lane:r[1],label:r[2],state:'usable',words:[],amounts:{}};});
var calls=[], tips=0;
var WORDS={words:[
 {id:'tough',label:'tough',meaning:'Only for a boss.',state:'owned',active:true,fits:['Attack','Keep up','Aura']},
 {id:'hurt',label:'hurt',meaning:'Only when life is low.',state:'owned',active:true,fits:['Attack','Keep up','Aura'],n:{default:50,choices:[25,50,75],words:['a quarter','half','three quarters']}},
 {id:'far',label:'far',meaning:'Only at range.',state:'revealed',price:4000,ok:true,fits:['Attack']},
 {id:'opening',label:'opening',meaning:'Only at the start.',state:'hidden',how:'It shows up after your first fight.',fits:['Attack']}]};
var amounts={open:false,teaser:'Save a loadout of your own five times.'}, editing=true, problems={}, host=mk('div');
var act={
 moveTo:function(i,pos){var m=window.dLoadoutLanes.moveInLane(rows,i,pos);calls.push('move:'+i+'>'+pos);if(m){rows=m.rows;}draw();},
 redraw:function(){draw();},
 remove:function(i){calls.push('remove:'+i);rows.splice(i,1);draw();},
 setSkill:function(){}, buy:function(w){calls.push('buy:'+w.id);},
 addWord:function(i,id){calls.push('add:'+i+':'+id);rows[i].words.push(id);draw();},
 removeWord:function(i,id){calls.push('rm:'+i+':'+id);rows[i].words=rows[i].words.filter(function(x){return x!==id;});delete rows[i].amounts[id];draw();},
 setAmount:function(i,id,n){calls.push('amt:'+i+':'+id+':'+n);rows[i].amounts[id]=n;draw();}};
function draw(){window.dLoadoutLanes.render(host,{rows:rows,editing:editing,view:{lanes:[{id:'cast',label:'Casts',hint:'first wins'},{id:'aura',label:'Aura',hint:'first applies'},{id:'move',label:'Move',hint:''}],tray:[{skill:'Charge',state:'unsupported',lane:'move'}]},
 words:WORDS,amounts:amounts,problems:problems,tipped:function(n){tips++;return n;},slottable:rows.map(function(r){return r.skill;}),act:act});}
function all(e,o){o=o||[];o.push(e);e.children.forEach(function(c){all(c,o);});return o;}
function find(attr,val){return all(host).filter(function(e){return attr in e.attrs&&(val===undefined||e.attrs[attr]===val);});}
function order(lane){return find('data-lane',lane).filter(function(e){return e.tag==='ul';})[0].children.filter(function(c){return 'data-slot' in c.attrs;}).map(function(c){return c.attrs['aria-label'].split(': ')[1].split(',')[0];}).join();}
function slotOf(skill){return find('data-slot').filter(function(c){return c.attrs['aria-label'].split(': ')[1].split(',')[0]===skill;})[0];}
function chips(skill,id){return all(slotOf(skill)).filter(function(e){return e.className==='lo-myword'&&e.attrs['data-word']===id;});}
function chipText(skill,id){return chips(skill,id).map(function(e){return e.textContent.replace('✕','');}).join();}
function inSlot(skill,attr,val){return all(slotOf(skill)).filter(function(e){return attr in e.attrs&&(val===undefined||e.attrs[attr]===val);});}
(function(){
 var out={}; draw();
 out.lanes=find('data-lane').filter(function(e){return e.tag==='ul';}).map(function(e){return e.attrs['data-lane'];}).join();
 out.cast0=order('cast'); out.aura0=order('aura');
 out.plain=find('data-fixed').length; out.noRowsMove=all(host).filter(function(e){return e.className==='lo-norows';}).map(function(e){return e.textContent;}).join('|');
 out.grips=find('data-grip').length;
 // drag the first cast row to the third place (pointer events)
 var first=rows.filter(function(r){return r.lane==='cast';})[0].skill, castN=rows.filter(function(r){return r.lane==='cast';}).length;
 var g=inSlot(first,'data-grip')[0];
 g.listeners.pointerdown({pointerId:1,clientY:5,preventDefault:function(){}});
 out.dragFlag=slotOf(first).attrs['data-drag'];
 g.listeners.pointermove({clientY:50*(castN>3?2:2)+5});
 out.overFlag=find('data-over').length;
 g.listeners.pointerup({});
 out.castDrag=order('cast'); out.auraDrag=order('aura'); out.dragFocus=focused&&focused.attrs['aria-label'];
 // Alt+ArrowDown moves one place; a plain arrow does nothing; Alt+ArrowUp on the top row does nothing
 var top=order('cast').split(',')[0], gt=inSlot(top,'data-grip')[0], before=calls.length;
 gt.listeners.keydown({key:'ArrowDown',altKey:false,preventDefault:function(){}}); out.plainArrow=calls.length===before;
 gt.listeners.keydown({key:'ArrowUp',altKey:true,preventDefault:function(){}}); out.topUp=calls.length===before;
 gt.listeners.keydown({key:'ArrowDown',altKey:true,preventDefault:function(){}}); out.altDown=order('cast'); out.altCalls=calls.slice(before);
 out.altFocus=focused&&focused.attrs['data-grip']!==undefined;
 // buttons: the first of a lane cannot go up, the last cannot go down
 var names=order('cast').split(','); out.upDisabled=inSlot(names[0],'data-up')[0].disabled; out.downDisabled=inSlot(names[names.length-1],'data-down')[0].disabled;
 inSlot(names[1],'data-up')[0].listeners.click(); out.btnUp=order('cast');
 // remove
 var victim=order('cast').split(',')[0]; inSlot(victim,'data-remove')[0].listeners.click(); out.afterRemove=order('cast');
 // chips and the picker
 var row=order('cast').split(',')[0]; out.addLabel=inSlot(row,'data-addw')[0].textContent;
 inSlot(row,'data-addw')[0].listeners.click();
 var pk=inSlot(row,'data-picker')[0]; out.pickerStates=pk?all(pk).filter(function(e){return e.className==='lo-wopt';}).map(function(e){return e.attrs['data-word']+':'+e.attrs['data-state'];}).join():'none';
 out.learn=inSlot(row,'data-learn').length; out.hiddenCap=all(pk).filter(function(e){return e.className==='lo-cap';}).map(function(e){return e.textContent;}).join();
 out.notEarned=all(pk).filter(function(e){return e.textContent==='Not yet earned';}).length;
 inSlot(row,'data-learn')[0].listeners.click();
 inSlot(row,'data-toggle','tough')[0].listeners.click(); out.afterTough=chipText(row,'tough');
 inSlot(row,'data-toggle','hurt')[0].listeners.click();
 out.chipHurtLocked=chipText(row,'hurt');
 // amounts locked: disabled select, caption, teaser
 var sel=inSlot(row,'data-amount','hurt')[0]; out.amtDisabled=sel.disabled; out.amtLockcap=inSlot(row,'data-lockcap','amounts')[0].textContent; out.amtTeaser=inSlot(row,'data-teaser','amounts')[0].textContent;
 out.amtWords=sel.children.map(function(o){return o.textContent;}).join();
 // earned: the select works and the chip reads in words
 amounts={open:true,teaser:''}; draw(); sel=inSlot(row,'data-amount','hurt')[0]; out.amtOpenDisabled=sel.disabled;
 sel.value='25'; sel.listeners.change(); out.chipHurtQuarter=chipText(row,'hurt'); out.amtCall=calls[calls.length-1];
 out.digitsOnChips=/[0-9]/.test(chipText(row,'hurt'));
 // an older bot sends no amounts: nothing to choose, the chip shows no amount
 amounts={open:undefined,teaser:''}; draw(); out.legacySelect=inSlot(row,'data-amount').length; out.legacyChip=chipText(row,'hurt');
 // remove the word
 inSlot(row,'data-removeword','hurt')[0].listeners.click(); out.afterRm=chips(row,'hurt').length; out.amountsDropped=JSON.stringify(rows.filter(function(r){return r.skill===row;})[0].amounts);
 // Escape closes the picker
 var pk2=inSlot(row,'data-picker')[0]; pk2.listeners.keydown({key:'Escape',stopPropagation:function(){}}); out.closed=inSlot(row,'data-picker').length===0;
 // read-only: no grip, no buttons, no chip buttons
 editing=false; draw(); out.roGrips=find('data-grip').length; out.roBtn=find('data-up').length+find('data-remove').length+find('data-addw').length;
 console.log(JSON.stringify(out));
})();`
			cmd := exec.Command(node, "-e", harness)
			b, err := cmd.CombinedOutput()
			if err != nil {
				t.Fatalf("node: %v\n%s", err, b)
			}
			var out map[string]any
			lines := strings.Split(strings.TrimSpace(string(b)), "\n")
			if err := json.Unmarshal([]byte(lines[len(lines)-1]), &out); err != nil {
				t.Fatalf("%v: %s", err, b)
			}
			chk := func(ok bool, what string, v ...any) {
				t.Helper()
				if !ok {
					t.Errorf("%s: %v", what, v)
				}
			}
			s := func(k string) string { v, _ := out[k].(string); return v }
			chk(s("lanes") == "cast,aura,move", "lanes in order", s("lanes"))
			chk(out["plain"].(float64) == 1, "the plain attack row", out["plain"])
			chk(strings.Contains(s("noRowsMove"), "Charge: not supported yet."), "the blocked skill in its lane", s("noRowsMove"))
			chk(out["grips"].(float64) == float64(strings.Count(tc.rows, `],[`)+1), "a grip on every row", out["grips"])
			chk(s("dragFlag") == "1" && out["overFlag"].(float64) == 1, "pointer drag marks the row and the target", out["dragFlag"], out["overFlag"])
			chk(s("castDrag") == tc.moved, "the drag reorders the cast lane", s("castDrag"), tc.moved)
			chk(s("auraDrag") == s("aura0"), "the other lane is untouched", s("auraDrag"), s("aura0"))
			chk(strings.HasPrefix(s("dragFocus"), "Move "), "focus follows the dragged grip", s("dragFocus"))
			chk(out["plainArrow"] == true && out["topUp"] == true, "only Alt+arrows move, and not past the top", out["plainArrow"], out["topUp"])
			chk(len(out["altCalls"].([]any)) == 1 && out["altFocus"] == true, "Alt+Down moves one place and keeps the focus on a grip", out["altCalls"])
			chk(out["upDisabled"] == true && out["downDisabled"] == true, "the lane ends have a disabled arrow", out["upDisabled"], out["downDisabled"])
			chk(s("btnUp") != s("altDown"), "the up button moves", s("btnUp"), s("altDown"))
			chk(len(strings.Split(s("afterRemove"), ",")) == len(strings.Split(s("btnUp"), ","))-1, "remove drops the row", s("afterRemove"))
			chk(s("addLabel") == "+ word (always applies)", "the empty row says it always applies", s("addLabel"))
			chk(s("pickerStates") == "tough:owned,hurt:owned,far:revealed,opening:hidden", "picker states", s("pickerStates"))
			chk(out["learn"].(float64) == 1 && out["notEarned"].(float64) == 1 && strings.Contains(s("hiddenCap"), "after your first fight"), "learn and the earned caption", out["learn"], s("hiddenCap"))
			chk(s("afterTough") == "tough", "the chip is added", s("afterTough"))
			chk(s("chipHurtLocked") == "hurt: half", "a chip shows its amount in words", s("chipHurtLocked"))
			chk(out["amtDisabled"] == true && s("amtLockcap") == "amount: not yet earned" && strings.Contains(s("amtTeaser"), "five times"), "locked amounts", out["amtDisabled"], s("amtLockcap"))
			chk(s("amtWords") == "a quarter,half,three quarters", "amount words", s("amtWords"))
			chk(out["amtOpenDisabled"] == false && s("chipHurtQuarter") == "hurt: a quarter" && s("amtCall") != "" && strings.HasSuffix(s("amtCall"), ":hurt:25"), "earned amounts", s("chipHurtQuarter"), s("amtCall"))
			chk(out["digitsOnChips"] == false, "no number on a chip")
			chk(out["legacySelect"].(float64) == 0 && s("legacyChip") == "hurt", "an older bot hides the amount", out["legacySelect"], s("legacyChip"))
			chk(out["afterRm"].(float64) == 0 && s("amountsDropped") == "{}", "removing a word drops its chip and amount", out["afterRm"], s("amountsDropped"))
			chk(out["closed"] == true, "Escape closes the picker")
			chk(out["roGrips"].(float64) == 0 && out["roBtn"].(float64) == 0, "a followed list has no grips or buttons", out["roGrips"], out["roBtn"])
		})
	}
}
