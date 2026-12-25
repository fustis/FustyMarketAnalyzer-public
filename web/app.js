'use strict';
const $=s=>document.querySelector(s), $$=s=>Array.from(document.querySelectorAll(s));
const glyph={
 graph:'M3 3v18h18M6 15l4-5 4 3 6-8M15 5h5v5',
 exchange:'M3 7h17m-4-4 4 4-4 4M21 17H4m4-4-4 4 4 4',
 pulse:'M2 12h5l4-9 4 18 3-9h4',
 list:'M8 5h13M8 12h13M8 19h13M3 5h.2M3 12h.2M3 19h.2',
 gear:'M9.5 2h5l.6 2.7 2 .9 2.4-1.1 2.3 4.1-2.2 1.8v3.2l2.2 1.8-2.3 4.1-2.4-1.1-2 .9-.6 2.7h-5l-.6-2.7-2-.9-2.4 1.1-2.3-4.1 2.2-1.8v-3.2L2.2 8.6l2.3-4.1 2.4 1.1 2-.9zM15.5 12a3.5 3.5 0 1 1-7 0 3.5 3.5 0 1 1 7 0',
 filter:'M3 7h4m4 0h10M3 17h10m4 0h4M11 7a2 2 0 1 1-4 0 2 2 0 1 1 4 0m6 10a2 2 0 1 1-4 0 2 2 0 1 1 4 0',
 star:'m12 2.5 3 6.3 7 1-5 4.9 1.2 7-6.2-3.3-6.2 3.3 1.2-7-5-4.9 7-1z',
 refresh:'M20 5v6h-6M4 19v-6h6M5 8a8 8 0 0 1 14.5 2M19 16a8 8 0 0 1-14.5-2',
 search:'M18 10.5a7.5 7.5 0 1 1-15 0 7.5 7.5 0 1 1 15 0M16 16l5 5',
 sort:'M8 4v16M4 16l4 4 4-4M13 8l4-4 4 4M17 4v16',
 calc:'M6 2h12a2 2 0 0 1 2 2v16a2 2 0 0 1-2 2H6a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2zM8 7h8M8 12h.05m3.95 0h.05M16 12h.05M8 17h.05m3.95 0h.05M16 17h.05',
 info:'M22 12a10 10 0 1 1-20 0 10 10 0 1 1 20 0M12 11v5M12 7.5h.05',
 close:'m6 6 12 12M18 6 6 18',
 arrow:'M4 12h16M14 6l6 6-6 6', up:'M5 17 18 4M6 4h12v12',down:'m5 7 13 13M6 20h12V8',
 clock:'M21 12a9 9 0 1 1-18 0 9 9 0 1 1 18 0M12 7v5l3 2',
 box:'M3 7l9-5 9 5v10l-9 5-9-5zM3 7l9 5 9-5M12 12v10',gem:'M6 3h12l4 6-10 12L2 9zM2 9h20M12 3l-4 6 4 12 4-12-4-6',
 copy:'M8 8h13v13H8zM3 16V3h13',
 pause:'M8 4v16M16 4v16', go:'M6 4l13 8-13 8z'
};
function icon(k,filled=false){return `<svg class="icon" aria-hidden="true" viewBox="0 0 24 24" fill="${filled?'currentColor':'none'}" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="${glyph[k]||glyph.box}"/></svg>`}
$$('[data-i]').forEach(x=>x.outerHTML=icon(x.dataset.i));
const esc=v=>String(v??'').replace(/[&<>"']/g,x=>({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[x]));
const cash=CH.cash, rub=(n,d=2)=>Number.isFinite(n)?cash(n,d)+' ₽':'—', signed=n=>n>0?'+':'', pct=n=>Number.isFinite(n)?signed(n)+cash(n,1)+'%':'—';
function plural(n,one,two,many){return n%100>=11&&n%100<=14?many:n%10===1?one:n%10>=2&&n%10<=4?two:many}
const salesLabel=(n,partial)=>cash(n)+(partial?'+ сделок':' '+plural(n,'сделка','сделки','сделок'));
const packLabel=r=>'×'+cash(r.Pack||1);
const samePacks=r=>S.Rows.filter(x=>x.ID===r.ID&&x.Variant===r.Variant).sort((a,b)=>a.Pack-b.Pack);
const tone=n=>n>0?'plus':n<0?'minus':'';
const compactTime=t=>t?new Date(t*1000).toLocaleTimeString('ru-RU',{hour:'2-digit',minute:'2-digit',second:'2-digit'}):'—';
const stamp=t=>t?CH.label(t,true):'—';
const duration=s=>s<0?'сейчас':s<60?Math.round(s)+' с':s<3600?Math.floor(s/60)+' мин':s<86400?Math.floor(s/3600)+' ч':Math.floor(s/86400)+' д';
const ago=t=>!t?'—':S.Now-t<3?'только что':duration(S.Now-t)+' назад';
const secName=k=>({up:'Возможен рост',down:'Возможно снижение',flat:'Стабильно',none:'Нет сигнала'}[k]||'Нет сигнала');
const cat=k=>({other:'Прочее',artefact:'Артефакты',misc:'Ресурсы',supply:'Расходники',armor:'Броня',bullet:'Патроны',weapon:'Оружие',device:'Устройства',grenade:'Гранаты',attachment:'Обвесы',containers:'Контейнеры',backpacks:'Рюкзаки',medicine:'Медицина',weapon_modules:'Модули'}[k]||'Предмет');
const qualityNames=['Обычный','Необычный','Особый','Редкий','Исключительный','Легендарный','Уникальный'];
const qualityClasses=['ordinary','unordinary','special','rare','exclusive','legendary','unique'];
function qualityInfo(r){
 if(!r)return null;
 if(typeof r.Quality==='string'&&r.Quality){const rank=Number.isInteger(r.QualityRank)?r.QualityRank:qualityNames.indexOf(r.Quality);return {rank,name:r.Quality,cls:qualityClasses[rank]||'ordinary'};}
 const m=/^Кач\.\s*(\d+)/.exec(r.Variant||'');
 if(!m)return null;
 const rank=Number(m[1]);
 return {rank,name:qualityNames[rank]||('Кач. '+rank),cls:qualityClasses[rank]||'ordinary'};
}
const qualityBadge=r=>{const q=qualityInfo(r);return q?`<span class="qbadge q-${q.cls}" title="Качество артефакта: ${esc(q.name)}">${esc(q.name)}</span>`:''};
const variantDetail=r=>{const q=qualityInfo(r);if(!q)return r?.Variant||'';return String(r.Variant||'').replace(/^Кач\.\s*\d+\s*·?\s*/,'');};
const variantLabel=r=>{const q=qualityInfo(r);const rest=variantDetail(r);return q?[q.name,rest].filter(Boolean).join(' · '):(r?.Variant||'');};
const MIN_ARTIFACT_PRICE=100000;
const MIN_RESALE_PRICE=50000;
const MIN_RESALE_SALES=5;
const MIN_ITEM_OFFER_PRICE=50000;
const categoryKeys=['weapon','armor','attachment','weapon_modules','containers','backpacks','device','misc','supply','medicine','bullet','other','grenade'];
const resaleFee=()=>Number(S?.Config?.Fee)||0;
const resalePriceOk=r=>{if(!r)return false;const p=Number(r.Ask)||Number(r.Median)||0;return r.Cat==='artefact'?p>=MIN_ARTIFACT_PRICE:p>=MIN_RESALE_PRICE;};
const resaleUseful=r=>resalePriceOk(r)&&(Number(r?.Sales)||0)>=MIN_RESALE_SALES;
const buyIdea=r=>{const t=r?.Trend||{};const ask=Number(r?.Ask)||0,med=Number(r?.Median)||0,target=Number(t.Target)||0;return t.Direction==='up'&&Number(t.Projected)>=2&&ask>0&&med>0&&ask<=med&&target*(1-resaleFee()/100)>ask;};
const fallIdea=r=>{const t=r?.Trend||{};const ask=Number(r?.Ask)||0,target=Number(t.Target)||0;return t.Direction==='down'&&Number(t.Projected)<=-1.5&&ask>0&&target<ask;};
const upgradeOf=r=>{const p=String(r?.Variant||'').split('·').map(x=>x.trim()).find(x=>/^\+\d+$/.test(x));if(!p)return null;const n=Number(p.slice(1));return Number.isFinite(n)?n:null;};
const artifactRest=r=>String(r?.Variant||'').split('·').map(x=>x.trim()).filter(x=>x&&!/^Кач\.\s*\d+$/.test(x)&&!/^\+\d+$/.test(x)).join(' · ');
const artifactIdentity=r=>{const q=qualityBadge(r);const rest=artifactRest(r);return `<div class="tname">${thumb(r)}<div><b>${esc(r.Name)}${q?' '+q:''}</b><small>${packLabel(r)}${rest?' · '+esc(rest):''}</small></div></div>`};
function offerCalc(o,t,fee,extra,cost){
 if(!t||!(Number(t.median)>0)||!(Number(o.amount)>0))return null;
 const gross=Number(t.median)*Number(o.amount);
 const feeAmount=Math.ceil(gross*fee/100-1e-8)+extra;
 const upgradeCost=t.level>o.upgrade?cost:0;
 const net=gross-feeAmount-Number(o.price)-upgradeCost;
 const roi=Number(o.price)>0?100*net/Number(o.price):NaN;
 return {...t,level:t.level,kind:t.kind,gross,feeAmount,upgradeCost,net,roi};
}
function offerTargetFor(o,mode,fee,extra,cost){
 const cand=[];
 if(mode==='native'||mode==='best')if(o.native)cand.push(offerCalc(o,{...o.native,level:o.upgrade,kind:'native'},fee,extra,cost));
 if(mode==='u10'||mode==='best')if(o.upgrade<10&&o.up10)cand.push(offerCalc(o,{...o.up10,level:10,kind:'upgrade'},fee,extra,cost));
 if(mode==='u15'||mode==='best')if(o.upgrade<15&&o.up15)cand.push(offerCalc(o,{...o.up15,level:15,kind:'upgrade'},fee,extra,cost));
 const valid=cand.filter(Boolean);
 if(!valid.length)return null;
 if(mode==='best')return valid.reduce((a,b)=>b.net>a.net?b:a);
 return valid[0];
}
function nativeInfo(o,fee,extra){
 if(!o.native||!(Number(o.native.median)>0)||!(Number(o.amount)>0))return null;
 const gross=Number(o.native.median)*Number(o.amount);
 const feeAmount=Math.ceil(gross*fee/100-1e-8)+extra;
 const net=gross-feeAmount-Number(o.price);
 return {...o.native,gross,feeAmount,saleAfterFee:gross-feeAmount,net,roi:Number(o.price)>0?100*net/Number(o.price):NaN,disc:Number(o.unit)>0?100*(1-Number(o.unit)/Number(o.native.median)):NaN,sales24:Number(o.native.sales_24)||0,sales7:Number(o.native.sales_7)||0,above24:Number(o.native_above_24)||0,above7:Number(o.native_above_7)||0};
}
function offerCompare(x,y,sort){
 const none={net:-Infinity,roi:-Infinity,sales_24:0,sales_7:0,offers:0,ask:0,median:0};
 const a=x.target||none,b=y.target||none;
 if(sort==='roi')return (b.roi??-Infinity)-(a.roi??-Infinity)||b.net-a.net;
 if(sort==='discount')return ((y.nat?.disc??-Infinity)-(x.nat?.disc??-Infinity))||b.net-a.net;
 if(sort==='new')return ((Number(y.o.gone_at)||Number(y.o.start))||0)-((Number(x.o.gone_at)||Number(x.o.start))||0)||b.net-a.net;
 if(sort==='price')return y.o.price-x.o.price||b.net-a.net;
 if(sort==='cheap')return x.o.price-y.o.price||b.net-a.net;
 if(sort==='sales')return (b.sales_24||0)-(a.sales_24||0)||(b.sales_7||0)-(a.sales_7||0)||b.net-a.net;
 if(sort==='expire')return x.o.end-y.o.end||b.net-a.net;
 return b.net-a.net;
}
function offerRowHtml(o,t,nat){
 const q={Quality:o.quality,QualityRank:o.quality_rank};
 const rest=artifactRest({Variant:o.variant});
 const expires=o.end>S.Now?duration(o.end-S.Now):'истёк';
 const native=!nat?'<span class="cellSub">нет продаж на точке</span>':`<span class="upgradeLevel ${o.upgrade>=10?'high':''}">+${o.upgrade}</span> <b>${rub(nat.median)}${o.amount>1?'/шт':''}</b><small class="cellSub ${nat.disc>=0?'plus':'minus'}">${nat.disc>=0?'дешевле на ':'дороже на '}${cash(Math.abs(nat.disc),1)}%${nat.basis==='7д'?' · 7д':''}${offerPriceSource(nat)}</small>${o.amount>1?`<small class="cellSub">лот ${rub(nat.gross)} · после комиссии ${rub(nat.saleAfterFee)}</small>`:''}<small class="cellSub ${tone(nat.net)}">${nat.net>=0?'+':''}${rub(nat.net)} · ${pct(nat.roi)}</small><small class="cellSub">выше цены: ${cash(nat.above24)} / ${cash(nat.sales24)} сд. 24ч</small>`;
 const attrsBase=`data-ladder-id="${esc(o.id)}" data-ladder-rank="${Number(o.quality_rank)}" data-ladder-target="${Number(t?t.level:o.upgrade)}" data-ladder-cost="${Number(upgradeCost)}"`;
 const identity=`<td><div class="tname">${thumb({ID:o.id})}<div><b>${esc(o.name)} ${qualityBadge(q)}</b><small>×${cash(o.amount)} · ${esc(rest||o.variant)}</small></div></div></td>`;
 const isNew=isNewLot(o);
 const lotCell=`<td><b>${rub(o.price)}</b>${isNew?' <span class="badge up">новый</span>':''}<small class="cellSub">${o.amount>1?cash(o.amount)+' × '+rub(o.unit)+'/шт':'1 шт.'}</small><small class="cellSub">создан ${stamp(o.start)} · до ${stamp(o.end)} · ${expires}</small></td>`;
 const status=o.status?`${offerStatusHtml(o)} <small class="cellSub">${ago(o.gone_at||o.checked)}</small>`:`${o.stale?'<span class="warnDot">устарел</span> ':''}${ago(o.checked)}`;
 const check=`<td>${status}</td>`;
 const rowClass=o.status?'goneOffer':o.stale?'staleOffer':'';
 if(!t)return `<tr ${attrsBase}${rowClass?' class="'+rowClass+'"':''}>${identity}${lotCell}<td>${native}</td><td><span class="cellSub">нет сделок для цели</span></td><td>—</td><td>—</td><td>—</td>${check}</tr>`;
 const level=t.kind==='upgrade'?`<span class="upgradeLevel ${t.level>=10?'high':''}">+${t.level}</span>`:`<span class="upgradeLevel">+${o.upgrade}</span>`;
 const sub=t.kind==='upgrade'?`заточка с +${o.upgrade}`:'без заточки';
 const low=t.basis==='7д'||Number(t.source_sales||t.sales_24||0)<3;
 const costLine=t.upgradeCost>0?`<small class="cellSub">− заточка ${rub(t.upgradeCost)}</small>`:'';
 return `<tr ${attrsBase}${rowClass?' class="'+rowClass+'"':''}>${identity}${lotCell}<td>${native}</td><td>${level}<small class="cellSub">${rub(t.median)}${o.amount>1?'/шт':''} · ${sub} · ${esc(t.basis)}${offerPriceSource(t)}</small>${o.amount>1?`<small class="cellSub">лот ${rub(t.median*o.amount)} · после комиссии ${rub(t.median*o.amount-t.feeAmount)}</small>`:''}</td><td class="${tone(t.net)}"><b>${signed(t.net)}${rub(t.net)}</b><small class="cellSub ${tone(t.roi)}">${pct(t.roi)}</small>${costLine}</td><td><b>${cash(t.sales_24||0)}</b> сд. 24ч<small class="cellSub">7д: ${cash(t.sales_7||0)} · цель по ${esc(t.basis)}${low?' · <span class="warnDot">мало сделок</span>':''}</small></td><td>${cash(t.offers||0)} лот.<small class="cellSub">${t.ask>0?'мин. '+rub(t.ask):'нет выкупа'}</small></td>${check}</tr>`;
}
function itemStats(o,fee,extra){
 const t=o.target;
 if(!t||!(Number(t.median)>0)||!(Number(o.amount)>0))return null;
 const gross=Number(t.median)*Number(o.amount);
 const feeAmount=Math.ceil(gross*fee/100-1e-8)+extra;
 const net=gross-feeAmount-Number(o.price);
 return {...t,gross,feeAmount,saleAfterFee:gross-feeAmount,net,roi:Number(o.price)>0?100*net/Number(o.price):NaN,disc:Number(o.unit)>0?100*(1-Number(o.unit)/Number(t.median)):NaN,sales24:Number(t.sales_24)||0,sales7:Number(t.sales_7)||0,offers:Number(t.offers)||0,ask:Number(t.ask)||0};
}
function itemOfferCompare(x,y,sort){
 const none={net:-Infinity,roi:-Infinity,sales24:0,sales7:0};
 const a=x.s||none,b=y.s||none;
 if(sort==='new')return (Number(y.o.start)||0)-(Number(x.o.start)||0)||b.net-a.net;
 if(sort==='roi')return (b.roi??-Infinity)-(a.roi??-Infinity)||b.net-a.net;
 if(sort==='price')return y.o.price-x.o.price||b.net-a.net;
 if(sort==='cheap')return x.o.price-y.o.price||b.net-a.net;
 if(sort==='sales')return (b.sales24||0)-(a.sales24||0)||(b.sales7||0)-(a.sales7||0)||b.net-a.net;
 if(sort==='expire')return x.o.end-y.o.end||b.net-a.net;
 return b.net-a.net;
}
function itemOfferRowHtml(o,s){
 const q=o.quality?{Quality:o.quality,QualityRank:Number(o.quality_rank)}:null;
 const expires=o.end>S.Now?duration(o.end-S.Now):'истёк';
 const isNew=isNewLot(o);
 const low=s?s.basis==='7д'||Number(s.sales24||0)<3:false;
 const disc=s?s.disc:NaN;
 const market=s?`<b>${rub(s.median)}${o.amount>1?'/шт':''}</b><small class="cellSub ${disc>=0?'plus':'minus'}">${disc>=0?'дешевле на ':'дороже на '}${cash(Math.abs(disc),1)}%${s.basis==='7д'?' · 7д':''}</small>`:'<span class="cellSub">нет сделок для медианы</span>';
 const payout=s?`<b>${rub(s.saleAfterFee)}</b><small class="cellSub">после комиссии ${cash(S.Config.Fee)}%</small><small class="cellSub">продажа ${rub(s.gross)} − комиссия ${rub(s.feeAmount)}</small>`:'—';
 const profit=s?`<b class="${tone(s.net)}">${s.net>=0?'+':''}${rub(s.net)}</b><small class="cellSub ${tone(s.roi)}">${pct(s.roi)} к покупке</small><small class="cellSub">куплено за ${rub(o.price)}</small>`:'—';
 const sales=s?`<b>${cash(s.sales24)}</b> сд. 24ч<small class="cellSub">7д: ${cash(s.sales7)} · ${esc(s.basis)}${low?' · <span class="warnDot">мало сделок</span>':''}</small><small class="cellSub">выше цены: ${cash(o.above_24||0)} / ${cash(s.sales24)} сд. 24ч</small>`:'<span class="cellSub">сделок 24ч нет</span>';
 const offers=`${cash(o.target?.offers||0)} лот.<small class="cellSub">${o.target?.ask>0?'мин. '+rub(o.target.ask):'нет выкупа'}</small>`;
 return `<tr data-row-key="${esc(o.row_key)}"${o.stale?' class="staleOffer"':''}><td><div class="tname">${thumb({ID:o.id})}<div><b>${esc(o.name)}${q?' '+qualityBadge(q):''}</b><small>${esc(cat(o.cat))} · ×${cash(o.amount)}</small></div></div></td><td><b>${rub(o.price)}</b>${isNew?' <span class="badge up">новый</span>':''}<small class="cellSub">${o.amount>1?cash(o.amount)+' × '+rub(o.unit)+'/шт':'1 шт.'}</small><small class="cellSub">создан ${stamp(o.start)} · до ${stamp(o.end)} · ${expires}</small></td><td>${market}</td><td>${payout}</td><td>${profit}</td><td>${sales}</td><td>${offers}</td><td>${o.stale?'<span class="warnDot">устарел</span> ':''}${ago(o.checked)}</td></tr>`;
}
function offersSignature(rows){
 let h=2166136261>>>0;
 for(const o of rows){
  const t=o.target||{},n=o.native||{},u10=o.up10||{},u15=o.up15||{};
  const str=o.key+'|'+o.price+'|'+(t.median||0)+'|'+(n.median||0)+'|'+(u10.median||0)+'|'+(u15.median||0)+'|'+(o.stale?1:0);
  for(let i=0;i<str.length;i++){h^=str.charCodeAt(i);h=Math.imul(h,16777619)>>>0;}
 }
 return rows.length+':'+h;
}
const NEW_LOT_SECONDS=1800;
const isNewLot=o=>{const st=Number(o?.start)||0;return st>0&&!!S&&S.Now-st<=NEW_LOT_SECONDS};
const offerStatusHtml=o=>o?.status==='sold'?'<span class="badge up">продан</span>':o?.status==='expired'?'<span class="warnDot">истёк</span>':o?.status==='gone'?'<span class="warnDot">нет на аукционе</span>':'';
const offerPriceSource=x=>x?.source?` · ${esc(x.source)}${x.source_sales?` (${cash(x.source_sales)} сд.)`:''}${x.capped?' ≤выкуп':''}`:'';
function freshInfoText(loadedAt,diffReady,newCount){
 return `обновлено ${compactTime(loadedAt)} · авто ${Math.round(AUTO_OFFER_MS/1000)} с${diffReady?(newCount>0?` · <span class="badge up">+${newCount} новых</span>`:' · новых нет'):''}`;
}
async function loadItemOffers(force=false,auto=false){
 if(itemOfferLoading)return;
 if(!force&&itemOfferRows&&S&&S.Now-itemOfferLoadedAt<60)return;
 itemOfferLoading=true;itemOfferError='';
 const prev=itemOfferRows,prevKeys=prev?new Set(prev.map(o=>o.key)):null;
 let shouldRender=true;
 if(view==='flip'&&pageFilter==='items'&&!auto)renderSecondary();
 try{
  const got=await askOffer('item-offers',prev?itemOfferEtag:'');
  if(got.same){
   itemOfferLoadedAt=S.Now||itemOfferLoadedAt;shouldRender=!auto;
   if(prevKeys){itemOfferNew=0;itemOfferDiffReady=true;if(!auto)toast(`Новых предметов нет (всего ${prev.length})`);}
   const info=freshInfoText(itemOfferLoadedAt,itemOfferDiffReady,itemOfferNew);
   if($('#itemOfferFreshInfo'))$('#itemOfferFreshInfo').innerHTML=info;
   return;
  }
  const res=got.data;itemOfferEtag=got.etag||'';
  const rows=res.offers||[];
  const sig=offersSignature(rows),changed=sig!==itemOfferSig;
  if(prevKeys){
   const added=rows.reduce((n,o)=>prevKeys.has(o.key)?n:n+1,0);
   itemOfferNew=added;itemOfferDiffReady=true;
   if(!auto)toast(added>0?`Новых предметов: +${added} (всего ${rows.length})`:`Новых предметов нет (всего ${rows.length})`);
  }else{itemOfferNew=0;itemOfferDiffReady=false;}
  const fetchedNow=Number(res.now)||S.Now||0;
  itemOfferMeta=res;itemOfferRows=rows;itemOfferLoadedAt=(!changed&&prev)?(S.Now||fetchedNow):fetchedNow;itemOfferSig=sig;
  shouldRender=!auto||changed||!prev;
  if(auto&&!changed&&$('#itemOfferFreshInfo'))$('#itemOfferFreshInfo').innerHTML=freshInfoText(itemOfferLoadedAt,itemOfferDiffReady,itemOfferNew);
 }catch(e){itemOfferError=e.message||'Ошибка загрузки';shouldRender=!auto;}
 finally{itemOfferLoading=false;if(view==='flip'&&pageFilter==='items'&&shouldRender)renderSecondary();}
}
async function refreshData(){
 if(!S||refreshing)return;
 refreshing=true;$$('[data-act="refreshData"]').forEach(b=>b.disabled=true);
 try{
  refreshTimers.forEach(clearTimeout);refreshTimers=[];
  const res=await ctrl('refresh_all');
  await sync(true);
  offerLoadedAt=0;itemOfferLoadedAt=0;
  if(view==='flip'&&pageFilter==='offers')await loadArtifactOffers(true,false);
  else if(view==='flip'&&pageFilter==='items')await loadItemOffers(true,false);
  else if(view!=='market')renderSecondary();
  const q=res&&typeof res==='object'&&res.queued!=null?Number(res.queued)||0:0;
  const cloud=res&&typeof res==='object'&&res.cloud;
  if(!(view==='flip'&&(pageFilter==='offers'||pageFilter==='items')))toast(q>0?`Обновляем: ${q} позиций в очереди${cloud?' и облако':''}`:'Запросили свежие данные');
  for(const ms of [4000,10000,18000])refreshTimers.push(setTimeout(async()=>{
   if(exit)return;
   try{
    offerLoadedAt=0;itemOfferLoadedAt=0;await sync(true);
    if(view==='flip'&&pageFilter==='offers')await loadArtifactOffers(true,true);
    else if(view==='flip'&&pageFilter==='items')await loadItemOffers(true,true);
   }catch(e){}
  },ms));
 }finally{refreshing=false;$$('[data-act="refreshData"]').forEach(b=>b.disabled=false);}
}
async function loadArtifactOffers(force=false,auto=false){
 if(offerLoading)return;
 if(!force&&offerRows&&S&&S.Now-offerLoadedAt<60)return;
 offerLoading=true;offerError='';
 const prev=offerRows,prevKeys=prev?new Set(prev.map(o=>o.key)):null;
 let shouldRender=true;
 if(view==='flip'&&pageFilter==='offers'&&!auto)renderSecondary();
 try{
  const got=await askOffer('artifact-offers',prev?offerEtag:'');
  if(got.same){
   offerLoadedAt=S.Now||offerLoadedAt;shouldRender=!auto;
   if(prevKeys){offerNew=0;offerDiffReady=true;if(!auto)toast(`Новых лотов артов нет (всего ${prev.length})`);}
   const info=freshInfoText(offerLoadedAt,offerDiffReady,offerNew);
   if($('#offerFreshInfo'))$('#offerFreshInfo').innerHTML=info;
   return;
  }
  const res=got.data;offerEtag=got.etag||'';
  const rows=res.offers||[];
  const sig=offersSignature(rows),changed=sig!==offerSig;
  if(prevKeys){
   const added=rows.reduce((n,o)=>prevKeys.has(o.key)?n:n+1,0);
   offerNew=added;offerDiffReady=true;
   if(!auto)toast(added>0?`Новых лотов артов: +${added} (всего ${rows.length})`:`Новых лотов артов нет (всего ${rows.length})`);
  }else{offerNew=0;offerDiffReady=false;}
  const fetchedNow=Number(res.now)||S.Now||0;
  offerMeta=res;offerRows=rows;offerGone=res.gone||[];offerLoadedAt=(!changed&&prev)?(S.Now||fetchedNow):fetchedNow;offerSig=sig;
  shouldRender=!auto||changed||!prev;
  if(auto&&!changed&&$('#offerFreshInfo'))$('#offerFreshInfo').innerHTML=freshInfoText(offerLoadedAt,offerDiffReady,offerNew);
 }catch(e){offerError=e.message||'Ошибка загрузки';shouldRender=!auto;}
 finally{offerLoading=false;if(view==='flip'&&pageFilter==='offers'&&shouldRender)renderSecondary();}
}
let feedTicket=0,feedTimer=null,feedKey='',listHTML='';
let offerRows=null,offerGone=[],offerMeta=null,offerLoadedAt=0,offerLoading=false,offerError='',offerShown=300,offerView='summary',offerArtifact='',offerMode='best',offerScope='all100',upgradeCost=Math.max(0,Number(localStorage.getItem('fma.upgradeCost'))||0);
let itemOfferRows=null,itemOfferMeta=null,itemOfferLoadedAt=0,itemOfferLoading=false,itemOfferError='',itemOfferShown=300,itemView='summary',itemOnly='',itemScope='all',itemCat='',refreshTimers=[];
let offerNew=0,offerDiffReady=false,itemOfferNew=0,itemOfferDiffReady=false,refreshing=false,offerSig='',itemOfferSig='',offerEtag='',itemOfferEtag='';
const AUTO_OFFER_MS=5000;
const OFFER_PAGE=300;
let S=null,D=null,view='market',key=localStorage.getItem('fma.last')||'',list='all',span='24h',series='Median',book='lots',mode='flip',pageFilter='',pageSort='',pageQuery='',pageQuality='',modal='',eventList=[],exit=false;
let noticeTimer,requestID=0,lock=false,manualLot=null,renderedVersion='',scrollMemo=null,pollID=0;
const drafts=new Map();
let focusSent='';
const active=()=>S?.Rows.find(r=>r.Key===key);
const favorite=id=>S.Config.Favorites?.includes(id);
const profits=()=>S.Rows.filter(r=>!r.Stale&&resaleUseful(r)&&(buyIdea(r)||r.Trade?.Qualifies));
const demandRatio=(n,total)=>cash(n)+' из '+cash(total);
const trendBadge=t=>`<span class="badge ${t.Direction}">${['up','down'].includes(t.Direction)?icon(t.Direction):''}${secName(t.Direction)}</span>`;
const miniText=r=>[cat(r.Cat),variantDetail(r)].filter(Boolean).join(' · ');
const part=v=>v?'<span class="warnDot" title="Получены не все страницы">частично</span>':'';
const thumb=(r,big=false)=>`<span class="thumb ${big?'big':''}">${icon('box')}<img loading="${big?'eager':'lazy'}" src="/icon/${esc(r.ID)}?v=2" alt=""></span>`;
document.addEventListener('error',e=>{if(e.target instanceof HTMLImageElement)e.target.hidden=true},true);
function toast(t){clearTimeout(noticeTimer);$('#toast').textContent=t;$('#toast').hidden=false;noticeTimer=setTimeout(()=>$('#toast').hidden=true,3300)}
function ask(path,body) {
 return fetch('/api/'+path,body===undefined?{cache:'no-store'}:{method:'POST',headers:{'X-FMA':'1','Content-Type':'application/json'},body:JSON.stringify(body)})
 .then(async res=>{let v=await res.json();if(!res.ok)throw Error(v.error||'Ошибка сервера');return v});
}
async function askOffer(path,etag){
 const headers=etag?{'If-None-Match':etag}:{};
 const res=await fetch('/api/'+path,{cache:'no-store',headers});
 if(res.status===304)return {same:true,etag};
 let v;try{v=await res.json();}catch(e){v={};}
 if(!res.ok)throw Error(v.error||'Ошибка сервера');
 return {same:false,data:v,etag:res.headers.get('ETag')||etag};
}
const ctrl=(Action,ID='')=>ask('control',{Action,ID});
function fail(e){toast(e?.message==='Failed to fetch'?'Нет связи с приложением. Запусти Fusty’s Market Analyzer.':e.message||'Ошибка связи')}
function panelMessage(title,body,action=''){
 $('#content').hidden=true;
 $('#loading').hidden=false;
 const html=`<div class="blankIcon">${icon('graph')}</div><h2>${title}</h2><p>${body}</p>${action}`;
 if($('#loading').innerHTML!==html)$('#loading').innerHTML=html;
}
function cloudNotice(){
 const c=S.Cloud;
 if(!c||S.Paused)return '';
 if(c.Error)return 'Не удалось обновить облако. '+c.Error+'.';
 if(c.Region&&S.Config.Region!==c.Region)return 'В облаке выбран другой регион.';
 if(!c.LastSync)return '';
 if(!c.Fresh)return 'Свежих данных из облака пока нет.'+(c.NewestLots?' Последние цены получены '+ago(c.NewestLots)+'.':'');
 return '';
}
function renderHeader(){
 const g=S.Rate,c=S.Cloud,only=c&&!c.Hybrid,hold=g.PausedUntil>S.Now||S.Paused||g.ConnectivityIssue;
 const remote=c?.Fresh>0&&!c.Error,live=g.LastOK&&S.Now-g.LastOK<=120&&!hold;
 let label=!S.Ready?'Нет ключей':g.ConnectivityIssue?'Проверка связи':hold?'На паузе':live?'API подключён':'Подключение';
 if(c)label=remote?(live?'EXBO + облако':'Облако'):live?'EXBO':c.Error?'Ошибка связи':c.LastSync?'Ждём данные':'Подключение';
 $('#conn').textContent=S.Paused?'На паузе':label;
 $('#statusButton').classList.toggle('muted',S.Paused||!remote&&!live);
 $('#region').textContent=S.Config.Region;
 $('#profitCount').textContent=profits().length||'';
 $('#nRows').textContent=S.Rows.length;
 $('#progressLabel').textContent=!S.Ready?'Ожидание подключения':hold?'Сбор на паузе':only?'Свежие в облаке':S.Checked===S.Total?'Каталог проверен':'Проверка каталога';
 const ready=only?c.Fresh:S.Checked;
 $('#progressCount').textContent=cash(ready)+' / '+cash(S.Total);
 $('#progressBar').style.width=100*ready/Math.max(1,S.Total)+'%';
 $('#speed').textContent=only?(c.Busy?'Синхронизация…':'Проверка '+compactTime(c.LastSync)):g.Recent+' запр./мин';
 $('#statusLink').textContent=c?(c.Busy?'Загрузка…':c.Error?'Ошибка облака ↗':c.Hybrid?'Облако '+c.Fresh+'/'+c.Total+' ↗':'Статус облака ↗'):'Статус API ↗';
 $('#footTime').textContent='Локальное время '+compactTime(S.Now);
 const staleParts=[];
 if(!S.Rows.length){
  if(S.NewestSale&&S.Now-S.NewestSale>20*60) staleParts.push('сделки с '+stamp(S.NewestSale)+' ('+ago(S.NewestSale)+')');
  if(S.NewestLot&&S.Now-S.NewestLot>20*60) staleParts.push('лоты с '+stamp(S.NewestLot)+' ('+ago(S.NewestLot)+')');
 }
 const staleMsg=staleParts.length?'STALZONE API не присылает свежие данные: '+staleParts.join(', ')+'. Данные старше 20 минут скрыты; проверяем автоматически.':'';
 const msg=!S.Ready?S.Warning:S.Paused?(c?'Синхронизация на этом устройстве приостановлена. ':'Сбор приостановлен. ')+S.Warning:g.ConnectivityIssue?(S.Warning||'Нет ответа от EXBO.')+(g.PausedUntil>S.Now?' Следующая проверка в '+compactTime(g.PausedUntil):' Проверяем связь…'):g.PausedUntil>S.Now?'Пауза EXBO до '+compactTime(g.PausedUntil):c?.Hybrid&&!c.LocalReady?'Локальный сбор выключен. Проверь ключи EXBO в настройках.':staleMsg||cloudNotice();
 $('#warning').hidden=!msg;
 $('#warning').innerHTML=esc(msg)+' <button class="link" data-act="'+(!S.Ready?'connect':'status')+'">Подробнее</button>';
}
function renderList(){
 const q=$('#query').value.toLowerCase().trim(),sort=$('#sort').value;
 let rows=S.Rows.filter(r=>(list==='all'||favorite(r.ID)) && (r.Name+' '+r.ID+' '+r.Variant+' '+variantLabel(r)).toLowerCase().includes(q));
 const sortFns={
  name:(a,b)=>a.Name.localeCompare(b.Name,'ru'),sales:(a,b)=>b.Sales-a.Sales,
  volume:(a,b)=>b.Volume-a.Volume,cheap:(a,b)=>a.Ask-b.Ask,expensive:(a,b)=>b.Ask-a.Ask,
  profit:(a,b)=>(b.Trade?.Gain??-Infinity)-(a.Trade?.Gain??-Infinity)
 };
 rows.sort(sortFns[sort]);
 $('#nRows').textContent=rows.length;
 const target=$('#items');
 const html=rows.map(r=>{const rest=variantDetail(r);const meta=r.Variant?qualityBadge(r)+(rest?esc(rest):''):salesLabel(r.Sales,r.Partial);return `<button class="item ${r.Key===key?'picked':''}" data-key="${esc(r.Key)}" aria-pressed="${r.Key===key}">
  ${thumb(r)}<span class="itemDesc"><strong title="${esc(r.Name)}">${esc(r.Name)}</strong><small>${favorite(r.ID)?icon('star',true):''}${packLabel(r)+' · '+meta}</small></span>
  <span class="quote"><strong>${rub(r.Ask)}</strong><small class="${r.Stale?'':tone(r.Trend.Change)}" title="Отклонение последней медианы от предыдущих четырёх периодов">${r.Stale?'устарело':r.Trend.Window?pct(r.Trend.Change)+' · '+duration(r.Trend.Window):'нет сигнала'}</small></span></button>`}).join('');
 const a=html||`<div class="blank">${!S.Ready?'После подключения здесь появятся ликвидные предметы':q?'Совпадений среди ликвидных предметов нет':list==='star'?'Добавь предмет, нажав на звезду рядом с его названием':'Пока нет подходящих предметов'}</div>`;
 if(listHTML!==a){
  const top=target.scrollTop,first=target.firstElementChild;
  const anchor=top>0&&first?.offsetHeight?target.children[Math.floor(top/first.offsetHeight)]:null;
  const previous=anchor?.dataset.key,y=anchor?.offsetTop;
  target.innerHTML=a;listHTML=a;
  const next=previous?target.querySelector('[data-key="'+CSS.escape(previous)+'"]'):null;
  target.scrollTop=next?top+next.offsetTop-y:top
 }
 if(scrollMemo===key){
  const selected=target.querySelector('.picked');
  if(selected){const a=selected.getBoundingClientRect(),b=target.getBoundingClientRect();if(a.top<b.top||a.bottom>b.bottom)target.scrollTop+=a.top-b.top-8}
  scrollMemo=null
 }
}
function displayTitle(r){
 $('#itemTitle').innerHTML=`<div class="identity">${thumb(r,true)}<div><div class="eyebrow">${esc(miniText(r))}<small>${esc(r.ID)}</small></div><div class="nameAndPack"><h1>${esc(r.Name)}</h1>${qualityBadge(r)}<button class="pack" data-act="packs" title="Сравнить размеры лота">${packLabel(r)} шт.${samePacks(r).length>1?' ▾':''}</button></div></div></div>
 <div class="actions">
   <button class="ico" data-act="itemFeed" title="Лента этого лота" aria-label="Лента этого лота">${icon('list')}</button>
   <button class="ico ${favorite(r.ID)?'fav':''}" data-act="favorite" title="${favorite(r.ID)?'Убрать из избранного':'В избранное'}" aria-label="Избранное">${icon('star',favorite(r.ID))}</button>
   <button class="subtle refresh" data-act="refresh">${icon('refresh')}<span>Обновить</span></button>
 </div>`;
}
function renderMarket(force=false){
 if(!S || view!=='market')return;
 renderList();
 if(!S.Rows.length){requestID++;D=null;renderedVersion='';focusSent=''}
 if(!S.Ready){panelMessage('Подключи аукцион','Введи Client ID и Client Secret приложения EXBO, чтобы загрузить лоты и историю продаж.','<button class="primary" data-act="connect">Подключить EXBO</button>');return}
 if(S.Cloud&&!S.Rows.length){
  const c=S.Cloud,local=c.Hybrid&&c.LocalReady;
  const title=S.Paused?'Проверка приостановлена':c.Busy?'Загружаем данные аукциона':local&&S.Busy?'Проверяем продажи и лоты':c.Error?'Облако недоступно':c.LastSync&&!c.Fresh?'Ждём свежие цены':c.LastSync?'Нет подходящих предметов':'Подключаемся к облаку';
  const info=S.Paused?'Нажми «Продолжить», чтобы снова получать цены.':cloudNotice()||(c.Fresh?'В облаке свежих предметов '+c.Fresh+' из '+c.Total+'. Проверь условия ликвидности в настройках.':'Загружаем список наблюдения.');
  const detail=S.Paused?'':local?' На этом устройстве проверяется каталог из '+cash(S.Total)+' предметов.':c.Next?' Следующая попытка в '+compactTime(c.Next)+'.':'';
  const act=S.Paused?'<button class="primary" data-act="resume">Продолжить</button>':c.Busy?'':'<button class="primary" data-act="syncCloud">Обновить из облака</button>';
  panelMessage(title,esc(info+detail),act+'<button class="subtle" data-act="status">Статус проверки</button>');return
 }
 if(!S.Rows.length){panelMessage(S.Paused?'Проверка приостановлена':S.Rate.ConnectivityIssue?'Ждём ответа EXBO':S.Checked<S.Total?'Проверяем ликвидность':'Нет подходящих предметов',S.Paused?'Возобнови сбор в разделе «Статус проверки».':S.Checked<S.Total?'Список заполняется после проверки продаж и лотов. Устаревшие цены скрыты.':'Открой настройки и проверь пороги ликвидности.','<button class="subtle" data-act="status">Статус проверки</button>');return}
 let r=active();
 if(!r){
  r=S.Rows.find(x=>x.ID==='y3nmw'&&!x.Stale)||S.Rows[0];key=r.Key;scrollMemo=key;renderList();
 }
 if(focusSent!==r.ID){focusSent=r.ID;ctrl('focus',r.ID).catch(()=>{focusSent=''})}
 if(D && D.Row.Key!==r.Key){
   D=null;manualLot=null;renderedVersion='';panelMessage('Загружаем сделки',esc(r.Name)+' · '+packLabel(r)+' шт.');
 }
 const mark=JSON.stringify([r.Key,span,r.Checked,r.LotChecked,r.Stale,r.Next,r.Mean,r.Sales,S.Config]);
 if(force||mark!==renderedVersion){renderedVersion=mark;fetchDetail(r,mark)}
}
async function fetchDetail(r,mark){
 const ticket=++requestID;
 try{
  const fresh=await ask('series?key='+encodeURIComponent(r.Key)+'&span='+span);
  if(ticket!==requestID||key!==fresh.Row.Key||view!=='market')return;
  const changed=D?.Row.Key!==fresh.Row.Key;
  if(changed){manualLot=null;$('#bookdata').scrollTop=0}
  D=fresh;
  $('#loading').hidden=true;$('#content').hidden=false;
  displayTitle(D.Row);drawStats();marketHours.render(D.Row);drawBook();drawCalc(changed);renderDaily(D);
  CH.render(D,series);
 }catch(e){
   if(ticket!==requestID||view!=='market')return;
   D=null;renderedVersion='';panelMessage('Ждём свежих данных','Идёт повторная проверка лотов.');
 }
}
function drawStats(){
 const s=D.Stats,r=D.Row,t=r.Trend;
 const f=(name,v,hint='',extra='')=>`<div class="${extra}"><div>${name}</div><b>${v}</b><small>${hint}</small></div>`;
 const gap=s.Median>0?(r.Ask/s.Median-1)*100:null;
 $('#stats').innerHTML=f('Выкуп за штуку',rub(r.Ask),`${cash(r.Offers)} ${plural(r.Offers,'лот','лота','лотов')} ${r.PartialLots?'· не все':''}`,'highlight')+
 f('Средняя за штуку',s.Count?rub(s.Mean):'—',salesLabel(s.Count,D.Partial))+
 f('Медиана',s.Count?rub(s.Median):'—',gap===null?'Нет сделок':`Выкуп <span class="${tone(-gap)}">${pct(gap)}</span> к ней`)+
 f('Продано',cash(s.Volume)+(D.Partial?'+':'')+' <em>шт.</em>',D.Partial?'Частично · '+duration(Math.max(0,S.Now-D.HistoryFrom)):'За весь период');
 $$('#stats b').forEach(el=>{const n=el.textContent.replace(/\s/g,'').length;if(n>=9)el.classList.add(n>=11?'xlong':'long')});
 $('#underChart').innerHTML=`<button class="forecast" data-act="forecast">${trendBadge(t)}${t.Projected?`<span>на ${duration(t.Window)} <b class="${tone(t.Projected)}">${pct(t.Projected)}</b></span>`:''}${icon('info')}</button>
 <button class="statusline" data-act="data">${D.Partial||r.PartialLots?part(true):''}${icon('clock')} ${r.Stale?'Данные устарели':'Проверка '+compactTime(r.LotChecked)}</button>`;
}
function dayLabel(day){
 const d=new Date((Number(day)+3*3600)*1000);
 return String(d.getUTCDate()).padStart(2,'0')+'.'+String(d.getUTCMonth()+1).padStart(2,'0');
}
function renderDaily(d){
 const el=$('#dailyPrices');if(!el)return;
 const daily=d.Daily||[];
 if(!daily.length){el.hidden=true;el.innerHTML='';return;}
 el.hidden=false;
 const r=d.Row,today=daily[daily.length-1],weekDay=today.Day-7*86400;
 const week=d.WeekAgoMedian>0?{median:d.WeekAgoMedian,sales:d.WeekAgoSales,pct:d.WeekChangePct}:null;
 const summary=week?`Неделю назад (${dayLabel(weekDay)}): <b>${rub(week.median)}</b> → сейчас <b>${rub(r.Median)}</b> · <b class="${tone(week.pct)}">${pct(week.pct)}</b>`:`Неделю назад (${dayLabel(weekDay)}): сделок не было`;
 let prev=0;
 const rows=daily.map(x=>{
  let chg='—';
  if(x.Sales>0&&x.Median>0){if(prev>0){const dv=x.Median-prev;chg=`<span class="${tone(dv)}">${pct(dv/prev*100)}</span>`;}prev=x.Median;}
  const cls=x.Day===today.Day?'today':x.Day===weekDay?'week':'';
  const mark=x.Day===today.Day?' · сегодня':x.Day===weekDay?' · неделю назад':'';
  return `<tr class="${cls}"><td>${dayLabel(x.Day)}${mark}</td><td>${x.Sales>0?rub(x.Median):'—'}</td><td>${x.Sales>0?cash(x.Sales):'—'}</td><td>${chg}</td></tr>`;
 }).reverse().join('');
 el.innerHTML=`<div class="dailyHead between"><h3>Цены по дням · МСК</h3><span class="note">14 дней · медиана за день</span></div>
  <p class="dailySummary">${summary}</p>
  <div class="dailyTableWrap"><table class="dailyTable"><thead><tr><th>День</th><th>Медиана</th><th>Сделки</th><th>Δ к пред. дню</th></tr></thead><tbody>${rows}</tbody></table></div>`;
}
function drawBook(){
 const activeLots=book==='lots',items=(activeLots?D.Offers:D.Sales)||[],selected=activeLots?selectedIndex():-1;
 $('#offerCount').textContent=cash(D.Row.Offers);
 const heading=activeLots?'До конца':'Время · МСК';
 const table=`<table><thead><tr><th>За 1 шт.</th><th>Шт.</th><th>За лот</th><th>${heading}</th>${activeLots?'<th></th>':''}</tr></thead><tbody>${items.map((v,i)=>{
  const chosen=activeLots&&mode==='flip'&&i===selected;
  return `<tr ${activeLots?'data-offer="'+i+'"':''} class="${chosen?'chosen':''}"><td>${rub(v.Price/v.Amount)}</td><td>${cash(v.Amount)}</td><td>${rub(v.Price)}</td><td title="${stamp(activeLots?v.End:v.Time)}">${activeLots?duration(v.End-S.Now):marketHours.tag(v.Time)+marketHours.time(v.Time)}</td>
  ${activeLots?`<td><button class="pickLot" aria-label="Рассчитать лот ${i+1}" data-offer="${i}">${icon('arrow')}</button></td>`:''}</tr>`;
 }).join('')}</tbody></table>`;
 const scroller=$('#bookdata');const top=scroller.scrollTop;
 scroller.innerHTML=items.length?table:'<div class="blank">Нет сделок за выбранное время</div>';scroller.scrollTop=top;
 const r=D.Row;
 $('#bookTip').innerHTML=activeLots?`<button data-act="data">${r.PartialLots?'Получено '+cash(r.ReadLots)+' из '+cash(r.TotalLots)+' лотов. ':''}Только выкуп. Нажми на лот для расчёта.</button>`:`Показано ${salesLabel(items.length,false)} за выбранный период. Цена пересчитана за штуку.`;
}
function signature(l){return [l.Start,l.End,l.Amount,l.Price].join(':')}
function selectedIndex(){
 if(!manualLot)return 0;
 return D.Offers.findIndex(l=>signature(l)===manualLot);
}
function inputNumber(label,id,value,min=0,max=1e10,step=1){
 return `<label class="field">${label}<input type="number" id="${id}" inputmode="decimal" min="${min}" max="${max}" step="${step}" required value="${value}"></label>`;
}
const pair=(n,v,kind='')=>`<div class="pair"><span>${n}</span><b class="${kind}">${v}</b></div>`;
function drawCalc(reset=false){
 const r=D.Row,own=mode==='sell',el=$('#calcBody'),i=selectedIndex(),l=D.Offers[i];
 if(!own && !l){el.innerHTML='<div class="blank">Выбранного лота больше нет в ответе API.</div><button class="subtle" data-act="first">К первому лоту</button>';return}
 const draft=drafts.get(r.Key)||{cost:0,qty:1};
 if(!own||reset||!$('#ownCost')){
  el.innerHTML=own?`<div class="fields">${inputNumber('Затраты за 1 шт., ₽','ownCost',draft.cost,0,1e10,.01)}${inputNumber('Лотов по '+cash(r.Pack)+' шт.','ownQty',draft.qty,1,1000000)}</div><div id="result"></div>`:
   `<div class="lotSummary"><span>Выкупить ${cash(l.Amount)} шт. по ${rub(l.Price/l.Amount)}</span><b>${rub(l.Price)}</b></div><div id="result"></div>`;
 }
 recalc();
}
function recalc(){
 const r=D.Row,c=S.Config,own=mode==='sell',i=selectedIndex(),lot=D.Offers[i],out=$('#result');
 if(!out)return;
 if(own&&(!$('#ownCost')?.validity.valid||!$('#ownQty')?.validity.valid)){out.innerHTML='<p class="caution">Проверь цену и целое количество лотов.</p>';return}
 const count=own?Number($('#ownQty').value):1;
 const qty=count*r.Pack;
 const base=own?Math.max(0,Math.ceil(Number($('#ownCost').value)*qty-1e-8)):lot.Price;
 if(own)drafts.set(r.Key,{qty:count,cost:Number($('#ownCost').value)});
 const competitor=D.Offers[own||i>0?0:1];
 if(!competitor){out.innerHTML='<p class="caution">Для расчёта не хватает других лотов.</p>';return}
 const rival=competitor.Price/competitor.Amount;
 let ceiling=r.Median;
 if(r.Trend.Direction==='down')ceiling=Math.min(r.Median,r.Trend.Target);
 const under=competitor.Price-c.Step*r.Pack;
 const perLot=own?under:Math.min(under,Math.floor(ceiling*r.Pack+1e-8));
 const target=perLot/r.Pack;
 const minLot=Math.max(0,Math.ceil((Math.ceil(base/count)+c.Extra)/(1-c.Fee/100)-1e-8));
 if(perLot<=0){out.innerHTML='<p class="caution">Шаг больше доступного уровня цены. Уменьши его в настройках.</p>';return}
 const gross=count*perLot;
 const fee=count*(Math.ceil(perLot*c.Fee/100-1e-8)+c.Extra);
 if(![gross,base,fee,base+fee,qty].every(Number.isSafeInteger)){out.innerHTML='<p class="caution">Сумма слишком велика для точного расчёта.</p>';return}
 const net=gross-fee,gain=net-base,roi=base>0?gain/base*100:null;
 const maxBuy=Math.max(0,Math.min(net-Math.max(1,c.MinProfit),Math.floor(net/(1+c.MinROI/100)+1e-8),c.Budget||Infinity));
 const requiredNet=Math.max(Math.ceil(base/count)+c.MinProfit,Math.ceil(base*(1+c.MinROI/100)/count-1e-8));
 const goalLot=Math.max(0,Math.ceil((requiredNet+c.Extra)/(1-c.Fee/100)-1e-8));
 const demand={sold:0,hits:0,recent:0,recentHits:0};
 for(const level of D.DayLevels||[]){
  demand.sold+=level.Count; demand.recent+=level.Recent;
  if(level.Total>=perLot){demand.hits+=level.Count;demand.recentHits+=level.Recent}
 }
 out.dataset.target=perLot;
 const flags=[];
 if(r.Stale)flags.push('Снимок устарел. Обнови данные перед продажей.');
 if(r.PartialLots)flags.push('Вне полученных страниц могут быть лоты дешевле.');
 if(gain<0&&own)flags.push('Снижать цену до этого уровня убыточно.');
 if(!own&&gain>0&&base>maxBuy&&(!c.Budget||base<=c.Budget))flags.push('Доход ниже выбранной цели.');
 if(own&&gain>=0&&goalLot>perLot)flags.push('Для выбранной цели цена слишком низкая.');
 if(!demand.recentHits)flags.push('За 2 ч нет видимых продаж по этой цене или выше.');
 else if(own&&count>demand.recentHits)flags.push('По этой цене за 2 ч купили меньше лотов, чем ты хочешь продать.');
 if(target>r.Median&&own)flags.push('Цена выше медианы продаж. Сделка может занять больше времени.');
 if(qty>r.Volume)flags.push('Объём выше подтверждённых продаж за сутки.');
 if(!own&&c.Budget&&base>c.Budget)flags.push('Выкуп превышает заданный бюджет.');
 if(!own&&lot.End<=S.Now)flags.push('Время лота истекло. Обнови данные.');
 out.innerHTML=pair(own?'Конкурент за 1 шт.':'Следующий выкуп за 1 шт.',rub(rival))+
  pair(`Выставить за 1 шт. <button data-act="formula" class="inlineIcon">${icon('info')}</button>`,rub(target))+
  pair('Цена лота ×'+cash(r.Pack),rub(perLot))+
  (count>1?pair('Все лоты · '+cash(qty)+' шт.',rub(gross)):'')+
  pair('Расходы ('+cash(c.Fee)+'%'+(c.Extra?' + '+rub(c.Extra):'')+')',rub(fee))+
  pair('Без убытка за лот',rub(minLot))+
  (own?(c.MinROI||c.MinProfit?pair('Для цели за лот',rub(goalLot)):''):pair('Предел выкупа лота',rub(maxBuy),base<=maxBuy?'plus':''))+
  pair('Продажи от этой цены за 2 ч <button data-act="demand" class="inlineIcon" title="Проверка спроса" aria-label="Проверка спроса">'+icon('info')+'</button>',demandRatio(demand.recentHits,demand.recent))+

  `<div class="gain ${gain<0?'negative':''}"><div><small>${own&&!base?'После расходов':'Расчётная прибыль'} ${roi===null?'':'· '+pct(roi)}</small><b>${signed(gain)}${rub(gain)}</b></div>
  <button class="ico" data-copy="${perLot}" title="Копировать цену лота" aria-label="Скопировать цену лота">${icon('copy')}</button></div>
  ${flags.length?`<p class="caution">${flags.join(' ')}</p>`:'<p class="note">Сверь цену и наличие лота в игре перед сделкой.</p>'}`;
}
function selectKey(k,asFlip=false){
 if(!S.Rows.some(r=>r.Key===k))return;
 if(modal==='packs'){close();scrollMemo=k}
 if(k!==key||asFlip){manualLot=null;book='lots';if(asFlip)mode='flip';syncSegments()}
 key=k;localStorage.setItem('fma.last',key);
 if(view!=='market'){list='all';$('#query').value='';scrollMemo=key;go('market')}
 else renderMarket(true);

 if(window.innerWidth<=790)$('#workspace').scrollIntoView({behavior:'smooth',block:'start'});
}
function syncSegments(){
 for(const [k,v] of Object.entries({nav:view,list,span,mode,book,series})){
   $$('[data-'+k+']').forEach(el=>{
    const yes=el.dataset[k]===v;
    el.classList.toggle('active',yes);
    el.setAttribute('aria-pressed',String(yes));
   })
 }
}
function go(next,exactKey=''){
 clearTimeout(feedTimer);feedTicket++;feedKey=exactKey;
 view=next;pageFilter=next==='flip'?'offers':'all';pageSort=next==='flip'?'profit':next==='artifacts'?'artifact':next==='signals'?'size':'time';pageQuery='';pageQuality='';offerShown=OFFER_PAGE;offerError='';offerView='summary';offerArtifact='';pageSort=next==='flip'?'profit':pageSort;itemOfferShown=OFFER_PAGE;itemOfferError='';itemView='summary';itemOnly='';itemCat='';
 $('#market').hidden=next!=='market';$('#secondary').hidden=next==='market';
 window.scrollTo(0,0);
 syncSegments();
 if(!S)return;
 if(view==='market'){renderMarket(true);return}
 buildBar();
 if(view==='events'){eventList=[];$('#page').innerHTML='<div class="blank">Загружаем события…</div>';loadFeed().catch(fail)}
 else renderSecondary();
}
function buildBar(){
 const c=S.Config;
 $('#periodFilters').hidden=true;
 const config={
  flip:['Перепродажа','Все лоты артов, ликвидные предметы и идеи для перепродажи: каждый лот с расчётом прибыли, рост, падение и дневная динамика.',[['offers','Все лоты артов'],['items','Предметы'],['buy','Купить на рост'],['fall','Может упасть'],['profit','По цели'],['period','День и ночь'],['all','Все расчёты']],[['projected','По прогнозу'],['potential','По потенциалу'],['gain','По прибыли'],['roi','По доходности'],['cost','По стоимости'],['demand','По числу продаж']]],
  artifacts:['Артефакты','Ликвидные артефакты от 100 000 ₽: редкость цветом, точка «+», цены и перепродажа. Сравнивай уровни +0…+15 внутри одного артефакта и редкости.',[['all','Все'],['profit','Выгодные'],['plus10','+10 и выше'],['up','Рост'],['down','Падение']],[['artifact','По артефакту и +'],['upgrade','По точке (+)'],['price','По цене'],['profit','По прибыли'],['move','По изменению']]],
  signals:['Ценовые сигналы','Оценка возврата к обычной цене. Срок и результаты прошлых проверок указаны для каждого размера лота.',[['all','Все'],['up','Рост'],['down','Снижение'],['tested','Есть проверки'],['flat','Стабильно']],[['size','По изменению'],['activity','По активности'],['time','Сначала свежие']]],
  events:['Лента рынка','Новые лоты, сделки и смена минимальной цены с начала наблюдения. Время указано по твоему компьютеру.',[['all','Всё'],['lot','Лоты'],['sale','Сделки'],['price','Изменения цены']],[]]
 }[view];
 const isOffers=view==='flip'&&pageFilter==='offers';
 const isItems=view==='flip'&&pageFilter==='items';
 const offerCatalog=offerMeta?.catalog?.length?offerMeta.catalog:[...new Map((offerRows||[]).map(o=>[o.id,o.name])).entries()].map(([id,name])=>({id,name}));
  const itemCatalog=itemOfferMeta?.catalog?.length?itemOfferMeta.catalog:[...new Map((itemOfferRows||[]).map(o=>[o.id,{id:o.id,name:o.name,cat:o.cat}])).values()];
 const itemActiveIds=new Set((itemOfferRows||[]).map(o=>o.id));
 const itemOptions=itemCatalog.filter(a=>itemActiveIds.has(a.id)||a.id===itemOnly).sort((a,b)=>String(a.name).localeCompare(String(b.name),'ru'));
 const sortOptions=isOffers?(offerView==='summary'?[['profit','По лучшей прибыли'],['new','По новым лотам'],['lots','По числу лотов'],['name','По названию'],['price','По цене лота']]:[['new','Сначала новые'],['profit','По прибыли'],['discount','По скидке к своей точке'],['roi','По доходности'],['cheap','Сначала недорогие'],['price','По цене лота'],['sales','По продажам цели'],['expire','Скоро истекают']]):isItems?(itemView==='summary'?[['profit','По лучшей прибыли'],['new','По новым лотам'],['lots','По числу лотов'],['name','По названию']]:[['new','Сначала новые'],['profit','По прибыли'],['roi','По доходности'],['cheap','Сначала недорогие'],['price','По цене лота'],['sales','По продажам'],['expire','Скоро истекают']]):config[3];
 $('#pageTitle').textContent=config[0];$('#subtitle').textContent=config[1];
 $('#pagebar').innerHTML=`<div class="segments">${config[2].map(([k,l])=>`<button data-filter="${k}" class="${k===pageFilter?'active':''}">${l}</button>`).join('')}</div>
  <div class="barend"><button class="subtle" id="pageRefresh" data-act="refreshData" title="Запросить свежие данные и перечитать предложения">${icon('refresh')}Обновить</button><div class="search">${icon('search')}<input type="search" id="tableQuery" aria-label="Поиск по таблице" placeholder="Поиск по предметам"></div>
  ${view==='artifacts'?'<button class="subtle" data-act="ladder">Лестница +0→+10</button>':''}
  ${isOffers?`<label class="sort">Вид<select id="offerView" aria-label="Вид списка артефактов"><option value="summary" ${offerView==='summary'?'selected':''}>Все артефакты</option><option value="lots" ${offerView==='lots'?'selected':''}>Лоты</option><option value="new" ${offerView==='new'?'selected':''}>Новые лоты</option></select></label>${offerView!=='summary'?`<label class="sort">Артефакт<select id="offerArtifact" aria-label="Артефакт"><option value="">Все артефакты</option>${offerCatalog.map(a=>`<option value="${esc(a.id)}" ${a.id===offerArtifact?'selected':''}>${esc(a.name)}</option>`).join('')}</select></label>`:''}<label class="sort">Цель<select id="offerMode" aria-label="Цель продажи"><option value="best" ${offerMode==='best'?'selected':''}>Лучшая</option><option value="u10" ${offerMode==='u10'?'selected':''}>+10</option><option value="u15" ${offerMode==='u15'?'selected':''}>+15</option><option value="native" ${offerMode==='native'?'selected':''}>Без заточки</option></select></label><label class="sort">Заточка ₽<input id="offerCost" type="number" min="0" step="1000" inputmode="numeric" aria-label="Затраты на заточку до цели" value="${upgradeCost}"></label>${offerView!=='summary'?`<label class="sort">Показ<select id="offerScope" aria-label="Фильтр предложений"><option value="new" ${offerScope==='new'?'selected':''}>Новые за 30 мин</option><option value="gone" ${offerScope==='gone'?'selected':''}>Недавно ушли (продан/снят)</option><option value="all100" ${offerScope==='all100'?'selected':''}>Все лоты от 100 000 ₽</option><option value="positive100" ${offerScope==='positive100'?'selected':''}>Выгодные от 100 000 ₽</option><option value="positive" ${offerScope==='positive'?'selected':''}>Все выгодные</option><option value="discount" ${offerScope==='discount'?'selected':''}>Дешевле своей медианы</option><option value="big" ${offerScope==='big'?'selected':''}>Прибыль от 100 000 ₽</option><option value="fresh" ${offerScope==='fresh'?'selected':''}>Только свежие</option><option value="all" ${offerScope==='all'?'selected':''}>Все лоты</option></select></label>`:''}`:''}
  ${isItems?`<label class="sort">Вид<select id="itemView" aria-label="Вид списка предметов"><option value="summary" ${itemView==='summary'?'selected':''}>Все предметы</option><option value="lots" ${itemView==='lots'?'selected':''}>Лоты</option><option value="new" ${itemView==='new'?'selected':''}>Новые лоты</option></select></label>${itemView!=='summary'?`<label class="sort">Предмет<select id="itemOnly" aria-label="Предмет"><option value="">Все предметы</option>${itemOptions.map(a=>`<option value="${esc(a.id)}" ${a.id===itemOnly?'selected':''}>${esc(a.name)}</option>`).join('')}</select></label>`:''}<label class="sort">Категория<select id="itemCat" aria-label="Категория предметов"><option value="">Все категории</option>${categoryKeys.map(k=>`<option value="${k}" ${k===itemCat?'selected':''}>${cat(k)}</option>`).join('')}</select></label>${itemView!=='summary'?`<label class="sort">Показ<select id="itemScope" aria-label="Фильтр предложений"><option value="new" ${itemScope==='new'?'selected':''}>Новые за 30 мин</option><option value="all" ${itemScope==='all'?'selected':''}>Все лоты</option><option value="min50" ${itemScope==='min50'?'selected':''}>Лоты от 50 000 ₽</option><option value="positive" ${itemScope==='positive'?'selected':''}>Выгодные</option><option value="big" ${itemScope==='big'?'selected':''}>Прибыль от 100 000 ₽</option><option value="fresh" ${itemScope==='fresh'?'selected':''}>Только свежие</option></select></label>`:''}`:''}
  ${!isItems?`<label class="sort">${icon('filter')}<select id="qualityFilter" aria-label="Качество артефактов"><option value="">Все качества</option>${qualityNames.map((name,i)=>`<option value="${i}" ${String(i)===pageQuality?'selected':''}>${name}</option>`).join('')}</select></label>`:''}
  ${sortOptions.length?`<label class="sort">${icon('sort')}<select id="tableSort" aria-label="Сортировка">${sortOptions.map(([k,l])=>`<option value="${k}" ${k===pageSort?'selected':''}>${l}</option>`).join('')}</select></label>`:''}</div>`;
 if(view==='events'&&feedKey){
   const selected=S.Rows.find(x=>x.Key===feedKey);
   $('#subtitle').textContent=selected?[selected.Name,packLabel(selected)+' шт.',selected.Variant].filter(Boolean).join(' · '):'Этот лот больше не проходит проверку ликвидности.';
   $('#pagebar .search').outerHTML=`<button class="subtle" data-act="resetFeed">Весь рынок ${icon('close')}</button>`;
 }else $('#tableQuery').oninput=e=>{
   pageQuery=e.target.value.toLowerCase().trim();offerShown=OFFER_PAGE;itemOfferShown=OFFER_PAGE;
   if(view==='events'){
     feedTicket++;clearTimeout(feedTimer);feedTimer=setTimeout(()=>loadFeed().catch(fail),200);
   }
   renderSecondary()
 };
 if($('#tableSort'))$('#tableSort').onchange=e=>{pageSort=e.target.value;offerShown=OFFER_PAGE;itemOfferShown=OFFER_PAGE;renderSecondary()};
 if($('#qualityFilter'))$('#qualityFilter').onchange=e=>{pageQuality=e.target.value;offerShown=OFFER_PAGE;itemOfferShown=OFFER_PAGE;renderSecondary()};
 if($('#offerMode'))$('#offerMode').onchange=e=>{offerMode=e.target.value;offerShown=OFFER_PAGE;renderSecondary()};
 if($('#offerScope'))$('#offerScope').onchange=e=>{offerScope=e.target.value;offerShown=OFFER_PAGE;renderSecondary()};
 if($('#offerView'))$('#offerView').onchange=e=>{offerView=e.target.value;if(offerView==='summary'){offerArtifact='';pageSort='profit'}else if(offerView==='new'){offerArtifact='';offerScope='new';pageSort='new'}else if(!['new','profit','discount','roi','cheap','price','sales','expire'].includes(pageSort))pageSort='profit';offerShown=OFFER_PAGE;buildBar();if($('#tableQuery'))$('#tableQuery').value=pageQuery;renderSecondary()};
 if($('#offerArtifact'))$('#offerArtifact').onchange=e=>{offerArtifact=e.target.value;offerShown=OFFER_PAGE;renderSecondary()};
 if($('#offerCost'))$('#offerCost').oninput=e=>{upgradeCost=Math.max(0,Number(e.target.value)||0);localStorage.setItem('fma.upgradeCost',String(upgradeCost));offerShown=OFFER_PAGE;renderSecondary()};
 if($('#itemView'))$('#itemView').onchange=e=>{itemView=e.target.value;if(itemView==='summary'){itemOnly='';pageSort='profit'}else if(itemView==='new'){itemOnly='';itemScope='new';pageSort='new'}else if(!['new','profit','roi','cheap','price','sales','expire'].includes(pageSort))pageSort='new';itemOfferShown=OFFER_PAGE;buildBar();if($('#tableQuery'))$('#tableQuery').value=pageQuery;renderSecondary()};
 if($('#itemOnly'))$('#itemOnly').onchange=e=>{itemOnly=e.target.value;itemOfferShown=OFFER_PAGE;renderSecondary()};
 if($('#itemScope'))$('#itemScope').onchange=e=>{itemScope=e.target.value;itemOfferShown=OFFER_PAGE;renderSecondary()};
 if($('#itemCat'))$('#itemCat').onchange=e=>{itemCat=e.target.value;itemOfferShown=OFFER_PAGE;renderSecondary()};
 const notes={
  flip:`Комиссия ${cash(c.Fee)}%, дополнительные расходы ${rub(c.Extra)} на лот, шаг ${rub(c.Step)} за штуку. ${c.Budget?'Бюджет до '+rub(c.Budget)+'. ':''}Цель от ${rub(c.MinProfit||1)} прибыли и ${cash(c.MinROI)}%. «Купить на рост»: выкуп не выше медианы и ниже цели с учётом комиссии. «Может упасть»: текущая цена выше ожидаемой цели снижения. Скрыты дешёвые и неликвидные позиции: артефакты ниже ${rub(MIN_ARTIFACT_PRICE)}, остальные ниже ${rub(MIN_RESALE_PRICE)}, минимум ${MIN_RESALE_SALES} продаж; цвет бейджа — редкость. Перед покупкой проверь лот в игре.`,
  artifacts:'Показаны текущие ликвидные артефакты от 100 000 ₽. Цвет бейджа — редкость (Обычный → Уникальный), колонка «Точка» — уровень заточки +N. Строки с одинаковым названием и редкостью идут по возрастанию +: так видно, как меняется цена от +0 к +10/+15. Это информация, не команда покупать; проверь лот в игре.',
  signals:'Ориентир учитывает треть разницы с прежней медианой, максимум 20%. Если проверок меньше четырёх, оценка предварительная. Нажми на предмет, чтобы открыть его историю.',
  events:'Время обнаружения и время события могут отличаться. Исчезновение лота не считается продажей. Поиск охватывает до 10 000 сохранённых событий. В таблице до 150 совпадений по текущим ликвидным позициям.'
 };
 $('#footnote').textContent=isOffers?(offerView==='summary'?`Сводка по всем артефактам каталога, включая артефакты без активных лотов. «Лучшее предложение» — самый выгодный из активных лотов при выбранной цели (+10/+15/без заточки) и комиссии ${cash(c.Fee)}%; если продаж для цели нет, показывается самый дешёвый лот и пометка. Нажми на строку, чтобы открыть все лоты этого артефакта. Цена цели подстраивается под набор характеристик и ограничивается выкупом: «набор» — медиана сделок того же набора; «рынок» — осторожный 30-й перцентиль по редкости/точке; «выкуп» — не выше минимального текущего выкупа. Ушедшие лоты 30 мин видны в «Показ → Недавно ушли»: «продан», «истёк» или «нет на аукционе». Тип «точка» в Сталкрафте — уровень заточки артефакта +N. Устаревшие снимки помечены; это оценка по прошлым продажам, не гарантия.`:`Каждый активный лот артефакта из каталога (включая лоты без истории продаж — у них нет цели), в том числе устаревшие снимки с пометкой «устарел». Обновление каждые 5 с; новые лоты за 30 мин помечаются «новый» (вид «Новые лоты», фильтр «Новые за 30 мин», сортировка «Сначала новые»). Ушедшие лоты 30 мин показываются в «Показ → Недавно ушли» с пометкой «продан» (найдена соответствующая сделка), «истёк» или «нет на аукционе». Цена цели подстраивается под набор характеристик: «набор» — медиана сделок того же набора; «рынок» — осторожная оценка по редкости и точке; «выкуп» — ограничение минимальным текущим выкупом. «Своя точка» — цена продажи с поправкой: «набор» — медиана сделок того же набора характеристик; «рынок» — осторожная оценка (30-й перцентиль) по той же редкости и точке, если сделок набора нет; «выкуп» — цена ограничена минимальным текущим выкупом на цели (≤выкуп). Ниже «дешевле на X%» и чистая прибыль после комиссии ${cash(c.Fee)}%; «выше цены» — сколько сделок за 24ч прошло по цене выше этого лота. «Цель» — выбранная точка (+10/+15 или без заточки), чистыми = цена цели − комиссия − цена лота − заточка. Малый выбор сделок помечен «мало сделок». Это оценка по прошлым продажам, не гарантия; проверь лот в игре.`):isItems?`Все предметы каталога (кроме артефактов): сводка показывает каждый предмет, включая позиции без активных лотов; нажми на строку, чтобы открыть все его лоты. «Рыночная медиана» — медиана продаж той же позиции и размера пачки; для больших и огромных подарков — медиана цены за штуку по всем сделкам независимо от размера стопки (из-за тысяч лотов загружается часть страниц — новые и дешёвые лоты); «Получу за лот» — медиана × количество минус комиссия ${cash(c.Fee)}%; «Плюс к покупке» — эта сумма минус цена лота и доходность к покупке. В лотах по умолчанию все активные предложения (сначала новые, обновление каждые 5 с), включая новые без истории продаж; есть вид «Новые лоты» и фильтр «Новые за 30 мин»; бейдж «новый» — лот добавлен за 30 мин; устаревшие снимки помечены. Это оценка по прошлым продажам, не гарантия; проверь лот в игре.`:(notes[view]||'');
}
const tableIdentity=r=>{const rest=variantDetail(r);const sub=r.Variant?(rest||''):r.ID;const q=qualityBadge(r);return `<div class="tname">${thumb(r)}<div><b>${esc(r.Name)}${q?' '+q:''}</b><small>${packLabel(r)}${sub?' · '+esc(sub):''}</small></div></div>`};
function renderSecondary(){
 if(!S||view==='market')return;
 let rows=[],head=[],empty='Нет подходящих позиций. Попробуй изменить фильтр.',body='',after='';
 const qualityOk=r=>!pageQuality||String(qualityInfo(r)?.rank??'')===pageQuality;
  const match=r=>qualityOk(r)&&(view!=='flip'||resaleUseful(r))&&(r.Name+' '+r.ID+' '+r.Variant+' '+variantLabel(r)).toLowerCase().includes(pageQuery);
 if(view==='artifacts'){
  rows=S.Rows.filter(r=>r.Cat==='artefact'&&!r.Stale&&resalePriceOk(r)&&match(r)&&(
   pageFilter==='all'||
   pageFilter==='profit'&&r.Trade?.Qualifies&&r.Trade.Gain>0||
   pageFilter==='plus10'&&(upgradeOf(r)??-1)>=10||
   pageFilter==='up'&&((Number(r.Change)||0)>0||r.Trend?.Direction==='up')||
   pageFilter==='down'&&((Number(r.Change)||0)<0||r.Trend?.Direction==='down')
  ));
  const qrank=r=>qualityInfo(r)?.rank??-1;
  rows.sort((a,b)=>{
   const ua=upgradeOf(a),ub=upgradeOf(b);
   if(pageSort==='upgrade')return (ub??-1)-(ua??-1)||String(a.Name).localeCompare(String(b.Name),'ru');
   if(pageSort==='price')return (Number(b.Ask)||0)-(Number(a.Ask)||0);
   if(pageSort==='profit')return (b.Trade?.Gain??-Infinity)-(a.Trade?.Gain??-Infinity);
   if(pageSort==='move')return Math.abs(Number(b.Change)||0)-Math.abs(Number(a.Change)||0);
   return String(a.Name).localeCompare(String(b.Name),'ru')||qrank(a)-qrank(b)||((ua??-1)-(ub??-1))||String(a.Variant||'').localeCompare(String(b.Variant||''),'ru');
  });
  head=['Предмет','Точка','Выкуп','Медиана','Изм. 24ч','Продажи','Лоты','Перепродажа','Проверка'];
  body=rows.map(r=>{
   const up=upgradeOf(r),t=r.Trade;
   const upHtml=up===null?'—':`<span class="upgradeLevel ${up>=10?'high':''}">+${up}</span>`;
   const tradeHtml=t?`<b class="${t.Gain>0?(t.Qualifies?'plus':''):'minus'}">${signed(t.Gain)}${rub(t.Gain)}</b><small class="cellSub ${t.Qualifies?'plus':''}">${pct(t.ROI)}</small>`:'—';
   return `<tr data-key="${esc(r.Key)}"><td>${artifactIdentity(r)}</td><td>${upHtml}</td><td>${rub(r.Ask)}</td><td>${rub(r.Median)}</td><td class="${tone(r.Change)}">${pct(r.Change)}</td><td>${cash(r.Sales)}</td><td>${cash(r.Offers)}</td><td>${tradeHtml}</td><td>${ago(r.LotChecked)}</td></tr>`;
  }).join('');
  empty='Нет ликвидных артефактов по этому фильтру. Попробуй изменить редкость, точку или поиск.';
 }else if(view==='flip'&&pageFilter==='items'){
  if(!itemOfferRows){
   if(!itemOfferLoading&&!itemOfferError)loadItemOffers();
   body='';
   empty=itemOfferError?('Не удалось загрузить предложения предметов: '+itemOfferError):'Загружаем предложения предметов…';
   if(itemOfferError)after='<div class="offerFoot"><button class="subtle" data-act="itemsRefresh">Повторить</button></div>';
  }else{
   if(!itemOfferLoading&&!itemOfferError&&!refreshing&&itemOfferRows.length&&S.Now-itemOfferLoadedAt>60)loadItemOffers(true,true);
   const fee=Number(S.Config.Fee)||0,extra=Number(S.Config.Extra)||0,analyzed=itemOfferRows.length;
   const staleCount=itemOfferRows.filter(o=>o.stale).length;
   const freshInfo=`<span id="itemOfferFreshInfo">${freshInfoText(itemOfferLoadedAt,itemOfferDiffReady,itemOfferNew)}</span>`;
   const staleNote=staleCount?`<p class="caution">В расчёт входят устаревшие снимки (${cash(staleCount)} лотов): цены могли измениться, строки помечены «устарел». Выбери «Показ → Только свежие» для проверенных цен.</p>`:'';
   if(itemView==='summary'){
    const catalog=itemOfferMeta?.catalog?.length?itemOfferMeta.catalog:[...new Map(itemOfferRows.map(o=>[o.id,{id:o.id,name:o.name,cat:o.cat}])).values()];
    const byItem=new Map();
    for(const o of itemOfferRows){const arr=byItem.get(o.id);if(arr)arr.push(o);else byItem.set(o.id,[o]);}
    const rowsS=[];
    for(const a of catalog){
     if(itemCat&&a.cat!==itemCat)continue;
     if(pageQuery&&!(a.name+' '+a.id+' '+a.cat+' '+cat(a.cat)).toLowerCase().includes(pageQuery))continue;
     const all=byItem.get(a.id)||[];
     let best=null,bestNet=-Infinity,profitCount=0,bestNoTarget=null,staleOffers=0,newCount=0,latestStart=0;
     for(const o of all){
      if(o.stale)staleOffers++;
      if(isNewLot(o))newCount++;
      const startAt=Number(o.start)||0;if(startAt>latestStart)latestStart=startAt;
      const st=itemStats(o,fee,extra);
      if(st&&st.net>0)profitCount++;
      if(st&&st.net>bestNet){best={o,s:st};bestNet=st.net;}
      if(!bestNoTarget||o.price<bestNoTarget.price)bestNoTarget=o;
     }
     const bestOffer=best?best.o:bestNoTarget,bs=best?best.s:null;
     rowsS.push({a,all,bestOffer,bs,profitCount,staleOffers,newCount,latestStart});
    }
    rowsS.sort((x,y)=>{
     if(pageSort==='name')return String(x.a.name).localeCompare(String(y.a.name),'ru');
     if(pageSort==='lots')return (y.all.length-x.all.length)||String(x.a.name).localeCompare(String(y.a.name),'ru');
     if(pageSort==='new')return (y.latestStart-x.latestStart)||(y.newCount-x.newCount)||String(x.a.name).localeCompare(String(y.a.name),'ru');
     const act=(y.all.length>0?1:0)-(x.all.length>0?1:0);
     if(act)return act;
     return ((y.bs?.net??-Infinity)-(x.bs?.net??-Infinity))||String(x.a.name).localeCompare(String(y.a.name),'ru');
    });
    const withLots=rowsS.filter(r=>r.all.length).length,withProfit=rowsS.filter(r=>r.profitCount>0).length,newTotal=rowsS.reduce((n,r)=>n+r.newCount,0);
    head=['Предмет','Категория','Лотов','Лучшее предложение','Рынок','Получу за лот','Плюс к покупке','Проверка'];
    body=rowsS.map(({a,all,bestOffer,bs,profitCount,staleOffers,newCount})=>{
     const q=bestOffer?.quality?{Quality:bestOffer.quality,QualityRank:Number(bestOffer.quality_rank)}:null;
     if(!bestOffer)return `<tr data-item-id="${esc(a.id)}"><td><div class="tname">${thumb({ID:a.id})}<div><b>${esc(a.name)}</b><small>${esc(a.id)}</small></div></div></td><td>${esc(cat(a.cat))}</td><td><b>0</b></td><td><span class="cellSub">нет активных лотов</span></td><td>—</td><td>—</td><td>—</td><td>—</td></tr>`;
     const o=bestOffer,isNew=isNewLot(o);
     const disc=bs?bs.disc:NaN;
     const lotCell=`<b>${rub(o.price)}</b>${isNew?' <span class="badge up">новый</span>':''}${q?' '+qualityBadge(q):''}<small class="cellSub">${o.amount>1?cash(o.amount)+' × '+rub(o.unit)+'/шт':'1 шт.'}</small>`;
     const market=bs?`<b>${rub(bs.median)}${o.amount>1?'/шт':''}</b><small class="cellSub ${disc>=0?'plus':'minus'}">${disc>=0?'дешевле на ':'дороже на '}${cash(Math.abs(disc),1)}%${bs.basis==='7д'?' · 7д':''}</small>`:'<span class="cellSub">нет продаж</span>';
     const payout=bs?`<b>${rub(bs.saleAfterFee)}</b><small class="cellSub">после комиссии ${cash(S.Config.Fee)}%</small>`:'—';
     const profit=bs?`<b class="${tone(bs.net)}">${bs.net>=0?'+':''}${rub(bs.net)}</b><small class="cellSub ${tone(bs.roi)}">${pct(bs.roi)}</small>`:'—';
     return `<tr data-item-id="${esc(a.id)}"${o.stale?' class="staleOffer"':''}><td><div class="tname">${thumb({ID:a.id})}<div><b>${esc(a.name)}</b><small>${esc(a.id)}</small></div></div></td><td>${esc(cat(a.cat))}</td><td><b>${cash(all.length)}</b>${newCount?`<small class="cellSub plus">новых ${cash(newCount)}</small>`:''}${profitCount?`<small class="cellSub plus">выгодных ${cash(profitCount)}</small>`:''}${staleOffers?`<small class="cellSub"><span class="warnDot">устарело ${cash(staleOffers)}</span></small>`:''}</td><td>${lotCell}</td><td>${market}</td><td>${payout}</td><td>${profit}</td><td>${o.stale?'<span class="warnDot">устарел</span> ':''}${ago(o.checked)}</td></tr>`;
    }).join('');
    if(!rowsS.length)empty=pageQuery?'Нет предметов по поиску.':'Нет предметов по фильтру.';
    const stats=`Предметов: ${cash(rowsS.length)}${rowsS.length!==catalog.length?` из ${cash(catalog.length)}`:''} · с лотами ${cash(withLots)} · новых за 30 мин ${cash(newTotal)} · с выгодными ${cash(withProfit)} · лотов ${cash(analyzed)} · свежих ${cash(analyzed-staleCount)} · ${freshInfo}`;
    after=`${staleNote}<div class="offerFoot"><span>${stats}</span><span class="offerActions"><button class="subtle" data-act="refreshData">Проверить новые</button><button class="subtle" data-act="itemShowNewLots">Новые лоты</button><button class="subtle" data-act="itemShowAllLots">Все лоты</button></span></div>`;
   }else{
    const list=[];
    for(const o of itemOfferRows){
     if(itemCat&&o.cat!==itemCat)continue;
     if(itemOnly&&o.id!==itemOnly)continue;
     if(pageQuery&&!(o.name+' '+o.id+' '+o.cat+' '+o.variant+' '+cat(o.cat)).toLowerCase().includes(pageQuery))continue;
     if(itemScope==='fresh'&&o.stale)continue;
     if(itemScope==='new'&&!isNewLot(o))continue;
     if(itemScope==='min50'&&Number(o.price)<50000)continue;
     const st=itemStats(o,fee,extra);
     if(itemScope==='positive'&&(!st||st.net<=0))continue;
     if(itemScope==='big'&&(!st||st.net<100000))continue;
     list.push({o,s:st});
    }
    list.sort((a,b)=>itemOfferCompare(a,b,pageSort));
    const total=list.length,shown=list.slice(0,itemOfferShown);
    const itemCount=new Set(itemOfferRows.map(o=>o.id)).size,catalogTotal=Number(itemOfferMeta?.catalog_items)||0;
    head=['Предмет','Лот','Рыночная медиана','Получу за лот','Плюс к покупке','Продажи','Лоты','Проверка'];
    body=shown.map(({o,s})=>itemOfferRowHtml(o,s)).join('');
    if(!total)empty=itemScope==='new'?'Нет новых лотов за 30 мин по фильтру. Переключи «Показ» на «Все лоты» или измени категорию/поиск.':itemScope==='fresh'?'Нет свежих предложений по фильтру: снимки обновляются. Переключи «Показ» на «Все лоты».':'Нет предложений по фильтру. Переключи «Показ» на «Все лоты» или измени категорию/поиск.';
    const itemName=itemOnly?((itemOfferMeta?.catalog||[]).find(a=>a.id===itemOnly)?.name||itemOfferRows.find(o=>o.id===itemOnly)?.name||itemOnly):'';
    const lead=itemOnly?`Предмет: ${esc(itemName)} · `:'';
    const stats=`${lead}Проанализировано ${cash(analyzed)} лотов · предметов ${cash(itemCount)}${catalogTotal?` (в каталоге ${cash(catalogTotal)})`:''} · свежих ${cash(analyzed-staleCount)}${staleCount?` · устаревших ${cash(staleCount)}`:''} · показано ${cash(shown.length)} из ${cash(total)} · ${freshInfo}`;
    after=`${staleNote}<div class="offerFoot"><span>${stats}</span><span class="offerActions"><button class="subtle" data-act="refreshData">Проверить новые</button>${total>shown.length?`<button class="subtle" data-act="itemOfferMore">Показать ещё ${cash(Math.min(OFFER_PAGE,total-shown.length))}</button>`:''}</span></div>`;
   }
  }
 }else if(view==='flip'&&pageFilter==='offers'){
  if(!offerRows){
   if(!offerLoading&&!offerError)loadArtifactOffers();
   body='';
   empty=offerError?('Не удалось загрузить предложения: '+offerError):'Загружаем все предложения артефактов…';
   if(offerError)after='<div class="offerFoot"><button class="subtle" data-act="offersRefresh">Повторить</button></div>';
  }else{
   if(!offerLoading&&!offerError&&!refreshing&&offerRows.length&&S.Now-offerLoadedAt>60)loadArtifactOffers(true,true);
   const fee=Number(S.Config.Fee)||0,extra=Number(S.Config.Extra)||0,analyzed=offerRows.length;
   const staleCount=offerRows.filter(o=>o.stale).length;
   const freshInfo=`<span id="offerFreshInfo">${freshInfoText(offerLoadedAt,offerDiffReady,offerNew)}</span>`;
   const staleNote=staleCount?`<p class="caution">В расчёт входят устаревшие снимки (${cash(staleCount)} лотов): цены могли измениться, строки помечены «устарел». Выбери «Показ → Только свежие» для проверенных цен.</p>`:'';
   if(offerView==='summary'){
    const catalog=offerMeta?.catalog?.length?offerMeta.catalog:[...new Map(offerRows.map(o=>[o.id,o.name])).entries()].map(([id,name])=>({id,name}));
    const byArt=new Map();
    for(const o of offerRows){const arr=byArt.get(o.id);if(arr)arr.push(o);else byArt.set(o.id,[o]);}
    const goneByArt=new Map();
    for(const g of offerGone){const arr=goneByArt.get(g.id);if(arr)arr.push(g);else goneByArt.set(g.id,[g]);}
    const rowsS=[];
    for(const a of catalog){
     if(pageQuery&&!(a.name+' '+a.id).toLowerCase().includes(pageQuery))continue;
     const all=byArt.get(a.id)||[],goneCount=(goneByArt.get(a.id)||[]).length;
     const offers=all.filter(o=>qualityOk({Quality:o.quality,QualityRank:o.quality_rank}));
     if(pageQuality&&!offers.length)continue;
     let best=null,bestNet=-Infinity,profitCount=0,bestNoTarget=null,newCount=0,latestStart=0;
     for(const o of offers){
      if(isNewLot(o))newCount++;
      const startAt=Number(o.start)||0;if(startAt>latestStart)latestStart=startAt;
      const target=offerTargetFor(o,offerMode,fee,extra,upgradeCost);
      const nat=nativeInfo(o,fee,extra);
      if(target&&target.net>0)profitCount++;
      if(target&&target.net>bestNet){best={o,target,nat};bestNet=target.net;}
      if(!bestNoTarget||o.price<bestNoTarget.price)bestNoTarget=o;
     }
     const bestOffer=best?best.o:bestNoTarget;
     const qr=[...new Set(offers.map(o=>Number(o.quality_rank)).filter(Number.isInteger))].sort((x,y)=>x-y);
     const staleOffers=offers.filter(o=>o.stale).length;
     rowsS.push({a,offers,all,best,bestOffer,profitCount,qr,staleOffers,newCount,latestStart,goneCount});
    }
    rowsS.sort((x,y)=>{
     if(pageSort==='name')return x.a.name.localeCompare(y.a.name,'ru');
     if(pageSort==='lots')return (y.offers.length-x.offers.length)||x.a.name.localeCompare(y.a.name,'ru');
     if(pageSort==='new')return (y.latestStart-x.latestStart)||(y.newCount-x.newCount)||x.a.name.localeCompare(y.a.name,'ru');
     if(pageSort==='price'){const px=x.bestOffer?x.bestOffer.price:Infinity,py=y.bestOffer?y.bestOffer.price:Infinity;return px-py||((y.best?.target.net??-Infinity)-(x.best?.target.net??-Infinity))||x.a.name.localeCompare(y.a.name,'ru');}
     return ((y.best?.target.net??-Infinity)-(x.best?.target.net??-Infinity))||x.a.name.localeCompare(y.a.name,'ru');
    });
    const visibleWithLots=rowsS.filter(r=>r.offers.length).length,visibleProfit=rowsS.filter(r=>r.profitCount>0).length,newTotal=rowsS.reduce((n,r)=>n+r.newCount,0);
    head=['Артефакт','Лотов','Лучшее предложение','Цель','Чистыми','Продажи цели','Качества','Проверка'];
    body=rowsS.map(({a,offers,all,best,bestOffer,profitCount,qr,staleOffers,newCount,goneCount})=>{
     const qs=qr.length?qr.map(r=>`<span class="qbadge q-${qualityClasses[r]||'ordinary'}">${esc(qualityNames[r]||('Кач. '+r))}</span>`).join(' '):'—';
     if(!offers.length)return `<tr data-offer-artifact="${esc(a.id)}"><td><div class="tname">${thumb({ID:a.id})}<div><b>${esc(a.name)}</b><small>${esc(a.id)}</small></div></div></td><td><b>0</b>${all.length?`<small class="cellSub">всего ${cash(all.length)}</small>`:''}</td><td><span class="cellSub">${all.length?'нет лотов под фильтр':'нет активных лотов'}</span></td><td>—</td><td>—</td><td>—</td><td>—</td><td>—</td></tr>`;
     const o=bestOffer,t=best?best.target:null,nat=best?best.nat:nativeInfo(o,fee,extra);
     const q=o.quality?{Quality:o.quality,QualityRank:o.quality_rank}:null;
     const lotCell=`<span class="upgradeLevel ${o.upgrade>=10?'high':''}">+${o.upgrade}</span>${q?' '+qualityBadge(q):''} <b>${rub(o.price)}</b><small class="cellSub">${o.amount>1?cash(o.amount)+' × '+rub(o.unit)+'/шт':'1 шт.'}${o.stale?' · устарел':''}</small>`;
     let targetCell='<span class="cellSub">нет сделок для цели</span>',netCell='—',salesCell='—';
     if(t){
      targetCell=`${t.kind==='upgrade'?`<span class="upgradeLevel ${t.level>=10?'high':''}">+${t.level}</span>`:`<span class="upgradeLevel">+${o.upgrade}</span>`} <b>${rub(t.median)}${o.amount>1?'/шт':''}</b><small class="cellSub">${t.kind==='upgrade'?'заточка с +'+o.upgrade:'без заточки'} · ${esc(t.basis)}</small>`;
      netCell=`<b class="${tone(t.net)}">${signed(t.net)}${rub(t.net)}</b><small class="cellSub ${tone(t.roi)}">${pct(t.roi)}</small>`;
      salesCell=`<b>${cash(t.sales_24||0)}</b> сд. 24ч<small class="cellSub">7д ${cash(t.sales_7||0)} · лотов ${cash(t.offers||0)}${t.ask>0?' · мин. '+rub(t.ask):''}</small>`;
     }
     return `<tr data-offer-artifact="${esc(a.id)}"${o.stale?' class="staleOffer"':''}><td><div class="tname">${thumb({ID:a.id})}<div><b>${esc(a.name)}</b><small>${esc(a.id)}</small></div></div></td><td><b>${cash(offers.length)}</b>${newCount?`<small class="cellSub plus">новых ${cash(newCount)}</small>`:''}${profitCount?`<small class="cellSub plus">выгодных ${cash(profitCount)}</small>`:''}${goneCount?`<small class="cellSub"><span class="warnDot">ушло ${cash(goneCount)}</span></small>`:''}${staleOffers?`<small class="cellSub"><span class="warnDot">устарело ${cash(staleOffers)}</span></small>`:''}${all.length>offers.length?`<small class="cellSub">всего ${cash(all.length)}</small>`:''}</td><td>${lotCell}</td><td>${targetCell}</td><td>${netCell}</td><td>${salesCell}</td><td>${qs}</td><td>${o.stale?'<span class="warnDot">устарел</span> ':''}${ago(o.checked)}</td></tr>`;
    }).join('');
    if(!rowsS.length)empty=pageQuery?'Нет артефактов по поиску.':'Нет артефактов по фильтру.';
    const goneSold=offerGone.filter(o=>o.status==='sold').length,goneExpired=offerGone.filter(o=>o.status==='expired').length,goneOther=offerGone.length-goneSold-goneExpired;
    const goneInfo=offerGone.length?` · ушло с аукциона ${cash(offerGone.length)} (продано ${cash(goneSold)}${goneExpired?` · истекло ${cash(goneExpired)}`:''}${goneOther?` · снято/нет ${cash(goneOther)}`:''})`:'';
    const stats=`Артефактов: ${cash(rowsS.length)}${rowsS.length!==catalog.length?` из ${cash(catalog.length)}`:''} · с активными лотами ${cash(visibleWithLots)} · новых за 30 мин ${cash(newTotal)} · выгодных ${cash(visibleProfit)} · лотов ${cash(analyzed)} · свежих ${cash(analyzed-staleCount)}${goneInfo} · ${freshInfo}`;
    after=`${staleNote}<div class="offerFoot"><span>${stats}</span><span class="offerActions"><button class="subtle" data-act="refreshData">Проверить новые</button><button class="subtle" data-act="offerShowNewLots">Новые лоты</button>${offerGone.length?`<button class="subtle" data-act="offerShowGone">Ушли (${cash(offerGone.length)})</button>`:''}<button class="subtle" data-act="offerShowAllLots">Все лоты</button></span></div>`;
   }else{
    const items=[];
    const sourceRows=offerScope==='gone'?offerGone:offerRows;
    for(const o of sourceRows){
     if(offerArtifact&&o.id!==offerArtifact)continue;
     if(!qualityOk({Quality:o.quality,QualityRank:o.quality_rank}))continue;
     if(pageQuery&&!(o.name+' '+o.id+' '+o.variant+' '+o.quality).toLowerCase().includes(pageQuery))continue;
     if(offerScope!=='gone'&&offerScope==='fresh'&&o.stale)continue;
     if(offerScope!=='gone'&&offerScope==='new'&&!isNewLot(o))continue;
     const target=offerTargetFor(o,offerMode,fee,extra,upgradeCost);
     const nat=nativeInfo(o,fee,extra);
     if(offerScope!=='gone'){
      const expensiveEnough=Number(o.price)>=MIN_ARTIFACT_PRICE;
      if(offerScope==='all100'&&!expensiveEnough)continue;
      if(offerScope==='positive100'&&(!target||target.net<=0||!expensiveEnough))continue;
      if(offerScope==='positive'&&(!target||target.net<=0))continue;
      if(offerScope==='big'&&(!target||target.net<100000))continue;
      if(offerScope==='discount'&&(!(nat&&nat.net>0)||!expensiveEnough))continue;
     }
     items.push({o,target,nat});
    }
    items.sort((a,b)=>offerCompare(a,b,pageSort));
    const total=items.length,shown=items.slice(0,offerShown);
    const artifactCount=new Set(offerRows.map(o=>o.id)).size,catalogTotal=Number(offerMeta?.catalog_artifacts)||0;
    head=['Предмет','Лот','Своя точка','Цель','Чистыми','Продажи цели','Лоты цели','Проверка'];
    body=shown.map(({o,target,nat})=>offerRowHtml(o,target,nat)).join('');
    if(!total)empty=offerScope==='gone'?'Пока нет недавно ушедших лотов. Они появятся здесь, когда лот исчезнет с аукциона (продан, истёк или снят).':offerScope==='new'?'Нет новых лотов за 30 мин по фильтру. Переключи «Показ» на «Все лоты» или измени цель/поиск.':offerScope==='all'||offerScope==='all100'?'Нет активных лотов по этому фильтру.':offerScope==='fresh'?'Нет свежих лотов по этому фильтру: снимки ещё обновляются. Переключи «Показ» на «Все лоты».':offerScope==='discount'?'Нет лотов от 100 000 ₽ дешевле своей медианы после комиссии по этому фильтру.':'Нет выгодных лотов по фильтру. Переключи «Показ» на «Все лоты» или измени цель/поиск.';
    const artName=offerArtifact?((offerMeta?.catalog||[]).find(a=>a.id===offerArtifact)?.name||offerRows.find(o=>o.id===offerArtifact)?.name||offerArtifact):'';
    const lead=offerArtifact?`Артефакт: ${esc(artName)} · `:'';
    const goneSold=offerGone.filter(o=>o.status==='sold').length,goneExpired=offerGone.filter(o=>o.status==='expired').length,goneOther=offerGone.length-goneSold-goneExpired;
    const goneInfo=offerGone.length?` · ушло с аукциона ${cash(offerGone.length)} (продано ${cash(goneSold)}${goneExpired?` · истекло ${cash(goneExpired)}`:''}${goneOther?` · снято/нет ${cash(goneOther)}`:''})`:'';
    const stats=`${lead}Проанализировано ${cash(analyzed)} лотов · артов с лотами ${cash(artifactCount)}${catalogTotal?` из ${cash(catalogTotal)}`:''} · свежих ${cash(analyzed-staleCount)}${staleCount?` · устаревших ${cash(staleCount)}`:''}${goneInfo} · показано ${cash(shown.length)} из ${cash(total)} · ${freshInfo}`;
    after=`${staleNote}<div class="offerFoot"><span>${stats}</span><span class="offerActions"><button class="subtle" data-act="refreshData">Проверить новые</button>${offerGone.length?`<button class="subtle" data-act="offerShowGone">Ушли (${cash(offerGone.length)})</button>`:''}${total>shown.length?`<button class="subtle" data-act="offerMore">Показать ещё ${cash(Math.min(OFFER_PAGE,total-shown.length))}</button>`:''}</span></div>`;
   }
  }
 }else if(view==='flip'&&pageFilter==='period'){
  ({rows,head,body,empty}=periodTable(match));
 }else if(view==='flip'){
  if(pageFilter==='buy'||pageFilter==='fall'){
   const isBuy=pageFilter==='buy',fee=resaleFee();
   const potOf=r=>{const ask=Number(r.Ask)||0,target=Number(r.Trend?.Target)||0;const net=isBuy?target*(1-fee/100)-ask:target-ask;return {net,pct:ask>0?100*net/ask:NaN};};
   rows=S.Rows.filter(r=>!r.Stale&&match(r)&&(isBuy?buyIdea(r):fallIdea(r)));
   rows.sort((a,b)=>{
    const pa=Number(a.Trend?.Projected)||0,pb=Number(b.Trend?.Projected)||0;
    const xa=potOf(a),xb=potOf(b);
    if(pageSort==='potential'||pageSort==='roi')return isBuy?xb.pct-xa.pct:Math.abs(xb.pct)-Math.abs(xa.pct);
    if(pageSort==='cost')return (Number(a.Ask)||0)-(Number(b.Ask)||0);
    if(pageSort==='demand')return (b.Sales||0)-(a.Sales||0);
    if(pageSort==='gain')return isBuy?xb.net-xa.net:xa.net-xb.net;
    return isBuy?pb-pa:pa-pb;
   });
   head=['Предмет','Сейчас','Прогноз','Цель',isBuy?'Чистыми после комиссии':'Снижение к цели','24ч','Спрос 24ч','Лоты','Проверка'];
   body=rows.map(r=>{
    const tr=r.Trend||{},ask=Number(r.Ask)||0,med=Number(r.Median)||0,target=Number(tr.Target)||0;
    const x=potOf(r);
    const sig=isBuy?'<span class="badge up">Купить на рост</span>':'<span class="badge down">Может упасть</span>';
    return `<tr data-key="${esc(r.Key)}"><td>${r.Cat==='artefact'?artifactIdentity(r):tableIdentity(r)}</td><td><b>${rub(ask)}</b><small class="cellSub">мед. ${rub(med)}</small></td><td>${sig}<small class="cellSub ${tone(tr.Projected)}">${pct(tr.Projected)} · ${duration(tr.Window)}</small></td><td>${rub(target)}</td><td><b class="${tone(x.net)}">${signed(x.net)}${rub(x.net)}</b><small class="cellSub ${tone(x.pct)}">${pct(x.pct)}</small></td><td class="${tone(r.Change)}">${pct(r.Change)}</td><td>${cash(r.Sales)} <small>· проверки ${tr.Trials?tr.Hits+'/'+tr.Trials:'—'}</small></td><td>${cash(r.Offers)}</td><td>${ago(r.LotChecked)}</td></tr>`;
   }).join('');
   empty=isBuy?`Нет позиций, где выкуп ниже медианы и даёт прибыль после комиссии ${cash(fee)}%.`:'Нет позиций, где текущая цена выше ожидаемой цели снижения.';
  }else{
   rows=S.Rows.filter(r=>!r.Stale&&r.Trade&&match(r)&&(pageFilter==='all'||(r.Trade.Qualifies&&(pageFilter==='profit'||!r.PartialLots&&(pageFilter==='full'||r.Trade.RecentAtTarget>=3)))));
   rows.sort((a,b)=>pageSort==='gain'?b.Trade.Gain-a.Trade.Gain:pageSort==='cost'?a.Trade.Cost-b.Trade.Cost:pageSort==='demand'?b.Trade.RecentAtTarget-a.Trade.RecentAtTarget:b.Trade.ROI-a.Trade.ROI);
   head=['Предмет','Выкуп лота','Предел выкупа','Продать лот','Прибыль','Доходность','Спрос за 2 ч','Лоты','Проверка'];
   body=rows.map(r=>{
    const t=r.Trade;
    return `<tr data-key="${esc(r.Key)}"><td>${tableIdentity(r)}</td><td>${rub(t.Cost)}</td><td>${rub(t.BuyLimit)}</td><td title="За штуку ${rub(t.Resell)}">${rub(t.Gross)}</td><td class="${tone(t.Gain)}"><b>${signed(t.Gain)}${rub(t.Gain)}</b></td><td class="${tone(t.ROI)}">${pct(t.ROI)}</td><td title="Сделки по цене продажи или выше / все продажи">${demandRatio(t.RecentAtTarget,t.RecentSales)}</td><td>${r.PartialLots?part(true):'все'}</td><td>${ago(r.LotChecked)}</td></tr>`;
   }).join('');
   if(pageFilter!=='all')empty='Подходящих предложений сейчас нет. Проверь цель, бюджет и условия фильтра.';
  }
 }else if(view==='signals'){
  rows=S.Rows.filter(r=>!r.Stale&&r.Trend.Window&&r.Trend.Direction!=='none'&&match(r)&&(pageFilter==='all'||r.Trend.Direction===pageFilter||pageFilter==='tested'&&r.Trend.Trials>=4));
  rows.sort((a,b)=>pageSort==='activity'?b.Sales-a.Sales:pageSort==='time'?b.Last-a.Last:Math.abs(b.Trend.Projected)-Math.abs(a.Trend.Projected));
  head=['Предмет','Динамика','Сигнал','Сценарий','Горизонт','Ориентир за шт.','Сделки','Проверки¹'];
  body=rows.map(r=>{
   const t=r.Trend;
   return `<tr data-key="${esc(r.Key)}"><td>${tableIdentity(r)}</td><td>${CH.spark(r.Chart)}</td><td>${trendBadge(t)}</td><td class="${tone(t.Projected)}">${pct(t.Projected)}</td><td>${duration(t.Window)}</td><td>${rub(t.Target)}</td><td>${t.Recent}</td><td title="Направление совпало / проверено на прошлых периодах">${t.Trials?t.Hits+' / '+t.Trials:'—'}</td></tr>`;
  }).join('');
 }else{
  const liquid=new Set(S.Rows.map(r=>r.Key));
  rows=eventList.filter(e=>liquid.has(e.Key)&&(!feedKey||e.Key===feedKey)&&match(e)&&(pageFilter==='all'||e.Kind===pageFilter));
  head=['Предмет','Событие','Количество','За штуку','Всего','В игре / снимок','Замечено'];
  body=rows.map(e=>`<tr data-key="${esc(e.Key)}" data-seq="${e.Seq}"><td>${tableIdentity(e)}</td><td><span class="event ${e.Kind}">${({lot:'Новый лот',sale:'Продажа',price:'Смена минимума',first:'Первый снимок'})[e.Kind]}</span></td><td>${e.Amount?cash(e.Amount):'—'}</td><td class="${e.Before?tone(e.Price-e.Before):''}">${e.Before?rub(e.Before)+' → ':''}${rub(e.Price)}</td><td>${e.Total?rub(e.Total):'—'}</td><td>${e.Kind==='sale'?marketHours.tag(e.At):''}${stamp(e.At)}</td><td>${compactTime(e.Time)}</td></tr>`).join('');
  empty='Пока нет событий по этому фильтру.';
 }
 const p=$('#page'),scroll=p.scrollLeft,anchor=view==='events'&&p.scrollTop>0?[...p.querySelectorAll('tr[data-seq]')].find(row=>row.getBoundingClientRect().top>=p.getBoundingClientRect().top):null;
 const y=anchor?.getBoundingClientRect().top;
 p.innerHTML=(body?`<table><thead><tr>${head.map(h=>`<th>${h}</th>`).join('')}</tr></thead><tbody>${body}</tbody></table>`:'<div class="blank">'+empty+'</div>')+after;
 p.scrollLeft=scroll;
 if(anchor){
   const next=p.querySelector('[data-seq="'+anchor.dataset.seq+'"]');
   if(next)p.scrollTop+=next.getBoundingClientRect().top-y
 }
 if(view==='signals'&& !$('#footnote').textContent.includes('¹'))$('#footnote').textContent+=' ¹ Сколько раз направление сигнала совпало с движением цены в прошлом / сколько раз удалось проверить.';
}
async function loadFeed(){
 if(view!=='events')return;
 const ticket=++feedTicket;
 const result=await ask('feed?'+new URLSearchParams({kind:pageFilter,key:feedKey,q:pageQuery}));
 if(view!=='events'||ticket!==feedTicket)return;
 eventList=result;renderSecondary()
}
function show(title,html,kind){
 modal=kind;
 $('#modal').innerHTML=`<div class="modalTitle between"><h2 id="modalHeading">${title}</h2><button class="ico" data-act="close" aria-label="Закрыть">${icon('close')}</button></div><div class="modalBody">${html}</div>`;
 if(!$('#dialog').open)$('#dialog').showModal();
}
function close(){modal='';$('#dialog').close()}
$('#dialog').addEventListener('close',()=>{modal='';$('#modal').innerHTML=''});
$('#dialog').addEventListener('click',e=>{if(e.target===$('#dialog'))close()});
function cloudSummary(){
 const c=S.Cloud;
 if(!c)return '';
 const hint=c.Hybrid?'В облаке проверяется список из Telegram. Ноутбук проверяет остальной каталог и подхватывает устаревшие позиции.':'Список наблюдения обновляется в облаке. Приложение загружает готовые цены.';
 const next=S.Paused?'На паузе':c.Busy?'Загружаем…':compactTime(c.Next);
 const note=cloudNotice();
 return `<h3>${c.Hybrid?'Облако и ноутбук':'Облачный сбор'}</h3>
 <div class="summary">
  ${pair('Свежие проверки в облаке',cash(c.Fresh)+' / '+cash(c.Total),c.Fresh?'plus':'')}
  ${pair('Последние цены EXBO',stamp(c.NewestLots))}
  ${pair('Снимок опубликован',stamp(c.ExportedAt))}
  ${pair('Получен на этом устройстве',compactTime(c.LastSync))}
  ${pair('Успешных загрузок',cash(c.Successes)+' / '+cash(c.Requests))}
  ${pair('Следующая проверка',next)}
 </div>
 ${note?`<p class="caution">${esc(note)}</p>`:''}
 <p>${hint} Проверка обновлений каждые ${duration(c.Interval)}. Облако запрашивает цены по расписанию, возможны задержки. Цены старше 20 минут скрыты.</p>
 ${!S.Paused?`<button class="subtle" data-act="syncCloud" ${c.Busy?'disabled':''}>${icon('refresh')}${c.Busy?'Загрузка…':'Обновить из облака'}</button>`:''}`;
}
function statusBody(){
 if(!S.Ready)return '<p>Для проверки лотов подключи приложение EXBO. Текущий регион — '+esc(S.Config.Region)+'.</p><div class="modalActions"><button class="subtle" data-act="settings">Настройки</button><button class="primary" data-act="connect">Подключить EXBO</button></div>';
 const g=S.Rate,expired=g.Reset<S.Now*1000,c=S.Cloud;
 if(c&&!c.Hybrid)return cloudSummary()+`<div class="modalActions"><button class="subtle" data-act="settings">Настройки</button><button class="primary" data-act="${S.Paused?'resume':'pause'}">${S.Paused?'Продолжить':'Пауза'}</button></div>`;
 return `<p>${S.Ready?'Данные аукциона STALZONE для региона '+S.Config.Region+'.':'Подключение не настроено.'} Интерфейс обновляется каждые 4 секунды. Время проверки лотов зависит от квоты и ответа сервера.</p>
  <div class="summary">${pair('Проверено предметов',cash(S.Checked)+' / '+cash(S.Total))}
  <div class="meter"><div style="width:${100*S.Checked/Math.max(1,S.Total)}%"></div></div>
  ${pair('Изучено с начала наблюдения',cash(S.Cached??S.Checked))+pair('Скрыто устаревших снимков',cash(S.Stale||0))+pair('Ликвидных предметов',cash(S.Active),'plus')+pair('Ликвидных вариантов лота',cash(S.Rows.length))+pair('Проверяется сейчас',cash(S.Busy))+pair('Нет торгов / ошибки',cash(S.Skipped)+' / '+cash(S.Failed))}</div>
  ${cloudSummary()}
  <h3>${c?'Запросы с ноутбука':'Скорость обновления'}</h3>
  ${c&&!c.LocalReady?'<p class="caution">Ключи для локального сбора недоступны. Проверь их в настройках.</p>':''}
  ${pair('Запросов за последние 60 с',g.Recent+' / '+(g.Target||g.PerMinute))+pair('Рабочий темп с запасом', (g.Target||g.PerMinute)+' запр./мин')}
  ${pair('Квота сервера',g.Limit?g.Limit+' ед.':'Уточняется')+pair('Расход за запрос',g.Cost+' ед.')+pair('Остаток с учётом очереди',g.Limit&&!expired?g.Remaining+' ед.':'—')}
  ${pair('Сброс квоты',!expired?compactTime(g.Reset/1000):'—')+pair('Паузы по HTTP 429',g.Throttled)+pair('Ошибок подряд',g.ConsecutiveErrors||0)+pair('Успешных повторов после обрыва',cash(g.Recovered||0))+pair('Ответов из кэша',g.CacheHits)+pair('Последний ответ API',compactTime(g.LastOK))}
  ${pair('Запросов в работе',g.Inflight||0)+pair('Резерв квоты',(g.Reserve||0)+' ед.')+pair('Чужой расход квоты',g.Foreign?g.Foreign+' запр./мин':'—')}
  ${S.Warning?`<p class="caution">${esc(S.Warning)}</p>`:''}
  ${g.Shared?`<p class="caution">Квоту EXBO одновременно расходует другая копия приложения или другое устройство с тем же выходом в сеть. Темп снижен автоматически, чтобы обходиться без пауз 429.</p>`:''}
  <p>При запуске обновляем просроченные данные, начиная с ранее ликвидных предметов. Открытый предмет и избранное проверяются чаще. Остаток квоты идёт на поиск ликвидных позиций. Публикация лота в EXBO может запаздывать. Серверный лимит и темп обновления могут меняться.</p>
  <p>Неофициальный локальный инструмент. Не связан с EXBO и STALZONE; сделки в игре совершаются вручную.</p>
  <div class="modalActions"><button class="subtle" data-act="settings">Настройки</button><button class="primary" data-act="${S.Paused?'resume':'pause'}">${icon(S.Paused?'go':'pause')}${S.Paused?'Продолжить':'Пауза'}</button></div>`;
}
function credentialFields(){
 const storage=S.Platform==='linux'?'При сохранении ключи шифруются для твоей учётной записи Linux через systemd-creds.':'Секрет защищён Windows и привязан к твоей учётной записи.';
 return `<p>Введи данные одобренного приложения EXBO. Пароль от игры не нужен. ${storage}</p>
   <form id="credentials" autocomplete="off">
    <div class="fields">
     <label class="field">Client ID<input id="clientID" inputmode="numeric" pattern="[0-9]+" maxlength="14" autocomplete="off" required></label>
     <label class="field">Client Secret<input id="clientSecret" type="password" autocomplete="new-password" minlength="10" maxlength="256" required></label>
    </div>
    ${S.Platform==='linux'?'<label class="sessionOnly"><input id="sessionOnly" type="checkbox">Подключиться только до выхода</label>':''}
    <p id="keyMsg" role="status"></p><button class="primary">Проверить и подключить</button>
   </form>`;
}
async function submitKeys(ev){
 ev.preventDefault();
 const form=ev.currentTarget,btn=form.querySelector('button'),msg=$('#keyMsg');
 btn.disabled=true;msg.textContent='Проверяем доступ…';
 try{
  const credentials={ClientID:$('#clientID').value.trim(),Secret:$('#clientSecret').value.trim()};
  if($('#sessionOnly'))credentials.SessionOnly=$('#sessionOnly').checked;
  const promise=ask('keys',credentials);$('#clientSecret').value='';
  await promise;
  if(form.isConnected)close();
  toast(credentials.SessionOnly?'EXBO подключён до выхода. Ключи не сохранены.':'Ключи проверены. Подключено к EXBO.');
  await sync(true)
 }catch(e){msg.textContent=e.message;btn.disabled=false}
}
function connectEXBO(){
 show('Подключить EXBO',credentialFields(),'connect');
 $('#credentials').onsubmit=submitKeys;
 $('#clientID').focus();
}
function settings(fees=false){
 const c=S.Config;
 show('Настройки',`<form id="options">
  <div class="between"><h3>Аукцион</h3><select id="configRegion" aria-label="Регион">${['RU','EU','NA','SEA','NEA'].map(x=>`<option ${c.Region===x?'selected':''}>${x}</option>`).join('')}</select></div>
  <h3>Только ликвидные предметы</h3>
  <div class="fields">
    ${inputNumber('Сделок за 24 часа от','configSales',c.Sales,10,1000)}
    ${inputNumber('Часов с продажами от','configHours',c.Hours,3,24)}
    ${inputNumber('Давность сделки до, ч','configFreshHours',c.FreshHours,1,6)}
    ${inputNumber('Лотов с выкупом от','configBuyouts',c.Buyouts,2,100)}
  </div>
  <p>Размер пачки, качество и заточка проверяются отдельно. Для интенсивных торгов есть отдельная проверка. Если за 2 часа произошло вчетверо больше сделок, чем задано за сутки, хотя бы в ${Math.max(10,c.Hours*2)} разных минутах, дневной порог по часам не нужен.</p>
  <h3>Расчёт сделки</h3>
  <div class="fields">
    ${inputNumber('Комиссия, %','configFee',c.Fee,0,50,.01)}
    ${inputNumber('Прочие расходы на лот, ₽','configExtra',c.Extra)}
    ${inputNumber('Снижение за штуку, ₽','configStep',c.Step,1,1e9)}
    ${inputNumber('Бюджет на выкуп, ₽','configBudget',c.Budget,0,1e13)}
    ${inputNumber('Мин. прибыль за лот, ₽','configMinProfit',c.MinProfit,0,1e13)}
    ${inputNumber('Мин. доходность, %','configMinROI',c.MinROI,0,10000,.01)}
  </div>
  <p>Сверь комиссию с игрой. Нулевой бюджет снимает ограничение по сумме. При нулевых целях в подборку попадёт любая прибыль от 1 ₽.</p>
  <div class="modalActions"><button type="button" class="subtle" data-act="close">Отмена</button><button class="primary">Сохранить</button></div>
  </form>
  ${S.Cloud&&!S.Cloud.Hybrid?'<p>Источник данных — облако. Локальные ключи EXBO не используются.</p>':`<details ${S.Ready?'':'open'}><summary>${S.Ready?'Заменить ключи EXBO':'Подключить EXBO'}</summary>
    ${credentialFields()}
  </details>`}`,'settings');
 if(fees)$('#configFee').focus();
 if($('#credentials'))$('#credentials').onsubmit=submitKeys;
 $('#options').onsubmit=async ev=>{
  ev.preventDefault();const c={...S.Config,Region:$('#configRegion').value};
  for(const field of ['Sales','Hours','FreshHours','Buyouts','Fee','Extra','Step','Budget','MinProfit','MinROI']) c[field]=Number($('#config'+field).value);
  try{
   await ask('options',c);close();
   manualLot=null;if(S.Config.Region!==c.Region){key='';D=null;drafts.clear();eventList=[]}
   await sync(true);if(view!=='market'){go(view)}toast('Настройки сохранены')
  }catch(e){fail(e)}
 };
}
function info(kind){
 const r=D?.Row,t=r?.Trend,c=S.Config;
 if(kind==='demand'){
  const target=Number($('#result').dataset.target), hit={n:0,last:0,day:0,two:0};
  for(const x of D.DayLevels||[]){hit.day+=x.Count;hit.two+=x.Recent;if(x.Total>=target){hit.n+=x.Count;hit.last+=x.Recent}}
  return show('Проверка спроса',`<h3>${esc(r.Name)} · ${packLabel(r)}</h3>
   ${pair('Цена выхода за лот',rub(target))+pair('Цена за единицу',rub(target/r.Pack))}
   <p>Сколько таких же лотов купили по этой цене или дороже</p>
   ${pair('За 2 часа',demandRatio(hit.last,hit.two))+pair('За 24 часа',demandRatio(hit.n,hit.day))}
   <p>${r.Partial?'История за сутки неполная. ':''}Сравниваем только завершённые продажи того же размера и варианта. Расчёт не зависит от периода графика. Прошлые сделки не обещают новую продажу.</p>`,'demand');
 }
 if(kind==='packs'){const rest=variantDetail(r);return show('Размер лота',`<p>${esc(r.Name)} ${qualityBadge(r)}${rest?' · '+esc(rest):''}</p><div class="packTable">${samePacks(r).map(x=>`<button data-key="${esc(x.Key)}" class="${x.Key===key?'current':''}"><span><b>${packLabel(x)} шт.</b><small>${salesLabel(x.Sales,x.Partial)} за 24 ч</small></span><span>Выкуп за шт.<b>${rub(x.Ask)}</b></span><span>Медиана<b>${rub(x.Median)}</b></span></button>`).join('')}</div>
  <p>Только размеры с частыми продажами и активными лотами. Средняя цена, сигналы и расчёт сделки относятся к выбранному размеру пачки.</p>`,'packs')}
 if(kind==='data')return show('Полнота данных',`<p>${esc(r.Name)} · ${esc(r.ID)} · ${c.Region}</p>
  ${pair('Проверка лотов',stamp(r.LotChecked))+pair('Последняя смена минимума',stamp(r.Changed))+pair('Снимок лотов с учётом кэша',stamp(r.LotsAsOf))+pair('Новейший видимый лот',stamp(r.LastLot)+' · '+ago(r.LastLot))+pair('Лотов получено / всего',cash(r.ReadLots)+' / '+cash(r.TotalLots))+pair('Выкупов в этой группе',cash(r.Offers))}
  <p class="${r.PartialLots?'caution':''}">${esc(D.LotsIssue||'Доступные страницы получены. Лоты только со ставкой исключены.')}</p>
  <h3>Завершённые сделки</h3>
  ${pair('История проверена',stamp(r.Checked))+pair('Последняя сделка',stamp(r.Last))+pair('Локальных записей в группе',cash(D.Stored))+pair('Активных часовых интервалов',r.Hours+' из 24')}
  <p>${D.Partial?esc(D.HistoryIssue||'Получена часть истории')+' Объёмы за период могут быть выше.':'История за выбранное время доступна.'} ${r.ActiveBurst?'Сработал отбор по высокой частоте продаж.':''}</p>
  <p>Плюс у объёма или числа сделок означает нижнюю границу. Пропущенные страницы не экстраполируются. Задержка публикации лотов на стороне EXBO возможна даже после успешного запроса.</p>
  <button class="primary" data-act="refresh">Проверить ещё раз</button>`,'data');
 if(kind==='forecast')return show('Сценарий изменения цены',`<h3>${esc(r.Name)}</h3>${trendBadge(t)}<p>${esc(t.Why)}</p>
  ${t.Window?pair('Период оценки',duration(t.Window))+pair('Прежняя медиана · '+cash(t.Previous)+' продаж',rub(t.Reference))+pair('Последняя медиана · '+cash(t.Recent)+' продаж',rub(t.Latest))+pair('Фактическое отклонение',pct(t.Change),tone(t.Change))+(t.Direction!=='none'?pair('Ориентир за штуку',rub(t.Target))+pair('Сценарий изменения',pct(t.Projected),tone(t.Projected)):'')+pair('Совпадений направления',t.Trials?t.Hits+' из '+t.Trials:'Пока нет проверок'):''}
  ${t.Trials?pair('Средняя ошибка сценария',cash(t.ModelError,2)+'%')+pair('Ошибка при неизменной цене',cash(t.BaselineError,2)+'%'):''}
  <p>Сравниваем медиану последних сделок с медианой четырёх предыдущих периодов. Нужно от 8 продаж в последнем периоде и от 16 в предыдущих вместе. При отклонении меньше 2,5% считаем цену стабильной. При большом разбросе пропускаем сигнал.</p>
  <p>Ориентир предполагает возврат на треть расстояния до прежней медианы, но не более чем на 20%. Проверки в прошлом сравнивают направление с медианой следующего завершённого периода. При четырёх проверках и более оставляем только сценарии с большинством совпадений и меньшей ошибкой, чем при неизменной цене. Это оценка без гарантии результата.</p>`,'forecast');
 show('Как считаем',`<h3>Цена за штуку</h3><p>Сравниваем только лоты одного размера. Делим выкуп или сумму покупки на количество предметов в лоте. В среднюю цену входит каждый проданный предмет. Для этого общую сумму продаж делим на общее количество единиц. Медиана — середина отсортированных цен за штуку по сделкам.</p>
  <h3>Перепродажа</h3><p>Считаем выкуп всей выбранной пачки. После выкупа остаётся самый дешёвый из других лотов. Снижаем его цену за штуку на заданный шаг и ограничиваем результат медианой за доступные 24 часа. При сигнале снижения также учитываем более низкий ориентир.</p>
  <p>Из суммы продажи вычитаем комиссию с округлением вверх, дополнительные расходы и цену покупки. Доходность — доля прибыли от суммы выкупа. Предел выкупа показывает, сколько максимум можно заплатить за весь лот с учётом бюджета и обеих целей. При нулевых целях оставляем хотя бы 1 ₽ прибыли.</p>
  <h3>Свой лот</h3><p>Выбери размер пачки рядом с названием предмета. Введи число таких лотов и свои затраты на единицу. Расходы начисляются на каждый лот. Кнопка копирует цену одного лота. Увидишь цену чуть ниже доступного минимума и границу продажи без убытка. Если они несовместимы, результат станет красным.</p>
  <h3>Границы расчёта</h3><p>Цена выхода опирается на снимок торгов. Перепроверь цену, количество и характеристики в игре. Если API передаёт случайные характеристики, сравниваем одинаковые наборы. Различия, которые API не показывает, могут влиять на стоимость. Приложение только читает данные аукциона.</p>
  <h3>Данные</h3><p>Аукцион и каталог предметов — EXBO. Приложение создано независимо. График группирует продажи по времени. Сигнал всегда использует последние сделки независимо от выбранной длины графика.</p>`,'help');
}
const ladderPrice=l=>{if(!l)return null;if(Number(l.sales_24)>0&&Number(l.median_24)>0)return {price:Number(l.median_24),span:'24ч'};if(Number(l.sales_7)>0&&Number(l.median_7)>0)return {price:Number(l.median_7),span:'7д'};return null;};
function ladderHtml(d){
 const ranks=[...new Set((d.levels||[]).map(l=>l.quality_rank))].sort((a,b)=>a-b);
 const qSel=$('#ladderQuality'),tSel=$('#ladderTarget');
 if(!ranks.length)return '<div class="blank">По этому артефакту пока нет сделок с качеством и точкой.</div>';
 let rank=qSel&&qSel.value!==''?Number(qSel.value):ranks[0];
 if(!ranks.includes(rank))rank=ranks[0];
 if(qSel)qSel.innerHTML=ranks.map(r=>{const l=(d.levels||[]).find(x=>x.quality_rank===r);return `<option value="${r}" ${r===rank?'selected':''}>${esc(l?.quality||('Кач. '+r))}</option>`}).join('');
 const target=Math.max(0,Math.min(15,Number(tSel?.value??10)));
 const cost=Math.max(0,Number($('#ladderCost')?.value)||0);
 const levels=(d.levels||[]).filter(l=>l.quality_rank===rank).sort((a,b)=>a.upgrade-b.upgrade);
 const byUp=new Map(levels.map(l=>[l.upgrade,l]));
 const p0=ladderPrice(byUp.get(0)),pt=ladderPrice(byUp.get(target));
 const base=p0?.price||0,targetPrice=pt?.price||0;
 const growth=base>0&&pt?((targetPrice-base)/base*100):NaN;
 const summary=p0&&pt?`Цена +0 → +${target}: <b>${rub(base)}</b> → <b>${rub(targetPrice)}</b> · <b class="${tone(targetPrice-base)}">${targetPrice>=base?'+':''}${rub(targetPrice-base)} (${pct(growth)})</b>`:`Недостаточно данных для +0 → +${target}: нет медианы продаж на одной из точек.`;
 let netLine='';
 if(p0&&pt&&cost>0){
  const net=targetPrice-base-cost,invest=base+cost,netRoi=invest>0?(net/invest*100):NaN;
  netLine=`<p class="ladderNet">Чистая прибыль с заточкой ${rub(cost)}: <b class="${tone(net)}">${net>=0?'+':''}${rub(net)} (${pct(netRoi)})</b></p>`;
 }
 let best=null;
 for(const l of levels){
  if(l.upgrade<=0)continue;
  const p=ladderPrice(l);
  if(!p||base<=0)continue;
  const per=(p.price-base)/l.upgrade;
  if(!best||per>best.per)best={upgrade:l.upgrade,per,total:p.price-base,pct:(p.price-base)/base*100};
 }
 const bestLine=best&&best.per>0?`<p class="ladderBest">Лучший прирост за точку: <b>+${best.upgrade}</b> — <b>${best.per>=0?'+':''}${rub(best.per)}/точка</b> (всего ${best.total>=0?'+':''}${rub(best.total)}, ${pct(best.pct)})</p>`:'';
 let prev=0;
 const rows=levels.map(l=>{
  const p=ladderPrice(l),price=p?.price||0;
  let delta='—',step='—',perPoint='—';
  if(p&&base>0){const dv=price-base;delta=`<span class="${tone(dv)}">${dv>0?'+':''}${rub(dv)} (${pct(dv/base*100)})</span>`;}
  if(p&&prev>0){const sv=price-prev;step=`<span class="${tone(sv)}">${sv>0?'+':''}${rub(sv)} (${pct(sv/prev*100)})</span>`;}
  if(p&&base>0&&l.upgrade>0){const pv=(price-base)/l.upgrade;perPoint=`<span class="${tone(pv)}">${pv>=0?'+':''}${rub(pv)}</span>`;}
  if(p)prev=price;
  const ask=l.ask>0?`${rub(l.ask)}${l.offers?` <small>· ${l.offers} лот.</small>`:''}`:'—';
  return `<tr class="${l.upgrade===target?'chosen':''}"><td><span class="upgradeLevel ${l.upgrade>=10?'high':''}">+${l.upgrade}</span></td><td>${p?`${rub(price)} <small>· ${p.span}</small>`:'—'}</td><td>${cash(l.sales_24||0)} / ${cash(l.sales_7||0)}</td><td>${ask}</td><td>${delta}</td><td>${perPoint}</td><td>${step}</td></tr>`;
 }).join('');
 return `<p class="ladderSummary">${summary}</p>${netLine}${bestLine}
  <p class="note">Цена — медиана продаж за 24 ч (если сделок нет — за 7 дней) по всем наборам свойств одной редкости и точки. «Выкуп» — самый дешёвый активный лот. Затраты на заточку до цели вводятся вручную; чистая прибыль = цена цели − цена +0 − затраты. +0 означает отсутствие заточки. Данные обновляются вместе с аукционом; проверяй лот в игре.</p>
  <div class="scrollTable" style="max-height:330px"><table class="ladderTable"><thead><tr><th>Точка</th><th>Медиана</th><th>Сделки 24ч / 7д</th><th>Выкуп</th><th>Δ от +0</th><th>За точку</th><th>Шаг к пред.</th></tr></thead><tbody>${rows}</tbody></table></div>`;
}
async function openLadder(itemId='',rank=null,target=null,cost=null){
 let ids=[];
 try{const res=await ask('artifacts');ids=(res.items||[]).map(x=>({ID:x.ID||x.id,Name:x.Name||x.name,Cat:x.Cat||x.cat}));}catch(e){}
 ids=ids.filter(x=>x.Cat==='artefact');
 if(!ids.length){const arts=S.Rows.filter(r=>r.Cat==='artefact'&&variantLabel(r));ids=arts.map(r=>({ID:r.ID,Name:r.Name,Cat:r.Cat}));}
 if(!ids.length){toast('Нет артефактов для лестницы');return;}
 const favs=new Set(S.Config.Favorites||[]);
 ids.sort((a,b)=>{const fa=favs.has(a.ID)?0:1,fb=favs.has(b.ID)?0:1;return fa-fb||String(a.Name).localeCompare(String(b.Name),'ru')});
 const current=active();
 const initial=itemId&&ids.some(x=>x.ID===itemId)?itemId:(current?.Cat==='artefact'&&ids.some(x=>x.ID===current.ID)?current.ID:ids[0].ID);
 const preferredTarget=Number.isInteger(target)&&target>=0&&target<=15?target:10;
 const preferredCost=cost!==null&&Number.isFinite(Number(cost))&&Number(cost)>=0?Number(cost):Number(localStorage.getItem('fma.ladderCost')||0);
 show('Лестница цен +0 → +10',`<div class="fields ladderControls">
  <label class="field">Артефакт<select id="ladderItem">${ids.map(r=>`<option value="${esc(r.ID)}" ${r.ID===initial?'selected':''}>${esc(r.Name)}</option>`).join('')}</select></label>
  <label class="field">Редкость<select id="ladderQuality"></select></label>
  <label class="field">Цель<select id="ladderTarget">${Array.from({length:16},(_,i)=>`<option value="${i}" ${i===preferredTarget?'selected':''}>+${i}</option>`).join('')}</select></label>
  <label class="field">Затраты на заточку до цели, ₽<input type="number" id="ladderCost" min="0" step="1000" inputmode="numeric" value="${esc(preferredCost)}"></label>
 </div><div id="ladderBody"><div class="blank">Загрузка…</div></div>`,'ladder');
 const itemSel=$('#ladderItem'),qSel=$('#ladderQuality'),tSel=$('#ladderTarget'),costSel=$('#ladderCost');
 let data=null,preferredRank=Number.isInteger(rank)?rank:null;
 const render=()=>{if(data)$('#ladderBody').innerHTML=ladderHtml(data);};
 const load=async()=>{try{data=await ask('artifact-ladder?item='+encodeURIComponent(itemSel.value));qSel.innerHTML='';render();if(preferredRank!==null&&[...qSel.options].some(x=>Number(x.value)===preferredRank)){qSel.value=String(preferredRank);preferredRank=null;render();}}catch(e){$('#ladderBody').innerHTML=`<div class="blank">${esc(e.message||'Ошибка загрузки')}</div>`;}};
 itemSel.onchange=()=>{preferredRank=null;load()};
 qSel.onchange=render;
 tSel.onchange=render;
 costSel.oninput=()=>{const v=Math.max(0,Number(costSel.value)||0);localStorage.setItem('fma.ladderCost',costSel.value||'0');upgradeCost=v;localStorage.setItem('fma.upgradeCost',String(v));if($('#offerCost'))$('#offerCost').value=String(v);if(view==='flip'&&pageFilter==='offers')renderSecondary();render();};
 await load();
}
async function action(act){
 if(act==='close')return close();
 if(act==='exit')return show('Завершить работу?',`<p>${S?.Cloud?'Обновление на этом устройстве остановится. Облачный сбор продолжится.':'Сбор остановится.'} История и настройки сохранятся.</p><div class="modalActions"><button class="subtle" data-act="close">Отмена</button><button class="primary" data-act="shutdown">Завершить</button></div>`,'exit');
 if(act==='shutdown'){await ctrl('exit');exit=true;close();document.body.innerHTML='<main class="card placeholder"><h1>Сбор остановлен</h1><p>Теперь эту вкладку можно закрыть.</p></main>';return}
 if(!S)return;
 if(act==='connect')return connectEXBO();
 if(act==='hours')return marketHours.open();
 if(act==='comparePeriods'){
  close();go('flip');$('[data-filter="period"]').click();return
 }
 if(act==='itemFeed'&&D)return go('events',D.Row.Key);
 if(act==='resetFeed')return go('events');
 if(act==='settings'||act==='fees')return settings(act==='fees');
 if(act==='status')return show(S.Cloud?'Обновление аукциона':'Подключение к EXBO',statusBody(),'status');
 if(act==='ladder')return openLadder();
 if(act==='offerMore'){offerShown+=OFFER_PAGE;renderSecondary();return}
 if(act==='offersRefresh'){offerLoadedAt=0;loadArtifactOffers(true);return}
 if(act==='offerShowAllLots'){offerView='lots';offerArtifact='';offerScope='all';pageSort='profit';offerShown=OFFER_PAGE;buildBar();if($('#tableQuery'))$('#tableQuery').value=pageQuery;renderSecondary();return}
 if(act==='offerShowNewLots'){offerView='new';offerArtifact='';offerScope='new';pageSort='new';offerShown=OFFER_PAGE;buildBar();if($('#tableQuery'))$('#tableQuery').value=pageQuery;renderSecondary();return}
 if(act==='offerShowGone'){offerView='lots';offerArtifact='';offerScope='gone';pageSort='new';offerShown=OFFER_PAGE;buildBar();if($('#tableQuery'))$('#tableQuery').value=pageQuery;renderSecondary();return}
 if(act==='itemOfferMore'){itemOfferShown+=OFFER_PAGE;renderSecondary();return}
 if(act==='itemsRefresh'){itemOfferLoadedAt=0;loadItemOffers(true);return}
 if(act==='itemShowAllLots'){itemView='lots';itemOnly='';itemScope='all';pageSort='new';itemOfferShown=OFFER_PAGE;buildBar();if($('#tableQuery'))$('#tableQuery').value=pageQuery;renderSecondary();return}
 if(act==='itemShowNewLots'){itemView='new';itemOnly='';itemScope='new';pageSort='new';itemOfferShown=OFFER_PAGE;buildBar();if($('#tableQuery'))$('#tableQuery').value=pageQuery;renderSecondary();return}
 if(act==='refreshData')return refreshData();
 if(act==='syncCloud'){toast(await ctrl('refresh'));await sync(true);return}
 if(act==='pause'||act==='resume'){await ctrl(act);await sync(true);return}
 if(['help','data','forecast','formula','packs','demand'].includes(act))return info(act);
 if(act==='favorite'){
  const id=D.Row.ID;
  let favorites=[...S.Config.Favorites||[]];
  favorites=favorites.includes(id)?favorites.filter(x=>x!==id):[...favorites,id];
  await ask('options',{...S.Config,Favorites:favorites});
  await sync(true);toast(favorites.includes(id)?'Предмет в избранном':'Предмет убран из избранного');return
 }
 if(act==='refresh'&&D){
  if($('#dialog').open)close();
  const feedback=await ctrl('refresh',D.Row.ID);
  toast(feedback===true?'Предмет первый в очереди на проверку':feedback);return
 }
 if(act==='first'){manualLot=null;drawCalc(true);drawBook()}
}
document.addEventListener('click',async e=>{
 const target=e.target.closest('button,[data-key],[data-offer],[data-ladder-id],[data-row-key],[data-offer-artifact],[data-item-id]'); if(!target)return;
 const data=target.dataset;
 try{
  if(data.nav)return go(data.nav);
  if(data.act)return await action(data.act);
  if(data.itemId){itemView='lots';itemOnly=data.itemId;itemScope='all';pageSort='new';itemOfferShown=OFFER_PAGE;buildBar();if($('#tableQuery'))$('#tableQuery').value=pageQuery;$('#page').scrollTop=0;renderSecondary();return}
  if(data.offerArtifact){offerView='lots';offerArtifact=data.offerArtifact;offerScope='all';pageSort='profit';offerShown=OFFER_PAGE;buildBar();if($('#tableQuery'))$('#tableQuery').value=pageQuery;$('#page').scrollTop=0;renderSecondary();return}
  if(data.ladderId)return openLadder(data.ladderId,Number(data.ladderRank),Number(data.ladderTarget),Number(data.ladderCost));
  if(data.rowKey){if(!S.Rows.some(r=>r.Key===data.rowKey&&!r.Stale)){toast('Лот уже не проходит фильтр ликвидности или устарел');return}return selectKey(data.rowKey,true)}
  if(data.key)return selectKey(data.key,view==='flip');
  if(data.list){list=data.list;syncSegments();renderList();return}
  if(data.span){span=data.span;syncSegments();renderMarket(true);return}
  if(data.series){series=data.series;syncSegments();CH.render(D,series);return}
  if(data.book){book=data.book;syncSegments();$('#bookdata').scrollTop=0;drawBook();return}
  if(data.mode){mode=data.mode;syncSegments();drawCalc(true);drawBook();return}
  if(data.offer!==undefined){manualLot=signature(D.Offers[+data.offer]);mode='flip';syncSegments();drawCalc(true);drawBook();if(innerWidth<1000)$('#calculator').scrollIntoView({block:'center',behavior:'smooth'});return}
  if(data.copy){await navigator.clipboard.writeText(data.copy);toast('Сумма за лот скопирована');return}
  if(data.filter){const old=pageFilter;pageFilter=data.filter;
  if(view==='flip'&&old!==pageFilter&&(old==='period'||pageFilter==='period'))togglePeriodFilters(pageFilter==='period');
  if(view==='flip'&&old!==pageFilter){
   if(pageFilter==='offers'){if(!['profit','discount','roi','cheap','price','sales','expire'].includes(pageSort))pageSort='profit'}
   else if(pageFilter==='items'){itemView='summary';itemOnly='';pageSort='profit'}
   else if(!['projected','potential','gain','roi','cost','demand'].includes(pageSort))pageSort='projected';
   offerShown=OFFER_PAGE;itemOfferShown=OFFER_PAGE;buildBar();if($('#tableQuery'))$('#tableQuery').value=pageQuery;
  }
  $$('[data-filter]').forEach(x=>x.classList.toggle('active',x.dataset.filter===pageFilter));$('#page').scrollTop=0;renderSecondary();if(view==='events')await loadFeed()}
 }catch(e){fail(e)}
});
$('#query').oninput=()=>{if(S)renderList()};$('#sort').onchange=()=>{if(S)renderList()};
$('#calcBody').oninput=recalc;
document.addEventListener('keydown',e=>{
 if(e.key==='/'&&!$('#dialog')?.open&&!['INPUT','SELECT'].includes(document.activeElement.tagName)){
  e.preventDefault();$(view==='market'?'#query':'#tableQuery')?.focus()
 }
 if(e.key==='Escape'&&document.activeElement?.type==='search'){document.activeElement.value='';document.activeElement.oninput?.({target:document.activeElement});document.activeElement.blur()}
});
let resizeTimer;
new ResizeObserver(()=>{clearTimeout(resizeTimer);resizeTimer=setTimeout(()=>{if(D&&view==='market'&&!exit)CH.render(D,series)},80)}).observe($('#plot'));
async function sync(force=false){
 if(exit||lock&&!force)return;
 lock=true;const id=++pollID;
 try{
  const fresh=await ask('state');if(id!==pollID)return;
  const old=S;S=fresh;
  if(old&&(old.Config.Region!==fresh.Config.Region||old.Rate.Requests>fresh.Rate.Requests)){focusSent='';renderedVersion='';if(old.Config.Region!==fresh.Config.Region){offerRows=null;offerMeta=null;offerLoadedAt=0;offerError='';itemOfferRows=null;itemOfferMeta=null;itemOfferLoadedAt=0;itemOfferError='';offerNew=0;offerDiffReady=false;itemOfferNew=0;itemOfferDiffReady=false;offerSig='';itemOfferSig='';offerEtag='';itemOfferEtag='';offerGone=[];offerView='summary';offerArtifact='';itemView='summary';itemOnly=''}}
  renderHeader();
  if(modal==='status')$('#modal .modalBody').innerHTML=statusBody();
  if(modal==='hours'&&(!active()||!D||active().Key!==D.Row.Key||active().Checked!==D.Row.Checked||active().LotChecked!==D.Row.LotChecked)){
   close();toast('Данные предмета изменились. Открой актуальное сравнение по часам.')
  }
  if(view==='market')renderMarket(force);
  else if(view==='events')await loadFeed();
  else if(force||old?.Version!==S.Version)renderSecondary();
 }catch(e){
  if(exit)return;
  $('#conn').textContent='Нет связи';$('#statusButton').classList.add('muted');
  $('#warning').hidden=false;$('#warning').textContent='Связь прервана. Проверь, запущен ли Fusty’s Market Analyzer.';
  if(!S)panelMessage('Нет связи с приложением','Запусти Fusty’s Market Analyzer, чтобы продолжить.');
 }finally{if(id===pollID)lock=false}
}
syncSegments();sync(true);
setInterval(()=>{if(!document.hidden&&!exit)sync()},4000);
setInterval(()=>{
 if(document.hidden||exit||!S)return;
 if(view==='flip'&&pageFilter==='offers'&&offerRows&&!refreshing&&!offerLoading&&!offerError&&!$('#dialog')?.open)loadArtifactOffers(true,true);
 else if(view==='flip'&&pageFilter==='items'&&itemOfferRows&&!refreshing&&!itemOfferLoading&&!itemOfferError&&!$('#dialog')?.open)loadItemOffers(true,true);
},AUTO_OFFER_MS);
document.addEventListener('visibilitychange',()=>{
 if(document.hidden||exit)return;
 sync(true);
 if(view==='flip'&&pageFilter==='offers'&&offerRows&&S&&S.Now-offerLoadedAt>=AUTO_OFFER_MS/1000&&!refreshing&&!offerLoading&&!offerError)loadArtifactOffers(true,true);
 else if(view==='flip'&&pageFilter==='items'&&itemOfferRows&&S&&S.Now-itemOfferLoadedAt>=AUTO_OFFER_MS/1000&&!refreshing&&!itemOfferLoading&&!itemOfferError)loadItemOffers(true,true);
});
