const test=require('node:test'),assert=require('node:assert/strict'),vm=require('node:vm'),fs=require('node:fs');
const source=fs.readFileSync(__dirname+'/background.js','utf8'),rules=require('./rules.js');
function harness(){
 let now=100000,token='a',alarm=null;
 const session={},local={enabled:true},writes=[],reports=[];
 const tab={id:1,url:'https://open.spotify.com/',mutedInfo:{muted:false}};
 const clone=x=>structuredClone(x);
 const area=obj=>({get:async k=>typeof k==='string'?{[k]:clone(obj[k])}:{...k,...clone(obj)},set:async v=>Object.assign(obj,clone(v)),remove:async k=>{delete obj[k]}});
 const event=()=>({listeners:[],addListener(fn){this.listeners.push(fn)},fn(...a){let handled=false;for(const fn of this.listeners){if(fn(...a)===true)handled=true}return handled}});
 let events;
 function start(){
  events={msg:event(),updated:event(),removed:event(),alarm:event(),startup:event(),installed:event()};
  const chrome={storage:{local:area(local),session:area(session)},
   runtime:{id:'ours',sendNativeMessage:async(host,m)=>{reports.push({host,m:clone(m)});return {ok:true}},getURL:x=>'extension://ours/'+x,onMessage:events.msg,onStartup:events.startup,onInstalled:events.installed},
   tabs:{get:async()=>clone(tab),query:async q=>q.muted?(tab.mutedInfo.muted?[clone(tab)]:[]):[clone(tab)],
    update:async(n,v)=>{writes.push(v.muted);tab.mutedInfo={muted:v.muted,reason:'extension',extensionId:'ours'};return clone(tab);},
    sendMessage:async(n,m)=>m.type==='probe'?{token}:null,onUpdated:events.updated,onRemoved:events.removed},
   alarms:{get:async()=>alarm,create:async()=>{alarm={name:'lease'}},onAlarm:events.alarm}};
  vm.runInNewContext(source,{chrome,AdShhRules:rules,importScripts(){},Date:{now:()=>now},setTimeout:()=>1,clearTimeout(){}});
 }
 function message(m,s){return new Promise(resolve=>{if(!events.msg.fn(m,s,resolve))resolve({ok:false})});}
 function state(raw,seq,doc=token,end=false){return message({type:'state',state:raw,token:doc,seq,sentAt:now,end},{tab:{id:1},url:'https://open.spotify.com/',frameId:0,documentId:doc,documentLifecycle:'active'});}
 function toggle(enabled){return message({type:'toggle',enabled},{url:'extension://ours/popup.html'});}
 const flush=()=>new Promise(r=>setImmediate(r));
 start();
 return {tab,session,writes,state,toggle,flush,reports,local,desktop:enabled=>message({type:"desktopIntegration",enabled},{url:"extension://ours/popup.html"}),restart:start,advance:ms=>{now+=ms},setToken:x=>{token=x},
  updated:change=>events.updated.fn(1,change,clone(tab)),alarm:()=>events.alarm.fn({name:'lease'})};
}

test('manual unmute survives worker restart',async()=>{
 const h=harness();assert.equal((await h.state('ad',1)).ok,true);assert.equal(h.tab.mutedInfo.muted,true);
 h.tab.mutedInfo={muted:false,reason:'user'};h.updated({mutedInfo:h.tab.mutedInfo});await h.flush();
 h.restart();await h.state('ad',2);assert.equal(h.tab.mutedInfo.muted,false);
 await h.state('music',3);await h.state('ad',4);assert.equal(h.tab.mutedInfo.muted,true);
});
test('new document rejects stale state and old pagehide',async()=>{
 const h=harness();await h.state('ad',1);h.setToken('b');
 assert.equal((await h.state('music',1,'b')).ok,true);assert.equal(h.tab.mutedInfo.muted,false);
 assert.equal((await h.state('ad',2,'a')).ok,false);assert.equal(h.tab.mutedInfo.muted,false);
 await h.state('ad',2,'b');assert.equal((await h.state('unknown',3,'a',true)).ok,false);
 assert.equal(h.tab.mutedInfo.muted,true);
});
test('expired unknown lease restores after restart',async()=>{
 const h=harness();await h.state('ad',1);await h.state('unknown',2);
 assert.equal(h.tab.mutedInfo.muted,true);h.restart();h.advance(2100);h.alarm();await h.flush();
 assert.equal(h.tab.mutedInfo.muted,false);
});
test('disable restores owned mute but not manual mute',async()=>{
 const h=harness();await h.state('ad',1);assert.equal((await h.toggle(false)).ok,true);
 assert.equal(h.tab.mutedInfo.muted,false);await h.state('ad',2);assert.equal(h.tab.mutedInfo.muted,false);
 h.tab.mutedInfo={muted:true,reason:'user'};await h.toggle(false);assert.equal(h.tab.mutedInfo.muted,true);
});
test('navigation clears own mute and expired heartbeat cannot re-mute',async()=>{
 const h=harness();await h.state('ad',1);h.tab.url='https://example.com';h.updated({url:h.tab.url});await h.flush();
 assert.equal(h.tab.mutedInfo.muted,false);assert.equal((await h.state('ad',2)).ok,false);
});
test('duplicate sequence cannot overwrite newer music state',async()=>{
 const h=harness();await h.state('music',5);assert.equal((await h.state('ad',4)).ok,false);
 assert.equal(h.tab.mutedInfo.muted,false);
});


test('desktop reporting is opt-in and sends only aggregate data',async()=>{
 const h=harness();h.alarm();await h.flush();assert.equal(h.reports.length,0);
 await h.state('ad',1);
 assert.equal((await h.desktop(true)).ok,true);
 assert.deepEqual(h.reports[0],{host:'com.adshh.status',m:{version:1,enabled:true,tabs:1,muted:1}});
 assert.equal(h.local.desktopConnected,true);
 await h.desktop(false);h.alarm();await h.flush();assert.equal(h.reports.length,1);
});