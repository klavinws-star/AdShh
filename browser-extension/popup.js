const toggle=document.querySelector('#toggle'),status=document.querySelector('#status');
(async()=>{toggle.checked=(await chrome.storage.local.get({enabled:false})).enabled===true})();
toggle.addEventListener('change',async()=>{toggle.disabled=true;try{const r=await chrome.runtime.sendMessage({type:'toggle',enabled:toggle.checked});status.textContent=r?.ok?'Настройка сохранена':'Не удалось применить';}catch{status.textContent='Не удалось применить'}finally{toggle.checked=(await chrome.storage.local.get({enabled:false})).enabled===true;toggle.disabled=false}});

const desktop=document.querySelector('#desktop'),connection=document.querySelector('#connection');
async function desktopState(){
 const p=await chrome.storage.local.get({desktopIntegration:false,desktopConnected:false});
 desktop.checked=p.desktopIntegration===true;
 connection.textContent=!desktop.checked?'Локальная связь отключена':p.desktopConnected?'Последний отчёт доставлен':'Ожидание связи с AdShh';
}
desktop.addEventListener('change',async()=>{
 desktop.disabled=true;
 try{await chrome.runtime.sendMessage({type:'desktopIntegration',enabled:desktop.checked});}
 catch{connection.textContent='Не удалось изменить настройку';}
 finally{desktop.disabled=false;await desktopState();}
});
desktopState();
chrome.storage.onChanged.addListener((changes,area)=>{if(area==='local'&&(changes.desktopConnected||changes.desktopIntegration))desktopState();});
