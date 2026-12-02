const $=id=>document.getElementById(id);
const toggle=$('toggle'),desktop=$('desktop'),status=$('status');
let pending=false,noticeTimer;
function notice(message){status.textContent=message;clearTimeout(noticeTimer);noticeTimer=setTimeout(()=>status.textContent='Локальная обработка',3500)}
async function render(){try{
const p=await chrome.storage.local.get({enabled:false,desktopIntegration:false,desktopConnected:false});
const tabs=await chrome.tabs.query({url:'https://open.spotify.com/*'});
const muted=tabs.filter(t=>t.mutedInfo?.muted&&t.mutedInfo?.extensionId===chrome.runtime.id).length;
if(!pending){toggle.checked=p.enabled===true;desktop.checked=p.desktopIntegration===true}
$('tabCount').textContent=tabs.length;$('muteCount').textContent=muted;
const state=!p.enabled?'off':muted?'muted':tabs.length?'on':'idle'; $('stateChip').dataset.state=state; document.querySelector('.hero').dataset.state=state; $('muteCount').dataset.active=String(muted>0);
$('stateChipText').textContent=!p.enabled?'На паузе':muted?'Реклама заглушена':tabs.length?'Защита включена':'Ожидание Spotify';
$('heroDesc').textContent=!p.enabled?'Автозаглушение выключено':muted?'Рекламный звук отключён':tabs.length?'Следим за Spotify Web':'Ожидаем вкладку Spotify';
$('connection').textContent=!p.desktopIntegration?'Локальная связь отключена':p.desktopConnected?'Последний отчёт доставлен':'Ожидаем ответ приложения';
}catch{notice('Не удалось получить статус')}}
async function change(input,type){pending=true;toggle.disabled=desktop.disabled=true;try{const r=await chrome.runtime.sendMessage({type,enabled:input.checked});notice(r?.ok?'Настройка сохранена':'Не удалось применить')}catch{notice('Не удалось применить')}finally{pending=false;toggle.disabled=desktop.disabled=false;await render()}}
toggle.addEventListener('change',()=>change(toggle,'toggle'));
desktop.addEventListener('change',()=>change(desktop,'desktopIntegration'));
$('openSpotify').addEventListener('click',async()=>{try{const tabs=await chrome.tabs.query({url:'https://open.spotify.com/*'});if(tabs.length){await chrome.tabs.update(tabs[0].id,{active:true});await chrome.windows.update(tabs[0].windowId,{focused:true})}else await chrome.tabs.create({url:'https://open.spotify.com/'});window.close()}catch{notice('Не удалось открыть Spotify')}});
chrome.storage.onChanged.addListener((_,area)=>{if(area==='local')render()});chrome.tabs.onUpdated.addListener(()=>render());chrome.tabs.onRemoved.addListener(()=>render());chrome.tabs.onCreated.addListener(()=>render());render();setInterval(render,1500);