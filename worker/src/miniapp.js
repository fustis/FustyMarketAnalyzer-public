// Telegram Mini App. The markup reuses the desktop app's palette, Onest font,
// section names and calculation rules, adapted for phone and Telegram WebView.
// Access is gated twice: the server verifies Telegram initData on every API
// call, and the page shows no data until /api/miniapp/session confirms the user.
export const MINIAPP_HTML = `<!DOCTYPE html>
<html lang="ru">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1, maximum-scale=1, viewport-fit=cover">
<meta name="theme-color" content="#0e1013">
<meta name="color-scheme" content="dark">
<title>Fusty’s Market Analyzer · STALZONE</title>
<script src="https://telegram.org/js/telegram-web-app.js"></script>
<style>
@font-face{font-family:Onest;src:url('/onest-ru.woff2') format('woff2');font-weight:400 800;font-display:swap;unicode-range:U+0301,U+0400-045F,U+0490-0491,U+04B0-04B1,U+2116}
@font-face{font-family:Onest;src:url('/onest.woff2') format('woff2');font-weight:400 800;font-display:swap}
:root{color-scheme:dark;--bg:#0e1013;--layer:#171a1f;--sub:#1d2127;--field:#101317;--hover:#21262c;--text:#f0f3f5;--soft:#a6aeb9;--muted:#919aa7;--line:#2a2e36;--grid:#333942;--lime:#c0f477;--red:#ff8b82;--blue:#86befc;--warn:#eabb76}
*{box-sizing:border-box;-webkit-tap-highlight-color:transparent}
[hidden]{display:none!important}
html{background:var(--bg);color:var(--text);font:14px/1.45 Onest,'Segoe UI',system-ui,sans-serif;-webkit-font-smoothing:antialiased;font-variant-numeric:tabular-nums}
body{margin:0;background:var(--bg);color:var(--text);min-height:100dvh}
body.noScroll{overflow:hidden}
h1,h2,h3,p{margin:0}
button,input,select{font:inherit;color:inherit;line-height:inherit;border:0;outline:none}
button{cursor:pointer;background:none;display:inline-flex;align-items:center;justify-content:center;gap:7px;padding:0;transition:background .16s,color .16s,border-color .16s}
button:active{transform:translateY(.3px)}
input{min-width:0;background:transparent}
input::placeholder{color:#858e9b}
select{max-width:100%;cursor:pointer}
option{background:var(--sub);color:var(--text)}
h1,h2,h3,b,strong{font-weight:600}
button:focus-visible,select:focus-visible,input:focus-visible{outline:2px solid var(--lime);outline-offset:2px}
.icon{width:17px;height:17px;flex-shrink:0;display:block}
.plus{color:var(--lime)!important}
.minus{color:var(--red)!important}
.muted{color:var(--muted)!important}
.between{display:flex;align-items:center;justify-content:space-between;gap:10px}
.between.small{font-size:11.5px;color:var(--soft);margin-bottom:8px}
.logo{width:32px;height:32px;flex-shrink:0;display:block}
/* gate */
.gate{position:fixed;inset:0;z-index:60;display:flex;align-items:center;justify-content:center;padding:22px;background:radial-gradient(1100px 520px at 50% -8%,#1b2616,#0e1013 62%)}
.gateCard{width:min(420px,100%);background:var(--layer);border:1px solid var(--line);border-radius:18px;padding:26px 22px;text-align:center;box-shadow:0 24px 80px #0008}
.gateBrand{display:inline-flex;align-items:center;gap:10px;text-align:left;line-height:1.12;font-weight:700;font-size:19px;letter-spacing:-.5px}
.gateBrand b{font-weight:500;color:#d4d8de}
.gateBrand small{display:block;letter-spacing:3px;font-size:8.5px;margin-top:3px;color:var(--soft);font-weight:600}
.gateBody{margin-top:16px}
.gateTitle{font-size:17px;margin-bottom:8px}
.gateMsg{color:var(--soft);font-size:13px;line-height:1.55}
.gateBtn{margin-top:16px}
.loader{width:26px;height:26px;border:2px solid #3a414a;border-top-color:var(--lime);border-radius:50%;animation:spin 1s linear infinite;margin:4px auto 12px}
@keyframes spin{to{transform:rotate(360deg)}}
/* top bar */
.top{position:sticky;top:0;z-index:20;background:#121519e6;backdrop-filter:blur(10px);border-bottom:1px solid var(--line)}
.topInner{max-width:1240px;margin:0 auto;height:58px;padding:0 13px;display:flex;align-items:center;justify-content:space-between;gap:10px}
.brand{display:flex;align-items:center;gap:9px;text-align:left;line-height:1.1;font-weight:700;font-size:16px;letter-spacing:-.5px;white-space:nowrap}
.brand b{font-weight:500;color:#d4d8de}
.brand small{display:block;letter-spacing:2.6px;font-size:8px;color:var(--soft);font-weight:600;margin-top:2px}
.topTools{display:flex;align-items:center;gap:8px}
.pill{border:1px solid var(--line);background:var(--layer);border-radius:99px;padding:5px 9px;font-size:11px;color:#c0c8ce;display:inline-flex;align-items:center;gap:6px;white-space:nowrap}
.pill em{font-style:normal;background:var(--hover);padding:1px 5px;border-radius:5px;font-weight:600;font-size:10px;letter-spacing:.3px}
.ico{width:34px;height:34px;background:var(--sub);border:1px solid #333941;border-radius:9px;color:var(--soft)}
.ico:hover{background:#2b3038;color:#fff}
.ico.spin .icon{animation:spin 1s linear infinite}
.wrap{max-width:1240px;margin:0 auto;padding:11px 12px 30px}
.dataLine{display:flex;justify-content:space-between;gap:10px;font-size:11px;color:var(--muted);margin:0 2px 10px}
.dotLabel{display:inline-flex;align-items:center;gap:6px;white-space:nowrap}
.dot{width:7px;height:7px;border-radius:50%;background:var(--lime);box-shadow:0 0 0 4px #bced6810;display:inline-block;flex-shrink:0}
.dot.warn{background:var(--warn)}
.dot.err{background:var(--red)}
.notice{border:1px solid var(--line);background:#2c271d;color:#eec880;border-radius:12px;padding:9px 12px;font-size:12px;line-height:1.5;margin-bottom:10px}
/* summary */
.summary{display:flex;gap:8px;overflow-x:auto;padding:1px 1px 5px;margin-bottom:9px;scrollbar-width:none}
.summary::-webkit-scrollbar{display:none}
.stat{flex:1 0 auto;min-width:92px;background:var(--layer);border:1px solid var(--line);border-radius:12px;padding:9px 11px}
.stat b{display:block;font-size:18px;line-height:1.2;letter-spacing:-.4px;margin-bottom:2px;white-space:nowrap}
.stat span{display:block;font-size:10px;color:var(--muted);line-height:1.3}
.stat.good b{color:var(--lime)}
.stat.up b{color:var(--lime)}
.stat.down b{color:var(--red)}
/* nav */
.mainNav{display:flex;gap:17px;overflow-x:auto;border-bottom:1px solid var(--line);margin-bottom:13px;scrollbar-width:none}
.mainNav::-webkit-scrollbar{display:none}
.mainNav button{flex:0 0 auto;padding:9px 1px 10px;color:var(--soft);font-size:14px;font-weight:550;position:relative;white-space:nowrap}
.mainNav button .icon{width:15px;height:15px}
.mainNav button:hover{color:var(--text)}
.mainNav button.active{color:var(--lime)}
.mainNav button.active:after{content:'';position:absolute;left:0;right:0;bottom:-1px;height:2px;background:var(--lime)}
.navBadge{font-size:10.5px;font-weight:600;background:#2b3b22;color:var(--lime);border-radius:6px;padding:1px 6px}
.navBadge:empty{display:none}
@media(max-width:520px){.mainNav{gap:13px}.mainNav button .icon{display:none}}

/* cards and common */
.card{background:var(--layer);border:1px solid var(--line);border-radius:16px;min-width:0}
.segments{display:inline-flex;gap:2px;background:var(--field);border-radius:9px;padding:3px;white-space:nowrap}
.segments button{height:27px;padding:0 10px;font-size:12px;color:var(--soft);border-radius:6px;font-weight:500;gap:5px}
.segments button .icon{width:13px;height:13px}
.segments button:hover{color:var(--text);background:var(--sub)}
.segments button.active{background:#30353d;color:var(--text);box-shadow:0 1px 2px #0001}
.segments button.active .icon{color:var(--lime)}
.search{display:flex;align-items:center;gap:8px;border:1px solid #2d333b;border-radius:9px;background:var(--field);height:38px;padding:0 10px;color:var(--muted)}
.search input{flex:1;color:var(--text);font-size:13px;min-width:0}
.search .icon{width:16px;height:16px}
.search:focus-within{border-color:#7c9a58;box-shadow:0 0 0 3px #8dcc3912}
.sortSel{background:var(--field);border:1px solid #2d333b;border-radius:8px;padding:5px 7px;color:var(--soft);font-size:12px}
.primary{background:var(--lime);color:#182012;border-radius:9px;font-weight:600;font-size:13px;padding:9px 15px}
.primary:hover{background:#d1ff96}
.subtle{background:var(--sub);border:1px solid #333941;border-radius:9px;font-weight:500;font-size:12.5px;height:33px;padding:0 12px;color:#e3e7ed}
.empty{padding:34px 16px;text-align:center;color:var(--muted);font-size:13px;line-height:1.55}
.counter{font-size:11px;background:#282c32;color:#bdc5cc;border-radius:6px;padding:2px 6px;font-weight:600;margin-left:5px}
.moreBtn{display:flex;width:100%;padding:11px;font-size:12px;color:var(--soft);background:var(--sub);border-top:1px solid var(--line);border-radius:0 0 15px 15px}
/* market view */
.market{display:grid;grid-template-columns:minmax(0,1fr);gap:14px;align-items:start}
@media(min-width:960px){.market{grid-template-columns:minmax(0,360px) minmax(0,1fr)}}
@media(max-width:959px){.workspace{display:none}}
.side{overflow:hidden}
.sideHead{padding:13px 13px 11px;border-bottom:1px solid var(--line)}
.sideTitle{display:flex;align-items:center;justify-content:space-between;margin-bottom:9px}
.sideTitle h2{font-size:17px;letter-spacing:-.3px;display:flex;align-items:center}
.side .search{margin-bottom:9px}
.launchRow{display:flex;align-items:center;justify-content:space-between;gap:8px}
.items{display:flex;flex-direction:column}
.item{display:grid;grid-template-columns:34px minmax(0,1fr) auto;gap:9px;align-items:center;text-align:left;width:100%;padding:10px 12px;border-bottom:1px solid #24282e;position:relative;border-radius:0}
.item:hover{background:var(--hover)}
.item.sel{background:linear-gradient(90deg,rgba(192,244,119,.12),rgba(192,244,119,.04))}
.item.sel:before{content:'';position:absolute;left:0;top:0;bottom:0;width:3px;background:var(--lime)}
.thumb{width:34px;height:34px;border-radius:9px;background:linear-gradient(135deg,#30343a,#24272d);display:grid;place-items:center;color:#6b7480;border:1px solid #ffffff08;flex-shrink:0}
.thumb .icon{width:18px;height:18px}
.itemInfo{min-width:0}
.itemInfo strong{display:block;font-size:13px;font-weight:550;letter-spacing:-.1px;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.itemInfo small{display:flex;align-items:center;gap:4px;font-size:10.5px;color:var(--muted);margin-top:4px;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.itemInfo small .icon{width:11px;height:11px;color:var(--lime);flex-shrink:0}
.quote{text-align:right;white-space:nowrap}
.quote strong{display:block;font-size:13px;font-weight:600}
.item.sel .quote strong{color:var(--lime)}
.quote small{display:block;font-size:10px;color:var(--muted);margin-top:2px}
.quote small.chg{font-size:10.5px}
.qbadge{display:inline-flex;align-items:center;padding:1px 5px;border-radius:5px;font-size:9.5px;font-weight:600;line-height:1.35;vertical-align:middle;white-space:nowrap;background:#2b3440;color:#c8d2e0;border:1px solid currentColor;font-style:normal}
.qbadge.q-unordinary{background:#1f3a27;color:#6fd67a}
.qbadge.q-special{background:#18364d;color:#58b8ff}
.qbadge.q-rare{background:#322454;color:#b58cff}
.qbadge.q-exclusive{background:#422a18;color:#ff9f5a}
.qbadge.q-legendary{background:#3f3217;color:#ffc84a}
.qbadge.q-unique{background:#47202e;color:#ff6f91}
.upgradeLevel{display:inline-flex;align-items:center;justify-content:center;min-width:34px;padding:1px 6px;border-radius:6px;background:#202a33;color:#b9c5d3;font-weight:650;font-size:11px;vertical-align:middle}
.upgradeLevel.high{background:#3f3217;color:#ffc84a;border:1px solid #6d5620}
/* workspace / overview */
.placeholder{min-height:420px;display:flex;flex-direction:column;align-items:center;justify-content:center;text-align:center;gap:10px;padding:26px;color:var(--muted);font-size:13px}
.placeholder h2{color:var(--text);font-size:18px}
.placeholder p{max-width:330px;line-height:1.55}
.placeholder .blankIcon{display:grid;place-items:center;width:52px;height:52px;border-radius:14px;color:var(--lime);background:#263021}
.placeholder .blankIcon .icon{width:25px;height:25px}
.overview{padding:15px 15px 17px}
.ovHead{display:flex;justify-content:space-between;align-items:flex-start;gap:10px}
.eyebrow{color:var(--soft);font-size:11.5px;font-weight:500;margin-bottom:4px}
.ovName{font-size:20px;line-height:1.25;letter-spacing:-.5px;display:flex;flex-wrap:wrap;align-items:center;gap:5px}
.warnChip{display:inline-flex;padding:1px 5px;border-radius:5px;background:#352e25;color:var(--warn);font-size:10.5px;font-weight:500}
.favBtn{border:1px solid #333941;background:var(--sub);border-radius:9px;height:33px;padding:0 10px;font-size:12px;color:var(--soft);font-weight:500;white-space:nowrap;flex-shrink:0}
.favBtn .icon{width:14px;height:14px}
.favBtn.on{color:var(--lime);border-color:#44533b;background:#242d20}
.statsGrid{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:8px;margin:13px 0 11px}
@media(min-width:620px){.statsGrid{grid-template-columns:repeat(4,minmax(0,1fr))}}
.metric{background:var(--field);border:1px solid var(--line);border-radius:11px;padding:9px 11px}
.metric span{display:block;font-size:10.5px;color:var(--soft);line-height:1.3}
.metric b{display:block;font-size:18px;letter-spacing:-.4px;margin:2px 0 1px;white-space:nowrap}
.metric b.lime{color:var(--lime)}
.metric small{display:block;font-size:10px;color:var(--muted);line-height:1.35}
.extraLine{font-size:11.5px;color:var(--muted);line-height:1.55;margin-bottom:10px}
.chartBox{border-top:1px solid var(--line);padding-top:11px;margin-top:6px}
.chartHead{display:flex;justify-content:space-between;gap:8px;font-size:11.5px;color:var(--soft);margin-bottom:6px}
.spark{width:100%;height:124px;display:block}
.chartFoot{display:flex;justify-content:space-between;font-size:10.5px;color:var(--muted);margin-top:2px}
.chartEmpty{font-size:12px;color:var(--muted);padding:16px 0;text-align:center}
.signalBox{border:1px solid var(--line);border-radius:12px;background:var(--field);padding:10px 12px;margin:11px 0;font-size:12px;line-height:1.5}
.signalTop{display:flex;align-items:center;justify-content:space-between;gap:10px;margin-bottom:6px}
.signalTop b{font-size:15px}
.signalText{color:var(--soft);margin-top:6px;line-height:1.5}
.signalGrid{display:flex;flex-wrap:wrap;gap:5px 14px;color:var(--soft);font-size:11.5px}
.signalGrid b{color:var(--text);font-weight:550}
.signalWhy{color:var(--muted);font-size:11.5px;margin-top:7px;line-height:1.5}
.badge{display:inline-flex;align-items:center;gap:4px;padding:3px 7px;border-radius:6px;background:#2a3036;color:#b1bac4;font-size:11px;font-weight:550;line-height:1.35;white-space:nowrap}
.badge .icon{width:12px;height:12px}
.badge.up{background:#283822;color:var(--lime)}
.badge.down{background:#40282a;color:var(--red)}
.badge.warn{background:#352e25;color:var(--warn)}
.tradeBox{border:1px solid #37452d;background:#253022;border-radius:12px;padding:11px 12px;margin:11px 0}
.tradeBox.neutral{background:var(--field);border-color:var(--line)}
.timePlan,.quickCheck{display:grid;gap:6px;border-top:1px solid var(--line);padding-top:10px;margin-top:8px;font-size:13px}
.timePlan b,.quickCheck summary{color:var(--lime)}
.quickCheck{display:block}
.quickCheck summary{cursor:pointer;font-size:14px;padding:5px 0}
.quickCheck small{display:block;color:var(--soft);font-size:12px;margin:6px 0}
.quickFields{display:grid;grid-template-columns:1fr 1fr .8fr;gap:6px;font-size:11px;color:var(--soft)}
.quickFields label{min-width:0}
.quickFields input{color:var(--text);border:1px solid var(--line);background:var(--field);padding:8px 5px;width:100%;min-width:0;font:inherit;font-size:16px;border-radius:6px}
.quickResult{margin:8px 0}
.quickCheck .pair{display:flex;justify-content:space-between;font-size:13px;padding:2px 0}
.tradeBox.negative{border-color:#493133;background:#352426}
.pairs .pair{display:flex;justify-content:space-between;gap:12px;font-size:12.5px;padding:2.5px 0;line-height:1.5}
.pairs .pair span{color:#b4c6a9}
.tradeBox.negative .pairs .pair span{color:#d8b8b8}
.pairs .pair b{white-space:nowrap;font-weight:600}
.reasonBox{margin:10px 0;font-size:12px;line-height:1.55}
.reasonBox span{display:block;color:var(--muted);font-size:10.5px;margin-bottom:3px}
.reasonBox p{color:var(--soft)}
.note{font-size:10.5px;color:var(--muted);line-height:1.5;margin-top:11px}
/* secondary pages */
.pageHead{margin:2px 0 12px}
.pageHead h1{font-size:22px;letter-spacing:-.7px;line-height:1.2}
.pageSub{font-size:12px;color:var(--soft);margin-top:5px;line-height:1.5;max-width:780px}
.pageControls{display:flex;flex-direction:column;gap:8px;margin-bottom:10px}
.chips{display:flex;gap:6px;overflow-x:auto;padding-bottom:2px;scrollbar-width:none}
.chips::-webkit-scrollbar{display:none}
.chip{flex:0 0 auto;height:30px;padding:0 11px;border-radius:99px;font-size:12px;font-weight:500;border:1px solid var(--line);background:var(--layer);color:var(--soft)}
.chip.active{background:#263021;color:var(--lime);border-color:#3f5735}
.filterRow{display:flex;gap:8px;align-items:center}
.filterRow .search{flex:1;min-width:0;height:36px}
.filterRow .sortSel{max-width:49%;min-width:0;height:36px;text-overflow:ellipsis}
.filterRow .search input{width:100%}
.periodBox .pair{display:flex;justify-content:space-between;font-size:12.5px;line-height:1.55;gap:12px;padding:3px 0}
.periodBox .pair>span{color:var(--soft)}
.periodBox .pair>b{font-weight:550;white-space:nowrap}
@media(max-width:600px){
 .summary{display:grid;grid-template-columns:1.3fr 1fr 1fr;gap:5px}
 .stat{min-width:0;padding:9px 7px}
 .stat b{font-size:clamp(14px,4vw,18px)}
 .stat span{font-size:10px;overflow-wrap:anywhere;white-space:normal}
 .stat.up,.stat.down{display:none}
 .mainNav{gap:9px;justify-content:space-between}
 .mainNav button{font-size:clamp(11px,3.3vw,14px)}
 .navBadge{padding:1px 4px;font-size:10px}
 .pageControls .chips{flex-wrap:wrap}
 .pageControls .chip{flex:1 0 auto;padding:7px 10px}
 .periodChips .chip{font-size:11.5px;padding:7px 8px}
 .dataLine{flex-wrap:wrap}
}
@media(max-width:359px){
 .mainNav{gap:5px}
 .stat:first-child b{font-size:12px}
 .filterRow{flex-wrap:wrap}
 .filterRow .sortSel{max-width:100%;width:100%}
 .filterRow .search{flex-basis:100%}
}
.tableWrap{overflow:auto;border:1px solid var(--line);border-radius:14px;background:var(--layer);max-width:100%;-webkit-overflow-scrolling:touch}
.dataTable{width:100%;border-collapse:separate;border-spacing:0;white-space:nowrap;font-size:12.5px}
.dataTable th{position:sticky;top:0;background:#191d22;color:var(--muted);font-size:11px;font-weight:450;text-align:right;padding:10px 10px;border-bottom:1px solid var(--line);z-index:1}
.dataTable td{text-align:right;padding:9px 10px;border-bottom:1px solid var(--line);vertical-align:middle}
.dataTable tr:last-child td{border-bottom:0}
.dataTable th:first-child,.dataTable td:first-child{text-align:left;padding-left:13px}
.dataTable th:last-child,.dataTable td:last-child{padding-right:13px}
.dataTable tbody tr{cursor:pointer}
.dataTable tbody tr:hover{background:var(--hover)}
.tname{display:flex;flex-direction:column;gap:2px;white-space:normal;min-width:140px;max-width:240px}
.tname strong{font-size:12.5px;font-weight:550;display:flex;align-items:center;gap:4px;flex-wrap:wrap}
.tname small{font-size:10.5px;color:var(--muted)}
.cellSub{display:block;font-size:10.5px;color:var(--muted);line-height:1.35;margin-top:1px}
.tableFoot{display:flex;justify-content:space-between;align-items:center;gap:10px;padding:10px 12px;border-top:1px solid var(--line);font-size:11.5px;color:var(--muted)}
/* sheet */
.sheet{position:fixed;inset:0;z-index:40;display:flex;align-items:flex-end;justify-content:center}
.sheetBackdrop{position:absolute;inset:0;background:#05080bbd;backdrop-filter:blur(4px)}
.sheetPanel{position:relative;width:min(620px,100%);max-height:92dvh;background:var(--layer);border:1px solid #353c45;border-radius:18px 18px 0 0;display:flex;flex-direction:column;box-shadow:0 32px 120px #0008;overflow:hidden}
@media(min-width:640px){.sheet{align-items:center;padding:20px}.sheetPanel{border-radius:18px;max-height:88dvh}}
.sheetBar{display:flex;align-items:center;justify-content:space-between;padding:11px 14px;border-bottom:1px solid var(--line);background:var(--layer);flex-shrink:0}
.sheetTitle{font-size:12px;color:var(--soft);font-weight:500;letter-spacing:.2px;text-transform:uppercase}
.sheetBody{overflow:auto;padding:14px 14px calc(20px + env(safe-area-inset-bottom));-webkit-overflow-scrolling:touch}
.sheet .overview{border:0;padding:0;background:none}
/* footer & toast */
.foot{display:flex;justify-content:space-between;gap:10px;flex-wrap:wrap;color:var(--muted);font-size:10.5px;padding:6px 2px 18px}
.toast{position:fixed;left:50%;bottom:calc(20px + env(safe-area-inset-bottom));transform:translateX(-50%);background:#292e34;color:var(--text);border:1px solid #444d54;border-radius:10px;box-shadow:0 7px 30px #0006;padding:10px 16px;max-width:92vw;z-index:70;font-size:12.5px;text-align:center}
.periodBox,.resaleCard{background:var(--layer);border:1px solid var(--line);border-radius:15px;padding:14px;min-width:0}
.periodBox{margin:12px 0}
.periodTiles,.resaleGrid{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:10px;margin:12px 0}
.periodTiles>div{background:var(--field);padding:10px;border-radius:10px;display:grid;gap:6px;color:var(--soft);font-size:12px}
.periodTiles strong{font-size:17px;overflow-wrap:anywhere}
.periodTiles>div:first-child strong,.resaleCard .day{color:#ffd184}
.periodTiles>div:last-child strong,.resaleCard .night{color:#afbfff}
.periodChips{margin:10px 0}
.resaleCard{display:flex;flex-direction:column;align-items:stretch;text-align:left;gap:7px;line-height:1.35}
.resaleCard .between{display:flex;flex-wrap:wrap;gap:6px 12px;justify-content:space-between;font-size:13px;align-items:baseline}
.resaleCard strong{font-size:15px;flex:1;min-width:110px;overflow-wrap:anywhere}
.resaleCard b{font-size:16px;flex:none}
.resaleCard small{font-size:12px;color:var(--soft);overflow-wrap:anywhere}
@media(max-width:680px){.resaleGrid{grid-template-columns:1fr}}
</style>
</head>
<body>
<div id="gate" class="gate">
  <div class="gateCard">
    <div class="gateBrand">
      <svg class="logo" viewBox="0 0 48 48" aria-hidden="true"><rect x="1" y="1" width="46" height="46" rx="13" fill="#c0f477"/><g fill="#101610"><path d="M11 12h28l-5 7H11zM11 23h21l-5 7H11zM11 34h14l-5 6h-9z"/></g></svg>
      <span>Fusty’s <b>Market</b><small>ANALYZER</small></span>
    </div>
    <div class="gateBody" id="gateBody">
      <div class="loader"></div>
      <p class="gateMsg">Проверяем авторизацию Telegram…</p>
    </div>
  </div>
</div>
<div id="app" hidden>
  <header class="top">
    <div class="topInner">
      <div class="brand">
        <svg class="logo" viewBox="0 0 48 48" aria-hidden="true"><rect x="1" y="1" width="46" height="46" rx="13" fill="#c0f477"/><g fill="#101610"><path d="M11 12h28l-5 7H11zM11 23h21l-5 7H11zM11 34h14l-5 6h-9z"/></g></svg>
        <span>Fusty’s <b>Market</b><small>ANALYZER</small></span>
      </div>
      <div class="topTools">
        <span class="pill">Регион <em id="regionChip">RU</em></span>
        <button class="ico" id="refreshBtn" type="button" data-act="refresh" aria-label="Обновить данные" title="Обновить данные"></button>
      </div>
    </div>
  </header>
  <main class="wrap">
    <div class="dataLine">
      <span class="dotLabel"><i class="dot" id="statusDot"></i><span id="connText">STALZONE</span></span>
      <span id="ageText">Загрузка…</span>
    </div>
    <div class="notice" id="notice" hidden></div>
    <section class="summary" id="summary" aria-label="Сводка рынка"></section>
    <nav class="mainNav" id="nav" aria-label="Разделы">
      <button type="button" data-view="market" class="active">Аукцион</button>
      <button type="button" data-view="flip">Перепродажа <span class="navBadge" id="navProfit"></span></button>
      <button type="button" data-view="artifacts">Артефакты</button>
      <button type="button" data-view="signals">Сигналы</button>
    </nav>
    <section id="view"></section>
    <footer class="foot"><span>Fusty’s Market Analyzer · STALZONE</span><span id="accessNote"></span></footer>
  </main>
</div>
<div id="sheet" class="sheet" hidden>
  <div class="sheetBackdrop" data-close="1"></div>
  <div class="sheetPanel" role="dialog" aria-modal="true" aria-label="Карточка предмета">
    <div class="sheetBar">
      <span class="sheetTitle">Карточка предмета</span>
      <button class="subtle" type="button" data-close="1" aria-label="Закрыть">Закрыть ✕</button>
    </div>
    <div class="sheetBody" id="sheetBody"></div>
  </div>
</div>
<div id="toast" class="toast" role="status" hidden></div>
<script>
(function () {
  'use strict';
  var tg = window.Telegram && window.Telegram.WebApp;
  var initData = (tg && tg.initData) || '';
  if (tg) {
    try {
      if (typeof tg.ready === 'function') tg.ready();
      if (typeof tg.expand === 'function') tg.expand();
      if (typeof tg.setHeaderColor === 'function') tg.setHeaderColor('#121519');
      if (typeof tg.setBackgroundColor === 'function') tg.setBackgroundColor('#0e1013');
      if (typeof tg.disableVerticalSwipes === 'function') tg.disableVerticalSwipes();
    } catch (e) {}
  }

  var QUALITY_NAMES = ['Обычный', 'Необычный', 'Особый', 'Редкий', 'Исключительный', 'Легендарный', 'Уникальный'];
  var QUALITY_CLASSES = ['ordinary', 'unordinary', 'special', 'rare', 'exclusive', 'legendary', 'unique'];
  var CATEGORY_NAMES = { other: 'Прочее', artefact: 'Артефакт', misc: 'Ресурсы', supply: 'Расходники', armor: 'Броня', bullet: 'Патроны', weapon: 'Оружие', device: 'Устройства', grenade: 'Гранаты', attachment: 'Обвесы', containers: 'Контейнеры', backpacks: 'Рюкзаки', medicine: 'Медицина', weapon_modules: 'Модули' };
  var GLYPH = {
    graph: 'M3 3v18h18M6 15l4-5 4 3 6-8M15 5h5v5',
    exchange: 'M3 7h17m-4-4 4 4-4 4M21 17H4m4-4-4 4 4 4',
    pulse: 'M2 12h5l4-9 4 18 3-9h4',
    gem: 'M6 3h12l4 6-10 12L2 9zM2 9h20M12 3l-4 6 4 12 4-12-4-6',
    star: 'm12 2.5 3 6.3 7 1-5 4.9 1.2 7-6.2-3.3-6.2 3.3 1.2-7-5-4.9 7-1z',
    refresh: 'M20 5v6h-6M4 19v-6h6M5 8a8 8 0 0 1 14.5 2M19 16a8 8 0 0 1-14.5-2',
    search: 'M18 10.5a7.5 7.5 0 1 1-15 0 7.5 7.5 0 1 1 15 0M16 16l5 5',
    close: 'm6 6 12 12M18 6 6 18',
    box: 'M3 7l9-5 9 5v10l-9 5-9-5zM3 7l9 5 9-5M12 12v10',
    up: 'M5 17 18 4M6 4h12v12',
    down: 'm5 7 13 13M6 20h12V8',
    clock: 'M21 12a9 9 0 1 1-18 0 9 9 0 1 1 18 0M12 7v5l3 2',
    arrow: 'M4 12h16M14 6l6 6-6 6'
  };
  function icon(name, filled) {
    return '<svg class="icon" aria-hidden="true" viewBox="0 0 24 24" fill="' + (filled ? 'currentColor' : 'none') + '" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="' + (GLYPH[name] || GLYPH.box) + '"/></svg>';
  }
  function esc(v) {
    return String(v == null ? '' : v).replace(/[&<>"']/g, function (c) {
      return ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' })[c];
    });
  }
  function fmt(n, d) {
    var x = Number(n);
    if (!isFinite(x)) return '—';
    return x.toLocaleString('ru-RU', { minimumFractionDigits: d || 0, maximumFractionDigits: d == null ? 2 : d });
  }
  function rub(n) {
    var x = Number(n);
    if (!isFinite(x)) return '—';
    return x.toLocaleString('ru-RU', { maximumFractionDigits: 2 }) + ' ₽';
  }
  function signedRub(n) {
    var x = Number(n);
    if (!isFinite(x)) return '—';
    return (x > 0 ? '+' : '') + rub(x);
  }
  function pct(n) {
    var x = Number(n);
    if (!isFinite(x)) return '—';
    return (x > 0 ? '+' : '') + x.toLocaleString('ru-RU', { minimumFractionDigits: 1, maximumFractionDigits: 1 }) + '%';
  }
  function norm(text) { return String(text || '').toLowerCase().split('ё').join('е'); }
  function catLabel(k) { return CATEGORY_NAMES[k] || 'Предмет'; }
  function duration(s) {
    s = Number(s) || 0;
    if (s < 0) return 'сейчас';
    if (s < 60) return Math.round(s) + ' с';
    if (s < 3600) return Math.floor(s / 60) + ' мин';
    if (s < 86400) return Math.floor(s / 3600) + ' ч';
    return Math.floor(s / 86400) + ' д';
  }
  function timeMsk(ts) {
    var n = Number(ts) || 0;
    if (n <= 0) return '—';
    var d = new Date(n * 1000 + 3 * 3600 * 1000);
    var hh = String(d.getUTCHours()).padStart(2, '0');
    var mm = String(d.getUTCMinutes()).padStart(2, '0');
    var ss = String(d.getUTCSeconds()).padStart(2, '0');
    return hh + ':' + mm + ':' + ss;
  }
  function serverNow() { return Math.floor(Date.now()/1000 + (state.clockOffset || 0)); }
  function ageSeconds(ts) { return Math.max(0, serverNow() - (Number(ts) || 0)); }
  function ageText(ts) {
    var s = ageSeconds(ts);
    if (s < 5) return 'только что';
    return duration(s) + ' назад';
  }
  function parseVariantQuality(variant) {
    var v = String(variant || '');
    if (v.indexOf('Кач. ') !== 0) return null;
    var rest = v.slice(5), i = 0;
    while (i < rest.length && rest.charAt(i) >= '0' && rest.charAt(i) <= '9') i++;
    if (i === 0) return null;
    var rank = Number(rest.slice(0, i));
    var tail = rest.slice(i);
    if (tail.indexOf(' · ') === 0) tail = tail.slice(3);
    return { rank: rank, tail: tail };
  }
  function qualityInfo(item) {
    if (!item) return null;
    var parsed = parseVariantQuality(item.variant || '');
    if (typeof item.quality === 'string' && item.quality) {
      var rank = (typeof item.quality_rank === 'number' && item.quality_rank >= 0) ? item.quality_rank : QUALITY_NAMES.indexOf(item.quality);
      if (rank < 0 || rank >= QUALITY_NAMES.length) rank = 0;
      return { name: item.quality, rank: rank, cls: QUALITY_CLASSES[rank], tail: parsed ? parsed.tail : '' };
    }
    if (!parsed) return null;
    return { name: QUALITY_NAMES[parsed.rank] || ('Кач. ' + parsed.rank), rank: parsed.rank, cls: QUALITY_CLASSES[parsed.rank] || 'ordinary', tail: parsed.tail };
  }
  function qualityBadge(item) {
    var q = qualityInfo(item);
    return q ? '<span class="qbadge q-' + q.cls + '">' + esc(q.name) + '</span>' : '';
  }
  function variantRest(item) {
    var q = qualityInfo(item);
    if (q) return q.tail || '';
    return String(item.variant || '');
  }
  function upgradeOf(item) {
    var parts = String((item && item.variant) || '').split('·');
    for (var i = 0; i < parts.length; i++) {
      var p = parts[i].trim();
      if (p.charAt(0) === '+' && p.length > 1) {
        var n = Number(p.slice(1));
        if (isFinite(n)) return n;
      }
    }
    return null;
  }
  function artifactRest(item) {
    var parts = String((item && item.variant) || '').split('·');
    var out = [];
    for (var i = 0; i < parts.length; i++) {
      var p = parts[i].trim();
      if (!p || p.indexOf('Кач.') === 0) continue;
      if (p.charAt(0) === '+' && isFinite(Number(p.slice(1)))) continue;
      out.push(p);
    }
    return out.join(' · ');
  }
  function isWide() { return window.matchMedia && window.matchMedia('(min-width: 960px)').matches; }

  var state = {
    authorized: false,
    data: null,
    session: null,
    view: 'market',
    query: '',
    list: 'all',
    sort: 'sales',
    flip: 'best',
    flipSort: 'safe',
    period: 'any',
    clockOffset: 0,
    watchVersion: 0,
    art: 'all',
    artSort: 'upgrade',
    sig: 'all',
    sigSort: 'projected',
    selected: null,
    limit: 120,
    pageLimit: 120,
    loading: false,
    refreshing: false,
    favBusy: false,
    error: '',
    toastTimer: null
  };

  function items() { return (state.data && state.data.items) || []; }
  function pruneExpired() {
    if (!state.data) return false;
    var now=serverNow(),generated=Number(state.data.generated_at);
    var list=items(), next=[],changed=false;
    list.forEach(function (item) {
      var oldest=Math.min(generated,Number(item.lots_as_of || item.lot_checked || generated),Number(item.history_as_of || item.checked || generated));
      var until=Number(item.quote_until || (item.trade && item.trade.end) || 0);
      if (item.stale || !oldest || now-oldest>1200 || (until && until<=now)) {
        state.data.hidden_stale=(state.data.hidden_stale||0)+1;
        changed=true;
        return;
      }
      if(item.trade && item.trade.best && !bestOffer(item)) {item.trade.best=false;changed=true;}
      if(item.day_night && item.day_night.timing_ok && (until<=now+60||!item.trade||!(item.trade.confirmed_until>now))){
        item.day_night.timing_ok=false;item.day_night.meets_goal=false;changed=true;
      }
      next.push(item);
    });
    if(changed)state.data.items=next;
    if(state.selected&&!findItem(state.selected)){
      closeSheet();
      state.selected=null;
      toast('Лот больше не доступен. Данные обновлены.');
    }
    return changed;
  }
  async function apiFetch(url, options) {
    var controller=new AbortController();
    var timeout=setTimeout(function(){controller.abort();},15000);
    try {return await fetch(url,Object.assign({},options,{signal:controller.signal}));}
    finally {clearTimeout(timeout);}
  }
  function cfg() { return (state.data && state.data.config) || {}; }
  function fee() { var f = Number(cfg().fee); return isFinite(f) && f > 0 ? f : 0; }
  function minRoi() { var v = Number(cfg().min_roi); return v >= 0 ? v : 10; }
  function favorites() { var f = cfg().favorites; return Array.isArray(f) ? f : []; }
  function isFavorite(id) { return favorites().indexOf(id) >= 0; }
  function findItem(key) {
    var list = items();
    for (var i = 0; i < list.length; i++) if (list[i] && list[i].key === key) return list[i];
    return null;
  }
  function queryMatch(item) {
    var q = norm(state.query).trim();
    if (!q) return true;
    var tokens = q.split(' ').filter(Boolean);
    if (!tokens.length) return true;
    var pack = q.match(/(?:^| )[xх×#] *(\\d+)$/);
    if (pack) {
      if (Number(item.pack) !== Number(pack[1])) return false;
      tokens = q.slice(0, pack.index).split(' ').filter(Boolean);
    }
    var qinfo = qualityInfo(item);
    var hay = norm([item.name, item.id, item.variant, qinfo ? qinfo.name : '', catLabel(item.category)].join(' '));
    for (var i = 0; i < tokens.length; i++) if (hay.indexOf(tokens[i]) < 0) return false;
    return true;
  }
  function buyIdea(item) {
    var t = item.trend || {};
    var ask = Number(item.ask) || 0, med = Number(item.median) || 0, target = Number(t.target) || 0;
    return bestOffer(item) && resaleUseful(item) && t.direction === 'up' && Number(t.projected_pct) >= 2 && ask > 0 && ask <= med &&
      item.scenario && item.scenario.gain > 0 && (!cfg().budget || item.scenario.cost <= cfg().budget);
  }
  function fallIdea(item) {
    var t = item.trend || {};
    var ask = Number(item.ask) || 0, target = Number(t.target) || 0;
    return resaleUseful(item) && t.direction === 'down' && Number(t.projected_pct) <= -1.5 && ask > 0 && target < ask;
  }
  function resaleUseful(item) {
    if (!item) return false;
    var p = Number(item.ask) || Number(item.median) || 0;
    var ok = item.category === 'artefact' ? p >= 100000 : p >= 50000;
    return ok && (Number(item.sales) || 0) >= 5;
  }
  function bestOffer(x) {
    var t=x&&x.trade,v=x&&x.exit,now=serverNow();
    return !!(t&&v&&!x.stale&&!x.partial_lots&&t.best&&t.qualifies&&t.gain>0&&t.stress_gain>0&&t.stress_gross<=t.gross&&
      x.quote_until>now+60&&t.end>now+60&&v.rival_end>now+60&&v.rival_amount>0&&v.rival_total>0&&
      t.sold_at_target>=3&&t.recent_moments>=2&&t.confirmed_until>now&&t.cost>0&&t.cost<=t.buy_limit&&
      t.gross<=Math.min(v.book_max,v.sales_max,v.max_gross)&&t.gross-t.fee-t.cost===t.gain);
  }
  function waitingPrice(item){
    var d=item.day_night,w=d&&d.watch,t=item.trade,x=item.exit,now=serverNow();
    return !!(w&&d.timing_ok&&x&&t&&!t.best&&!item.partial_lots&&!item.stale&&item.quote_until>now+60&&t.confirmed_until>now&&
      w.matches>=2&&w.buy>0&&w.buy<t.cost&&w.sell<=Math.min(d.gross,x.own_max,x.max_gross)&&w.stress_gain>0&&w.gain>0);
  }
  function profitCount() { return items().filter(bestOffer).length; }
  function byName(a, b) { return String(a.name || '').localeCompare(String(b.name || ''), 'ru'); }

  function marketRows() {
    var rows = items().filter(function (x) {
      if (!x || x.stale) return false;
      if (state.list === 'star' && !isFavorite(x.id)) return false;
      return queryMatch(x);
    });
    var s = state.sort;
    rows.sort(function (a, b) {
      if (s === 'sales') return (Number(b.sales) || 0) - (Number(a.sales) || 0) || byName(a, b);
      if (s === 'volume') return (Number(b.volume) || 0) - (Number(a.volume) || 0) || byName(a, b);
      if (s === 'cheap') return (Number(a.ask) || 0) - (Number(b.ask) || 0) || byName(a, b);
      if (s === 'expensive') return (Number(b.ask) || 0) - (Number(a.ask) || 0) || byName(a, b);
      if (s === 'profit') {
        var ga = a.trade && isFinite(Number(a.trade.gain)) ? Number(a.trade.gain) : -1e18;
        var gb = b.trade && isFinite(Number(b.trade.gain)) ? Number(b.trade.gain) : -1e18;
        return gb - ga || byName(a, b);
      }
      return byName(a, b);
    });
    return rows;
  }

  function flipNet(item) {
    var t = item.trend || {};
    var ask = Number(item.ask) || 0, target = Number(t.target) || 0;
    if (state.flip === 'buy' && item.scenario) return { net: item.scenario.gain, pct: item.scenario.roi };
    return { net: Math.round((target-ask)*item.pack), pct: ask > 0 ? 100*(target-ask)/ask : NaN };
  }
  function flipRows() {
    var rows = items().filter(function (x) { return x && !x.stale && queryMatch(x); });
    if (state.flip === 'best') rows = rows.filter(bestOffer);
    else if (state.flip === 'watch') rows=rows.filter(function(x){return waitingPrice(x)&&(state.period==='any'||state.period===x.day_night.buy);});
    else if (state.flip === 'period') rows = rows.filter(function (x) { return x.day_night && (state.period === 'any' || state.period === x.day_night.buy); });
    else if (state.flip === 'buy') rows = rows.filter(buyIdea);
    else if (state.flip === 'fall') rows = rows.filter(fallIdea);
    else if (state.flip === 'profit') rows = rows.filter(function (x) { return x.trade && x.trade.qualifies && Number(x.trade.gain) > 0; });
    else rows = rows.filter(function (x) { return x.trade && isFinite(Number(x.trade.gain)); });
    var s = state.flipSort;
    rows.sort(function (a, b) {
      if (state.flip === 'watch') {
        function score(item) { var w=item.day_night.watch;return s==='gain'?w.gain:s==='safe'?w.stress_gain:w.buy/item.trade.cost; }
        return score(b)-score(a)||byName(a,b);
      }
      if (state.flip === 'period') {
        var da = a.day_night, db = b.day_night;
        function value(p) { return p.enough && p.buy && p.gross ? (Number(p[s]) || 0) : -1e20; }
        return value(db)-value(da) || b.sales-a.sales || byName(a,b);
      }
      if (s === 'safe') return b.trade.stress_gain-a.trade.stress_gain || b.trade.gain-a.trade.gain || b.trade.recent_at_target-a.trade.recent_at_target || a.key.localeCompare(b.key);
      if (state.flip === 'buy' || state.flip === 'fall') {
        var pa = Number((a.trend || {}).projected_pct) || 0, pb = Number((b.trend || {}).projected_pct) || 0;
        if (s === 'potential') {
          var xa = flipNet(a).pct, xb = flipNet(b).pct;
          return state.flip === 'buy' ? (xb - xa) : (Math.abs(xb) - Math.abs(xa));
        }
        if (s === 'gain') {
          var na = flipNet(a).net, nb = flipNet(b).net;
          return state.flip === 'buy' ? (nb - na) : (na - nb);
        }
        if (s === 'cost') return a.ask*a.pack - b.ask*b.pack;
        if (s === 'demand') return (Number(b.sales) || 0) - (Number(a.sales) || 0) || byName(a, b);
        return Number(b.trend.trials>=4)-Number(a.trend.trials>=4) || (state.flip === 'buy' ? (pb - pa) : (pa - pb));
      }
      var ta = a.trade || {}, tb = b.trade || {};
      if (s === 'cost') return (Number(ta.cost) || 0) - (Number(tb.cost) || 0);
      if (s === 'demand') return (Number(tb.recent_at_target) || 0) - (Number(ta.recent_at_target) || 0);
      if (s === 'roi') return (Number(tb.roi) || 0) - (Number(ta.roi) || 0);
      return (Number(tb.gain) || 0) - (Number(ta.gain) || 0);
    });
    return rows;
  }

  function artifactRows() {
    var rows = items().filter(function (x) {
      if (!x || x.stale || x.category !== 'artefact') return false;
      var p = Number(x.ask) || Number(x.median) || 0;
      return p >= 100000 && queryMatch(x);
    });
    if (state.art === 'plus10') rows = rows.filter(function (x) { var u = upgradeOf(x); return u !== null && u >= 10; });
    else if (state.art === 'profit') rows = rows.filter(bestOffer);
    else if (state.art === 'up') rows = rows.filter(function (x) { return Number(x.change_pct) > 0 || (x.trend && x.trend.direction === 'up'); });
    else if (state.art === 'down') rows = rows.filter(function (x) { return Number(x.change_pct) < 0 || (x.trend && x.trend.direction === 'down'); });
    var s = state.artSort;
    rows.sort(function (a, b) {
      if (s === 'upgrade') { var ua = upgradeOf(a), ub = upgradeOf(b); return (ub === null ? -1 : ub) - (ua === null ? -1 : ua) || byName(a, b); }
      if (s === 'profit') {
        var ga = a.trade ? Number(a.trade.gain) || 0 : -1e18, gb = b.trade ? Number(b.trade.gain) || 0 : -1e18;
        return gb - ga || byName(a, b);
      }
      if (s === 'price') return (Number(b.ask) || 0) - (Number(a.ask) || 0) || byName(a, b);
      return byName(a, b);
    });
    return rows;
  }

  function signalRows() {
    var rows = items().filter(function (x) { return x && !x.stale && queryMatch(x); });
    function dir(x) { return (x.trend || {}).direction || 'none'; }
    if (state.sig === 'up') rows = rows.filter(function (x) { return dir(x) === 'up'; });
    else if (state.sig === 'down') rows = rows.filter(function (x) { return dir(x) === 'down'; });
    else if (state.sig === 'tested') rows = rows.filter(function (x) { return (dir(x) === 'up' || dir(x) === 'down') && Number((x.trend || {}).trials) >= 4; });
    else rows = rows.filter(function (x) { return (dir(x) === 'up' || dir(x) === 'down') && Number((x.trend || {}).window) > 0; });
    var s = state.sigSort;
    rows.sort(function (a, b) {
      if (s === 'activity') return (Number(b.sales) || 0) - (Number(a.sales) || 0) || byName(a, b);
      if (s === 'time') return (Number(b.last_sale) || 0) - (Number(a.last_sale) || 0) || byName(a, b);
      var pa = Math.abs(Number((a.trend || {}).projected_pct) || 0), pb = Math.abs(Number((b.trend || {}).projected_pct) || 0);
      return pb - pa || byName(a, b);
    });
    return rows;
  }

  function summaryHtml() {
    var list = items().filter(function (x) { return x && !x.stale; });
    var s = (state.data && state.data.summary) || {};
    var checked = s.checked != null ? s.checked : list.length;
    var total = s.total != null ? s.total : '—';
    var active = new Set(list.map(function(x){return x.id;})).size;
    var profit = profitCount();
    var up = list.filter(function (x) { return Number(x.change_pct) > 0 || (x.trend && x.trend.direction === 'up'); }).length;
    var down = list.filter(function (x) { return Number(x.change_pct) < 0 || (x.trend && x.trend.direction === 'down'); }).length;
    return '<div class="stat"><b>' + esc(fmt(checked, 0)) + '/' + esc(fmt(total, 0)) + '</b><span>проверено / всего</span></div>'
      + '<div class="stat"><b>' + esc(fmt(active, 0)) + '</b><span>активных позиций</span></div>'
      + '<div class="stat good"><b>' + esc(fmt(profit, 0)) + '</b><span>выгодных ≥ ' + esc(minRoi()) + '%</span></div>'
      + '<div class="stat up"><b>' + esc(fmt(up, 0)) + '</b><span>рост / сигнал вверх</span></div>'
      + '<div class="stat down"><b>' + esc(fmt(down, 0)) + '</b><span>падение / сигнал вниз</span></div>';
  }
  function renderSummary() {
    if (!state.data) return;
    document.getElementById('summary').innerHTML = summaryHtml();
    var count = profitCount();
    var badge = document.getElementById('navProfit');
    badge.textContent = count > 0 ? String(count) : '';
    var region = state.data.region || cfg().region || 'RU';
    document.getElementById('regionChip').textContent = region;
    var notice = document.getElementById('notice');
    var s = state.data.summary || {};
    var text = '';
    if (!items().length && state.data.hidden_stale) text = 'Цены устарели. Ждём новую проверку. Выгодные лоты скрыты.';
    else if (s.warning) text = String(s.warning);
    else if (s.paused) text = 'Сбор данных приостановлен.';
    if (text) { notice.textContent = text; notice.hidden = false; } else { notice.hidden = true; }
  }

  function marketRowHtml(item) {
    var chg = Number(item.change_pct) || 0;
    var rest = variantRest(item);
    var sel = state.selected === item.key ? ' sel' : '';
    var fav = isFavorite(item.id) ? icon('star', true) : '';
    var meta = '×' + fmt(item.pack || 1, 0) + (rest ? ' · ' + rest : '') + ' · сделок ' + fmt(item.sales || 0, 0);
    return '<button type="button" class="item' + sel + '" data-key="' + esc(item.key) + '">'
      + '<span class="thumb">' + icon('box') + '</span>'
      + '<span class="itemInfo"><strong>' + esc(item.name || item.id) + ' ' + qualityBadge(item) + '</strong><small>' + fav + esc(meta) + '</small></span>'
      + '<span class="quote"><strong>' + (Number(item.ask) > 0 ? rub(item.ask) : '—') + '</strong><small>мед. ' + rub(item.median) + '</small><small class="chg ' + (chg > 0 ? 'plus' : chg < 0 ? 'minus' : 'muted') + '">' + (chg > 0 ? '↑ ' : chg < 0 ? '↓ ' : '') + pct(chg) + '</small></span>'
      + '</button>';
  }
  function marketListHtml(rows) {
    if (!rows.length) {
      var msg = state.query ? 'Ничего не найдено по запросу «' + esc(state.query) + '».' : (state.list === 'star' ? 'В избранном пока нет ликвидных позиций. Добавь их звёздочкой в карточке предмета.' : 'Нет свежих ликвидных позиций. Данные обновляются автоматически.');
      return '<div class="empty">' + msg + '</div>';
    }
    var shown = rows.slice(0, state.limit);
    var html = shown.map(marketRowHtml).join('');
    if (rows.length > shown.length) html += '<button type="button" class="moreBtn" data-act="more-market">Показать ещё ' + fmt(Math.min(120, rows.length - shown.length), 0) + ' из ' + fmt(rows.length - shown.length, 0) + '</button>';
    return html;
  }
  function metric(label, value, sub, cls) {
    return '<div class="metric"><span>' + label + '</span><b' + (cls ? ' class="' + cls + '"' : '') + '>' + value + '</b>' + (sub ? '<small>' + sub + '</small>' : '') + '</div>';
  }
  function sparkHtml(chart) {
    var pts = Array.isArray(chart) ? chart.map(Number).filter(function (x) { return isFinite(x) && x > 0; }) : [];
    if (pts.length < 2) return '<div class="chartBox"><div class="chartHead"><span>Медиана за 24 ч</span></div><div class="chartEmpty">График медианы пока недоступен</div></div>';
    var W = 600, H = 150, padL = 6, padR = 6, padT = 8, padB = 14;
    var min = Math.min.apply(null, pts), max = Math.max.apply(null, pts);
    if (max === min) max = min + 1;
    var coords = [];
    for (var i = 0; i < pts.length; i++) {
      var x = padL + (W - padL - padR) * (i / (pts.length - 1));
      var y = padT + (H - padT - padB) * (1 - (pts[i] - min) / (max - min));
      coords.push(x.toFixed(1) + ',' + y.toFixed(1));
    }
    var line = coords.join(' ');
    var area = padL + ',' + (H - padB) + ' ' + line + ' ' + (W - padR) + ',' + (H - padB);
    var last = coords[coords.length - 1].split(',');
    return '<div class="chartBox"><div class="chartHead"><span>Медиана за 24 ч</span><span>' + rub(min) + ' — ' + rub(max) + '</span></div>'
      + '<svg class="spark" viewBox="0 0 600 150" preserveAspectRatio="none" role="img" aria-label="График медианы">'
      + '<defs><linearGradient id="sparkFill" x1="0" x2="0" y1="0" y2="1"><stop offset="0%" stop-color="#c0f477" stop-opacity="0.28"/><stop offset="100%" stop-color="#c0f477" stop-opacity="0"/></linearGradient></defs>'
      + '<polygon points="' + area + '" fill="url(#sparkFill)"/>'
      + '<polyline points="' + line + '" fill="none" stroke="#c0f477" stroke-width="2.2" stroke-linejoin="round" stroke-linecap="round" vector-effect="non-scaling-stroke"/>'
      + '<circle cx="' + last[0] + '" cy="' + last[1] + '" r="4" fill="#c0f477"/>'
      + '</svg><div class="chartFoot"><span>' + pts.length + ' точек</span><span>последняя: ' + rub(pts[pts.length - 1]) + '</span></div></div>';
  }
  function signalHtml(item) {
    var tr = item.trend || {};
    var dir = tr.direction || 'none';
    if (dir !== 'up' && dir !== 'down') {
      var chg = Math.abs(Number(item.change_pct) || 0);
      if (chg >= 20) return '<div class="signalBox"><span class="badge warn">Резкое движение</span><div class="signalText">Изменение цены за сутки ' + pct(item.change_pct) + '.' + (tr.why ? ' ' + esc(tr.why) : '') + '</div></div>';
      if (tr.why) return '<div class="signalBox"><span class="badge">Нет сигнала</span><div class="signalText">' + esc(tr.why) + '</div></div>';
      return '';
    }
    var label = dir === 'up' ? 'Возможен рост' : 'Возможно снижение';
    var html = '<div class="signalBox"><div class="signalTop"><span class="badge ' + dir + '">' + icon(dir) + esc(label) + '</span><b class="' + (dir === 'up' ? 'plus' : 'minus') + '">' + pct(tr.projected_pct) + '</b></div>';
    html += '<div class="signalGrid"><span>Цель <b>' + rub(tr.target) + '</b>/шт</span><span>Горизонт <b>' + duration(tr.window) + '</b></span><span>Проверок <b>' + fmt(tr.trials || 0, 0) + '</b></span><span>Совпадений <b>' + fmt(tr.hits || 0, 0) + '</b></span></div>';
    if (tr.trials > 0 && isFinite(tr.model_error)) {
      html += '<div class="signalWhy">Средняя ошибка ' + fmt(tr.model_error,1) + '% · при неизменной цене ' + fmt(tr.baseline_error,1) + '%</div>';
    }
    if (tr.trials < 4) html += '<span class="warnChip">Мало проверок</span>';
    if (item.scenario&&bestOffer(item)&&item.scenario.gross<=item.exit.max_gross) html += '<div class="signalWhy">Выставить лот за ' + rub(item.scenario.gross) + ' · после затрат ' + signedRub(item.scenario.gain) + '</div>';
    if (tr.why) html += '<div class="signalWhy">' + esc(tr.why) + '</div>';
    html += '</div>';
    return html;
  }
  function pairHtml(label, value) {
    return '<div class="pair"><span>' + label + '</span><b>' + value + '</b></div>';
  }
  function timingHtml(item){
    var p=item.day_night;
    if(!p||!p.enough)return '<small>Мало продаж для сравнения дня и ночи</small>';
    var day=p.buy==='day';
    if(waitingPrice(item)){
      var w=p.watch;
      return '<span class="timePlan"><span>Брать '+(day?'днём':'ночью')+' до <b>'+rub(w.buy)+'</b></span>'+
        '<span>Выставить '+(day?'ночью':'днём')+' до <b>'+rub(w.sell)+'</b></span>'+
        '<small>Цены совпали в '+w.matches+' из '+p.forward_pairs+' пар · МСК</small></span>';
    }
    if(bestOffer(item)&&p.timing_ok&&p.plan_buy>0&&p.gross>0&&item.exit&&p.gross<=item.exit.max_gross){
      return '<span class="timePlan"><span>Брать '+(day?'днём':'ночью')+' до <b>'+rub(p.plan_buy)+'</b></span>'
        +'<span>Выставить '+(day?'ночью':'днём')+' до <b>'+rub(p.gross)+'</b></span>'
        +'<small>В плюс '+fmt(p.net_wins,0)+' из '+fmt(p.forward_pairs,0)+' раз · МСК</small></span>';
    }
    return '<small>'+(p.buy?(day?'Днём дешевле, ночью дороже':'Ночью дешевле, днём дороже'):'Цены равны')+
      ' · устойчивой выгоды нет</small><small>За лот по медиане · день '+rub(p.day*item.pack)+' · ночь '+rub(p.night*item.pack)+'</small>';
  }

  // Local draft only. A changed listing must never silently inherit input
  // from a previous purchase. Values in these fields are whole-lot totals.
  var draft=null;
  function checkKey(item){
    var x=item.exit,t=item.trade,c=cfg();
    return JSON.stringify([item.key,t.start,t.end,t.cost,t.gross,t.stress_gross,t.buy_limit,x.rival_total,x.rival_amount,x.rival_end,c.fee,c.extra,c.step,c.min_roi,c.min_profit,c.budget]);
  }
  function draftResult(item,values){
    if(!bestOffer(item))return '<b class="minus">Цены изменились. Сверь лот заново.</b>';
    if(!values.every(function(n){return Number.isSafeInteger(n)&&n>0&&n<=1e13;}))return 'Введи целые цены и количество.';
    var t=item.trade,c=cfg(),cost=values[0],rival=values[1],size=values[2],step=Number(c.step||1);
    var diff=BigInt(rival)-BigInt(step)*BigInt(size);
    if(diff<=0n)return '<b class="minus">Цена не покрывает шаг.</b>';
    var gross=Math.min(t.gross,item.exit.max_gross,Number(diff*BigInt(item.pack)/BigInt(size)));
    if(gross<=0)return '<b class="minus">Нет цены выхода.</b>';
    function net(n){
      var feePct=Number(c.fee||0);
      var points=Math.round(feePct*100);
      var tax=Math.abs(feePct*100-points)>1e-8?Math.ceil(n*feePct/100-1e-8):Number((BigInt(n)*BigInt(points)+9999n)/10000n);
      return n-tax-Number(c.extra||0);
    }
    var proceeds=net(gross),gain=proceeds-cost,worst=net(Math.min(gross,t.stress_gross));
    var limit=Math.max(0,Math.min(t.buy_limit,worst-1,Number(c.budget)||Infinity,proceeds-Math.max(1,c.min_profit||0),Math.floor(proceeds/(1+Number(c.min_roi||0)/100)+1e-8)));
    var ok=cost<=limit;
    return pairHtml('Выкуп до',rub(limit))+pairHtml('Выставить до',rub(gross))+
      pairHtml('После затрат',signedRub(gain))+pairHtml('При снижении',signedRub(worst-cost))+
      '<b class="'+(ok?'plus':'minus')+'">'+(ok?'Проходит по цене и спросу':gain<=0?'Покупка не окупается':'Выше предела покупки')+'</b>';
  }
  function quickCheck(item){
    var active=draft&&draft.key===item.key;
    if(active&&draft.sig!==checkKey(item))return '<div class="reasonBox"><p>Цены изменились. Прошлый расчёт сброшен.</p><button class="subtle" data-act="reset-check">Сверить заново</button></div>';
    var values=active?draft.values:[item.trade.cost,item.exit.rival_total,item.exit.rival_amount];
    var names=['Выкуп, ₽','Конкурент, ₽','В нём, шт.'];
    return '<details class="quickCheck"'+(active?' open':'')+'><summary>Сверить цены в игре</summary>'+
      '<small>Введи полную цену и количество у самого дешёвого за штуку конкурента после выкупа.</small><div class="quickFields">'+
      values.map(function(value,i){return '<label>'+names[i]+'<input type="number" inputmode="numeric" min="1" step="1" value="'+(Number.isFinite(value)?value:'')+'" data-quantity="'+i+'"></label>';}).join('')+
      '</div><div class="quickResult" aria-live="polite">'+draftResult(item,values)+'</div><button class="subtle" data-act="reset-check">Как в API</button></details>';
  }
  document.addEventListener('input',function(e){
    if(!e.target.hasAttribute('data-quantity'))return;
    var box=e.target.closest('.quickCheck'),item=findItem(state.selected);
    if(!box||!item||!bestOffer(item))return;
    var values=Array.from(box.querySelectorAll('input')).map(function(el){return el.valueAsNumber});
    draft={key:item.key,sig:checkKey(item),values:values};
    box.querySelector('.quickResult').innerHTML=draftResult(item,values);
  });
  function tradeHtml(item) {
    var t = item.trade;
    var html = '';
    if (t) {
      var gain = Number(t.gain) || 0, roi = Number(t.roi) || 0;
      html += '<div class="tradeBox' + (gain<0?' negative':bestOffer(item)?'':' neutral') + '">';
      html += '<div class="between small"><span>Расчёт перепродажи</span>' + (bestOffer(item) ? '<span class="badge up">По цели</span>' : '<span>Для сравнения</span>') + '</div>';
      html += '<div class="pairs">';
      html += pairHtml('Купить лот', rub(t.cost));
      html += pairHtml('Продать лот', rub(t.gross) + (Number(t.qty) > 1 ? ' · ' + fmt(t.qty, 0) + ' шт' : ''));
      html += pairHtml('Комиссия и расходы', rub(t.fee));
      if (item.exit) html+=pairHtml('Конкурент ×'+fmt(item.exit.rival_amount,0),rub(item.exit.rival_total));
      if (t.buy_limit) html += pairHtml('Предел выкупа', rub(t.buy_limit));
      if (t.stress_gross) html += pairHtml('При продаже за ' + rub(t.stress_gross), signedRub(t.stress_gain));
      html += pairHtml('Чистыми после комиссии', '<b class="' + (gain<0?'minus':bestOffer(item)?'plus':'') + '">' + signedRub(gain) + '</b>');
      html += pairHtml('Доходность', '<b class="' + (roi<0?'minus':bestOffer(item)?'plus':'') + '">' + pct(roi) + '</b>');
      if (Number(t.recent_at_target)) html += pairHtml('Сделок по цене цели', fmt(t.recent_at_target, 0) + ' из ' + fmt(t.recent_sales || 0, 0));
      html += '</div>' + (bestOffer(item)?quickCheck(item):'')+'</div>';
    }
    if (item.reason) html += '<div class="reasonBox"><span>Почему так</span><p>' + esc(item.reason) + '</p></div>';
    return html;
  }
  function itemFoot(item) {
    var ts = item.lots_as_of || item.history_as_of || (state.data && state.data.generated_at) || 0;
    return '<p class="note">Данные на ' + timeMsk(ts) + ' МСК · возможна задержка API. Это информация, а не команда покупать; проверяй цену в игре.</p>';
  }
  function detailHtml(item) {
    if (!item) return '';
    var q = qualityInfo(item);
    var up = upgradeOf(item);
    var rest = variantRest(item);
    var chg = Number(item.change_pct) || 0;
    var h = '<div class="ovHead"><div>'
      + '<div class="eyebrow">' + esc(catLabel(item.category)) + ' · ×' + fmt(item.pack || 1, 0)
      + (item.category === 'artefact' && artifactRest(item) ? ' · ' + esc(artifactRest(item)) : '')
      + (item.partial || item.partial_lots ? ' · <span class="warnChip">частично</span>' : '')
      + '</div>'
      + '<h2 class="ovName">' + esc(item.name || item.id)
      + (q ? qualityBadge(item) : '')
      + (up !== null ? '<span class="upgradeLevel' + (up >= 10 ? ' high' : '') + '">+' + up + '</span>' : '')
      + '</h2></div>'
      + '<button type="button" class="favBtn' + (isFavorite(item.id) ? ' on' : '') + '" data-act="fav" data-id="' + esc(item.id) + '" aria-label="Избранное">' + icon('star', isFavorite(item.id)) + '<span>' + (isFavorite(item.id) ? 'В избранном' : 'В избранное') + '</span></button>'
      + '</div>';
    h += '<div class="statsGrid">';
    h += metric('Мин. выкуп', (Number(item.ask) > 0 ? rub(item.ask) : '—'), 'медиана ' + rub(item.median), 'lime');
    h += metric('Изменение за сутки', '<span class="' + (chg > 0 ? 'plus' : chg < 0 ? 'minus' : '') + '">' + pct(chg) + '</span>', 'средняя ' + rub(item.mean));
    h += metric('Сделки 24ч', fmt(item.sales || 0, 0), 'объём ' + fmt(item.volume || 0, 0) + ' шт');
    h += metric('Лоты', fmt(item.offers || 0, 0), 'запас ' + fmt(item.stock || 0, 0) + ' шт');
    h += '</div>';
    h += '<div class="extraLine">Диапазон цен: ' + rub(item.min) + ' — ' + rub(item.max) + ' · часов активности: ' + fmt(item.hours || 0, 0) + (isFavorite(item.id) ? '' : '') + '</div>';
    h += sparkHtml(item.chart);
    h += periodsHtml(item);
    h += signalHtml(item);
    h += tradeHtml(item);
    h += itemFoot(item);
    return h;
  }
  function workspaceInner() {
    if (!state.selected) {
      return '<div class="card placeholder"><div class="blankIcon">' + icon('graph') + '</div><h2>Выберите предмет</h2><p>Слева ликвидные позиции аукциона. Нажми на строку, чтобы увидеть цены, график, сигнал и расчёт перепродажи.</p></div>';
    }
    var item = findItem(state.selected);
    if (!item) return '<div class="card placeholder"><div class="blankIcon">' + icon('info') + '</div><h2>Предмет не найден</h2><p>Данные обновились. Выбери позицию из списка заново.</p></div>';
    return '<div class="card overview">' + detailHtml(item) + '</div>';
  }
  function renderMarket() {
    var rows = marketRows();
    var all = items();
    var s = (state.data && state.data.summary) || {};
    var count = s.active != null ? s.active : all.filter(function (x) { return x && !x.stale; }).length;
    return '<div class="market"><aside class="card side">'
      + '<div class="sideHead"><div class="sideTitle"><h2>Ликвидные <span class="counter">' + fmt(count, 0) + '</span></h2></div>'
      + '<div class="search">' + icon('search') + '<input id="mQuery" type="search" placeholder="Предмет или ID" value="' + esc(state.query) + '" autocomplete="off" aria-label="Поиск по названию или ID"></div>'
      + '<div class="launchRow"><div class="segments"><button type="button" data-list="all" class="' + (state.list === 'all' ? 'active' : '') + '">Все</button><button type="button" data-list="star" class="' + (state.list === 'star' ? 'active' : '') + '">' + icon('star') + 'Избранное</button></div>'
      + '<select id="mSort" class="sortSel" aria-label="Сортировка">' + sortOptions([['sales', 'По сделкам'], ['volume', 'По объёму'], ['cheap', 'Дешевле'], ['expensive', 'Дороже'], ['profit', 'По прибыли'], ['name', 'А – Я']], state.sort) + '</select></div></div>'
      + '<div class="items" id="mList">' + marketListHtml(rows) + '</div>'
      + '</aside>'
      + '<section class="workspace" id="workspace">' + workspaceInner() + '</section>'
      + '</div>';
  }
  function sortOptions(pairs, selected) {
    return pairs.map(function (p) {
      return '<option value="' + esc(p[0]) + '"' + (p[0] === selected ? ' selected' : '') + '>' + esc(p[1]) + '</option>';
    }).join('');
  }
  function tableIdentity(item) {
    var q = qualityInfo(item);
    var up = upgradeOf(item);
    var rest = item.category === 'artefact' ? artifactRest(item) : variantRest(item);
    var sub = '×' + fmt(item.pack || 1, 0) + (rest ? ' · ' + esc(rest) : '');
    return '<div class="tname"><strong>' + esc(item.name || item.id) + (q ? ' ' + qualityBadge(item) : '') + (up !== null ? ' <span class="upgradeLevel' + (up >= 10 ? ' high' : '') + '">+' + up + '</span>' : '') + '</strong><small>' + sub + '</small></div>';
  }
  function pageControls(attr, chips, active, sortId, sortPairs, sortValue, placeholder) {
    var chipsHtml = chips.map(function (c) {
      return '<button type="button" class="chip' + (c[0] === active ? ' active' : '') + '" ' + attr + '="' + esc(c[0]) + '">' + esc(c[1]) + '</button>';
    }).join('');
    return '<div class="pageControls"><div class="chips">' + chipsHtml + '</div>'
      + '<div class="filterRow"><div class="search">' + icon('search') + '<input id="pageQuery" type="search" placeholder="' + esc(placeholder) + '" value="' + esc(state.query) + '" autocomplete="off" aria-label="Поиск"></div>'
      + '<select id="' + sortId + '" class="sortSel" aria-label="Сортировка">' + sortOptions(sortPairs, sortValue) + '</select></div></div>';
  }
  function tableFoot(shownCount, total) {
    var html = '<div class="tableFoot"><span>Показано ' + fmt(shownCount, 0) + ' из ' + fmt(total, 0) + '</span>';
    if (total > shownCount) html += '<button type="button" class="subtle" data-act="more-page">Показать ещё</button>';
    html += '</div>';
    return html;
  }
  function dataTable(head, rowsHtml) {
    return '<div class="tableWrap"><table class="dataTable"><thead><tr>' + head.map(function (h) { return '<th>' + h + '</th>'; }).join('') + '</tr></thead><tbody>' + rowsHtml + '</tbody></table></div>';
  }

  function periodPrice(p, side) {
    return p && p[side+'_sales'] ? rub(p[side]) : '—';
  }
  function periodDirection(p) {
    return p.buy === 'day' ? 'День → ночь' : p.buy === 'night' ? 'Ночь → день' : (p.day_sales && p.night_sales ? 'Цены равны' : 'Мало данных');
  }
  function periodResult(p) { return !!(p.enough && p.buy && p.gross > 0); }
  function periodsHtml(item) {
    var p=item.day_night;
    if (!p) return '';
    var html='<section class="periodBox"><div class="between small"><b>День и ночь</b><span>7 суток · МСК · за шт.</span></div>'
      +'<div class="periodTiles"><div><span>День · 08–22</span><strong>'+periodPrice(p,'day')+'</strong><span>Сделок '+fmt(p.day_sales,0)+'</span></div>'
      +'<div><span>Ночь · 22–08</span><strong>'+periodPrice(p,'night')+'</strong><span>Сделок '+fmt(p.night_sales,0)+'</span></div></div>';
    html+=pairHtml(periodDirection(p),p.buy?pct(p.spread):'—');
    if(periodResult(p)){
      if(p.timing_ok)html+=timingHtml(item);
      html+=pairHtml('Если купить сейчас за '+rub(p.cost),'<b class="'+(p.gain<0?'minus':p.meets_goal&&bestOffer(item)?'plus':'')+'">'+signedRub(p.gain)+'</b>');
      html+='<div class="signalWhy">Продажа за '+rub(p.gross)+' с учётом шага, цен конкурентов и последних сделок. Все расходы учтены.</div>';
    }else if(!p.enough){html+='<div class="signalWhy">Пока мало сделок для расчёта.</div>';}
    if(p.forward_pairs)html+=pairHtml('Пар в плюс после затрат',fmt(p.net_wins,0)+' из '+fmt(p.forward_pairs,0));
    if(p.partial)html+='<span class="warnChip">Часть истории</span>';
    return html+'</section>';
  }
  function resaleCards(rows) {
    var period=state.flip==='period',watch=state.flip==='watch';
    var shown=rows.slice(0,state.pageLimit);
    var hint=watch?'Расчёт на случай снижения за целый лот. День 08–22, ночь 22–08 МСК.':'Медианы за штуку за 7 суток по МСК. День с 08:00 до 22:00.';
    var html=period||watch?'<div class="chips periodChips">'+[['any','Все'],['day','Дешевле днём'],['night','Дешевле ночью']].map(function(z){
      return '<button class="chip'+(state.period===z[0]?' active':'')+'" data-period="'+z[0]+'">'+z[1]+'</button>';
    }).join('')+'</div><p class="pageSub">'+hint+'</p>':'<p class="pageSub">По цене выхода или дороже продано от трёх пачек за сутки, из них две в разное время за 2 ч. День 08–22, ночь 22–08 МСК. Цены за лот.</p>';
    if(!rows.length)return html+'<div class="empty">'+(watch?'Пока нет подтверждённых планов.':period?'Нет подходящих данных за день и ночь.':'Сейчас нет лотов с подтверждённым спросом по твоей цели.')+'</div>';
    html+='<div class="resaleGrid">'+shown.map(function(item){
      var p=item.day_night,t=item.trade;
      if(watch){
        return '<button type="button" class="resaleCard" data-key="'+esc(item.key)+'"><strong>'+esc(item.name)+' ×'+fmt(item.pack,0)+'</strong>'+
          '<span>Сейчас '+rub(t.cost)+' · ждать снижения</span>'+timingHtml(item)+
          '<small>По плану '+signedRub(p.watch.gain)+' · при снижении '+signedRub(p.watch.stress_gain)+'</small></button>';
      }
      var ok=period?periodResult(p):true;
      var gain=period?p.gain:t.gain;
      var gainText=ok?signedRub(gain):'—';
      var html='<button type="button" class="resaleCard" data-key="'+esc(item.key)+'"><span class="between"><strong>'+esc(item.name)+'</strong><b class="'+(ok&&gain>0&&(!period||p.meets_goal&&bestOffer(item))?'plus':ok&&gain<0?'minus':'')+'">'+gainText+'</b></span>'
       +'<small>×'+fmt(item.pack||1,0)+(item.variant?' · '+esc(item.variant):'')+'</small>';
      if(period){
        html+='<span class="between"><span class="day">День '+periodPrice(p,'day')+'</span><span class="night">Ночь '+periodPrice(p,'night')+'</span></span>';
        html+='<small>'+periodDirection(p)+(p.partial?' · часть истории':'')+(p.enough?'':' · мало сделок')+'</small>';
      }else{
        html+='<span class="between"><span>Купить '+rub(t.cost)+'</span><span>Продать '+rub(t.gross)+'</span></span>'
          +'<small>Предел покупки '+rub(t.buy_limit)+' · конкурент ×'+fmt(item.exit.rival_amount,0)+' за '+rub(item.exit.rival_total)+'</small>'
          +timingHtml(item)
          +'<small>За 2 ч от цены выхода · '+fmt(t.recent_at_target,0)+' из '+fmt(t.recent_sales,0)+' продаж</small>'
          +'<small>При продаже за '+rub(t.stress_gross)+' останется '+signedRub(t.stress_gain)+'</small>';
      }
      return html+'</button>';
    }).join('')+'</div>';
    return html+tableFoot(shown.length,rows.length);
  }

  function flipSortPairs() {
    if (state.flip === 'watch') return [['near','Близко к лимиту'],['gain','По плану'],['safe','При снижении цены']];
    if (state.flip === 'period') return [['gain','По прибыли'],['spread','По разнице цен'],['roi','По доходности']];
    if (state.flip === 'best') return [['safe','При снижении цены'],['gain','По прибыли'],['roi','По доходности'],['cost','По стоимости'],['demand','По спросу']];
    if (state.flip === 'buy' || state.flip === 'fall') return [['projected', 'По прогнозу'], ['potential', 'По потенциалу'], ['gain', 'По прибыли'], ['cost', 'По стоимости'], ['demand', 'По спросу']];
    return [['gain', 'По прибыли'], ['roi', 'По доходности'], ['cost', 'По стоимости'], ['demand', 'По спросу']];
  }
  function defaultFlipSort(flip) { return flip === 'watch' ? 'near' : flip === 'best' ? 'safe' : flip === 'buy' || flip === 'fall' ? 'projected' : 'gain'; }
  function updatePageBody() {
    var box = document.getElementById('pageBody');
    if (!box || !state.data) return;
    if (state.view === 'flip') box.innerHTML = flipTableOnly();
    else if (state.view === 'artifacts') box.innerHTML = artifactsTableOnly();
    else if (state.view === 'signals') box.innerHTML = signalsTableOnly();
  }
  // Page renderers keep controls outside #pageBody so typing/searching does not rebuild the input.
  function flipTableOnly() {
    var rows = flipRows();
    if (state.flip==='best'||state.flip==='watch'||state.flip==='period') return resaleCards(rows);
    var isBuy = state.flip === 'buy';
    var html = '';
    if (state.flip === 'buy' || state.flip === 'fall') {
      var head = ['Предмет', 'Выкуп лота', 'Прогноз', 'Цель за шт.', isBuy ? 'После затрат за лот' : 'Снижение к цели', '24ч', 'Спрос 24ч', 'Лоты'];
      var shown = rows.slice(0, state.pageLimit);
      var body = shown.map(function (item) {
        var tr = item.trend || {};
        var x = flipNet(item);
        var chg = Number(item.change_pct) || 0;
        var sig = isBuy ? '<span class="badge up">Возможен рост</span>' : '<span class="badge down">Может упасть</span>';
        if(tr.trials<4)sig+='<span class="cellSub">Мало проверок</span>';
        return '<tr data-key="' + esc(item.key) + '">'
          + '<td>' + tableIdentity(item) + '</td>'
          + '<td><b>' + rub(Math.round(item.ask*item.pack)) + '</b><span class="cellSub">мед. ' + rub(item.median) + '</span></td>'
          + '<td>' + sig + '<span class="cellSub ' + (Number(tr.projected_pct) > 0 ? 'plus' : 'minus') + '">' + pct(tr.projected_pct) + ' · ' + duration(tr.window) + '</span></td>'
          + '<td>' + rub(tr.target) + '</td>'
          + '<td><b class="' + (isBuy ? (x.net >= 0 ? 'plus' : 'minus') : (x.net <= 0 ? 'plus' : 'minus')) + '">' + signedRub(x.net) + '</b><span class="cellSub">' + pct(x.pct) + '</span></td>'
          + '<td class="' + (chg > 0 ? 'plus' : chg < 0 ? 'minus' : '') + '">' + pct(chg) + '</td>'
          + '<td>' + fmt(item.sales || 0, 0) + '</td>'
          + '<td>' + fmt(item.offers || 0, 0) + '</td></tr>';
      }).join('');
      if (!rows.length) body = '<tr><td colspan="' + head.length + '"><div class="empty">' + (isBuy ? 'Нет позиций, где выкуп ниже медианы и даёт прибыль после комиссии ' + fmt(fee(), 0) + '%.' : 'Нет позиций, где текущая цена выше ожидаемой цели снижения.') + '</div></td></tr>';
      html += dataTable(head, body) + tableFoot(shown.length, rows.length);
    } else {
      var head2 = ['Предмет', 'Купить лот', 'Продать лот', 'Прибыль', 'Доходность', 'Сделки у цели', 'Продаж 24ч', 'Лоты'];
      var shown2 = rows.slice(0, state.pageLimit);
      var body2 = shown2.map(function (item) {
        var t = item.trade || {};
        var gain = Number(t.gain) || 0, roi = Number(t.roi) || 0;
        return '<tr data-key="' + esc(item.key) + '">'
          + '<td>' + tableIdentity(item) + '</td>'
          + '<td>' + rub(t.cost) + '</td>'
          + '<td>' + rub(t.gross) + '<span class="cellSub">' + fmt(t.qty || 1, 0) + ' шт</span></td>'
          + '<td><b class="' + (gain<0?'minus':bestOffer(item)?'plus':'') + '">' + signedRub(gain) + '</b></td>'
          + '<td class="' + (roi<0?'minus':bestOffer(item)?'plus':'') + '">' + pct(roi) + '</td>'
          + '<td>' + fmt(t.recent_at_target || 0, 0) + '<span class="cellSub">из ' + fmt(t.recent_sales || 0, 0) + '</span></td>'
          + '<td>' + fmt(item.sales || 0, 0) + '</td>'
          + '<td>' + fmt(item.offers || 0, 0) + '</td></tr>';
      }).join('');
      if (!rows.length) body2 = '<tr><td colspan="' + head2.length + '"><div class="empty">Подходящих предложений сейчас нет. Проверь условия фильтра.</div></td></tr>';
      html += dataTable(head2, body2) + tableFoot(shown2.length, rows.length);
    }
    return html;
  }
  function artifactsTableOnly() {
    var rows = artifactRows();
    var head = ['Артефакт', 'Точка', 'Выкуп', 'Медиана 24ч', 'Изменение', 'Сделок', 'Лоты', 'Перепродажа'];
    var shown = rows.slice(0, state.pageLimit);
    var body = shown.map(function (item) {
      var up = upgradeOf(item);
      var chg = Number(item.change_pct) || 0;
      var t = item.trade;
      var resale = t
        ? '<b class="' + (Number(t.gain)<0?'minus':bestOffer(item)?'plus':'') + '">' + signedRub(t.gain) + '</b><span class="cellSub">' + pct(t.roi) + '</span>'
        : '<span class="muted">—</span>';
      return '<tr data-key="' + esc(item.key) + '">'
        + '<td>' + tableIdentity(item) + '</td>'
        + '<td>' + (up !== null ? '<span class="upgradeLevel' + (up >= 10 ? ' high' : '') + '">+' + up + '</span>' : '—') + '</td>'
        + '<td><b>' + rub(item.ask) + '</b></td>'
        + '<td>' + rub(item.median) + '</td>'
        + '<td class="' + (chg > 0 ? 'plus' : chg < 0 ? 'minus' : '') + '">' + pct(chg) + '</td>'
        + '<td>' + fmt(item.sales || 0, 0) + '</td>'
        + '<td>' + fmt(item.offers || 0, 0) + '</td>'
        + '<td>' + resale + '</td></tr>';
    }).join('');
    if (!rows.length) body = '<tr><td colspan="' + head.length + '"><div class="empty">Нет артефактов по этому фильтру.</div></td></tr>';
    return dataTable(head, body) + tableFoot(shown.length, rows.length);
  }
  function signalsTableOnly() {
    var rows = signalRows();
    var head = ['Предмет', 'Динамика', 'Сигнал', 'Сценарий', 'Горизонт', 'Ориентир за шт.', 'Сделок', 'Проверки'];
    var shown = rows.slice(0, state.pageLimit);
    var body = shown.map(function (item) {
      var tr = item.trend || {};
      var dir = tr.direction === 'up' ? 'up' : 'down';
      var chg = Number(item.change_pct) || 0;
      var trials = Number(tr.trials) || 0;
      return '<tr data-key="' + esc(item.key) + '">'
        + '<td>' + tableIdentity(item) + '</td>'
        + '<td class="' + (chg > 0 ? 'plus' : chg < 0 ? 'minus' : '') + '">' + pct(chg) + '</td>'
        + '<td><span class="badge ' + dir + '">' + (dir === 'up' ? 'Возможен рост' : 'Возможно снижение') + '</span><span class="cellSub">' + (trials<4?'Мало проверок':'Ошибка '+fmt(tr.model_error,1)+'%') + '</span></td>'
        + '<td class="' + (Number(tr.projected_pct) > 0 ? 'plus' : 'minus') + '">' + pct(tr.projected_pct) + '</td>'
        + '<td>' + duration(tr.window) + '</td>'
        + '<td>' + rub(tr.target) + '</td>'
        + '<td>' + fmt(tr.recent || item.sales || 0, 0) + '</td>'
        + '<td>' + (trials ? fmt(tr.hits || 0, 0) + ' / ' + fmt(trials, 0) : '—') + '</td></tr>';
    }).join('');
    if (!rows.length) body = '<tr><td colspan="' + head.length + '"><div class="empty">Сигналов по этому фильтру сейчас нет.</div></td></tr>';
    return dataTable(head, body) + tableFoot(shown.length, rows.length);
  }

  function flipPage() {
    var html = '<div class="pageHead"><h1>Перепродажа</h1><p class="pageSub">Расчёт за весь лот. Комиссия ' + fmt(fee(), 0) + '%.</p></div>';
    html += pageControls('data-flip', [['best', 'Лучшие'], ['watch', 'Ждать цены'], ['period', 'День и ночь'], ['buy', 'На рост'], ['fall', 'Может упасть'], ['profit', 'По цели'], ['all', 'Все расчёты']], state.flip, 'flipSort', flipSortPairs(), state.flipSort, 'Поиск в таблице');
    html += '<div id="pageBody">' + flipTableOnly() + '</div>';
    return html;
  }
  function artifactsPage() {
    var html = '<div class="pageHead"><h1>Артефакты</h1><p class="pageSub">Ликвидные артефакты от 100 000 ₽: качество, точка заточки, цены и расчёт перепродажи.</p></div>';
    html += pageControls('data-art', [['all', 'Все'], ['plus10', '+10 и выше'], ['profit', 'Выгодные'], ['up', 'Рост'], ['down', 'Падение']], state.art, 'artSort', [['upgrade', 'По точке (+)'], ['profit', 'По прибыли'], ['price', 'По цене'], ['name', 'А – Я']], state.artSort, 'Поиск по артефакту');
    html += '<div id="pageBody">' + artifactsTableOnly() + '</div>';
    return html;
  }
  function signalsPage() {
    var html = '<div class="pageHead"><h1>Сигналы</h1><p class="pageSub">Прогноз по истории продаж. До четырёх проверок оценка предварительная.</p></div>';
    html += pageControls('data-sig', [['all', 'Все сигналы'], ['up', 'Рост'], ['down', 'Падение'], ['tested', 'Проверенные']], state.sig, 'sigSort', [['projected', 'По силе сигнала'], ['activity', 'По активности'], ['time', 'По времени']], state.sigSort, 'Поиск по предмету');
    html += '<div id="pageBody">' + signalsTableOnly() + '</div>';
    return html;
  }

  function render() {
    if (!state.data) return;
    renderSummary();
    var viewEl = document.getElementById('view');
    var oldTable=viewEl.querySelector('.tableWrap');
    var left=oldTable?oldTable.scrollLeft:0;
    var oldChips=viewEl.querySelector('.chips');
    var chipLeft=oldChips?oldChips.scrollLeft:0;
    var listScroll = 0;
    var oldList = document.getElementById('mList');
    if (oldList) listScroll = oldList.scrollTop;
    var active = document.activeElement;
    var activeId = active && active.id ? active.id : '';
    var selStart = null, selEnd = null;
    try {
      if (activeId && typeof active.selectionStart === 'number') {
        selStart = active.selectionStart;
        selEnd = active.selectionEnd;
      }
    } catch (e) {}
    var sheetEl = document.getElementById('sheet');
    var sheetWasOpen = !sheetEl.hidden;
    var sheetScroll = 0;
    if (sheetWasOpen) {
      var oldSheetBody = document.getElementById('sheetBody');
      if (oldSheetBody) sheetScroll = oldSheetBody.scrollTop;
    }
    if (state.view === 'market') viewEl.innerHTML = renderMarket();
    else if (state.view === 'flip') viewEl.innerHTML = flipPage();
    else if (state.view === 'artifacts') viewEl.innerHTML = artifactsPage();
    else viewEl.innerHTML = signalsPage();
    var newTable=viewEl.querySelector('.tableWrap');
    if(newTable)newTable.scrollLeft=left;
    var chips=viewEl.querySelector('.chips');
    if(chips)chips.scrollLeft=chipLeft;
    var newList = document.getElementById('mList');
    if (newList && listScroll) newList.scrollTop = listScroll;
    markSelected();
    if (sheetWasOpen) {
      renderSheet();
      var newSheetBody = document.getElementById('sheetBody');
      if (newSheetBody && sheetScroll) newSheetBody.scrollTop = sheetScroll;
    }
    if (activeId) {
      var again = document.getElementById(activeId);
      if (again && typeof again.focus === 'function') {
        try {
          again.focus();
          if (selStart !== null && typeof again.setSelectionRange === 'function') again.setSelectionRange(selStart, selEnd);
        } catch (e) {}
      }
    }
    updateAge();
  }
  function markSelected() {
    var rows = document.querySelectorAll('#mList .item');
    for (var i = 0; i < rows.length; i++) {
      if (state.selected && rows[i].getAttribute('data-key') === state.selected) rows[i].classList.add('sel');
      else rows[i].classList.remove('sel');
    }
  }
  function renderSheet() {
    var body = document.getElementById('sheetBody');
    var item = state.selected ? findItem(state.selected) : null;
    body.innerHTML = item ? detailHtml(item) : '';
  }
  function selectItem(key) {
    document.getElementById('toast').hidden=true;
    var item = findItem(key);
    if (!item) return;
    draft=null;
    state.selected = key;
    if (state.view === 'market' && isWide()) {
      markSelected();
      var ws = document.getElementById('workspace');
      if (ws) ws.innerHTML = workspaceInner();
    } else {
      renderSheet();
      var sheet = document.getElementById('sheet');
      sheet.hidden = false;
      document.body.classList.add('noScroll');
      if (tg && tg.BackButton && typeof tg.BackButton.show === 'function') { try { tg.BackButton.show(); } catch (e) {} }
      markSelected();
    }
  }
  function closeSheet() {
    var sheet = document.getElementById('sheet');
    if (sheet.hidden) return;
    sheet.hidden = true;
    document.body.classList.remove('noScroll');
    if (tg && tg.BackButton && typeof tg.BackButton.hide === 'function') { try { tg.BackButton.hide(); } catch (e) {} }
    state.selected = null;
    if (state.view === 'market' && isWide()) {
      var ws = document.getElementById('workspace');
      if (ws) ws.innerHTML = workspaceInner();
    }
    markSelected();
  }
  function setView(next) {
    if (state.view === next) return;
    state.view = next;
    state.query = '';
    state.limit = 120;
    state.pageLimit = 120;
    state.selected = null;
    var sheet = document.getElementById('sheet');
    if (sheet && !sheet.hidden) closeSheet();
    var buttons = document.querySelectorAll('#nav button');
    for (var i = 0; i < buttons.length; i++) buttons[i].classList.toggle('active', buttons[i].getAttribute('data-view') === next);
    render();
    window.scrollTo(0, 0);
  }

  function toast(text) {
    var t = document.getElementById('toast');
    t.textContent = text;
    t.hidden = false;
    clearTimeout(state.toastTimer);
    state.toastTimer = setTimeout(function () { t.hidden = true; }, 3200);
  }
  function setRefreshSpin(on) {
    var btn = document.getElementById('refreshBtn');
    if (btn) btn.classList.toggle('spin', !!on);
  }
  function updateAge() {
    var line = document.getElementById('ageText');
    var dot = document.getElementById('statusDot');
    var conn = document.getElementById('connText');
    if (!state.data) {
      if (line) line.textContent = state.authorized ? 'Загрузка…' : '';
      return;
    }
    var gen = state.data.generated_at || 0;
    if (line) line.textContent = 'данные ' + timeMsk(gen) + ' МСК · ' + ageText(gen);
    var age = ageSeconds(gen);
    if (dot) {
      dot.classList.toggle('err', !!state.error || age > 1200);
      dot.classList.toggle('warn', !state.error && age > 300 && age <= 1200);
    }
    if (conn) conn.textContent = state.error ? 'Нет связи с сервером' : (age > 1200 ? 'Данные устарели' : state.data.source==='laptop'?'Ноутбук':'Облако');
  }
  function showGate(mode, reason) {
    state.authorized = false;
    state.data=null;
    draft=null;
    state.selected=null;
    state.session=null;
    ['view','summary','sheetBody'].forEach(function(id){var el=document.getElementById(id);if(el)el.replaceChildren();});
    var app = document.getElementById('app');
    if (app) app.hidden = true;
    var sheet = document.getElementById('sheet');
    if (sheet) sheet.hidden = true;
    document.body.classList.remove('noScroll');
    var gate = document.getElementById('gate');
    gate.hidden = false;
    var body = document.getElementById('gateBody');
    var html = '<div class="loader"></div>';
    if (mode === 'checking') {
      html += '<p class="gateMsg">Проверяем авторизацию Telegram…</p>';
    } else if (mode === 'no-telegram') {
      html = '<h2 class="gateTitle">Нужна авторизация Telegram</h2>'
        + '<p class="gateMsg">Это приложение открывается только из Telegram-бота. Запуск по прямой ссылке без подтверждённого входа запрещён.</p>'
        + '<p class="gateMsg">Открой бота и нажми кнопку «Мониторинг» или отправь /app.</p>';
    } else if (mode === 'network') {
      html = '<h2 class="gateTitle">Нет связи с сервером</h2>'
        + '<p class="gateMsg">Не удалось проверить доступ. Проверь интернет и попробуй ещё раз.</p>'
        + '<button type="button" class="primary gateBtn" data-act="gate-retry">Проверить снова</button>';
    } else {
      var text = 'Нет подтверждённой авторизации Telegram. Открой приложение заново кнопкой «Мониторинг» в боте.';
      if (reason === 'forbidden') text = 'Вход разрешён только владельцу бота. Открой приложение из своего аккаунта Telegram.';
      else if (reason === 'expired') text = 'Сессия авторизации устарела. Закрой приложение и открой его заново кнопкой «Мониторинг» в боте.';
      else if (reason === 'not_configured') text = 'На сервере не настроена проверка доступа. Приложение закрыто для всех.';
      else if (reason === 'invalid') text = 'Подпись Telegram не прошла проверку. Открой приложение заново через кнопку в боте.';
      html = '<h2 class="gateTitle">Доступ запрещён</h2>'
        + '<p class="gateMsg">' + esc(text) + '</p>'
        + '<button type="button" class="primary gateBtn" data-act="gate-retry">Проверить снова</button>';
    }
    body.innerHTML = html;
  }
  async function load(manual) {
    if (!state.authorized || state.loading) return;
    state.loading = true;
    var prev=state.data, watchVersion=state.watchVersion;
    if (manual) { state.refreshing = true; setRefreshSpin(true); }
    try {
      var res = await apiFetch('/api/miniapp/data', {
        headers: { 'X-Telegram-Init-Data': initData },
        cache: 'no-store'
      });
      if (res.status === 401 || res.status === 403 || res.status === 503) {
        var errBody = null;
        try { errBody = await res.json(); } catch (e) {}
        showGate('denied', errBody && errBody.reason ? errBody.reason : 'unauthorized');
        return;
      }
      if (!res.ok) throw new Error('Сервер вернул ошибку ' + res.status);
      var data = await res.json();
      if (!data || !Array.isArray(data.items)) throw new Error('Некорректный ответ сервера');
      if (!state.authorized) return;
      if (Number(data.server_time)>0) state.clockOffset = Number(data.server_time)-Date.now()/1000;
      if (prev && prev.region===data.region && prev.generated_at>data.generated_at && ageSeconds(prev.generated_at)<=1200 && items().length) {
        if(manual)toast('Свежих цен пока нет');
        return;
      }
      if (watchVersion !== state.watchVersion && data.config) data.config.favorites=favorites();
      state.data=data;
      state.error='';
      pruneExpired();
      render();
      if(manual) toast(prev && prev.generated_at===data.generated_at?'Новых цен пока нет':'Данные обновлены');
    } catch (err) {
      if (!state.authorized) return;
      var msg = err && err.message === 'Failed to fetch' ? 'Нет связи с сервером' : (err && err.message ? err.message : 'Ошибка данных');
      state.error = msg;
      updateAge();
      if (manual) toast(msg);
      if (!state.data) {
        var notice=document.getElementById('notice');
        notice.textContent='Не удалось загрузить цены. Повторим автоматически через 15 секунд.';
        notice.hidden=false;
      }
    } finally {
      state.loading = false;
      if (manual) { state.refreshing = false; setRefreshSpin(false); }
    }
  }
  async function toggleFavorite(id) {
    if (!id || state.favBusy) return;
    var on = !isFavorite(id);
    state.favBusy = true;
    try {
      var res = await apiFetch('/api/miniapp/watch', {
        method: 'POST',
        headers: { 'X-Telegram-Init-Data': initData, 'Content-Type': 'application/json' },
        body: JSON.stringify({ id: id, on: on }),
        cache: 'no-store'
      });
      if (res.status === 401 || res.status === 403 || res.status === 503) {
        var errBody = null;
        try { errBody = await res.json(); } catch (e) {}
        showGate('denied', errBody && errBody.reason ? errBody.reason : 'unauthorized');
        return;
      }
      var body = await res.json();
      if (!res.ok || !body.ok) throw new Error(body && body.error ? body.error : 'Не удалось сохранить избранное');
      if (!state.authorized) return;
      state.watchVersion++;
      if (state.data) {
        state.data.config = state.data.config || {};
        state.data.config.favorites = Array.isArray(body.favorites) ? body.favorites : (on ? favorites().concat([id]) : favorites().filter(function (x) { return x !== id; }));
      }
      render();
      toast(on ? 'Предмет добавлен в избранное' : 'Предмет убран из избранного');
    } catch (err) {
      toast(err && err.message ? err.message : 'Не удалось сохранить избранное');
    } finally {
      state.favBusy = false;
    }
  }
  async function boot() {
    showGate('checking');
    if (!tg || !initData) { showGate('no-telegram'); return; }
    try {
      var res = await apiFetch('/api/miniapp/session', {
        headers: { 'X-Telegram-Init-Data': initData },
        cache: 'no-store'
      });
      if (!res.ok) {
        var errBody = null;
        try { errBody = await res.json(); } catch (e) {}
        if (res.status === 503) { showGate('denied', 'not_configured'); return; }
        showGate('denied', errBody && errBody.reason ? errBody.reason : 'unauthorized');
        return;
      }
      var session = await res.json();
      if (!session || !session.ok || !session.user) { showGate('denied', 'invalid'); return; }
      state.session = session;
      state.authorized = true;
      document.getElementById('gate').hidden = true;
      document.getElementById('app').hidden = false;
      document.getElementById('accessNote').textContent = 'Доступ подтверждён Telegram';
      renderSummary();
      await load(false);
    } catch (e) {
      showGate('network');
    }
  }

  document.addEventListener('click', function (e) {
    var target = e.target && e.target.closest ? e.target.closest('[data-view],[data-key],[data-list],[data-period],[data-flip],[data-art],[data-sig],[data-act],[data-close]') : null;
    if (!target) return;
    if (target.hasAttribute('data-close')) { closeSheet(); return; }
    if (target.hasAttribute('data-act')) {
      var act = target.getAttribute('data-act');
      if (act === 'reset-check') { draft=null;render();return; }
      if (act === 'refresh') { load(true); return; }
      if (act === 'gate-retry') { boot(); return; }
      if (act === 'more-market') { state.limit += 120; render(); return; }
      if (act === 'more-page') { state.pageLimit += 120; updatePageBody(); return; }
      if (act === 'fav') { toggleFavorite(target.getAttribute('data-id')); return; }
    }
    if (target.hasAttribute('data-view')) { setView(target.getAttribute('data-view')); return; }
    if (target.hasAttribute('data-list')) {
      state.list = target.getAttribute('data-list');
      state.limit = 120;
      var listWrap = document.getElementById('mList');
      if (listWrap) { listWrap.innerHTML = marketListHtml(marketRows()); }
      var listButtons = document.querySelectorAll('[data-list]');
      for (var i = 0; i < listButtons.length; i++) listButtons[i].classList.toggle('active', listButtons[i].getAttribute('data-list') === state.list);
      return;
    }
    if (target.hasAttribute('data-period')) {
      state.period=target.getAttribute('data-period');
      state.pageLimit=120;
      updatePageBody();return;
    }
    if (target.hasAttribute('data-flip')) {
      state.flip = target.getAttribute('data-flip');
      state.period='any';
      state.flipSort = defaultFlipSort(state.flip);
      state.pageLimit = 120;
      render();
      return;
    }
    if (target.hasAttribute('data-art')) { state.art = target.getAttribute('data-art'); state.pageLimit = 120; render(); return; }
    if (target.hasAttribute('data-sig')) { state.sig = target.getAttribute('data-sig'); state.pageLimit = 120; render(); return; }
    if (target.hasAttribute('data-key')) { selectItem(target.getAttribute('data-key')); return; }
  });
  document.addEventListener('input', function (e) {
    var t = e.target;
    if (!t) return;
    if (t.id === 'mQuery') {
      state.query = t.value || '';
      state.limit = 120;
      var list = document.getElementById('mList');
      if (list) list.innerHTML = marketListHtml(marketRows());
    } else if (t.id === 'pageQuery') {
      state.query = t.value || '';
      state.pageLimit = 120;
      updatePageBody();
    }
  });
  document.addEventListener('change', function (e) {
    var t = e.target;
    if (!t) return;
    if (t.id === 'mSort') {
      state.sort = t.value;
      var list = document.getElementById('mList');
      if (list) list.innerHTML = marketListHtml(marketRows());
    } else if (t.id === 'flipSort') {
      state.flipSort = t.value;
      updatePageBody();
    } else if (t.id === 'artSort') {
      state.artSort = t.value;
      updatePageBody();
    } else if (t.id === 'sigSort') {
      state.sigSort = t.value;
      updatePageBody();
    }
  });
  document.addEventListener('keydown', function (e) {
    if (e.key === 'Escape') closeSheet();
  });
  document.addEventListener('visibilitychange', function () {
    if (!document.hidden && state.authorized) load(false);
  });

  var navIcons = { market: 'graph', flip: 'exchange', artifacts: 'gem', signals: 'pulse' };
  var navLabels = { market: 'Аукцион', flip: 'Перепродажа', artifacts: 'Артефакты', signals: 'Сигналы' };
  var navEls = document.querySelectorAll('#nav button');
  for (var bi = 0; bi < navEls.length; bi++) {
    var bv = navEls[bi].getAttribute('data-view');
    navEls[bi].innerHTML = icon(navIcons[bv] || 'box') + '<span>' + (navLabels[bv] || '') + '</span>' + (bv === 'flip' ? ' <span class="navBadge" id="navProfit"></span>' : '');
  }
  document.getElementById('refreshBtn').innerHTML = icon('refresh');
  if (tg && tg.BackButton && typeof tg.BackButton.onClick === 'function') {
    try {
      tg.BackButton.onClick(function () {
        var sheet = document.getElementById('sheet');
        if (sheet && !sheet.hidden) closeSheet();
      });
    } catch (e) {}
  }
  setInterval(function () {
    if (state.authorized && !document.hidden) load(false);
  }, 15000);
  setInterval(function(){
    if(!state.authorized||document.hidden)return;
    if(pruneExpired())render();
    else updateAge();
  }, 1000);
  document.addEventListener('visibilitychange',function(){
    if(!document.hidden&&state.authorized){
      if(pruneExpired())render();
      load(false);
    }
  });
  boot();
})();
</script>
</body>
</html>`;
