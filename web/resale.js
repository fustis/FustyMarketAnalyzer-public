'use strict';

// The Go engine selects the exact lot, competing ask and same-pack sales.
// Keep speculative appreciation separate from opportunities available now.
function offerWarning(t){
 return t?.warning?`<small class="cellSub warnDot">${esc(t.warning)}</small>`:'';
}
let dealScope='all',watchView=false,rawRows=new Map();
function priceUnavailable(t){
 if(t?.median>0&&!t.rival_total)return 'нет конкурента';
 if(t?.median>0)return 'шаг выше доступной цены';
 return (t?.sales_7||t?.sales_24)?'мало продаж':'нет продаж';
}
function bestOffer(row){
 return !reviewReason(row);
}
let seenDeals=new Map(),initialDeals=true;
function detectDeals(reset=false){
 if(reset){seenDeals.clear();initialDeals=true}
 if(!S.Ready||!S.Rows.length)return;
 const at=S.Now;
 for(const [key,entry]of seenDeals)if(at-entry.last>1800)seenDeals.delete(key);
 for(const r of S.Rows){
  if(!bestOffer(r))continue;
  const id=dealID(r),old=seenDeals.get(id);
  seenDeals.set(id,{first:old?.first??(initialDeals?0:at),last:at});
 }
 initialDeals=false;
}
function dealID(r){
 const t=r.Trade;
 return JSON.stringify([r.Key,t.Cost,t.Start,t.End]);
}
function waitCandidate(r,at=marketNow()){
 const d=r.DayNight,w=d?.Watch,x=r.Exit,t=r.Trade;
 return !!(!lostPrices&&at-S.Now<=15&&w&&d.TimingOK&&t&&x&&!t.Best&&!r.Stale&&!r.PartialLots&&t.Cost>w.buy&&w.buy>0&&w.matches>=2&&
  w.sell<=x.own_max&&w.sell<=x.max_gross&&w.gain>0&&w.stress_gain>0&&t.ConfirmedUntil>at&&
  r.QuoteUntil>at+60&&at-Math.min(r.LotsAsOf,r.HistoryAsOf)<=1200);
}
function waitingTable(candidates,match){
 const rows=candidates.filter(r=>match(r)&&(dealScope==='all'||dealScope===r.DayNight.BuyPeriod||dealScope==='pinned'&&S.Config.Favorites?.includes(r.ID)));
 const score=r=>{
  const w=r.DayNight.Watch;
  switch(pageSort){
   case 'gain':return w.gain;
   case 'cost':return -w.buy;
   case 'roi':return w.gain/w.buy;
   case 'demand':return r.Trade.RecentAtTarget;
   case 'safe':return w.stress_gain;
   case 'checked':return Math.min(r.LotsAsOf,r.HistoryAsOf);
   default:return w.buy/r.Trade.Cost;
  }
 };
 rows.sort((a,b)=>score(b)-score(a)||b.DayNight.Watch.matches-a.DayNight.Watch.matches||a.Key.localeCompare(b.Key));
 const head=['Предмет','Сейчас','Купить до','Выставить до','По плану','Если дешевле','Пары','Цены'];
 const body=rows.map(r=>{
  const d=r.DayNight,w=d.Watch,t=r.Trade;
  const [buy,sell]=whenLabel(d);
  return `<tr data-key="${esc(r.Key)}">
   <td>${tableIdentity(r)}</td>
   <td>${rub(t.Cost)}<small class="cellSub warnDot">ждать −${cash(100*(1-w.buy/t.Cost),1)}%</small></td>
   <td><b>${rub(w.buy)}</b><small class="cellSub ${buy==='днём'?'sun':'moon'}">${buy} · ${buy==='днём'?'08–22':'22–08'}</small></td>
   <td><b>${rub(w.sell)}</b><small class="cellSub ${sell==='днём'?'sun':'moon'}">${sell} · ${sell==='днём'?'08–22':'22–08'}</small></td>
   <td><b>+${rub(w.gain)}</b><small class="cellSub">${pct(100*w.gain/w.buy)}</small></td>
   <td><b>+${rub(w.stress_gain)}</b><small class="cellSub">при ${rub(Math.min(w.sell,t.StressGross))}</small></td>
   <td title="В обоих периодах были сделки по указанным ценам или лучше"><b>${w.matches} из ${d.ForwardPairs}</b><small class="cellSub">за 7 суток</small></td>
   <td><button class="link recheck" data-recheck="${esc(r.ID)}" title="Запросить цены">${icon('refresh')}${ago(Math.min(r.LotsAsOf,r.HistoryAsOf))}</button></td>
  </tr>`;
 }).join('');
 const after=`<div class="offerFoot"><span>Целей для наблюдения · ${cash(rows.length)}. Сейчас дороже лимита.</span><button class="subtle" data-deal-view="now">К текущим лотам ${icon('arrow')}</button></div>`;
 return {rows,head,body,empty:lostPrices?'Связь прервана. Ждём свежий ответ приложения.':!S.Rows.length?'Ждём свежие лоты и продажи.':candidates.length?'Нет совпадений. Проверь поиск и фильтры.':'Нет планов с повторяемой ценой покупки и продажи.',after};
}
function dealProgress(){
 const checked=S.Rows.reduce((t,r)=>Math.max(t,r.LotChecked||0),0);
 const syncAt=S.Cloud?.LastSync||0,okAt=S.Rate?.LastOK||0;
 const source=Math.max(okAt,syncAt);
 const status=lostPrices?'Нет связи с приложением':S.Paused?'Проверка на паузе':
  S.Restoring?'После сна осталось проверить '+cash(S.Restoring):
  S.Rate?.ConnectivityIssue?'Восстанавливаем связь с EXBO':
  checked?'Лоты проверены в '+compactTime(checked):
  source&&S.Now-source<120?'Получаем цены':'Ждём ответ';
 const more=S.Rate?.Recent?cash(S.Rate.Recent)+' запр./мин':'';
 const tail=watchView?'Ориентиры за лот при снижении цены':'За весь лот · цены в игре проверь через «Сверить»';
 $('#subtitle').textContent=[status,cash(S.Rows.length)+' '+plural(S.Rows.length,'вариант','варианта','вариантов'),more,tail,'08–22 / 22–08 МСК'].filter(Boolean).join(' · ');
}
function bestTable(match){
 dealProgress();
 const candidates=S.Rows.filter(bestOffer),at=marketNow();
 const wait=S.Rows.filter(r=>waitCandidate(r,at));
 if($('#nowCount'))$('#nowCount').textContent=cash(candidates.length);
 if($('#waitCount'))$('#waitCount').textContent=cash(wait.length);
 if(watchView)return waitingTable(wait,match);
 const recentID=r=>seenDeals.get(dealID(r))?.first||0;
 const rows=candidates.filter(r=>match(r)&&(dealScope!=='timed'||r.DayNight?.TimingOK)&&(dealScope!=='fresh'||S.Now-recentID(r)<300)&&(dealScope!=='pinned'||S.Config.Favorites?.includes(r.ID)));
 const sorting={
  gain:t=>t.Gain, roi:t=>t.ROI, cost:t=>-t.Cost, demand:t=>t.RecentAtTarget,
  safe:t=>t.StressGain
 };
 const value=sorting[pageSort]||sorting.safe;
 rows.sort((a,b)=>(pageSort==='newest'&&(recentID(b)-recentID(a)||b.Trade.Start-a.Trade.Start))||
  (pageSort==='checked'&&Math.min(b.LotsAsOf,b.HistoryAsOf)-Math.min(a.LotsAsOf,a.HistoryAsOf))||
  value(b.Trade)-value(a.Trade)||b.Trade.Gain-a.Trade.Gain||b.Trade.RecentAtTarget-a.Trade.RecentAtTarget||a.Key.localeCompare(b.Key));
 const head=['Предмет','Выкуп лота','Выставить','Чистыми','Если дешевле','Когда · за лот, МСК','Спрос','Сверка'];
 const body=rows.map(r=>{
  const t=r.Trade,c=r.DayNight,x=r.Exit;
  const checked=Math.min(r.LotsAsOf,r.HistoryAsOf);
  const isNew=S.Now-recentID(r)<300;
  const hint=c.TimingOK?'Цены с учётом конкурентов, спроса и затрат. Повторы считаются от покупки до следующего периода.':'Время приведено по медианам за 7 суток. Для выставления используй текущий предел.';
  return `<tr data-key="${esc(r.Key)}" class="${isNew?'dealNew':''}">
   <td>${tableIdentity(r)}${isNew?'<small class="newDeal">Впервые в лучших · до 5 мин</small>':''}</td>
   <td><b>${rub(t.Cost)}</b><small class="cellSub">до ${rub(t.BuyLimit)}</small></td>
   <td title="Конкурент ×${cash(x.rival_amount)} за ${rub(x.rival_total)}. С учётом шага до ${rub(x.book_max)}. По продажам до ${rub(x.sales_max)}."><b>${rub(t.Gross)}</b><small class="cellSub">${rub(t.Resell)} / шт.</small></td>
   <td class="plus"><b>+${rub(t.Gain)}</b><small class="cellSub plus">${pct(t.ROI)}</small></td>
   <td title="Продажа по нижнему квартилю сделок, не выше расчётной цены выхода"><b>+${rub(t.StressGain)}</b><small class="cellSub">при ${rub(t.StressGross)}</small></td>
   <td title="${hint}"><div class="timingText ${c.TimingOK?'confirmed':''}">${timingText(r)}</div></td>
   <td title="Сделки с такой же пачкой по цене выхода или дороже"><b>${cash(t.RecentAtTarget)}</b> за 2 ч<small class="cellSub">${cash(t.SoldAtTarget)} за 24 ч</small></td>
   <td><button class="verifyDeal" data-review="${esc(r.Key)}">Сверить</button><button class="link recheck" data-recheck="${esc(r.ID)}" title="Проверить заново. Лот до ${stamp(t.End)}">${icon('refresh')}${ago(checked)}</button></td>
  </tr>`;
 }).join('');
 const qualifying=S.Rows.filter(r=>r.Trade?.Qualifies&&!r.Stale);
 const rejected=new Map();
 for(const row of qualifying){
  const reason=reviewReason(row);
  if(reason)rejected.set(reason,(rejected.get(reason)||0)+1);
 }
 const reasons=[...rejected].sort((a,b)=>b[1]-a[1]).slice(0,3).map(([label,n])=>esc(label)+' · '+cash(n)).join('   ');
 const losses=S.Rows.filter(r=>r.Trade&&r.Trade.Gain<=0).length;
 const below=S.Rows.filter(r=>r.Trade?.Gain>0&&!r.Trade.Qualifies).length;
 const empty=lostPrices?'Связь прервана. Ждём свежий ответ приложения.':candidates.length?'Нет совпадений. Проверь поиск и фильтры.':
  !S.Rows.length?(S.Paused?'Сбор на паузе. Возобнови его в статусе проверки.':S.Restoring?'Возвращаем цены после сна. Старые лоты скрыты.':'Ждём свежие лоты и продажи. Устаревшие цены скрыты.'):
  qualifying.length?'Есть варианты по цели, но они не прошли проверку.':
  'Подходящих лотов пока нет. '+[losses?'Не окупаются после расходов — '+cash(losses):'',below?'Ниже цели или без запаса — '+cash(below):'',S.Rows.length-losses-below?'Без расчёта — '+cash(S.Rows.length-losses-below):''].filter(Boolean).join(' · ');
 const watchLink=wait.length?`<button class="link" data-deal-view="wait">Планы дня и ночи · ${cash(wait.length)} ${icon('arrow')}</button>`:'';
 const after=`<div class="offerFoot"><span><b>${cash(rows.length)}</b> из ${cash(qualifying.length)} по цели${reasons?'   ·   '+reasons:''}</span>${watchLink}<button class="subtle" data-filter="profit">Все по цели ${icon('arrow')}</button></div>`;
 return {rows,head,body,empty,after};
}

