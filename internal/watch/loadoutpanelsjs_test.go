package watch

import (
	"encoding/json"
	"os/exec"
	"strings"
	"testing"
)

// loadoutpanels.js in a stub DOM (node, skipped without it), over a fake list (window.dLoadout) and fake routes, for a
// Paladin and a Sorceress: the preview follows a reorder of the list and shows the saved-versus-edited line; advisor
// notes are off by default, Apply is greyed with "Not yet earned" until earned, then edits the draft; Dismiss hides a
// note; the dial words, a slider that moves the dial to Custom, the words-only comparison and Save.
func TestLoadoutPanelsJS(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("no node")
	}
	js, _ := webFS.ReadFile("web/loadoutpanels.js")
	for _, tc := range []struct{ class, first, second string }{{"paladin", "Zeal", "Holy Bolt"}, {"sorceress", "Ice Bolt", "Frost Nova"}} {
		t.Run(tc.class, func(t *testing.T) {
			harness := `
function mk(t){var e={tag:t,children:[],attrs:{},hidden:false,className:'',_text:'',listeners:{},disabled:false,checked:false,value:'',title:'',
 get textContent(){return this._text+this.children.map(function(c){return c.textContent;}).join('');}, set textContent(v){this._text=String(v);this.children=[];},
 get firstChild(){return this.children[0]||null;},
 appendChild:function(c){this.children.push(c);return c;},removeChild:function(c){this.children=this.children.filter(function(x){return x!==c;});},
 setAttribute:function(k,v){this.attrs[k]=String(v);},getAttribute:function(k){return k in this.attrs?this.attrs[k]:null;},
 addEventListener:function(n,f){this.listeners[n]=f;}};return e;}
var ids={};
['msg','lopreviewc','lopvintro','lopvpresets','lopvtweaks','lopvout','loadvc','loadvapply','loadvon','loadvnotes','losurv','losurvp','losvintro','lodial','losliders','locompare','losvalways','losvsave','losvrevert'].forEach(function(i){ids[i]=mk('div');});
ids.lopreviewc.hidden=true; ids.loadvc.hidden=true; ids.losurvp.hidden=true;
global.document={getElementById:function(i){return ids[i]||null;},createElement:mk};
global.location={origin:'http://h',protocol:'http:',hostname:'h'};
var CLASS='` + tc.class + `', A='` + tc.first + `', B='` + tc.second + `';
var list=[A,B], saved=[A,B], editable=true, applied=[], L=[], puts=[], posts=[];
var ADV={schema:'watch.loadoutadvisor/1',show:false,dismissed:[],apply:false,caption:'Not yet earned',teaser:'Save a loadout of your own three times.'};
var SURV={schema:'watch.loadoutsurvival/1',rev:'',choice:{dial:'balanced',base:'balanced',stops:[2,2,2]},table:{intro:'Not part of the rotation.',always:'Always on.',custom:'Custom',ends:['sooner','later'],
 dials:[{id:'cautious',label:'Cautious',stop:1},{id:'balanced',label:'Balanced',stop:2},{id:'aggressive',label:'Aggressive',stop:3}],
 sliders:[{id:'drink',title:'Drinking a potion',stops:['at the first scratch','early','at the usual point','late','only when badly hurt'],sooner:'drinks sooner',later:'drinks later'},
  {id:'leave',title:'Leaving the game',stops:['very early','early','at the usual point','late','as a last resort'],sooner:'leaves sooner',later:'stays longer'},
  {id:'crowd',title:'Backing away from crowds',stops:['at once','early','at the usual point','late','stands its ground'],sooner:'steps back sooner',later:'holds the line longer'}],
 read:{now:'Now (saved)',new:'With your change',careful:'Reads as more careful: the hero',bolder:'Reads as bolder: the hero',mixed:'Reads as mixed: the hero',same:'No change from what is saved.'}}};
global.window={dLoadout:{view:function(){return {class:CLASS,lanes:[{id:'cast',label:'Casts'}]};},
 file:function(){return {schema:'didle.loadout/1',class:CLASS,follow:'',slots:list.map(function(s){return {skill:s};})};},
 editable:function(){return editable;}, apply:function(op){applied.push(op);return true;}, on:function(f){L.push(f);}}};
function reply(j,st){return Promise.resolve({status:st||200,json:function(){return Promise.resolve(j);}});}
global.fetch=function(u,o){
 var m=(o&&o.method)||'GET', b=o&&o.body?JSON.parse(o.body):null;
 if(u==='/api/config')return reply({});
 if(u==='/api/loadout/preview'&&m==='GET')return reply({schema:'watch.loadoutpreview/1',intro:'This shows which skill your loadout would pick. It does not predict how the fight goes.',
   tweaks:[{id:'target',label:'Target',options:[{id:'ordinary',label:'an ordinary monster'},{id:'boss',label:'a boss'}]}],
   presets:[{id:'boss',label:'Boss fight',tweaks:{target:'boss'}},{id:'pack',label:'Big pack',tweaks:{target:'ordinary'}}]});
 if(u==='/api/loadout/preview'){posts.push(b);var c=b.loadout.slots[0].skill;
   return reply({schema:'watch.loadoutpreview/1',cast:c,aura:'',savedCast:saved[0],savedAura:'',same:c===saved[0],
     lanes:[{lane:'cast',pick:c,rows:b.loadout.slots.map(function(s,i){return {slot:i,skill:s.skill,state:i?'later':'picked',why:i?'a row above was picked':'no word, so it always applies'};})}],
     notes:[{id:'melee_first:'+c+':'+b.loadout.slots[1].skill,rule:'melee_first',text:c+' comes first and has no word.',apply:{op:'move',slot:1,to:0,label:'Move '+b.loadout.slots[1].skill+' above '+c}},{id:'all_mana',rule:'all_mana',text:'Every attack on this list uses mana.'}]});}
 if(u==='/api/loadout/advisor')return reply(ADV);
 if(u==='/api/loadout/survival')return reply(SURV);
 if(u==='http://h/api/loadout/advisor'){puts.push(b);if(b.show!==undefined)ADV.show=b.show;if(b.dismiss)ADV.dismissed=ADV.dismissed.concat([b.dismiss]);if(b.restore)ADV.dismissed=[];return reply({ok:true,view:JSON.parse(JSON.stringify(ADV))});}
 if(u==='http://h/api/loadout/survival'){puts.push(b);SURV.choice={dial:b.dial,base:b.base,stops:b.stops};SURV.rev='r1';return reply({ok:true,view:JSON.parse(JSON.stringify(SURV))});}
 return reply({code:'off'},503);
};
` + string(js) + `
function all(e,o){o=o||[];o.push(e);e.children.forEach(function(c){all(c,o);});return o;}
function find(root,attr,val){return all(root).filter(function(e){var v=attr in e.attrs?e.attrs[attr]:e[attr];return val===undefined?v!==undefined:v===val;});}
function tick(){return new Promise(function(r){setTimeout(r,200);});}
function fire(){L.forEach(function(f){f();});}
(async function(){
 var out={};
 await tick();
 out.intro=ids.lopvintro.textContent; out.pvShown=!ids.lopreviewc.hidden; out.head1=ids.lopvout.textContent.split('.')[0]; out.same1=ids.lopvout.textContent.indexOf('Same choice as the saved list.')>=0;
 out.presets=find(ids.lopvpresets,'data-preset').map(function(b){return b.textContent+':'+b.attrs['aria-pressed'];}).join();
 list=[B,A]; fire(); await tick();
 out.head2=ids.lopvout.textContent.split('.')[0]; out.diff2=ids.lopvout.textContent.indexOf('The saved list would use '+A)>=0;
 var sel=find(ids.lopvtweaks,'aria-label','Target')[0]; sel.value='ordinary'; sel.listeners.change(); await tick();
 out.custom=!!find(ids.lopvpresets,'id','lopvcustom').length; out.lastPost=posts[posts.length-1];
 out.advOff=ids.loadvnotes.textContent;
 ids.loadvon.checked=true; ids.loadvon.listeners.change(); await tick();
 var ap=find(ids.loadvnotes,'data-apply')[0];
 out.lockedDisabled=ap.disabled; out.lockcap=find(ids.loadvnotes,'data-lockcap')[0].textContent; out.notes=find(ids.loadvnotes,'data-note').length;
 ADV.apply=true; ids.loadvon.listeners.change(); await tick();
 ap=find(ids.loadvnotes,'data-apply')[0]; out.unlockedDisabled=ap.disabled; ap.listeners.click(); out.applied=applied; out.msg=ids.msg.textContent;
 find(ids.loadvnotes,'data-dismiss','all_mana')[0].listeners.click(); await tick();
 out.afterDismiss=find(ids.loadvnotes,'data-note').map(function(n){return n.attrs['data-note'];}); out.restore=!!find(ids.loadvnotes,'id','loadvrestore').length;
 out.survShown=!ids.losurvp.hidden&&ids.losurv.hidden; out.dial=find(ids.lodial,'data-dial').map(function(b){return b.textContent;}).join();
 find(ids.lodial,'data-dial','cautious')[0].listeners.click();
 out.cautiousPressed=find(ids.lodial,'data-dial','cautious')[0].attrs['aria-pressed']; out.word=find(ids.losliders,'id','losw-drink')[0].textContent;
 var sl=find(ids.losliders,'id','losl-drink')[0]; sl.value='4'; sl.listeners.input();
 out.customShown=!find(ids.lodial,'id','lodialcustom')[0].hidden; out.read=find(ids.locompare,'id','losvread')[0].textContent; out.saveEnabled=!ids.losvsave.disabled;
 out.numbers=/[0-9]/.test(ids.losurvp.textContent+ids.lodial.textContent+ids.losliders.textContent+ids.locompare.textContent);
 ids.losvsave.listeners.click(); await tick(); out.put=puts[puts.length-1]; out.savedMsg=ids.msg.textContent;
 console.log(JSON.stringify(out));
})();`
			cmd := exec.Command(node, "-e", harness)
			b, err := cmd.CombinedOutput()
			if err != nil {
				t.Fatalf("node: %v\n%s", err, b)
			}
			var out struct {
				Intro, Head1, Head2, Presets, AdvOff, Lockcap, Msg, Dial, CautiousPressed, Word, Read, SavedMsg                        string
				PvShown, Same1, Diff2, Custom, LockedDisabled, UnlockedDisabled, Restore, SurvShown, CustomShown, SaveEnabled, Numbers bool
				Notes                                                                                                                  int
				Applied                                                                                                                []map[string]any
				AfterDismiss                                                                                                           []string
				LastPost                                                                                                               map[string]any
				Put                                                                                                                    map[string]any
			}
			lines := strings.Split(strings.TrimSpace(string(b)), "\n")
			if err := json.Unmarshal([]byte(lines[len(lines)-1]), &out); err != nil {
				t.Fatalf("%v: %s", err, b)
			}
			check := func(ok bool, what string, v ...any) {
				t.Helper()
				if !ok {
					t.Errorf("%s: %v", what, v)
				}
			}
			check(out.PvShown && out.Intro == "This shows which skill your loadout would pick. It does not predict how the fight goes.", "intro", out.Intro)
			check(out.Head1 == "It would use "+tc.first && out.Same1, "first preview", out.Head1)
			check(out.Presets == "Boss fight:true,Big pack:false", "presets", out.Presets)
			check(out.Head2 == "It would use "+tc.second && out.Diff2, "reorder updates the preview and the saved line", out.Head2)
			check(out.Custom && out.LastPost["preset"] == "", "a tweak makes the situation Custom", out.LastPost)
			check(strings.Contains(out.AdvOff, "Advisor notes are off"), "advisor off by default", out.AdvOff)
			check(out.Notes == 2 && out.LockedDisabled && out.Lockcap == "Not yet earned", "locked Apply greyed with the caption", out.Notes, out.LockedDisabled, out.Lockcap)
			check(!out.UnlockedDisabled && len(out.Applied) == 1 && out.Applied[0]["op"] == "move" && strings.HasPrefix(out.Msg, "Applied: Move"), "earned Apply edits the draft", out.Applied, out.Msg)
			check(len(out.AfterDismiss) == 1 && out.Restore, "dismiss hides the note", out.AfterDismiss)
			check(out.SurvShown && out.Dial == "Cautious,Balanced,Aggressive", "dial words", out.Dial)
			check(out.CautiousPressed == "true" && out.Word == "early", "Cautious sets the sliders", out.CautiousPressed, out.Word)
			check(out.CustomShown && strings.HasPrefix(out.Read, "Reads as") && out.SaveEnabled, "a slider makes the dial Custom", out.Read)
			check(!out.Numbers, "no number on the survival panel")
			check(out.Put["dial"] == "custom" && out.Put["base"] == "cautious" && out.SavedMsg == "Saved.", "Save sends custom on its base", out.Put, out.SavedMsg)
		})
	}
}
