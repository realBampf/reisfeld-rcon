import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
let counter = 0;
async function setup() {
    globalThis.window = {};
    const nodes = new Map();
    for (const id of ['v4mLive','v4mRotation','v4mPreview','v4mEvents','v4mStart','v4mEnd','v4mNotice','vote4mapPage']) nodes.set(id, {innerHTML:'',textContent:''});
    globalThis.document = {getElementById: id => nodes.get(id) || null};
    const source = fs.readFileSync(new URL('../js/components/vote4map.js', import.meta.url), 'utf8').replace(/^import .*;\r?\n/gm, '');
    const i18nImport = `import { I18n } from '${new URL('../js/core/i18n.js', import.meta.url).href}';\n`;
    const module = await import('data:text/javascript;base64,' + Buffer.from(i18nImport + source + `\n//${counter++}`).toString('base64'));
    return {...module, nodes};
}
const sample = () => ({status:'active',error:'',reason:'',updatedAt:'2026-12-09T10:00:00Z',serverTime:'2026-12-09T10:00:00Z',current:'a',next:'b',players:40,startIn:0,participation:2.5,leader:'b',sequenceWritesAllowed:false,events:[],preview:[],rotation:[{id:'a',name:'Current',played:1,lastPlayed:'2026-12-09T09:00:00Z',roundsAgo:0,wins:0,nominations:0,averageShare:0,priority:10,status:'current',reason:'Always excluded'},{id:'b',name:'<img src=x onerror=alert(1)>',played:0,roundsAgo:10,wins:0,nominations:3,lastNominated:'2026-12-09T09:00:00Z',averageShare:25,priority:100,status:'guaranteed',reason:'Oldest'}],ballot:{status:'active',ends:'2026-12-09T10:05:00Z',candidates:[{id:'b',name:'<img src=x onerror=alert(1)>'}],total:1,counts:[1]}});
test('vote4map renders real vote shares, write gate and escaped names', async () => {
    const {Vote4MapComponent:panel,nodes,countdown} = await setup();
    panel.data=sample();panel.receivedAt=Date.now();panel.renderLive();panel.renderRotation();
    assert.match(nodes.get('v4mLive').innerHTML,/100\.0 %/);
    assert.match(nodes.get('v4mLive').innerHTML,/Schreibzugriff gesperrt/);
    assert.match(nodes.get('v4mLive').innerHTML,/&lt;img/);
    assert.doesNotMatch(nodes.get('v4mRotation').innerHTML,/<img/);
    assert.match(nodes.get('v4mRotation').innerHTML,/Garantierter Abstimmungsplatz/);
    assert.equal(countdown(null),'Unbekannt');assert.equal(countdown(61),'1:01');assert.equal(countdown(-5),'0:00');
});
test('failed actions display an error and never claim success', async () => {
    const {Vote4MapComponent:panel,nodes}=await setup();
    globalThis.fetch=async()=>({ok:false,json:async()=>({error:'Mapsequence not confirmed'})});
    await panel.action({action:'finish'});
    assert.equal(nodes.get('v4mNotice').textContent,'Mapsequence not confirmed');
});
test('requests use authenticated suite routes and late responses cannot overwrite another page', async () => {
    const {Vote4MapComponent:panel,nodes}=await setup();
    let finish,request;
    globalThis.fetch=(url,options)=>{request={url,options};return new Promise(resolve=>{finish=resolve;});};
    const loading=panel.refresh(0,true);panel.generation=1;
    finish({ok:true,json:async()=>sample()});await loading;
    assert.equal(panel.data,null);assert.equal(nodes.get('v4mLive').innerHTML,'');
    assert.equal(request.url,'/api/v2/vote4map');assert.equal(request.options.credentials,'include');
});
test('German statuses and compound rotation reasons are localized without changing source data', async () => {
    const {Vote4MapComponent:panel,nodes}=await setup();
    panel.data=sample();panel.data.reason='Minimum player count not reached';
    panel.data.rotation[1].reason='Never observed playing; highest absence tier; guaranteed oldest-priority ballot place';
    panel.data.rotation[1].priority=1010.123456;
    const before=JSON.stringify(panel.data);
    panel.renderLive();panel.renderRotation();
    assert.match(nodes.get('v4mLive').innerHTML,/Mindestspieleranzahl noch nicht erreicht/);
    assert.match(nodes.get('v4mRotation').innerHTML,/Noch nicht erfasst/);
    assert.match(nodes.get('v4mRotation').innerHTML,/Austragung noch nicht erfasst/);
    assert.doesNotMatch(nodes.get('v4mRotation').innerHTML,/Never observed|highest absence|oldest-priority/);
    assert.match(nodes.get('v4mRotation').innerHTML,/1\.010,12/);
    assert.equal(JSON.stringify(panel.data),before);
    assert.equal(panel.text('5 observed rounds absent; time 0.123; unsuccessful nominations 0.456'),'5 beobachtete Runden abwesend; Zeitbonus 0,12; Bonus für erfolglose Nominierungen 0,46');
    const projected=panel.payload({priority:12.123456,status:'pending',reason:'Current map is always excluded'});
    assert.deepEqual(projected,{priority:12.12,status:'Ergebnis wird bestätigt',reason:'Die aktuelle Karte ist immer ausgeschlossen'});
});

test('finished ballot errors and tally remain historical while current health stays visible', async () => {
    const {Vote4MapComponent:panel,nodes}=await setup();
    panel.data=sample();panel.data.status='waiting';panel.data.sequenceWritesAllowed=true;
    panel.data.ballot.status='error';panel.data.ballot.lastError='historical-write-error';
    const before=JSON.stringify(panel.data);
    panel.renderLive();
    const html=nodes.get('v4mLive').innerHTML;
    assert.match(html,/Live-Monitor · Wartend/);
    assert.match(html,/Schreibzugriff freigegeben/);
    assert.match(html,/<details><summary>Letzte Abstimmung · Fehler/);
    assert.match(html,/Damals gemeldeter Fehler: historical-write-error/);
    assert.doesNotMatch(html.split('<details>')[0],/historical-write-error|100\.0 %/);
    assert.match(html,/<strong>0 \/ 40<\/strong>/);
    assert.equal(JSON.stringify(panel.data),before);
    panel.data.status='error';panel.data.error='live-RCON-error';panel.renderLive();
    assert.match(nodes.get('v4mLive').innerHTML,/<p class="v4m-error">live-RCON-error<\/p>/);
    panel.data.status='active';panel.data.error='';panel.data.ballot.status='pending';panel.renderLive();
    assert.match(nodes.get('v4mLive').innerHTML,/<p class="v4m-error">historical-write-error<\/p>/);
});
