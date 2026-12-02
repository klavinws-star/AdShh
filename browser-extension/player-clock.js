const AdShhClock=(()=>{
function valid(s){return s?.state==='music'&&typeof s.trackId==='string'&&s.trackId!==''&&Number.isFinite(s.current)&&Number.isFinite(s.duration)&&s.current>=0&&s.duration>0}
function value(clock,now){if(!clock)return null;return Math.min(clock.duration,clock.base+(clock.playing?Math.max(0,Math.min(1.3,(now-clock.at)/1000)):0))}
function update(old,s,now,tabId){if(!valid(s))return null;const fresh={id:s.trackId,tabId,duration:s.duration,raw:s.current,base:Math.min(s.current,s.duration),at:now,playing:s.playing===true};if(!old||old.id!==fresh.id||old.tabId!==tabId||old.duration!==fresh.duration||!old.playing||!fresh.playing)return fresh;if(now<old.at)return fresh;if(old.raw===fresh.raw)return old;const predicted=value(old,now);if(Math.abs(predicted-fresh.raw)<=1.25&&fresh.raw>=old.raw&&fresh.raw-old.raw<=2){fresh.base=Math.min(fresh.duration,Math.max(fresh.raw,Math.min(predicted,fresh.raw+.8)))}return fresh}
function sameTarget(a,b){return !!a&&!!b&&a.id===b.id&&a.tabId===b.tabId}
return {update,value,sameTarget}
})();if(typeof module!=='undefined')module.exports=AdShhClock;