package journal

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

// HTMLOpts are the options of the fight timeline page.
type HTMLOpts struct {
	Title      string
	RefreshSec int     // > 0: the page reloads itself (a followed log)
	Clip       string  // optional clip file name, shown as a note only
	ClipOffset float64 // seconds to add to the virtual time since the first line to get the time in the clip
}

type htmlData struct {
	*FightModel
	Clip       string  `json:"clip,omitempty"`
	ClipOffset float64 `json:"clipOffset"`
}

// HTML writes ONE self-contained page (no network, no external asset): a summary, a fight list, and for the chosen fight a
// scrubbable timeline with lanes, a play cursor and the worst moments. The data is embedded as JSON.
func (fm *FightModel) HTML(w io.Writer, o HTMLOpts) error {
	b, err := json.Marshal(htmlData{fm, o.Clip, o.ClipOffset}) // json escapes < > & so the data cannot close the script tag
	if err != nil {
		return err
	}
	refresh := ""
	if o.RefreshSec > 0 {
		refresh = fmt.Sprintf(`<meta http-equiv="refresh" content="%d">`, o.RefreshSec)
	}
	page := strings.NewReplacer("{{TITLE}}", escHTML(firstOf(o.Title, "Fight trace")), "{{REFRESH}}", refresh, "{{DATA}}", string(b)).Replace(fightPage)
	_, err = io.WriteString(w, page)
	return err
}

func escHTML(s string) string {
	return strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;").Replace(s)
}