function forecastEvidence(t){
 if(t.Direction==='flat')return 'Стабильно';
 if(!t.Trials)return 'Без проверок';
 if(t.Trials<4)return 'Мало проверок';
 return t.Hits*2>t.Trials&&t.ModelError<t.BaselineError?'Лучше базового':'Нет преимущества';
}

function scenarioTable(match){
 const isBuy=pageFilter==='buy';
 const rows=S.Rows.filter(r=>!r.Stale&&match(r)&&(isBuy?buyIdea(r):fallIdea(r)));
 const potential=r=>isBuy?r.Scenario.Gain:Math.round((r.Trend.Target-r.Ask)*r.Pack);
 const rate=r=>isBuy?r.Scenario.ROI:100*(r.Trend.Target/r.Ask-1);
 rows.sort((a,b)=>{
  switch(pageSort){
   case 'roi':case 'potential':return Math.abs(rate(b))-Math.abs(rate(a));
   case 'gain':return Math.abs(potential(b))-Math.abs(potential(a));
   case 'cost':return a.Ask*a.Pack-b.Ask*b.Pack;
   case 'demand':return b.Sales-a.Sales;
   case 'tested':return b.Trend.Trials-a.Trend.Trials;
   default:return Number(b.Trend.Trials>=4)-Number(a.Trend.Trials>=4)||Math.abs(b.Trend.Projected)-Math.abs(a.Trend.Projected);
  }
 });
 const head=['Предмет','Выкуп лота','Прогноз за шт.','Горизонт',isBuy?'Продать лот':'Цена лота',isBuy?'После затрат':'Изменение','Проверки','Данные'];
 const body=rows.map(r=>{
  const t=r.Trend,x=r.Scenario;
  const gain=potential(r);
  return `<tr data-key="${esc(r.Key)}"><td>${tableIdentity(r)}</td>
   <td><b>${rub(Math.round(r.Ask*r.Pack))}</b><small class="cellSub">${rub(r.Ask)} за шт.</small></td>
   <td>${rub(t.Target)}<small class="cellSub ${tone(t.Projected)}">${pct(t.Projected)}</small></td><td>${duration(t.Window)}</td>
   <td>${rub(isBuy?x.Gross:Math.floor(t.Target*r.Pack))}${isBuy?`<small class="cellSub">${x.Capped?'цена ограничена · ':''}расходы ${rub(x.Fee)}</small>`:''}</td>
   <td><b class="${tone(gain)}">${signed(gain)}${rub(gain)}</b><small class="cellSub">${pct(rate(r))}${x?.MeetsGoal?' · по цели':''}</small></td>
   <td>${t.Trials?t.Hits+' из '+t.Trials:'—'}<small class="cellSub ${t.Trials<4?'warnDot':''}">${forecastEvidence(t)}</small></td>
   <td>${ago(Math.min(r.LotsAsOf,r.HistoryAsOf))}${r.PartialLots?'<small class="cellSub">'+part(true)+'</small>':''}</td></tr>`;
 }).join('');
 return {rows,head,body,empty:isBuy?'Нет подходящих лотов с потенциалом роста после расходов.':'Нет позиций с ожидаемым снижением ниже выкупа.'};
}

