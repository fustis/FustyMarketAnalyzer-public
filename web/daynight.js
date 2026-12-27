'use strict';

// The waiting list has a stricter, stress-tested entry than the ordinary
// period comparison. Always carry it through to the table and details.
function periodPlan(r){
 const c=r.DayNight;
 if(!c?.TimingOK)return null;
 if(waitCandidate(r))return c.Watch;
 if(!bestOffer(r)||!(c.PlanBuy>0))return null;
 return {buy:c.PlanBuy,sell:c.Gross,gain:c.PlanGain};
}
const marketHours=(function createMarketHours(){
 const pad=h=>String(h).padStart(2,'0');
 const clock=t=>new Date((t+10800)*1000);
 const hour=t=>clock(t).getUTCHours();
 const day=h=>h>=8&&h<22;
 const name=h=>day(h)?'День':'Ночь';
 const time=t=>pad(hour(t))+':'+pad(clock(t).getUTCMinutes());
 const label=t=>name(hour(t))+' · '+time(t)+' МСК';
 const symbol=light=>`<svg class="icon" aria-hidden="true" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round">${light?'<circle cx="12" cy="12" r="4"/><path d="M12 2v2m0 16v2M2 12h2m16 0h2M5 5l1.5 1.5m11 11L19 19M5 19l1.5-1.5m11-11L19 5"/>':'<path d="M21 13A9 9 0 0 1 11 3a9 9 0 1 0 10 10Z"/>'}</svg>`;
 const tag=t=>`<span class="timeTag ${day(hour(t))?'sun':'moon'}" aria-label="${label(t)}">${symbol(day(hour(t)))}${name(hour(t))}</span>`;
 const periodPrice=p=>p.Count?rub(p.Median):'—';
 const direction=c=>!c.Day.Count||!c.Night.Count?'Мало данных':!c.BuyPeriod?'Цены равны':c.BuyPeriod==='night'?'Ночь → день':'День → ночь';
 const repeated=c=>c.NetWins>=2&&c.NetWins*2>c.ForwardPairs;
 const enough=c=>c.Enough&&c.BuyPeriod&&c.Gross>0;
 const signedRub=n=>signed(n)+rub(n);
 function hint(c){
  if(!c.Day.Count||!c.Night.Count)return 'Нет продаж '+(c.Day.Count?'ночью':'днём');
  if(!c.Enough)return 'Мало сделок для расчёта';
  if(!c.BuyPeriod)return 'Медианы совпадают';
  if(!c.Gross)return 'Шаг выше цены продажи';
  if(!c.ForwardPairs)return 'Пока нет последовательных периодов для проверки';
  return 'Разница покрывала затраты в '+c.NetWins+' из '+c.ForwardPairs+' пар';
 }
 function tile(p,light){
  return `<div class="periodPrice"><div class="periodTitle ${light?'sun':'moon'}">${symbol(light)}${light?'День':'Ночь'} <span>${light?'08:00–22:00':'22:00–08:00'}</span></div>
   <b>${periodPrice(p)}</b><small>${p.Count?salesLabel(p.Count,false)+' · '+cash(p.Volume)+' шт.':'Нет продаж'}</small></div>`;
 }
 function render(r){
  const c=r.DayNight;
  const panel=$('#dayNight');
  panel.hidden=!c;
  if(!c)return;
  const heading=c.BuyPeriod?(c.BuyPeriod==='night'?'Днём дороже':'Ночью дороже'):'Сравнение';
  panel.innerHTML=`<div class="between periodHead"><span>Медиана за штуку · 7 суток · МСК${c.Partial?' · неполная история':''}</span><button class="link" data-act="hours">${icon('clock')}По часам</button></div>
   <div class="periodGrid">${tile(c.Day,true)+tile(c.Night,false)}
    <div class="periodDelta"><span>${heading}${c.BuyPeriod?' на '+cash(c.Spread,1)+'%':''}</span>
     ${enough(c)?`<b class="${tone(c.TypicalGain)}">${signedRub(c.TypicalGain)} <small>за лот</small></b><small>${c.Capped?'При текущем пределе':'По медианам после затрат'}</small>`:`<b>—</b><small>${hint(c)}</small>`}
    </div>
   </div>`;
 }
 function details(d){
  const r=d.Row,c=r.DayNight,plan=periodPlan(r);
  const q=typeof qualityBadge==='function'?qualityBadge(r):'';
  const rest=typeof variantDetail==='function'?variantDetail(r):(r.Variant||'');
  const lot=esc(r.Name)+(q?' '+q:'')+' '+packLabel(r)+(rest?' · '+esc(rest):'');
  const compare=enough(c)?`<h3>${direction(c)} · лот ${packLabel(r)}</h3>
   ${pair('Закупка по низкой медиане',rub(c.TypicalCost))}
   ${pair('Выставить с учётом рынка',rub(c.Gross))}
   ${plan?pair(plan===c.Watch?'Ждать цену до':'План покупки до',rub(plan.buy))+pair('План продажи до',rub(plan.sell))+pair('Прибыль по плану',signedRub(plan.gain)):'<small>Нет подтверждённого плана по времени.</small>'}
   ${pair('Комиссия и расходы',rub(c.Fee))}
   ${pair('Разница после затрат',signedRub(c.TypicalGain),tone(c.TypicalGain))}
   <div class="summary periodScenario">
    ${pair('Выкуп сейчас',rub(c.Cost))}
    ${pair('Предел при текущих лотах',rub(c.BuyLimit))}
    ${pair('Если купить сейчас',signedRub(c.Gain),tone(c.Gain))}
    ${pair('Доходность по сценарию',pct(c.ROI),tone(c.ROI))}
   </div>
   <p>Цена выхода не выше дорогой медианы за вычетом шага ${rub(S.Config.Step)} за штуку. Учитываем цены оставшихся лотов всех размеров и недавние продажи. Лимит покупки учитывает цель, бюджет и снижение цены.${r.PartialLots?' Видна только часть предложений.':''}</p>`:'';
  return `<h3>${lot}</h3>
    <div class="periodGrid mini">${tile(c.Day,true)+tile(c.Night,false)}</div>
    <p>${hint(c)}. ${c.Partial?'История за 7 дней неполная. ':''}Для сравнения нужно по 5 продаж в каждом периоде. Сравниваем закупку и следующий за ней период продажи. В обоих должно быть от 3 сделок. В повторах учитываем шаг и затраты.</p>
    <div class="between hourTitle"><b>По часам · МСК</b><div class="segments"><button data-hour-mode="Count" class="active">Сделки</button><button data-hour-mode="Median">Цена</button></div></div>
    <div id="hourBars" class="hourBars" aria-label="Распределение продаж по часам"></div>
    <div id="hourReadout" class="hourReadout" role="status"></div>
    <p class="hoursNote">Выбери час. Учитываются продажи этой пачки и варианта за последние 7 суток, независимо от масштаба графика.</p>
    ${compare}<button class="primary" data-act="comparePeriods">Сравнить предметы</button>`;
 }
 function open(){
  if(!D?.Row.DayNight||!D.Hourly)return;
  const data=D;
  show('День и ночь',details(data),'hours');
  const slots=data.Hourly;
  let active=slots.reduce((p,x,h)=>x.Count>slots[p].Count?h:p,0);
  function select(h){
   active=h;
   const cell=slots[h];
   for(const node of $$('#hourBars button'))node.setAttribute('aria-pressed',String(+node.dataset.hour===h));
   $('#hourReadout').innerHTML=`<b class="${day(h)?'sun':'moon'}">${pad(h)}:00–${pad((h+1)%24)}:00</b><span>${cell.Count?salesLabel(cell.Count,false)+' · '+cash(cell.Volume)+' шт.':'Нет продаж'}</span><b>${periodPrice(cell)}${cell.Count?' / шт.':''}</b>`;
  }
  function draw(metric){
   const max=Math.max(...slots.map(s=>s[metric]),.01);
   $('#hourBars').innerHTML=slots.map((s,h)=>{
    const text=`${pad(h)}:00, ${salesLabel(s.Count,false)}, ${periodPrice(s)}`;
    return `<button aria-label="${text}" title="${text}" class="${day(h)?'sun':'moon'}" data-hour="${h}"><i style="height:${s.Count?Math.max(3,100*s[metric]/max):0}%"></i><small>${h%4===0?pad(h):''}</small></button>`;
   }).join('');
   for(const el of $$('#hourBars button'))el.onfocus=el.onpointerenter=el.onclick=()=>select(+el.dataset.hour);
   for(const el of $$('[data-hour-mode]')){
    el.classList.toggle('active',el.dataset.hourMode===metric);
    el.setAttribute('aria-pressed',String(el.dataset.hourMode===metric));
    el.onclick=()=>draw(el.dataset.hourMode);
   }
   select(active);
  }
  draw('Count');
 }
 return {label,time,tag,render,open,direction,hint,periodPrice,repeated,enough,signedRub};
})();

