const {test}=require('node:test');
const assert=require('node:assert/strict');
const fs=require('node:fs');
const path=require('node:path');
const root=__dirname;
const manifest=JSON.parse(fs.readFileSync(path.join(root,'manifest.json'),'utf8'));
function asset(relative){
 assert.ok(typeof relative==='string' && relative.length>0);
 const target=path.resolve(root,relative);
 assert.ok(target.startsWith(root+path.sep),relative);
 assert.ok(fs.statSync(target).isFile(),relative);
}
test('manifest points to existing local extension files',()=>{
 asset(manifest.background.service_worker);
 asset(manifest.action.default_popup);
 for(const file of Object.values(manifest.icons))asset(file);
 for(const file of Object.values(manifest.action.default_icon))asset(file);
 for(const script of manifest.content_scripts)for(const file of [...(script.js||[]),...(script.css||[])])asset(file);
});
test('popup scripts and styles exist in source package',()=>{
 const html=fs.readFileSync(path.join(root,manifest.action.default_popup),'utf8');
 for(const match of html.matchAll(/<(?:script|link)[^>]+(?:src|href)="([^"]+)"/g))asset(match[1]);
});
test('extension host access remains limited to Spotify Web',()=>{
 assert.deepEqual(manifest.host_permissions,['https://open.spotify.com/*']);
 for(const script of manifest.content_scripts)assert.deepEqual(script.matches,['https://open.spotify.com/*']);
});