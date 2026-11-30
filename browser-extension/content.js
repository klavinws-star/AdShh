(() => {
  const token=crypto.randomUUID();
  let widget,observer,rootObserver,scheduled,last='',lastSent=0,seq=0,stopped=false;
  function send(state,end=false){
    chrome.runtime.sendMessage({type:'state',state,token,seq:++seq,sentAt:Date.now(),end}).catch(()=>{});
  }
  function read(){
    if(stopped)return;
    const next=document.querySelector('[data-testid="now-playing-widget"]');
    if(next!==widget){
      observer?.disconnect();widget=next;
      if(widget){
        observer=new MutationObserver(schedule);
        observer.observe(widget,{subtree:true,childList:true,attributes:true,attributeFilter:['aria-label','data-testid','href'],characterData:true});
      }
    }
    const adTitle=!!widget?.querySelector('[data-testid="context-item-info-ad-title"]');
    const trackLink=!!widget?.querySelector('a[href^="/track/"],a[href^="https://open.spotify.com/track/"],a[href^="/episode/"],a[href^="https://open.spotify.com/episode/"]');
    const labelValues=widget?[widget.getAttribute('aria-label')||'',...Array.from(widget.querySelectorAll('[aria-label]'),x=>x.getAttribute('aria-label')||'')]:[];
    const state=AdShhRules.classify({present:!!widget,adTitle,trackLink,labelValues});
    if(state!==last||Date.now()-lastSent>=(state==='unknown'?500:5000)){
      last=state;lastSent=Date.now();send(state);
    }
  }
  function schedule(){if(!scheduled&&!stopped)scheduled=setTimeout(()=>{scheduled=null;read();},40);}
  function attachRoot(){
    rootObserver?.disconnect();
    rootObserver=new MutationObserver(()=>{if(!widget?.isConnected)schedule();});
    rootObserver.observe(document.documentElement,{subtree:true,childList:true});
  }
  chrome.runtime.onMessage.addListener((m,s,reply)=>{
    if(m?.type==='probe'){reply({token});return;}
    if(m?.type==='refresh'){last='';read();}
  });
  document.addEventListener('visibilitychange',()=>{last='';read();});
  window.addEventListener('pagehide',()=>{
    stopped=true;clearTimeout(scheduled);scheduled=null;
    observer?.disconnect();rootObserver?.disconnect();widget=null;send('unknown',true);
  });
  window.addEventListener('pageshow',()=>{
    if(stopped){stopped=false;attachRoot();last='';read();}
  });
  attachRoot();read();setInterval(read,500);
})();
