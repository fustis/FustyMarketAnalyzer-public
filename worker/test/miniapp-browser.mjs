// Optional browser regression. With Playwright installed, run
// node worker/test/miniapp-browser.mjs. No requests leave this browser.
import { createRequire } from "node:module";
import assert from "node:assert/strict";
import { mkdir } from "node:fs/promises";
import { join } from "node:path";
import worker from "../src/index.js";
const { chromium } = createRequire(import.meta.url)("playwright");
const browser = await chromium.launch({headless:true,executablePath:process.env.FMA_CHROMIUM||undefined});
const output = process.env.FMA_TEST_SCREENSHOTS;
if (output) await mkdir(output,{recursive:true});
const errors=[];
const base="https://market.invalid";
const now=Math.floor(Date.now()/1000);
const p={day:10250,night:12100,day_sales:68,night_sales:27,buy:"day",enough:true,paired:4,matches:3,partial:false,gross:120990,gain:16940,cost:98000,buy_limit:104490,roi:17.3,spread:18};
const trade={best:true,cost:98000,gross:114000,fee:5700,gain:10300,roi:10.51,qty:10,qualifies:true,stress_gain:4125,stress_gross:107500,expected:11400,sold_at_target:19,recent_sales:6,recent_at_target:3,buy_limit:98454};
const trend={direction:'up',window:10800,trials:7,hits:5,model_error:6.715,baseline_error:8.81,projected_pct:4.7,target:12290,why:"Оценка на прошлых сделках."};
const sample={id:"synthetic",key:"synthetic|#10",name:"Огромный подарок",category:"misc",pack:10,variant:"",ask:9800,median:11400,mean:11202,min:9200,max:13000,change_pct:3.1,offers:7,stock:70,sales:80,hours:15,volume:800,day_night:p,trend,trade,quote_until:now+3600,history_as_of:now-120,lots_as_of:now-90,chart:[10100,10200,13100,11200,10100,10400,11300,11730]};
const rocket={...sample,key:"battery|#2",id:"battery",name:"Батарея холодного синтеза",pack:2,ask:50000,median:52200,scenario:{cost:100000,gross:122000,fee:6100,gain:15900,roi:15.9},trend:{...trend,trials:1,hits:0,target:61001},day_night:{...p,day:61000,night:51500,buy:"night",partial:true},trade:null};
const artifact={...sample,key:"art|rare#1",id:"art",category:"artefact",name:"Чёрная дыра",pack:1,variant:"Кач. 3 · +10",quality:"Редкий",quality_rank:3,ask:130000,median:150000,trend:{direction:"flat",trials:0},trade:null};
const fixtures=[sample,rocket,artifact];
async function run(width,height){
 const page=await browser.newPage({viewport:{width,height},locale:'ru-RU',timezoneId:'Europe/Moscow'});
 page.setDefaultTimeout(4500);
 page.on("pageerror",error=>errors.push(String(error.message)));
 let session=true, signed=true,network=true,favorites=[],expired=false,failLoad=false;
 const capture=async (name)=>{
   const overflow=await page.evaluate(()=>document.documentElement.scrollWidth-window.innerWidth);
   assert.ok(overflow<=1,name+" page overflow "+overflow);
   if(output)await page.screenshot({path:join(output,"mini-"+width+"-"+name+".png")});
 };
 await page.route('**/*',async (route)=>{
  const raw=route.request(), url=new URL(raw.url()),path=url.pathname;
  if(url.hostname==="telegram.org")return route.fulfill({contentType:'text/javascript',body:signed?"window.Telegram={WebApp:{initData:'test-fixture',ready(){},expand(){}}};":""});
  if(url.origin!==base)return route.abort();
  if(path==="/app"||path.endsWith('.woff2')){
   const response=await worker.fetch(new Request(url),{});
   return route.fulfill({status:response.status,headers:Object.fromEntries(response.headers),body:Buffer.from(await response.arrayBuffer())});
  }
  if(!path.startsWith('/api/miniapp/'))return route.abort();
  assert.equal(raw.headers()['x-telegram-init-data'],'test-fixture');
  if(!session)return route.fulfill({status:401,json:{reason:'expired'}});
  if(path.endsWith('/session'))return route.fulfill({json:{ok:true,user:{id:123}}});
  if(path.endsWith('/watch')){
    const {id,on}=raw.postDataJSON();
    favorites=on?[id]:[];
    return route.fulfill({json:{ok:true,favorites}});
  }
  if(!network||failLoad){failLoad=false;return route.fulfill({status:502,json:{error:'no data'}})}
  const data={server_time:now,generated_at:now-60,source:'laptop',region:'RU',config:{fee:5,min_roi:10,step:1,favorites},summary:{checked:137,total:140,active:3},items:expired?fixtures.slice(1):fixtures};
  return route.fulfill({json:data});
 });
 try{
  if(width===390){
   signed=false;await page.goto(base+'/app');
   await page.getByText('Нужна авторизация Telegram',{exact:true}).waitFor();
   assert.ok(await page.locator('#app').isHidden());
   signed=true;failLoad=true;await page.reload();
   await page.locator('#notice').filter({hasText:'Повторим автоматически'}).waitFor();
   await page.locator('#refreshBtn').click();
  }else await page.goto(base+'/app');
  await page.locator('#mList .item').first().waitFor();
  await page.evaluate(()=>document.fonts.ready);
  await capture('market');
  await page.locator('#mQuery').fill("подарок ×10");
  assert.equal(await page.locator('#mList .item').count(),1);
  await page.locator('#mList .item').first().click();
  const detail=page.locator(width>=960?'#workspace':'#sheetBody');
  await detail.locator('.periodBox').waitFor();
  assert.match(await detail.innerText(),/Средняя ошибка/);
  await capture('detail');
  await detail.locator('[data-act=fav]').click();
  await detail.locator('.favBtn.on').waitFor();
  assert.deepEqual(favorites,['synthetic']);
  if(width<960)await page.locator('button[data-close]').click();
  await page.locator('[data-view=flip]').click();
  assert.equal(await page.locator('.resaleCard').count(),1);
  assert.match(await page.locator('.resaleCard').innerText(),/Купить/);
  await capture('best');
  await page.locator('[data-flip=period]').click();
  await capture('period');
  await page.locator('[data-period=night]').click();
  assert.equal(await page.locator('.resaleCard').count(),1);
  assert.match(await page.locator('.resaleCard').innerText(),/Батарея/);
  await page.locator('[data-flip=buy]').click();
  assert.match(await page.locator('#pageBody').innerText(),/15\s*900/);
  await page.locator('[data-view=artifacts]').click();
  assert.match(await page.locator('#pageBody').innerText(),/Чёрная дыра/);
  await page.locator('[data-view=signals]').click();
  assert.match(await page.locator('#pageBody').innerText(),/Мало проверок/);
  await page.locator('[data-view=market]').click();
  await page.locator('#mList .item').filter({hasText:'Огромный подарок'}).first().click();
  network=false;
  await page.locator('#refreshBtn').evaluate(el=>el.click());
  await page.locator('#connText').filter({hasText:'Нет связи'}).waitFor();
  assert.ok(await detail.locator('.periodBox').isVisible());
  network=true;expired=true;
  await page.locator('#refreshBtn').evaluate(el=>el.click());
  await page.locator('#connText').filter({hasText:'Ноутбук'}).waitFor();
  assert.ok(await page.locator('#sheet').isHidden());
  assert.equal(await page.locator('#mList .item').count(),2);
  session=false;
  await page.locator('#refreshBtn').click();
  await page.locator('#gateBody').filter({hasText:'устарела'}).waitFor();
  assert.ok(await page.locator('#app').isHidden());
  assert.equal(await page.locator('#view').textContent(),'');
  console.log("OK",width,height);
 }catch(e){
  if(output)await page.screenshot({path:join(output,'mini-error.png')});
  console.error(errors);
  throw e;
 }finally{await page.close()}
}
try{
 for(const [w,h] of [[390,844],[320,640],[1024,760]])await run(w,h);
 assert.deepEqual(errors,[]);
}finally{await browser.close()}
