importScripts('rules.js');
const id=chrome.runtime.id, queues=new Map(), gapTimers=new Map();
let toggleQueue=Promise.resolve();
const key=n=>'lease:'+n;
async function enabled(){return (await chrome.storage.local.get({enabled:false})).enabled===true;}
async function load(n){return (await chrome.storage.session.get(key(n)))[key(n)]||null;}
async function store(n,v){if(v)await chrome.storage.session.set({[key(n)]:v});else await chrome.storage.session.remove(key(n));}
function serial(n,fn){
 const next=(queues.get(n)||Promise.resolve()).catch(()=>{}).then(fn);
 queues.set(n,next);const cleanup=()=>{if(queues.get(n)===next)queues.delete(n);};
 next.then(cleanup,cleanup);return next;
}
async function apply(n,lease,forceOff=false,restoreOnly=false){
 const tab=await chrome.tabs.get(n).catch(()=>null);if(!tab)return;
 const now=Date.now(),on=!forceOff&&await enabled();
 const state=lease&&now>=lease.at&&now-lease.at<=90000?AdShhRules.effectiveState(lease.raw,lease.gapStart,now):'unknown';
 const action=AdShhRules.decide(tab,state,on,id,lease?.raw==='unknown');
 if(action===true&&(restoreOnly||lease?.manual))return;
 if(action!==null)await chrome.tabs.update(n,{muted:action});
}
function clearGap(n){clearTimeout(gapTimers.get(n));gapTimers.delete(n);}
function scheduleGap(n,lease){
 clearGap(n);if(lease.raw!=='unknown'||lease.state!=='ad')return;
 const delay=Math.max(0,2000-(Date.now()-lease.gapStart));
 gapTimers.set(n,setTimeout(()=>{
  gapTimers.delete(n);
  serial(n,async()=>{const v=await load(n);if(v?.token===lease.token&&v.raw==='unknown'&&v.gapStart===lease.gapStart)await apply(n,v);}).catch(()=>{});
 },delay+20));
}

async function acceptState(n,m,s){
 const tab=await chrome.tabs.get(n).catch(()=>null);
 if(!tab||!AdShhRules.spotifyURL(tab.url))return false;
 const prior=await load(n),now=Date.now();
 if(now-m.sentAt>10000||m.sentAt>now+1000)return false;
 const document=s.documentId||'',same=prior?.token===m.token&&prior?.document===document;
 if(m.end===true){
  if(!same||m.seq<=prior.seq)return false;
  clearGap(n);await store(n,null);await apply(n,null,true);return true;
 }
 if(s.documentLifecycle&&s.documentLifecycle!=='active')return false;
 if(!same){
  const probe=await chrome.tabs.sendMessage(n,{type:'probe'},{frameId:0}).catch(()=>null);
  if(probe?.token!==m.token)return false;
 }else if(m.seq<=prior.seq)return false;
 const lease=AdShhRules.transition(same?prior:null,m.state,now,false);
 Object.assign(lease,{token:m.token,document,seq:m.seq,manual:!!(same&&prior.manual&&lease.state==='ad')});
 await store(n,lease);await apply(n,lease);scheduleGap(n,lease);return true;
}
async function sweep(forceOff=false){
 for(const tab of await chrome.tabs.query({muted:true})){
  if(tab.mutedInfo?.extensionId!==id)continue;
  await serial(tab.id,async()=>apply(tab.id,await load(tab.id),forceOff,true));
 }
}
chrome.runtime.onMessage.addListener((m,s,reply)=>{
 if(m?.type==='state'&&s.tab?.id!==undefined&&s.frameId===0&&AdShhRules.spotifyURL(s.url)&&
 ['ad','music','unknown'].includes(m.state)&&typeof m.token==='string'&&m.token.length>0&&m.token.length<=80&&
 Number.isSafeInteger(m.seq)&&m.seq>0&&Number.isFinite(m.sentAt)){
  serial(s.tab.id,()=>acceptState(s.tab.id,m,s)).then(ok=>reply({ok}),()=>reply({ok:false}));return true;
 }
 if(m?.type==='toggle'&&s.url===chrome.runtime.getURL('popup.html')&&typeof m.enabled==='boolean'){
  toggleQueue=toggleQueue.catch(()=>{}).then(async()=>{
   await chrome.storage.local.set({enabled:m.enabled});
   if(!m.enabled){await Promise.allSettled([...queues.values()]);await sweep(true);}
   else for(const tab of await chrome.tabs.query({url:'https://open.spotify.com/*'}))
    chrome.tabs.sendMessage(tab.id,{type:'refresh'},{frameId:0}).catch(()=>{});
  });toggleQueue.then(()=>reply({ok:true}),()=>reply({ok:false}));return true;
 }
});

