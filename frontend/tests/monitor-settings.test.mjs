import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
let counter=0;
async function setup() {
    const feedback={textContent:''},container={innerHTML:''};
    globalThis.window={};
    globalThis.document={getElementById: name => name==='monitorSettingsFeedback'?feedback:name==='monitorSettingsPanel'?container:null,querySelector:()=>null};
    const source=fs.readFileSync(new URL('../js/components/monitor-settings.js',import.meta.url),'utf8')
        .replace(/^import .*;\r?\n/,'const I18n={confirm:()=>true};\n');
    const {MonitorSettingsComponent:panel}=await import('data:text/javascript;base64,'+Buffer.from(source+'\n// '+counter++).toString('base64'));
    panel.verifyApplied=async()=>{};
    return {panel,feedback,container};
}
test('seeding save transmits actual loaded values and never claims apply on save alone',async()=>{
    const {panel,feedback}=await setup();
    const config={enabled:true,playerLimit:55,graceSeconds:25,zoneTolerance:500,mode:'warn_only',sendWarnings:true,warningMessageDE:'DE {graceSeconds}',warningMessageEN:'EN {graceSeconds}'};
    panel.render('seeding');
    globalThis.fetch=async()=>({ok:true,status:200,json:async()=>({config,version:'v1',applied:true,runtime:{restrictions:'Dry run'}})});
    await panel.load('seeding');
    assert.match(feedback.textContent,/übernommen.*Dry run/);
    let written;
    globalThis.fetch=async(_url,options)=>{written=JSON.parse(options.body);return {ok:true,json:async()=>({saved:true,applied:false,version:'v2'})};};
    panel.change('seeding','mode','live');
    await panel.save('seeding');
    assert.equal(written.playerLimit,55);
    assert.equal(written.graceSeconds,25);
    assert.equal(written.punishEnabled,true);
    assert.equal(written.warningMessageDE,'DE {graceSeconds}');
    assert.match(feedback.textContent,/Noch keine aktuelle Laufzeitbestätigung/);
});
test('welcome reminder switch and zero-second delay survive load and save',async()=>{
    const {panel}=await setup();panel.render('welcome');
    globalThis.fetch=async()=>({ok:true,status:200,json:async()=>({config:{enabled:true,welcomeDelay:0,reminderEnabled:false,reminderDelay:0,message:'Hello'},version:'v1',applied:true})});
    await panel.load('welcome');
    let written;globalThis.fetch=async(_url,options)=>{written=JSON.parse(options.body);return {ok:true,json:async()=>({applied:false,version:'v2'})};};
    await panel.save('welcome');assert.equal(written.reminderEnabled,false);assert.equal(written.welcomeDelay,0);assert.equal(written.reminderDelay,0);
});
test('late response for another monitor cannot overwrite current settings',async()=>{
    const {panel,feedback}=await setup();panel.render('welcome');
    let finish;globalThis.fetch=()=>new Promise(resolve=>{finish=resolve});
    const loading=panel.load('welcome');panel.render('mic');
    finish({ok:true,status:200,json:async()=>({config:{message:'wrong monitor'},applied:true})});
    await loading;assert.equal(panel.activeName,'mic');assert.notEqual(panel.drafts.welcome.message,'wrong monitor');assert.equal(feedback.textContent,'');
});