function signalsTable(match){
 const rows=S.Rows.filter(r=>{
  const t=r.Trend;
  return !r.Stale&&t.Window&&t.Direction!=='none'&&match(r)&&(pageFilter==='all'||pageFilter===t.Direction||pageFilter==='tested'&&t.Trials>=4);
 });
 rows.sort((a,b)=>{
  const left=a.Trend,right=b.Trend;
  if(pageSort==='activity')return b.Sales-a.Sales;
  if(pageSort==='time')return b.Last-a.Last;
  if(pageSort==='error')return (left.Trials>=4?left.ModelError:Infinity)-(right.Trials>=4?right.ModelError:Infinity)||right.Trials-left.Trials;
  if(pageSort==='tested')return right.Trials-left.Trials;
  return Math.abs(right.Projected)-Math.abs(left.Projected);
 });
 const head=['Предмет','Динамика','Сигнал','Изменение','Горизонт','Ориентир за шт.','Совпадения','Средняя ошибка'];
 const body=rows.map(r=>{
  const t=r.Trend;
  return `<tr data-key="${esc(r.Key)}"><td>${tableIdentity(r)}</td><td>${CH.spark(r.Chart)}</td>
   <td>${trendBadge(t)}<small class="cellSub">${forecastEvidence(t)}</small></td>
   <td class="${tone(t.Projected)}">${pct(t.Projected)}</td><td>${duration(t.Window)}</td>
   <td>${rub(t.Target)}<small class="cellSub">сейчас ${rub(t.Latest)}</small></td>
   <td>${t.Trials?t.Hits+' из '+t.Trials:'—'}</td>
   <td>${t.Trials?`${cash(t.ModelError,1)}%<small class="cellSub">без изменения ${cash(t.BaselineError,1)}%</small>`:'—'}</td></tr>`;
 }).join('');
 return {rows,head,body,empty:'За выбранный период не хватает сопоставимых продаж. Проверь фильтры.'};
}

