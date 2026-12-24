'use strict';
const CH = {
  cash(n,places=2) {
    if (n===null||n===undefined||!Number.isFinite(n))return '—';
    return n.toLocaleString('ru-RU',{maximumFractionDigits:places});
  },
  label(time,long=false){
    return new Date(time*1000).toLocaleString('ru-RU',long ? {day:'2-digit',month:'2-digit',hour:'2-digit',minute:'2-digit'}:{hour:'2-digit',minute:'2-digit'});
  },
  spark(list){
    if (!list||list.length<2) return '';
    const n=list.length,lo=Math.min(...list),hi=Math.max(...list);
    const color=list[n-1]>list[0]?'var(--lime)':list[n-1]<list[0]?'var(--red)':'var(--soft)';
    const coords=list.map((v,i)=>[i*61/(n-1)+1,hi===lo?13:24-(v-lo)/(hi-lo)*20]);
    const d='M'+coords.map(([x,y])=>x.toFixed(1)+' '+y.toFixed(1)).join(' L');
    return `<svg class="spark" viewBox="0 0 64 28" aria-hidden="true"><path d="${d}" fill="none" stroke="${color}" stroke-width="1.45" stroke-linejoin="round" stroke-linecap="round"/></svg>`;
  },
  render(data,series){
    const plot=document.getElementById('plot'),tip=document.getElementById('tooltip');
    if(!plot||plot.clientWidth<10)return;
    const points=data.Points||[];
    tip.hidden=true;
    const view=plot.getBoundingClientRect();
    const w=Math.round(view.width),h=Math.round(view.height);
    if(!points.length){plot.innerHTML='<div class="blank">Нет продаж в этом периоде</div>';plot.onpointermove=null;return}
    const vals=points.map(p=>p[series]);
    const direction=vals[vals.length-1]-vals[0];
    const main=series==='Mean'?'#86befc':direction<0?'#ff8b82':'#c0f477';
    const maxVol=Math.max(...points.map(p=>p.Volume),1);
    const left=8,right=w-(Math.max(...vals)>999999?87:70),top=17,bottom=h-69;
    const rawMin=Math.min(...vals),rawMax=Math.max(...vals);
    const pad=Math.max((rawMax-rawMin)*.12,rawMax*.012,.025);
    const min=Math.max(0,rawMin-pad),max=rawMax+pad;
    const first=points[0].Time,last=points.at(-1).Time,range=last-first;
    const X=p=>range?left+((p.Time-first)/range)*(right-left):(left+right)/2;
    const Y=v=>bottom-(v-min)/(max-min)*(bottom-top);
    const half=Math.max(1,Math.min(7,(right-left)/points.length*.3));
    const baseline=h-28;
    const medianGap=points.slice(1).map((p,i)=>p.Time-points[i].Time).sort((a,b)=>a-b)[Math.floor((points.length-1)/2)] || 1;
    const long=range>3600*16;
    const escaped=series==='Median'?'Медианные цены':'Средние цены';
    let svg=`<svg role="img" aria-label="${escaped} продаж и объёмы торгов" viewBox="0 0 ${w} ${h}" width="${w}" height="${h}">
      <defs><linearGradient id="shade" x1="0" x2="0" y1="0" y2="1"><stop offset="0%" stop-color="${main}" stop-opacity=".20"/><stop offset="100%" stop-color="${main}" stop-opacity=".008"/></linearGradient></defs>`;
    const nGrid=h>230?4:3;
    for(let i=0;i<=nGrid;i++){
      const v=min+(max-min)*i/nGrid,y=Y(v);
      svg+=`<path d="M${left} ${y} H${right}" stroke="var(--grid)" stroke-dasharray="3 4"/>
        <text x="${w-1}" y="${y+4}" text-anchor="end">${CH.cash(v,max-min>15?0:2)}</text>`;
    }
    const marks=range?Math.min(points.length-1,Math.max(1,Math.floor((right-left)/(long?120:78)))):0;
    for(let i=0;i<=marks;i++){
      const x=marks?left+(right-left)*i/marks:(right+left)/2;
      const t=marks?first+range*i/marks:first;
      svg+=`<path d="M${x} ${top} V${baseline}" stroke="var(--grid)" opacity=".55"/>
        <text x="${x}" y="${h-6}" text-anchor="${i===0?'start':i===marks?'end':'middle'}">${CH.label(t,long)}</text>`;
    }
    let segments=[[]];
    points.forEach((p,i)=>{
      const hBar=Math.max(1,p.Volume/maxVol*29);
      svg+=`<rect x="${X(p)-half}" y="${baseline-hBar}" rx="1" width="${half*2}" height="${hBar}" fill="#7891a9" opacity=".52"/>`;
      if(i&&p.Time-points[i-1].Time>medianGap*3.1){segments.push([])}
      segments.at(-1).push(p);
    });
    for(const segment of segments){
      const x1=X(segment[0]),x2=X(segment.at(-1));
      const d='M'+segment.map(p=>X(p).toFixed(1)+' '+Y(p[series]).toFixed(1)).join(' L');
      if(segment.length===1){svg+=`<circle cx="${x1}" cy="${Y(segment[0][series])}" r="2.5" fill="${main}"/>`;continue}
      svg+=`<path d="${d} V${bottom} H${x1} Z" fill="url(#shade)"/>
        <path d="${d}" fill="none" stroke="${main}" stroke-width="2.35" stroke-linejoin="round" stroke-linecap="round"/>`;
    }
    const p=points.at(-1),v=p[series],cx=X(p),cy=Y(v);
    svg+=`<circle cx="${cx}" cy="${cy}" r="7" fill="${main}" opacity=".16"/><circle cx="${cx}" cy="${cy}" r="3.6" fill="${main}" stroke="#161a1d" stroke-width="1.3"/>
       <g id="cross" visibility="hidden"><path d="M0 ${top} V${baseline}" stroke="#a9b5b9" stroke-dasharray="3 4"/><circle id="crossDot" r="4" fill="${main}" stroke="#101214" stroke-width="1.6"/></g></svg>`;
    plot.innerHTML=svg;
    plot.onpointermove=ev=>{
      const pos=ev.clientX-plot.getBoundingClientRect().left;
      const p=points.reduce((a,b)=>Math.abs(X(a)-pos)<=Math.abs(X(b)-pos)?a:b);
      const x=X(p),y=Y(p[series]),cross=document.getElementById('cross');
      cross.setAttribute('transform',`translate(${x},0)`);
      cross.setAttribute('visibility','visible');
      document.getElementById('crossDot').setAttribute('cy',y);
      tip.hidden=false;
      tip.innerHTML=`<b>${CH.label(p.Time,true)}</b>
        <div>${marketHours.label(p.Time)}</div>
        <div>Медиана <strong>${CH.cash(p.Median)} ₽</strong></div>
        <div>Средняя <strong>${CH.cash(p.Mean)} ₽</strong></div>
        <div>Продано <strong>${CH.cash(p.Volume)} шт.</strong></div>
        <div>Сделок <strong>${p.Count}</strong></div>`;
      tip.style.left=(x+tip.offsetWidth+20>w?Math.max(0,x-tip.offsetWidth-14):x+14)+'px';
      tip.style.top=Math.max(1,Math.min(y-32,h-tip.offsetHeight-8))+'px';
    };
    plot.onpointerleave=()=>{tip.hidden=true;document.getElementById('cross')?.setAttribute('visibility','hidden')};
  }
};
