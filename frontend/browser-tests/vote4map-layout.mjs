// Run in the isolated Playwright test image. No game server is contacted.
import assert from 'node:assert/strict';
import fs from 'node:fs/promises';
import http from 'node:http';
import path from 'node:path';
import os from 'node:os';
import { createRequire } from 'node:module';
const { chromium } = createRequire('/opt/ui/package.json')('playwright');
const root = process.env.UI_SOURCE || '/repo';
const output = process.env.UI_OUTPUT || '/out';
const baseline = process.argv.includes('--baseline');
const now = new Date().toISOString();
const rotation = Array.from({length:7},(_,i) => ({id:`wdev${String.fromCharCode(97+i)}_warfare_day`,name:['Van Tuong','Quang Ngai','Hue Outskirts','Dak To Airfield','Cam Ranh Port','Thanh Hòa Bridge','Khe Sanh'][i],mode:'Warfare',played:i<3?2:0,lastPlayed:now,lastNominated:now,roundsAgo:i+1,wins:0,nominations:2,averageShare:20,priority:1010.123456,status:i===0?'current':i===6?'guaranteed':'available',eligible:i!==0,reason:i===0?'Current map is always excluded':i===6?'Never observed playing; highest absence tier; guaranteed oldest-priority ballot place':`${i} observed rounds absent; time 0.123; unsuccessful nominations 0.456`}));
const data = {status:'waiting',error:'',reason:'Minimum player count not reached',updatedAt:now,serverTime:now,current:rotation[0].id,next:rotation[1].id,players:0,startIn:300,participation:0,leader:'',sequenceWritesAllowed:false,ballot:null,rotation,preview:rotation.slice(1,5),events:[{at:now,kind:'ballot_started',payload:{priority:123.123456,reason:'Never observed playing; highest absence tier',status:'active',notes:'Technical details '.repeat(400)}}],config:{enabled:true,allowChanges:true,allowSeeding:false,guaranteed:true,minPlayers:40,startBeforeSeconds:900,durationSeconds:300,options:4,minVotes:1,excludeRecent:2,reminderSeconds:120,roundWeight:10,timeWeight:1,nominationWeight:2,language:'en',pool:null,excludedUntil:{},messages:{en:{start:'Vote'},de:{start:'Abstimmung'}}}};
const server = http.createServer(async(req,res) => {
    const url = new URL(req.url,'http://localhost');
    if(url.pathname.startsWith('/api/') || url.pathname==='/version') {
        const value = url.pathname==='/api/v2/vote4map'?data:url.pathname==='/api/v2/maps'?rotation.map(m=>m.id):url.pathname==='/version'?{version:'0.11.3-suite'}:url.pathname==='/api/v2/connection/status'?{connected:false}:{players:[],modules:[]};
        res.writeHead(200,{'Content-Type':'application/json'});res.end(JSON.stringify(value));return;
    }
    const file = path.resolve(root,'frontend',url.pathname==='/'?'index.html':'.'+url.pathname);
    if(!file.startsWith(path.resolve(root,'frontend')+path.sep)){res.writeHead(403);res.end();return;}
    try {const content=await fs.readFile(file);res.writeHead(200,{'Content-Type':file.endsWith('.js')?'text/javascript':file.endsWith('.css')?'text/css':file.endsWith('.html')?'text/html':'application/octet-stream'});res.end(content);}
    catch {res.writeHead(404);res.end();}
});
await new Promise(resolve=>server.listen(0,'127.0.0.1',resolve));
await fs.mkdir(output,{recursive:true});
const extension=await fs.mkdtemp(path.join(os.tmpdir(),'v4m-zoom-'));
await fs.writeFile(path.join(extension,'manifest.json'),JSON.stringify({manifest_version:3,name:'Local UI zoom test',version:'1.0',permissions:['tabs'],background:{service_worker:'background.js'}}));
await fs.writeFile(path.join(extension,'background.js'),'chrome.runtime.onInstalled.addListener(() => {});');
const context = await chromium.launchPersistentContext('',{channel:'chromium',headless:true,viewport:{width:1440,height:900},args:[`--disable-extensions-except=${extension}`,`--load-extension=${extension}`]});
try {
    const page=await context.newPage();
    await page.goto(`http://127.0.0.1:${server.address().port}/index.html`);
    await page.waitForFunction(()=>typeof window.showVote4MapPage==='function');
    const originalShell=await page.locator('#interfaceCard').evaluate(el=>({overflow:getComputedStyle(el).overflowY,bodyHeight:getComputedStyle(document.body).height}));
    await page.locator('#menuBar').evaluate(el=>{el.style.display='block';});
    await page.evaluate(()=>window.showVote4MapPage());
    await page.waitForSelector('#v4mSave');
    const worker=context.serviceWorkers()[0] || await context.waitForEvent('serviceworker');
    const setZoom=async zoom=>worker.evaluate(async zoom=>{const tab=(await chrome.tabs.query({})).find(t=>t.url?.includes('/index.html'));await chrome.tabs.setZoom(tab.id,zoom);return chrome.tabs.getZoom(tab.id);},zoom);
    const cases=baseline?[[1440,900]]:[[1440,900],[1280,720],[1024,768],[768,1024],[390,844],[320,568]];
    const results=[];
    for(const [width,height] of cases) for(const zoom of baseline?[1]:[0.8,1,1.25,1.5,2]) {
        await setZoom(1);await page.setViewportSize({width,height});assert.equal(await setZoom(zoom),zoom);
        await page.evaluate(()=>new Promise(resolve=>requestAnimationFrame(()=>requestAnimationFrame(resolve))));
        const metrics=await page.evaluate(()=>({innerWidth,innerHeight,dpr:devicePixelRatio,documentHeight:document.scrollingElement.scrollHeight,documentWidth:document.scrollingElement.scrollWidth,pageBottom:document.getElementById('vote4mapPage').getBoundingClientRect().bottom+scrollY,interfaceOverflow:getComputedStyle(document.getElementById('interfaceCard')).overflowY,nested:[...document.querySelectorAll('#vote4mapPage,#vote4mapPage div,#vote4mapPage pre,.container,#interfaceCard,body')].filter(el=>/auto|scroll/.test(getComputedStyle(el).overflowY)&&el.clientHeight>0&&el.scrollHeight>el.clientHeight+2).map(el=>el.id||el.className)}));
        results.push({width,height,zoom,...metrics});
        if(baseline) {await page.screenshot({path:path.join(output,'baseline.png')});assert.equal(metrics.interfaceOverflow,'hidden');assert.ok(metrics.pageBottom>metrics.documentHeight+50);continue;}
        assert.ok(metrics.documentHeight>=metrics.pageBottom-2,JSON.stringify(results.at(-1)));
        if(metrics.documentWidth>metrics.innerWidth+2) {
            console.log(JSON.stringify({failure:results.at(-1),overflow:await page.evaluate(()=>[...document.querySelectorAll('body *')].filter(el=>el.getBoundingClientRect().right>innerWidth+2&&!el.closest('.v4m-scroll')).slice(0,16).map(el=>({tag:el.tagName,id:el.id,class:el.className,right:el.getBoundingClientRect().right})))}));
            await page.screenshot({path:path.join(output,'overflow.png')});
        }
        assert.ok(metrics.documentWidth<=metrics.innerWidth+2,'horizontal document overflow');
        assert.deepEqual(metrics.nested,[],'nested vertical scroll areas');
        for(const selector of ['#v4mAdmin [data-action="reset"]','#v4mExcludeButton','#v4mSave']) {
            await page.locator(selector).scrollIntoViewIfNeeded();
            assert.ok(await page.locator(selector).evaluate(el=>{const r=el.getBoundingClientRect();return r.top>=-1&&r.bottom<=innerHeight+1;}),`${selector} unreachable at ${width}/${zoom}`);
        }
        const horizontal=await page.locator('#v4mRotation').evaluate(el=>{el.scrollLeft=el.scrollWidth;return {overflow:el.scrollWidth>el.clientWidth+1,left:el.scrollLeft};});
        if(metrics.innerWidth<=768) assert.ok(horizontal.overflow,'map table must retain a readable horizontally scrollable width');
        if(horizontal.overflow) assert.ok(horizontal.left>0,'table horizontal scrolling failed');
        await page.evaluate(()=>scrollTo(0,document.scrollingElement.scrollHeight));
        if(zoom===1&&(width===1440||width===390)) await page.screenshot({path:path.join(output,`fixed-${width}.png`)});
    }
    if(!baseline) {
        await setZoom(1);await page.setViewportSize({width:1440,height:900});
        await page.locator('[name="minPlayers"]').fill('41');
        await page.selectOption('#languageSelect','en');
        await page.waitForFunction(()=>document.getElementById('v4mLive').textContent.includes('Minimum player count not reached'));
        assert.equal(await page.locator('[name="minPlayers"]').inputValue(),'41');
        await page.selectOption('#languageSelect','de');
        await page.waitForFunction(()=>document.getElementById('v4mLive').textContent.includes('Mindestspieleranzahl noch nicht erreicht'));
        assert.equal(await page.locator('[name="minPlayers"]').inputValue(),'41');
        assert.doesNotMatch(await page.locator('#v4mRotation').innerText(),/Never observed|unsuccessful nominations|highest absence|oldest-priority/);
        await page.locator('#v4mEvents details').evaluate(el=>{el.open=true;});
        assert.ok(await page.locator('#v4mEvents pre').evaluate(el=>el.scrollHeight<=el.clientHeight+2));
        await page.evaluate(()=>window.showDefaultView());
        const restored=await page.locator('#interfaceCard').evaluate(el=>({overflow:getComputedStyle(el).overflowY,bodyHeight:getComputedStyle(document.body).height}));
        assert.deepEqual(restored,originalShell,'Commands shell changed after leaving Vote4Map');
        await page.evaluate(()=>window.showPlayersPage());await page.waitForSelector('.players-card');
        assert.equal(await page.locator('#vote4mapPage').count(),0);
        await page.evaluate(()=>window.showMonitorsPage());await page.waitForSelector('#monitorSelector');
        assert.equal(await page.locator('#interfaceCard').evaluate(el=>getComputedStyle(el).overflowY),'visible');
    }
    await fs.writeFile(path.join(output,baseline?'baseline.json':'layout-results.json'),JSON.stringify(results,null,2));
    console.log(JSON.stringify({baseline,cases:results.length,realBrowserZoom:true,status:'passed'}));
} finally {await context.close();await new Promise(resolve=>server.close(resolve));}