function buildPeriodFilters(){
 const panel=$('#periodFilters'),sort=$('#tableSort');
 pageSort='gain';
 sort.innerHTML='<option value="gain">По прибыли за лот</option><option value="spread">По разнице цен</option><option value="roi">По доходности</option><option value="cost">По стоимости</option><option value="demand">По числу сделок</option>';
 $('#subtitle').textContent='Продажи за последние 7 суток по Москве. День с 08:00 до 22:00, ночь с 22:00 до 08:00.';
 panel.innerHTML=`<label class="sort"><select id="buyPeriod" aria-label="Когда дешевле"><option value="any">Все периоды</option><option value="night">Дешевле ночью</option><option value="day">Дешевле днём</option></select></label>
  <label><input id="repeatOnly" type="checkbox"> Регулярно в плюс</label>
  <label><input id="goalOnly" type="checkbox"> Выкуп в пределах цели</label>
  <span id="periodCount"></span>`;
 panel.onchange=()=>{$('#page').scrollTop=0;renderSecondary()};
 $('#footnote').textContent='Показываем итог для текущего выкупа и цены выставления в пределах предложений конкурентов и недавних продаж. В повторах считаем, сколько раз покупка в дешёвый период и продажа в следующий период покрывали комиссию, шаг и сборы. Для плана нужно минимум два таких случая и больше половины удачных пар.';
}

