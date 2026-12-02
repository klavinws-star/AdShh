const {test}=require('node:test'),assert=require('node:assert/strict'),C=require('./player-clock');
const sample=(current,over={})=>({state:'music',trackId:'/track/a',current,duration:180,playing:true,...over});
test('repeated samples do not reset progress',()=>{let c=C.update(null,sample(10),0,1);const v=C.value(c,950);c=C.update(c,sample(10),950,1);assert.equal(C.value(c,950),v);assert.equal(C.value(c,5000),11.3)});
test('normal samples stay continuous, large seeks reset',()=>{let c=C.update(null,sample(10),0,1);c=C.update(c,sample(11),1150,1);assert.ok(C.value(c,1150)>=11);c=C.update(c,sample(60),1200,1);assert.equal(C.value(c,1200),60)});
test('pause, new track and different tab reset time base',()=>{let c=C.update(null,sample(10),0,1);c=C.update(c,sample(10,{playing:false}),900,1);assert.equal(C.value(c,5000),10);c=C.update(c,sample(3,{trackId:'/track/b'}),5000,1);assert.equal(C.value(c,5000),3);c=C.update(c,sample(50,{trackId:'/track/b'}),5100,2);assert.equal(C.value(c,5100),50)});
test('ad, missing track and unknown duration clear clock',()=>{const c=C.update(null,sample(10),0,1);for(const s of [{state:'ad'},null,sample(10,{trackId:''}),sample(10,{duration:null})])assert.equal(C.update(c,s,10,1),null)});
test('progress never exceeds duration; commands require same tab and track',()=>{const c=C.update(null,sample(179),0,1);assert.equal(C.value(c,2000),180);assert.equal(C.sameTarget({id:'a',tabId:1},{id:'a',tabId:1}),true);assert.equal(C.sameTarget({id:'a',tabId:1},{id:'a',tabId:2}),false);assert.equal(C.sameTarget({id:'a',tabId:1},{id:'b',tabId:1}),false);assert.equal(C.sameTarget(null,{id:'a',tabId:1}),false)});
test('backward clock adjustment resets the interpolation base',()=>{
 let c=C.update(null,sample(10),10000,1);
 c=C.update(c,sample(10),1000,1);
 assert.equal(C.value(c,2000),11);
});