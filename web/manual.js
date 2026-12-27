'use strict';

// EXBO lists a single total for each stack. Keep the arithmetic integral
// until the last division. Never round a unit ask up or exclude a price tier.
function bookLimit(price,size,qty,step){
 if(![price,size,qty,step].every(n=>Number.isSafeInteger(n)&&n>0))return 0;
 const diff=BigInt(price)-BigInt(size)*BigInt(step);
 if(diff<=0n)return 0;
 return Number(diff*BigInt(qty)/BigInt(size));
}
function saleCharge(gross,fee,extra){
 // Desktop settings allow hundredths of one percent.
 const points=Math.round(fee*100);
 if(Math.abs(fee*100-points)>1e-8)return Math.ceil(gross*fee/100-1e-8)+extra;
 return Number((BigInt(gross)*BigInt(points)+9999n)/10000n)+extra;
}
function purchaseLimit(net,stressNet,c){
 const points=Math.round(c.MinROI*100);
 const byRate=net<=0?0:Math.abs(c.MinROI*100-points)>1e-8?Math.floor(net/(1+c.MinROI/100)+1e-8):Number(BigInt(net)*10000n/(10000n+BigInt(points)));
 return Math.max(0,Math.min(net-Math.max(1,c.MinProfit),stressNet-1,byRate,c.Budget||Infinity));
}
function marketNow(){
 return S.Now+(lastStateAt?Math.max(0,Math.floor(Date.now()/1000)-lastStateAt):0);
}
function whenLabel(c){
 return c?.BuyPeriod==='night'?['ночью','днём']:['днём','ночью'];
}
function timingText(r){
 const d=r.DayNight;
 const [buy,sell]=whenLabel(d);
 if(d?.TimingOK&&d.PlanBuy>0){
  return `<span>Брать ${buy} до <b>${rub(d.PlanBuy)}</b></span><span>Продать ${sell} до <b>${rub(d.Gross)}</b></span><small>В плюс ${d.NetWins} из ${d.ForwardPairs} раз</small>`;
 }
 const day=d?.Day?.Count?rub(d.Day.Median*r.Pack):'—';
 const night=d?.Night?.Count?rub(d.Night.Median*r.Pack):'—';
 const label=!d?.Enough?'Мало сделок':!d.BuyPeriod?'Цены равны':d.TypicalGain<=0?'Преимущество не покрывает расходы':'Нет устойчивой разницы';
 return `<span>${d?.Enough&&d.BuyPeriod?'Дешевле '+buy+', дороже '+sell:'Без привязки ко времени'}</span><small>Медианы · день ${day} · ночь ${night}</small><small>${label}</small>`;
}
function reviewReason(r,at=marketNow()){
 if(lostPrices||at-S.Now>15)return 'Нет свежего ответа приложения';
 if(!r||!r.Trade||!r.Exit)return 'Нет свежей цены';
 const t=r.Trade,x=r.Exit;
 if(r.Stale||!r.LotsAsOf||!r.HistoryAsOf||at-Math.min(r.LotsAsOf,r.HistoryAsOf)>1200)return 'Устаревшие цены';
 if(r.PartialLots)return 'Часть лотов скрыта';
 if(Math.min(t.End,r.QuoteUntil,x.rival_end)<=at+60)return 'Лот скоро истечёт';
 if(!(x.rival_total>0&&x.rival_amount>0&&x.max_gross>=t.Gross&&x.book_max>=t.Gross&&t.Gross>0))return 'Нет цены конкурента';
 if(t.Gain<=0)return 'Нет прибыли';
 if(!(t.StressGain>0))return 'Риск убытка при снижении';
 if(!t.Qualifies||t.Cost>t.BuyLimit)return 'Ниже цели';
 if(!(t.SoldAtTarget>=3&&t.RecentMoments>=2&&t.ConfirmedUntil>at))return 'Слабый спрос';
 return t.Best?'':'Нужна проверка';
}
function manualEstimate(r,c,cost,rival,amount){
 if(![cost,rival,amount].every(x=>Number.isSafeInteger(x)&&x>0))return null;
 const t=r.Trade,x=r.Exit;
 const gross=Math.min(t.Gross,x.max_gross,bookLimit(rival,amount,r.Pack,c.Step));
 if(!(gross>0))return null;
 const stress=Math.min(t.StressGross,gross);
 const fee=saleCharge(gross,c.Fee,c.Extra);
 const net=gross-fee,stressNet=stress-saleCharge(stress,c.Fee,c.Extra);
 const limit=Math.min(t.BuyLimit,purchaseLimit(net,stressNet,c));
 const gain=net-cost,stressGain=stressNet-cost;
 const roi=100*gain/cost;
 const warning=c.Budget&&cost>c.Budget?'Выше бюджета':gain<=0?'Покупка не окупается':stressGain<=0?'При снижении цены возможен убыток':cost>limit?'Выше предела покупки':'';
 return {cost,gross,stress,limit,gain,fee,stressGain,roi,warning};
}
function reviewFingerprint(r){
 const {Region,Fee,Extra,MinProfit,MinROI,Budget,Step}=S.Config;
 const t=r.Trade;
 return JSON.stringify([Region,Fee,Extra,MinProfit,MinROI,Budget,Step,r.Key,r.DayNight.TimingOK,r.DayNight.PlanBuy,r.DayNight.Gross,t.Start,t.End,t.Cost,t.Qty,t.Gross,t.StressGross,t.BuyLimit,r.Exit.rival_total,r.Exit.rival_amount,r.Exit.rival_end]);
}
let review=null;
function openReview(k){
 const r=S.Rows.find(v=>v.Key===k);
 if(reviewReason(r)){toast('Предложение изменилось. Обнови список.');return}
 const t=r.Trade,x=r.Exit,d=r.DayNight;
 review={key:k,region:S.Config.Region,fingerprint:reviewFingerprint(r),blocked:false};
 show('Сверка перед покупкой',`<div class="dealDesk">
  <div class="between deskItem">${tableIdentity(r)}<button class="subtle" data-copy-name="${esc(r.Name)}" title="Скопировать название для поиска в игре">${icon('copy')}Скопировать</button></div>
  <div class="deskTiming"><div class="timingText">${timingText(r)}</div><small>МСК · 08–22 / 22–08<br>Медианы за 7 суток${d?.Partial?' · часть истории':''}</small></div>
  <div class="deskStatus" id="deskStatus"></div>
  <div id="deskFeedback" role="status" hidden></div>
  <div id="deskInputs">
   <div class="between"><b>Цены в игре, ₽ за лот</b><button class="link" data-reset-deal="1">Как в API</button></div>
   <div class="deskFields">${inputNumber('Выкуп ×'+cash(r.Pack),'deskCost',t.Cost,1,1e13)}${inputNumber('Конкурент, ₽','deskRival',x.rival_total,1,1e13)}${inputNumber('В нём, шт.','deskAmount',x.rival_amount,1,1e9)}</div>
   <small>Найди самый дешёвый за штуку из оставшихся лотов. Введи его полную цену и количество.${x.other_roll?' У конкурента другой набор свойств.':''}</small>
  </div>
  <div id="deskResult" aria-live="polite"></div>
  <div class="between deskActions"><button class="subtle" data-recheck="${esc(r.ID)}">${icon('refresh')}Запросить цены</button><button class="link" data-deal-detail="${esc(k)}">Продажи и лоты ${icon('arrow')}</button></div>
 </div>`,'deal');
 for(const el of $$('#deskInputs input')){
  el.oninput=updateReview;
  el.onpaste=e=>{
   const text=e.clipboardData?.getData('text')?.trim()||'';
   if(!/^\d[\d\s]*₽?$/.test(text))return;
   e.preventDefault();el.value=text.replace(/\D/g,'');updateReview();
  };
  el.onfocus=()=>el.select();
 }
 updateReview();
}
function deskFeedback(msg){
 if(modal!=='deal')return;
 const el=$('#deskFeedback');
 if(!el)return;
 el.hidden=!msg;el.textContent=msg;
}
async function copyDealText(value,message){
 try{
  await navigator.clipboard.writeText(value);
  if(modal==='deal')deskFeedback(message);else toast(message);
 }catch(e){
  const node=document.createElement('input');
  node.readOnly=true;node.value=value;
  const container=(modal==='deal'?$('#deskFeedback'):$('#result'));
  if(!container){toast('Выдели и скопируй вручную');return}
  container.hidden=false;container.appendChild(node);
  node.select();
  let done=false;
  try{done=document.execCommand('copy')}catch(e){}
  if(done){
   node.remove();if(modal==='deal')deskFeedback(message);else toast(message);
  }else{
   node.setAttribute('aria-label','Выделено для ручного копирования');
   node.before('Выделено. Нажми Ctrl+C ');node.focus();node.select();
  }
 }
}
async function recheckDeal(id){
 const requested=review,r=S.Rows.find(v=>v.Key===requested.key);
 const msg=await ctrl('refresh',id);
 if(requested!==review||modal!=='deal')return;
 if(msg===true||msg==='Уже проверяем'){
  review.check={at:marketNow(),before:r?.LotChecked||0,stamp:r?.LotsAsOf||0};
  deskFeedback('Запрос в очереди. Пока показаны предыдущие цены.');
 }else deskFeedback(String(msg));
}
function updateReview(){
 if(modal!=='deal'||!review||!$('#deskResult'))return null;
 const r=S.Rows.find(v=>v.Key===review.key),at=marketNow();
 const reason=reviewReason(r,at),status=$('#deskStatus'),out=$('#deskResult');
 if(reason||review.blocked||review.fingerprint!==reviewFingerprint(r)){
  if(!review.blocked)deskFeedback('');
  review.blocked=true;
  $('#deskInputs').hidden=true;
  $('.deskTiming').hidden=true;
  status.textContent='Расчёт остановлен';
  const reset=!reason&&review.region===S.Config.Region?`<button class="subtle" data-review="${esc(r.Key)}">Взять новые цены</button>`:'';
  out.innerHTML=`<div class="deskStop"><b>${reason||'Цена, лот или условия изменились'}</b><p>Прошлый расчёт больше не действует. Сверь лот заново.</p>${reset}</div>`;
  return null;
 }
 if(review.check){
  if(r.LotChecked>review.check.before){
   deskFeedback(r.LotsAsOf>review.check.stamp?'Ответ обновлён. Лот и цены прежние.':'EXBO вернул тот же снимок. Проверь лот в игре.');review.check=null;
  }else if(at-review.check.at>=45){
   deskFeedback('Пока нет нового ответа. Проверь статус API.');review.check=null;
  }
 }
 const age=Math.max(0,at-Math.min(r.LotsAsOf,r.HistoryAsOf));
 status.textContent=`Снимок ${Math.floor(age/60)} мин ${age%60} с назад · в игре цена могла измениться`;
 const fields=$$('#deskInputs input');
 $('.deskTiming').hidden=fields.some((el,i)=>el.valueAsNumber!==[r.Trade.Cost,r.Exit.rival_total,r.Exit.rival_amount][i]);
 const calc=fields.every(el=>el.validity.valid)&&manualEstimate(r,S.Config,...fields.map(el=>el.valueAsNumber));
 if(!calc){review.rendered='';out.innerHTML='<div class="deskStop">Проверь цену и количество. Нужны целые суммы и цена выше шага.</div>';return null}
 const {gross,stress,fee,gain,limit,stressGain,roi,warning}=calc;
 const [,rival,n]=fields.map(el=>el.valueAsNumber);
 const copy=!warning?`<button class="ico" data-copy-sale="${gross}" title="Копировать сумму выставления" aria-label="Копировать сумму выставления">${icon('copy')}</button>`:'';
 const note=warning||'Проходит по цене и спросу';
 const cap=bookLimit(rival,n,r.Pack,S.Config.Step);
 const markup=`<div class="deskQuote">
  <div><small>Покупка до</small><strong>${rub(limit)}</strong></div>
  <div><small>Выставить ×${cash(r.Pack)}</small><strong>${rub(gross)} ${copy}</strong></div>
  <div><small>Чистыми · ${pct(roi)}</small><strong class="${warning?'minus':'plus'}">${signed(gain)}${rub(gain)}</strong></div>
  </div>
  <div class="deskVerdict ${warning?'minus':'plus'}">${note}</div>
  ${pair('Конкурент за штуку · шаг '+rub(S.Config.Step),rub(rival/n))}
  ${pair('Предел по лотам / продажам',rub(Math.min(cap,r.Exit.book_max))+' / '+rub(r.Exit.sales_max))}
  ${pair('Расходы на лот · '+cash(S.Config.Fee)+'%',rub(fee))}
  ${pair('Если продать за '+rub(stress),signed(stressGain)+rub(stressGain),tone(stressGain))}
  <small>${cash(r.Trade.RecentAtTarget)} продаж за 2 ч от ${rub(r.Trade.Gross)}. Цена выставления ограничена снимком и твоими данными. Покупка вручную.</small>`;
 if(review.rendered!==markup){out.innerHTML=markup;review.rendered=markup}
 return calc;
}
setInterval(()=>{if(modal==='deal'&&!document.hidden)updateReview()},1000);
