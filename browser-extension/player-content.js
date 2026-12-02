(()=>{if(window.__adshhPlayerAttached)return;window.__adshhPlayerAttached=true;
const q=(s,r=document)=>r?.querySelector(s),text=e=>e?.textContent?.trim()||'';
const widget=()=>q('[data-testid="now-playing-widget"]');
const bar=()=>q('[data-testid="playback-progressbar"]');
const button=n=>q('[data-testid="'+n+'"]');
const names={previous:'control-button-skip-back',play:'control-button-playpause',next:'control-button-skip-forward',shuffle:'control-button-shuffle',repeat:'control-button-repeat'};
const volumeRange=()=>q('[data-testid="volume-bar"] input[type="range"]')||q('input[data-testid="volume-bar"]');
function likedButton(){const w=widget(); if(!w)return null;return [...w.querySelectorAll('button[aria-label]')].find(b=>/^(add to liked songs|remove from liked songs|добавить в любимые треки|удалить из любимых треков|добавить в понравившиеся треки|удалить из понравившихся треков)$/iu.test(b.getAttribute('aria-label')||''))||null;}
function rangeValue(r){if(!r||r.disabled)return null;const min=Number(r.min||0),max=Number(r.max||100),v=Number(r.value);return max>min&&Number.isFinite(v)?Math.max(0,Math.min(1,(v-min)/(max-min))):null;}
function setRange(r,v){const min=Number(r.min||0),max=Number(r.max||100);Object.getOwnPropertyDescriptor(HTMLInputElement.prototype,'value').set.call(r,String(min+(max-min)*v));r.dispatchEvent(new Event('input',{bubbles:true}));r.dispatchEvent(new Event('change',{bubbles:true}));}
const time=s=>{const a=String(s).trim().split(':');return a.length>=2&&a.every(x=>/^\d+$/.test(x))?a.reduce((n,x)=>n*60+Number(x),0):null};
function snapshot(){const w=widget(),link=q('a[href^="/track/"],a[href^="/episode/"],a[href^="https://open.spotify.com/track/"],a[href^="https://open.spotify.com/episode/"]',w);
const state=AdShhRules.classify({present:!!w,adTitle:!!q('[data-testid="context-item-info-ad-title"]',w),trackLink:!!link,labelValues:w?[w.getAttribute('aria-label')||'',...Array.from(w.querySelectorAll('[aria-label]'),x=>x.getAttribute('aria-label')||'')]:[]});
if(state!=='music')return {state};
const title=text(q('[data-testid="context-item-link"]',w))||text(link);
const artist=Array.from(w.querySelectorAll('a[href^="/artist/"],a[href^="https://open.spotify.com/artist/"]')).map(text).filter(Boolean).join(', ');
const img=q('img',w),cover=img?.currentSrc||img?.src||'';
const progress=bar(),range=q('input[type="range"]',progress);
const current=time(text(q('[data-testid="playback-position"]'))),duration=time(text(q('[data-testid="playback-duration"]')));
const playback=button(names.play),label=playback?.getAttribute('aria-label')||'';
const playing=/pause|пауза|приостанов|paus/i.test(label)?true:/play|воспроизвести|играть|abspielen/i.test(label)?false:null;
const like=likedButton(); const trackId=link.getAttribute('href')||''; const pressed=n=>{const v=button(names[n])?.getAttribute('aria-pressed');return v==='true'?true:v==='false'?false:null}; return {state,trackId,title,artist,cover,current,duration,playing,shuffle:pressed('shuffle'),repeat:pressed('repeat'),volume:rangeValue(volumeRange()),liked:like?/^(remove|удалить)/iu.test(like.getAttribute('aria-label')):null,seek:!!range&&!range.disabled&&duration>0,controls:Object.fromEntries(Object.entries(names).map(([k,v])=>[k,!!button(v)&&!button(v).disabled&&button(v).getAttribute('aria-disabled')!=='true']))};}
chrome.runtime.onMessage.addListener((m,s,reply)=>{if(s.id!==chrome.runtime.id||s.url!==chrome.runtime.getURL('popup.html'))return;if(m?.type==='playerSnapshot'){reply(snapshot());return;}
if(m?.type!=='playerControl')return;const p=snapshot();if(p.state!=='music'||!p.trackId||m.trackId!==p.trackId){reply({ok:false});return;}
if(Object.hasOwn(names,m.action)&&p.controls[m.action]){button(names[m.action]).click();reply({ok:true});return;}
if(m.action==='like'&&p.liked!==null){likedButton()?.click();reply({ok:true});return;}
if(m.action==='volume'&&p.volume!==null&&Number.isFinite(m.value)&&m.value>=0&&m.value<=1){setRange(volumeRange(),m.value);reply({ok:true});return;}
if(m.action==='seek'&&p.seek&&Number.isFinite(m.value)&&m.value>=0&&m.value<=1){const r=q('input[type="range"]',bar()),min=Number(r.min||0),max=Number(r.max||100);Object.getOwnPropertyDescriptor(HTMLInputElement.prototype,'value').set.call(r,String(min+(max-min)*m.value));r.dispatchEvent(new Event('input',{bubbles:true}));r.dispatchEvent(new Event('change',{bubbles:true}));reply({ok:true});return;}reply({ok:false});});})();