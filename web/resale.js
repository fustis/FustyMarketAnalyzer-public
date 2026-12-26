'use strict';

// The Go engine selects the exact lot, competing ask and same-pack sales.
// Keep speculative appreciation separate from opportunities available now.
function offerWarning(t){
 return t?.warning?`<small class="cellSub warnDot">${esc(t.warning)}</small>`:'';
}
function priceUnavailable(t){
 if(t?.median>0)return 'шаг выше доступной цены';
 return (t?.sales_7||t?.sales_24)?'мало продаж':'нет продаж';
}
function bestOffer(row){
 const t=row.Trade;
 return !!t?.Best&&!row.Stale&&!row.PartialLots&&row.QuoteUntil>S.Now+60&&
  S.Now-Math.min(row.LotsAsOf,row.HistoryAsOf)<=1200;
}
function bestTable(match){
 const candidates=S.Rows.filter(bestOffer);
 const rows=candidates.filter(match);
 const sorting={
  gain:t=>t.Gain, roi:t=>t.ROI, cost:t=>-t.Cost, demand:t=>t.RecentAtTarget,
  safe:t=>t.StressGain
 };
 const value=sorting[pageSort]||sorting.safe;
 rows.sort((a,b)=>value(b.Trade)-value(a.Trade)||b.Trade.Gain-a.Trade.Gain||b.Trade.RecentAtTarget-a.Trade.RecentAtTarget||a.Key.localeCompare(b.Key));
 const head=['Предмет','Купить лот','Выставить','Чистая прибыль','Если дешевле','Спрос','День · ночь за шт.','Данные'];
 const body=rows.map(r=>{
  const t=r.Trade,c=r.DayNight;
  const checked=Math.min(r.LotsAsOf,r.HistoryAsOf);
  const phase=c?.Day.Count||c?.Night.Count;
  const period=phase?`<span class="sun">${marketHours.periodPrice(c.Day)}</span><small class="cellSub moon">${marketHours.periodPrice(c.Night)}</small>`:'—';
  return `<tr data-key="${esc(r.Key)}">
   <td>${tableIdentity(r)}</td>
   <td><b>${rub(t.Cost)}</b><small class="cellSub">до ${rub(t.BuyLimit)}</small></td>
   <td><b>${rub(t.Gross)}</b><small class="cellSub">расходы ${rub(t.Fee)}</small></td>
   <td class="plus"><b>+${rub(t.Gain)}</b><small class="cellSub plus">${pct(t.ROI)}</small></td>
   <td title="Продажа по нижнему квартилю сделок, не выше расчётной цены выхода"><b class="${tone(t.StressGain)}">${signed(t.StressGain)}${rub(t.StressGain)}</b><small class="cellSub">при ${rub(t.StressGross)}</small></td>
   <td title="Продажи такой же пачки по цене выхода или дороже"><b>${cash(t.RecentAtTarget)}</b> за 2 ч<small class="cellSub">${cash(t.SoldAtTarget)} за 24 ч</small></td>
   <td title="Медианы за штуку за 7 суток, МСК">${period}</td>
   <td><button class="link recheck" data-recheck="${esc(r.ID)}" title="Перепроверить только этот предмет">${icon('refresh')}${ago(checked)}</button><small class="cellSub">до ${stamp(t.End)}</small></td>
  </tr>`;
 }).join('');
 const qualifying=S.Rows.filter(r=>r.Trade?.Qualifies&&!r.Stale).length;
 const empty=candidates.length?'Нет совпадений. Проверь поиск и фильтр качества.':qualifying?'По твоей цели есть варианты, но пока не хватает недавних продаж, времени или полных данных по лотам.':'Сейчас нет лотов, которые проходят твой порог прибыли и доходности.';
 const after=`<div class="offerFoot"><span>С недавними продажами <b>${cash(rows.length)}</b> из ${cash(qualifying)} по цели</span><button class="subtle" data-filter="profit">Все по цели ${icon('arrow')}</button></div>`;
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
   <td>${rub(isBuy?x.Gross:Math.floor(t.Target*r.Pack))}${isBuy?`<small class="cellSub">расходы ${rub(x.Fee)}</small>`:''}</td>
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
 const ceiling=t.rival>0?Math.min(t.median,t.rival-S.Config.Step):t.median;
 const gross=Math.floor(ceiling*o.amount+1e-8);
 if(!Number.isSafeInteger(gross)||gross<=0)return null;
 const feeAmount=Math.ceil(gross*fee/100-1e-8)+extra;
 const net=gross-feeAmount-o.price-upgradeCost;
 const investment=o.price+upgradeCost;
 const roi=100*net/investment;
 const affordable=!S.Config.Budget||investment<=S.Config.Budget;
 const sales=t.price_sales??(t.source==='набор'?t.source_sales:t.basis==='7д'?t.sales_7:t.sales_24);
 const uncertain=t.kind==='upgrade'&&upgradeCost===0;
 const warning=!affordable?'выше бюджета':uncertain?'укажи цену заточки':o.stale||o.status?'':o.partial?'часть лотов':o.end<=S.Now+60?'скоро истечёт':!(sales>=3)?'мало продаж':'';
 const eligible=!warning&&!o.stale&&!o.status;
 return {...t,warning,gross,feeAmount,upgradeCost,net,roi,affordable,eligible,uncertain,saleAfterFee:gross-feeAmount,disc:100*(1-o.unit/t.median),sales24:Number(t.sales_24)||0,sales7:Number(t.sales_7)||0,above24:Number(o.native_above_24)||0,above7:Number(o.native_above_7)||0};
}