chrome.tabs.onUpdated.addListener((n,change,tab)=>{
 if(change.status==='loading'||(change.url&&!AdShhRules.spotifyURL(change.url))){
  serial(n,async()=>{const lease=await load(n);if(!lease&&tab.mutedInfo?.extensionId!==id)return;
   clearGap(n);await store(n,null);await apply(n,null,true);
  }).catch(()=>{});
 }else if(change.mutedInfo?.reason==='user'&&!change.mutedInfo.muted){
  serial(n,async()=>{const v=await load(n);if(v?.state==='ad'){v.manual=true;await store(n,v);}}).catch(()=>{});
 }
});
chrome.tabs.onRemoved.addListener(n=>{serial(n,async()=>{clearGap(n);await store(n,null);}).catch(()=>{});});
async function ensureAlarm(){if(!await chrome.alarms.get('lease'))await chrome.alarms.create('lease',{periodInMinutes:0.5});}
chrome.alarms.onAlarm.addListener(a=>{if(a.name==='lease')sweep().catch(()=>{});});
chrome.runtime.onStartup.addListener(()=>{ensureAlarm().then(()=>sweep()).catch(()=>{});});
chrome.runtime.onInstalled.addListener(()=>{ensureAlarm().then(()=>sweep()).catch(()=>{});});
ensureAlarm().catch(()=>{});


const BRIDGE_HOST='com.adshh.status';
let bridgeSending=false,bridgeLast=0;
async function reportDesktop(force=false){
 if(bridgeSending||(!force&&Date.now()-bridgeLast<15000))return;
 bridgeSending=true;
 try{
  const prefs=await chrome.storage.local.get({desktopIntegration:false,enabled:false});
  if(!prefs.desktopIntegration)return;
  bridgeLast=Date.now();
  const tabs=await chrome.tabs.query({url:'https://open.spotify.com/*'});
  const muted=tabs.filter(t=>t.mutedInfo?.muted&&t.mutedInfo?.extensionId===id).length;
  const reply=await chrome.runtime.sendNativeMessage(BRIDGE_HOST,{version:1,enabled:prefs.enabled===true,tabs:tabs.length,muted});
  await chrome.storage.local.set({desktopConnected:reply?.ok===true});
 }catch{
  await chrome.storage.local.set({desktopConnected:false}).catch(()=>{});
 }finally{bridgeSending=false;}
}
chrome.alarms.onAlarm.addListener(a=>{if(a.name==='lease')reportDesktop(true);});
chrome.runtime.onStartup.addListener(()=>reportDesktop(true));
chrome.runtime.onInstalled.addListener(()=>reportDesktop(true));
chrome.runtime.onMessage.addListener((m,s,reply)=>{
 if(m?.type!=='desktopIntegration'||s.url!==chrome.runtime.getURL('popup.html')||typeof m.enabled!=='boolean')return;
 (async()=>{
  await chrome.storage.local.set({desktopIntegration:m.enabled,desktopConnected:false});
  if(m.enabled)await reportDesktop(true);
  reply({ok:true});
 })().catch(()=>reply({ok:false}));
 return true;
});