const fightPage = `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">{{REFRESH}}
<title>{{TITLE}}</title>
<style>
:root{--bg:#fafafa;--fg:#1b1b1f;--mut:#666;--card:#fff;--line:#d8d8e0;--acc:#2a5bd7;--bad:#c62828;--warn:#e08a00;--ok:#2e7d32;--idle:rgba(198,40,40,.22)}
@media (prefers-color-scheme:dark){:root:not([data-theme=light]){--bg:#15161a;--fg:#e6e6ea;--mut:#9a9aa5;--card:#1e1f25;--line:#34353d;--acc:#7aa2ff;--bad:#ef6a6a;--warn:#f0b04a;--ok:#6ccf7a;--idle:rgba(239,106,106,.28)}}
:root[data-theme=dark]{--bg:#15161a;--fg:#e6e6ea;--mut:#9a9aa5;--card:#1e1f25;--line:#34353d;--acc:#7aa2ff;--bad:#ef6a6a;--warn:#f0b04a;--ok:#6ccf7a;--idle:rgba(239,106,106,.28)}
*{box-sizing:border-box}body{margin:0;padding:12px 16px;background:var(--bg);color:var(--fg);font:14px/1.4 system-ui,sans-serif}
h1{font-size:18px;margin:0 0 4px}h2{font-size:15px;margin:18px 0 6px}.mut{color:var(--mut)}
table{border-collapse:collapse;width:100%}th,td{text-align:left;padding:3px 8px;border-bottom:1px solid var(--line);white-space:nowrap}th{font-weight:600;color:var(--mut)}
td.n,th.n{text-align:right;font-variant-numeric:tabular-nums}.card{background:var(--card);border:1px solid var(--line);border-radius:6px;padding:8px 10px;margin:8px 0;overflow-x:auto}
tr.sel{background:color-mix(in srgb,var(--acc) 18%,transparent)}tr.act{background:color-mix(in srgb,var(--warn) 30%,transparent)}tr.pick{cursor:pointer}
button,select{font:inherit;background:var(--card);color:var(--fg);border:1px solid var(--line);border-radius:4px;padding:3px 9px}button:hover{border-color:var(--acc)}
.bar{display:flex;gap:10px;align-items:center;flex-wrap:wrap;margin:6px 0}input[type=range]{flex:1;min-width:200px}
svg{width:100%;height:auto;display:block;touch-action:none}.lane text{fill:var(--mut);font-size:10px}.lane line.g{stroke:var(--line)}
#tip{position:fixed;pointer-events:none;background:var(--card);border:1px solid var(--line);border-radius:4px;padding:4px 7px;font-size:12px;display:none;max-width:320px;z-index:5}
.log{max-height:260px;overflow:auto}.k{display:inline-block;width:10px;height:10px;border-radius:2px;margin-right:4px;vertical-align:-1px}
.warn{color:var(--warn)}
</style></head><body>
<h1>{{TITLE}}</h1>
<div class="mut" id="sub"></div>
<div id="degraded" class="card warn" hidden></div>
<h2>Summary per hero</h2><div class="card"><table id="sum"></table></div>
<h2>Fights</h2><div class="card log" style="max-height:220px"><table id="fl"></table></div>
<div id="detail">
<h2 id="ftitle"></h2><div class="mut" id="fnote"></div>
<div class="card"><div class="bar"><button id="play">Play</button><button id="rew">|&lt;</button>
<label>speed <select id="speed"><option>0.1</option><option>0.25</option><option>0.5</option><option selected>1</option><option>2</option><option>4</option></select>x</label>
<input type="range" id="scrub" min="0" max="1000" value="0" step="1"><span id="clock" class="mut"></span></div>
<svg id="tl" viewBox="0 0 1000 300" preserveAspectRatio="none"></svg>
<div class="mut" id="legend"></div><div id="now" class="mut"></div></div>
<h2>Decision sequence</h2><div class="card log"><table id="ev"></table></div>
<h2>Worst moments (longest idle with hostiles in range)</h2><div class="card"><table id="worst"></table></div>
<h2>Interruptions by cause</h2><div class="card"><table id="cause"></table></div>
</div>
<div id="tip"></div>
<script id="data" type="application/json">{{DATA}}</script>
<script>
"use strict";
var D=JSON.parse(document.getElementById("data").textContent);
var $=function(i){return document.getElementById(i)};
var cur=0,pos=0,playing=false,last=0,F=null;
var COL={target_acquired:"#2a8f55",target_switch:"#d4a017",target_lost:"#8a6bd1",target_dead:"#2e7d32",preempted_by:"#e08a00",kite:"#d96a2b",wait_cooldown:"#6b7bd1",anim_lock:"#6b7bd1",
 cast_failed:"#c62828",out_of_range:"#c62828",no_los:"#c62828",never_in_range_filter:"#c62828",immune_skip:"#a04a9a",danger_skip:"#a04a9a",no_progress:"#a04a9a",time_cap:"#a04a9a",no_skill:"#a04a9a",no_target:"#8a8a8a",idle:"#c62828"};
function col(c){return COL[c]||"#888"}
function el(t,a,txt){var e=document.createElementNS(t==="svg"||/^(g|line|rect|circle|path|polyline|text|polygon)$/.test(t)?"http://www.w3.org/2000/svg":"http://www.w3.org/1999/xhtml",t);for(var k in a||{})e.setAttribute(k,a[k]);if(txt!=null)e.textContent=txt;return e}
function td(r,v,c){var x=document.createElement("td");if(c)x.className=c;x.textContent=v;r.appendChild(x);return x}
function th(r,v,c){var x=document.createElement("th");if(c)x.className=c;x.textContent=v;r.appendChild(x)}
function s1(ms){return ms==null||ms<0?"-":(ms/1000).toFixed(1)+"s"}
function mmss(ms){var s=Math.max(0,Math.round(ms/1000));return Math.floor(s/60)+":"+("0"+s%60).slice(-2)}
function vclock(f){var v=(f.startMs-D.firstMs)/1000;return mmss(v*1000)}
function clipAt(f,t){if(!D.clip)return"";var v=(f.startMs-D.firstMs+(t||0))/1000+D.clipOffset;return " | clip "+D.clip+" at "+mmss(v*1000)}
function row(tb,vals,cls){var r=document.createElement("tr");if(cls)r.className=cls;vals.forEach(function(v){td(r,v[0],v[1])});tb.appendChild(r);return r}
function head(tb,cols){var r=document.createElement("tr");cols.forEach(function(c){th(r,c[0],c[1])});tb.appendChild(r)}
function init(){
 $("sub").textContent=D.fights.length+" fights"+(D.clip?" | clip note: "+D.clip+" (offset "+D.clipOffset+" s; virtual time since the first log line + offset)":"");
 if(D.degraded){var d=$("degraded");d.hidden=false;d.textContent="DEGRADED: this log has no engage lines (builds from card fighttrace write them). Only the per-fight totals of the older fight.tick lines are shown; there is no timeline, idle time or switch data."}
 var t=$("sum");t.textContent="";
 if(D.degraded){head(t,[["hero"],["fights","n"],["time","n"],["kills","n"],["atk/s","n"],["ticks w/o attack or move","n"],["median 1st attack","n"]]);
  D.summary.forEach(function(s){row(t,[[s.hero],[s.fights,"n"],[s1(s.durMs),"n"],[s.kills,"n"],[s.attacksPerSec.toFixed(2),"n"],[(s.noAttackTickPct||0).toFixed(0)+"%","n"],[s1(s.medianFirstAttackMs),"n"]])})}
 else{head(t,[["hero"],["fights","n"],["time","n"],["kills","n"],["atk/s","n"],["idle w/ hostiles","n"],["switches/min","n"],["thrash /100 sw","n"],["median 1st attack","n"],["worst idle","n"],["adjacent never attacked","n"]]);
  D.summary.forEach(function(s){row(t,[[s.hero],[s.fights,"n"],[s1(s.durMs),"n"],[s.kills,"n"],[s.attacksPerSec.toFixed(2),"n"],[s.idlePct.toFixed(1)+"%","n"],[s.switchesPerMin.toFixed(1),"n"],[s.thrashPer100Switches.toFixed(0),"n"],[s1(s.medianFirstAttackMs),"n"],[s1(s.worstIdleMs),"n"],[s.adjacentNeverAttacked,"n"]])})}
 var fl=$("fl");fl.textContent="";head(fl,[["#","n"],["hero"],["log time"],["time","n"],["kills","n"],["atk/s","n"],["idle","n"],["idle %","n"],["switches","n"],["1st attack","n"],["thrash","n"],["end"]]);
 D.fights.forEach(function(f,i){var r=row(fl,[[i+1,"n"],[f.hero||"?"],[vclock(f)],[s1(f.durMs),"n"],[f.kills,"n"],[f.attacksPerSec.toFixed(2),"n"],[D.degraded?"-":s1(f.idleMs),"n"],[D.degraded?"-":f.idlePct.toFixed(0)+"%","n"],[f.switches,"n"],[s1(f.firstAttackMs),"n"],[f.thrash,"n"],[(f.open?"open ":"")+(f.end||"")]],"pick");
  r.onclick=function(){pick(i,0)};f._row=r});
 var w=$("worst");w.textContent="";head(w,[["fight","n"],["hero"],["at","n"],["idle","n"],["hostiles","n"],["cause"],[""]]);
 D.worst.forEach(function(x){var f=D.fights[x.fight];var r=row(w,[[x.fight+1,"n"],[x.hero||"?"],["+"+s1(x.t),"n"],[s1(x.ms),"n"],[x.hostiles,"n"],[x.cause||"none"]]);var b=document.createElement("button");b.textContent="jump";b.onclick=function(){pick(x.fight,x.t);window.scrollTo(0,$("detail").offsetTop)};var c=document.createElement("td");c.appendChild(b);r.appendChild(c)});
 var h=location.hash.match(/f=(\d+)&t=(\d+)/);
 if(D.fights.length)pick(h?Math.min(+h[1],D.fights.length-1):D.fights.length-1,h?+h[2]:0);else $("detail").hidden=true;
}
function cause(f){var t=$("cause");t.textContent="";head(t,[["cause"],["lines (floor)","n"],["idle","n"]]);
 var ks=Object.keys(f.causes||{}).sort(function(a,b){return f.causes[b].idleMs-f.causes[a].idleMs});ks.forEach(function(k){row(t,[[k],[f.causes[k].lines,"n"],[s1(f.causes[k].idleMs),"n"]])})}
function pick(i,t){cur=i;F=D.fights[i];pos=t||0;playing=false;$("play").textContent="Play";
 D.fights.forEach(function(f){if(f._row)f._row.className=f===F?"pick sel":"pick"});
 $("ftitle").textContent="Fight "+(i+1)+" ("+(F.hero||"?")+", "+s1(F.durMs)+", "+F.kills+" kills)";
 $("fnote").textContent="log time "+vclock(F)+clipAt(F,0)+(F.open?" | still open":"")+(F.suppressed?" | "+F.suppressed+" lines suppressed by the rate limit":"");
 $("scrub").max=Math.max(1,F.durMs);cause(F);
 if(F.degraded){$("tl").style.display="none";$("ev").textContent="";$("legend").textContent="No timeline for a degraded log. Last non-cast reason of the fight: "+(F.lastNoCast||"-")+"; moves "+F.moves+", engage ticks "+F.ticks+".";return}
 $("tl").style.display="";draw();ev();seek(pos)}
var LANES=[["hostiles",20],["target",60],["attacks",100],["yields",140],["idle",190],["hero hp %",230]];
function X(t){return 70+930*(t/Math.max(1,F.durMs))}
function draw(){var s=$("tl");s.textContent="";var ev=F.events,dur=Math.max(1,F.durMs);
 LANES.forEach(function(l,k){var y=l[1];s.appendChild(el("text",{x:2,y:y+14,class:"lane"},l[0]));s.appendChild(el("line",{x1:70,x2:1000,y1:y+30,y2:y+30,stroke:"currentColor","stroke-opacity":.15}))});
 for(var t=0;t<=dur;t+=Math.max(1000,Math.ceil(dur/10/1000)*1000)){s.appendChild(el("line",{x1:X(t),x2:X(t),y1:0,y2:270,stroke:"currentColor","stroke-opacity":.08}));s.appendChild(el("text",{x:X(t)+2,y:290,fill:"currentColor","font-size":10,style:"fill:var(--mut)"},mmss(t)))}
 var mh=1;ev.forEach(function(e){mh=Math.max(mh,e.hostiles)});
 var pts=[],hp=[];ev.forEach(function(e){pts.push(X(e.t)+","+(48-26*e.hostiles/mh));hp.push(X(e.t)+","+(258-26*e.hp/100))});
 if(pts.length){s.appendChild(el("polyline",{points:pts.join(" "),fill:"none",stroke:"var(--acc)","stroke-width":1.5}));s.appendChild(el("polyline",{points:hp.join(" "),fill:"none",stroke:"var(--ok)","stroke-width":1.5}))}
 s.appendChild(el("text",{x:2,y:44,class:"lane"},"max "+mh));
 var segs=[],c=null;ev.forEach(function(e){if(e.code==="target_acquired"||e.code==="target_switch"){if(c)c.to=e.t;c={id:e.id,mon:e.mon,from:e.t,to:F.durMs,tier:e.tier};segs.push(c)}else if((e.code==="target_dead"||e.code==="target_lost")&&c){c.to=e.t;c.end=e.code;c=null}});
 segs.forEach(function(g){var hue=(g.id*47)%360;var r=el("rect",{x:X(g.from),y:68,width:Math.max(1.5,X(g.to)-X(g.from)),height:18,fill:"hsl("+hue+",55%,50%)","fill-opacity":.75});tip(r,function(){return (g.mon||"?")+" #"+g.id+" ("+g.tier+") "+s1(g.from)+" to "+s1(g.to)+(g.end?" "+g.end:"")});s.appendChild(r)});
 ev.forEach(function(e){var x=X(e.t);
  if(e.code==="attack"){s.appendChild(el("line",{x1:x,x2:x,y1:134,y2:134-Math.min(26,6+4*(e.n||1)),stroke:"var(--fg)","stroke-width":1.4}))}
  else if(e.code==="idle"){var r=el("rect",{x:X(e.t-e.ms),y:192,width:Math.max(1.5,X(e.t)-X(e.t-e.ms)),height:22,fill:"var(--bad)","fill-opacity":.55});tip(r,function(){return "idle "+s1(e.ms)+" with "+e.hostiles+" hostiles, cause "+(e.cause||"none")});s.appendChild(r)}
  else if(!/^target_/.test(e.code)){var m=el("polygon",{points:(x-4)+",166 "+(x+4)+",166 "+x+",150",fill:col(e.code)});tip(m,function(){return e.code+(e.sub?":"+e.sub:"")+(e.why?" ("+e.why+")":"")+" at "+s1(e.t)+", "+e.hostiles+" hostiles, hp "+e.hp+"%"+(e.mon?", "+e.mon+" dist "+e.dist:"")});s.appendChild(m)}});
 var cu=el("line",{id:"cu",x1:70,x2:70,y1:0,y2:270,stroke:"var(--warn)","stroke-width":2});s.appendChild(cu);
 s.onclick=function(ev){var r=s.getBoundingClientRect();var x=(ev.clientX-r.left)/r.width*1000;seek(Math.max(0,Math.min(F.durMs,(x-70)/930*F.durMs)))};
 var lg=$("legend");lg.textContent="";["target_switch","preempted_by","kite","wait_cooldown","anim_lock","cast_failed","no_los","out_of_range","immune_skip","never_in_range_filter"].forEach(function(c){var sp=document.createElement("span");sp.style.marginRight="10px";var k=document.createElement("span");k.className="k";k.style.background=col(c);sp.appendChild(k);sp.appendChild(document.createTextNode(c));lg.appendChild(sp)});
}
function ev(){var t=$("ev");t.textContent="";head(t,[["t","n"],["code"],["why / family"],["target"],["dist","n"],["hostiles","n"],["hp","n"],["skill"]]);
 F.events.forEach(function(e){var r=row(t,[["+"+s1(e.t),"n"],[e.code+(e.code==="attack"?" x"+(e.n||1):e.code==="idle"?" "+s1(e.ms):"")],[(e.sub||"")+(e.why?" "+e.why:"")+(e.cause?" "+e.cause:"")],[e.mon?e.mon+" #"+e.id:""],[e.dist||"","n"],[e.hostiles,"n"],[e.hp,"n"],[e.skill||""]],"pick");r.style.color=e.code==="attack"?"var(--mut)":"";r.onclick=function(){seek(e.t)};e._row=r})}
function seek(t){pos=Math.max(0,Math.min(F.durMs,t));$("scrub").value=pos;var c=$("cu");if(c){c.setAttribute("x1",X(pos));c.setAttribute("x2",X(pos))}
 var a=null,hs=0,hp=0;F.events.forEach(function(e){if(e._row)e._row.className=e._row.className.replace(" act","");if(e.t<=pos){a=e}});
 if(a&&a._row){a._row.className+=" act";var box=a._row.closest(".log");if(box&&(playing)){box.scrollTop=a._row.offsetTop-box.clientHeight/2}}
 $("clock").textContent="+"+s1(pos)+" / "+s1(F.durMs)+clipAt(F,pos);
 $("now").textContent=a?"at the cursor: "+a.code+(a.sub?":"+a.sub:"")+", "+a.hostiles+" hostiles in range, hp "+a.hp+"%"+(a.mon?", target "+a.mon:""):"";
 try{history.replaceState(null,"","#f="+cur+"&t="+Math.round(pos))}catch(e){}}
function tick(ts){if(!playing)return;var dt=ts-last;last=ts;seek(pos+dt*parseFloat($("speed").value));if(pos>=F.durMs){playing=false;$("play").textContent="Play";return}requestAnimationFrame(tick)}
$("play").onclick=function(){if(!F||F.degraded)return;playing=!playing;$("play").textContent=playing?"Pause":"Play";if(playing){if(pos>=F.durMs)pos=0;last=performance.now();requestAnimationFrame(tick)}};
$("rew").onclick=function(){if(F)seek(0)};$("scrub").oninput=function(){seek(+this.value)};
function tip(n,f){var T=$("tip");n.onmousemove=function(e){T.style.display="block";T.textContent=f();T.style.left=Math.min(window.innerWidth-330,e.clientX+12)+"px";T.style.top=(e.clientY+14)+"px"};n.onmouseleave=function(){T.style.display="none"}}
init();
</script></body></html>
`
