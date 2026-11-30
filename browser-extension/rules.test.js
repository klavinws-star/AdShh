const test=require('node:test'),assert=require('node:assert/strict'),r=require('./rules.js');
const base={url:'https://open.spotify.com/',mutedInfo:{muted:false}};
test('explicit ad and no generic track-title match',()=>{assert.equal(r.classify({present:true,adTitle:false,labelValues:['Реклама'],trackLink:false}),'ad');assert.equal(r.classify({present:true,adTitle:false,labelValues:['Advertisement'],trackLink:true}),'music');assert.equal(r.classify({present:true,adTitle:false,labelValues:[],trackLink:false}),'unknown')});
test('never mute a non-Spotify tab',()=>{assert.equal(r.decide({...base,url:'https://open.spotify.com.example.com/'},'ad',true,'ours'),null);assert.equal(r.decide(base,'ad',true,'ours'),true)});
test('only restore own mute, including navigation away',()=>{const own={...base,mutedInfo:{muted:true,reason:'extension',extensionId:'ours'}};assert.equal(r.decide(own,'music',true,'ours'),false);assert.equal(r.decide({...own,url:'https://example.com'},'ad',true,'ours'),false);assert.equal(r.decide({...base,mutedInfo:{muted:true,reason:'user'}},'music',true,'ours'),null);assert.equal(r.decide({...base,mutedInfo:{muted:true,reason:'extension',extensionId:'other'}},'music',false,'ours'),null)});
test('short unknown gap preserves ad mute, but cannot extend it indefinitely',()=>{
 assert.equal(r.effectiveState('unknown',1000,1500),'ad');
 assert.equal(r.effectiveState('unknown',1000,2999),'ad');
 assert.equal(r.effectiveState('unknown',1000,3000),'unknown');
 assert.equal(r.effectiveState('unknown',null,1500),'unknown');
 assert.equal(r.effectiveState('music',1000,1500),'music');
 assert.equal(r.effectiveState('ad',null,1500),'ad');
 assert.equal(r.effectiveState('unknown',2000,1500),'unknown');
});
test('unknown grace cannot initiate a new mute and stop clears it',()=>{
 const ad=r.transition(null,'ad',1000,false);
 const gap=r.transition(ad,'unknown',6000,false);
 assert.equal(gap.state,'ad'); assert.equal(gap.gapStart,6000);
 const repeated=r.transition(gap,'unknown',7500,false);
 assert.equal(repeated.gapStart,6000);
 assert.equal(r.transition(repeated,'unknown',8000,false).state,'unknown');
 assert.equal(r.transition(gap,'unknown',6500,true).state,'unknown');
 assert.equal(r.transition(gap,'music',6500,false).state,'music');
 assert.equal(r.decide(base,gap.state,true,'ours',true),null);
 const own={...base,mutedInfo:{muted:true,reason:'extension',extensionId:'ours'}};
 assert.equal(r.decide(own,gap.state,true,'ours',true),null);
 assert.equal(r.decide(own,gap.state,false,'ours',true),false);
});