function periodTable(match){
 const {direction,hint,periodPrice,repeated,enough,signedRub}=marketHours;
 const buy=$('#buyPeriod').value,goal=$('#goalOnly').checked,repeat=$('#repeatOnly').checked;
 const rows=S.Rows.filter(r=>{
  const c=r.DayNight;
  return c&&!r.Stale&&match(r)&&(buy==='any'||c.BuyPeriod===buy)&&(!repeat||repeated(c))&&(!goal||c.MeetsGoal&&bestOffer(r));
 });
 function score(c){
  switch(pageSort){
   case 'demand':return c.Day.Count+c.Night.Count;
   case 'cost':return -c.Cost;
   case 'spread':return c.Spread;
   case 'roi':return c.ROI;
   default:return c.Gain;
  }
 }
 rows.sort((a,b)=>{
  const left=a.DayNight,right=b.DayNight;
  if(['gain','roi','spread'].includes(pageSort)&&!!enough(left)!==!!enough(right))return enough(left)?-1:1;
  return score(right)-score(left)||b.Sales-a.Sales||a.Key.localeCompare(b.Key);
 });
 $('#periodCount').textContent=cash(rows.length)+' '+plural(rows.length,'вариант','варианта','вариантов');
 const head=['Предмет','День за шт.','Ночь за шт.','Дешевле → дороже','Повторы','Выкуп лота','Брать до','Выставить до','Сейчас чистыми'];
 const cell=(p,cls)=>`<td><b class="${cls}">${periodPrice(p)}</b><small class="periodDetail">${salesLabel(p.Count,false)}</small></td>`;
 const body=rows.map(r=>{
  const c=r.DayNight,ok=enough(c),plan=periodPlan(r);
  const note=[c.Partial?'часть истории':'',r.PartialLots?'часть лотов':''].filter(Boolean).join(' · ');
  return `<tr data-key="${esc(r.Key)}"><td>${tableIdentity(r)}</td>
    ${cell(c.Day,'sun')+cell(c.Night,'moon')}
    <td>${direction(c)}<small class="periodDetail">${c.BuyPeriod?pct(c.Spread):'—'}${c.Enough?'':' · мало сделок'}</small></td>
    <td title="${hint(c)}" class="${repeated(c)?'plus':''}">${c.ForwardPairs?c.NetWins+' из '+c.ForwardPairs:'—'}<small class="periodDetail">${note}</small></td>
    <td>${rub(c.Cost)}</td><td>${plan?rub(plan.buy)+(plan===c.Watch?'<small class="periodDetail">ждать цены</small>':''):'—'}</td><td>${ok?rub(c.Gross):'—'}${plan&&plan.sell<c.Gross?`<small class="periodDetail">по плану ${rub(plan.sell)}</small>`:c.Capped?'<small class="periodDetail">ограничено рынком</small>':''}</td>
    <td>${ok?`<b class="${c.Gain<=0||c.MeetsGoal&&bestOffer(r)?tone(c.Gain):''}">${signedRub(c.Gain)}</b><small class="periodDetail">${pct(c.ROI)}${c.MeetsGoal&&bestOffer(r)?' · по цели':''}</small>`:'—'}</td></tr>`;
 }).join('');
 return {rows,head,body,empty:'Нет вариантов с такими условиями. Проверь фильтры периода и цели.'};
}