// Market medians are shown separately from executable prices. Underbid
// remaining offers by the configured step and round the entire lot down.
function offerEconomics(o,t,fee,extra,upgradeCost=0){
 if(!t||!(t.median>0)||!(o.amount>0)||!(o.price>0))return null;
 const proof=t.support;
 const rival=bookLimit(t.rival_total,t.rival_amount,o.amount,S.Config.Step);
 // Even a pooled gift median or a similar artifact cannot certify this pack.
 const salesCap=Math.floor(t.median*o.amount+1e-8);
 const matched=o.row_key&&rawRows.get(o.row_key);
 const cap=matched?.Exit?.sales_max??Infinity;
 const gross=Math.min(salesCap,cap,proof?.gross??Infinity,rival);
 if(!Number.isSafeInteger(gross)||gross<=0)return null;
 const feeAmount=saleCharge(gross,fee,extra);
 const net=gross-feeAmount-o.price-upgradeCost;
 const investment=o.price+upgradeCost;
 const roi=100*net/investment;
 const affordable=!S.Config.Budget||investment<=S.Config.Budget;
 const sales=t.price_sales??(t.source==='набор'?t.source_sales:t.basis==='7д'?t.sales_7:t.sales_24);
 const uncertain=t.kind==='upgrade'&&upgradeCost===0;
 const stress=Math.min(gross,proof?.stress||0);
 const loss=stress-saleCharge(stress,fee,extra)<=investment;
 const warning=!affordable?'выше бюджета':uncertain?'укажи цену заточки':o.stale||o.status?'нет свежих данных':o.partial?'часть лотов':Math.min(o.end,t.rival_end)<=S.Now+60?'скоро истечёт':!(sales>=3)?'мало продаж':!(proof?.until>S.Now&&proof.gross>0)?'спрос не подтверждён':loss&&net>0?'риск убытка при снижении':'';
 const eligible=!warning&&!o.stale&&!o.status;
 return {...t,warning,gross,feeAmount,upgradeCost,net,roi,affordable,eligible,uncertain,saleAfterFee:gross-feeAmount,disc:100*(1-o.unit/t.median),sales24:Number(t.sales_24)||0,sales7:Number(t.sales_7)||0,above24:Number(o.native_above_24)||0,above7:Number(o.native_above_7)||0};
}
