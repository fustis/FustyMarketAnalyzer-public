//go:build desktoptest && desktop && cgo

package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// Exercise the actual embedded WebKit client in an isolated graphical session.
// Only the test server adds the assertions below. It serves synthetic data.
func TestWindowMarketFlows(t *testing.T) {
	if os.Getenv("WAYLAND_DISPLAY") == "" && os.Getenv("DISPLAY") == "" {
		t.Skip("requires a test display")
	}
	a := testApp(t)
	s := fixture(timestamp() - 20)
	s.ID = "401j"
	for i := range s.Lots {
		if s.Lots[i].Price == 8000 {
			s.Lots[i].Price = 6500
		}
	}
	for i, x := range s.Sales {
		if !daytime(marketHour(x.Time)) {
			s.Sales[i].Price = x.Price * 13 / 10
		}
	}
	raw := gzipFixture(t, SyncBundle{Version: 1, Region: "RU", ExportedAt: timestamp(), Snapshots: []Snapshot{s}})
	desktopCloud(t, a, "hybrid", func(w http.ResponseWriter, r *http.Request) { w.Write(raw) })
	a.startCloud()
	waitForSync(t, a, 1)
	a.mu.Lock()
	a.cloud.LastAttempt -= 10
	a.mu.Unlock()
	ctx, cancel := context.WithTimeout(t.Context(), 35*time.Second)
	defer cancel()
	result := make(chan string, 1)
	script, e := files.ReadFile("web/app.js")
	if e != nil {
		t.Fatal(e)
	}
	srv := httptest.NewUnstartedServer(nil)
	handler := a.handler(srv.Listener.Addr().String(), false, cancel)
	var itemCalls, artifactCalls atomic.Int32
	srv.Config.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if (r.URL.Path == "/api/item-offers" && itemCalls.Add(1) == 1) || (r.URL.Path == "/api/artifact-offers" && artifactCalls.Add(1) == 2) {
			problem(w, 503, "Временный сбой")
			return
		}
		switch r.URL.Path {
		case "/app.js":
			w.Header().Set("Content-Type", "application/javascript")
			w.Write(script)
			w.Write([]byte(marketFlowAssertions))
		case "/test-result":
			result <- r.URL.Query().Get("status")
			cancel()
		case "/test-view":
			if os.Getenv("FMA_TEST_VIEW") == "1" {
				t.Log("view", r.URL.Query().Get("name"))
			}
		default:
			if strings.HasPrefix(r.URL.Path, "/icon/") {
				http.NotFound(w, r)
				return
			}
			handler.ServeHTTP(w, r)
		}
	})
	srv.Start()
	defer srv.Close()
	if e := runWindow(ctx, homeDir(), srv.URL, false); e != nil {
		t.Fatal(e)
	}
	select {
	case msg := <-result:
		if msg != "ok" {
			t.Fatalf("market UI: %s", msg)
		}
	default:
		t.Fatal("market UI did not finish")
	}
}

const marketFlowAssertions = `
;(async function testMarket(){
 const find=(s)=>document.querySelector(s);
 const check=(v,why)=>{if(!v)throw Error(why)};
 const wait=async(f,why)=>{
   for(let i=0;i<190;i++){if(f())return;await new Promise(r=>setTimeout(r,40))}
   throw Error(why);
 };
 const capture=async name=>{await new Promise(r=>setTimeout(r,200));await fetch('/test-view?name='+name)};
 let result='ok';
 try{
  await wait(()=>D&&find('#dayNight .periodGrid')&&find('#chart svg'),'item detail');
  check(find('#statusLink').textContent.includes('1/1'),'cloud status');
  check(!find('#dayNight').hidden&&find('#dayNight').innerText.includes('22:00'),'day and night panel');
  find('[data-book="sales"]').click();
  check(find('#bookdata .timeTag.sun')&&find('#bookdata .timeTag.moon'),'sale times');
  await capture('item');
  find('[data-act="hours"]').click();
  check(document.querySelectorAll('#hourBars button').length===24,'hourly chart');
  find('[data-hour-mode="Median"]').click();
  find('[data-hour="22"]').click();
  check(find('#hourReadout').innerText.includes('22:00'),'hourly readout');
  await capture('hours');
  find('[data-act="comparePeriods"]').click();
  await wait(()=>viewIsPeriod(),'comparison table');
  check(find('#tableSort').value==='gain'&&find('#tableSort [value="spread"]')&&find('#subtitle').innerText.includes('08:00'),'period sort and hours');
  find('#buyPeriod').value='day';
  find('#buyPeriod').dispatchEvent(new Event('change',{bubbles:true}));
  check(find('#page tbody tr')&&find('#page').innerText.includes('День → ночь'),'day filter');
  await capture('comparison');
  find('[data-filter="all"]').click();
  check(find('#periodFilters').hidden&&!find('#tableSort [value="spread"]'),'return to immediate resale');
  find('[data-filter="period"]').click();
  check(viewIsPeriod()&&find('#buyPeriod').value==='any','period from tab');
  find('[data-filter="best"]').click();
  check(pageFilter==='best'&&find('#page tbody tr')&&find('#page').innerText.includes('Если дешевле'),'ranked trades');
  const demo={amount:10,price:800,unit:80,end:S.Now+300};
  const price={median:120,rival:110,rival_total:2200,rival_amount:20,rival_end:S.Now+300,support:{gross:1200,stress:1080,until:S.Now+100},sales_24:15,basis:'24ч'};
  const net=offerEconomics(demo,price,5,7);
  check(net.eligible&&net.gross===1090&&net.feeAmount===62&&net.net===228,'unit step and fixed pack expenses');
  check(!offerEconomics({...demo,partial:true},price,5,7).eligible,'partial book');
  check(!offerEconomics(demo,{...price,price_sales:1,capped:true},5,7).eligible,'one actual sale');
  check(!offerEconomics(demo,{...price,kind:'upgrade'},5,7).eligible,'unknown upgrade cost');
  const up=offerEconomics(demo,{...price,kind:'upgrade'},5,7,200);
  check(up.net===28&&Math.abs(up.roi-2.8)<.001,'upgrade part of investment');
  check(!offerEconomics(demo,{...price,support:null},5,7).eligible,'demand missing');
  check(!offerEconomics(demo,{...price,rival_end:S.Now+60},5,7).eligible,'rival expiring');
  check(!offerEconomics(demo,{...price,rival:0,rival_total:0},5,7),'no comparison');
  check(!offerEconomics(demo,{...price,support:{gross:1200,stress:800,until:S.Now+100}},5,7).eligible,'stress loss');
  check(bookLimit(20000,20,64,1)===63936,'whole pack conversion');
  check(find('#page .timingText')&&find('#page [data-review]')&&find('#dealScope'),'quick verification');
  check(find('#subtitle').innerText.includes('Лоты проверены в'),'time of actual offer update');
  const baseline=S.Rows.find(bestOffer);
  const target={buy:1234,sell:2410,gain:1055,stress_gain:894,matches:2};
  const plan={...baseline,Trade:{...baseline.Trade,Best:false},DayNight:{...baseline.DayNight,Watch:target,TimingOK:true,PlanBuy:1900}};
  check(periodPlan(plan)?.buy===target.buy&&periodPlan(plan).sell===target.sell,'same entry and exit across waiting list and comparison');
  check(!periodPlan({...plan,DayNight:{...plan.DayNight,Watch:null}}),'unverified plan hidden');
  lostPrices=true;
  check(!periodPlan(plan)&&!bestOffer(baseline),'disconnected plans hidden');
  lostPrices=false;
  const restore=S.Restoring;
  S.Restoring=12;dealProgress();
  check(find('#subtitle').innerText.includes('После сна')&&find('#subtitle').innerText.includes('12'),'resume status');
  S.Restoring=restore;dealProgress();
  check(!find('#page .newDeal'),'initial load is not new');
  await capture('best');
  find('#page [data-review]').click();
  check(modal==='deal'&&find('#deskResult [data-copy-sale]'),'manual result');
  const current=S.Rows.find(r=>r.Key===review.key),tr=current.Trade;
  check(updateReview().gross===tr.Gross&&updateReview().gain===tr.Gain&&updateReview().limit===tr.BuyLimit,'server and review mismatch');
  await capture('review');
  const change=(selector,value)=>{const el=find(selector);el.value=value;el.dispatchEvent(new Event('input',{bubbles:true}))};
  change('#deskRival',2000);change('#deskAmount',20);
  check(updateReview().gross===4950&&updateReview().gain<0&&!find('#deskResult [data-copy-sale]'),'protect against cheaper pack in game');
  await capture('loss');
  change('#deskAmount',0);
  check(!updateReview()&&!find('#deskResult [data-copy-sale]'),'bad input');
  change('#deskAmount',1);change('#deskRival',999999);
  check(updateReview().gross===tr.Gross,'never raise above market');
  change('#deskCost',tr.BuyLimit+1);
  check(updateReview().warning&&!find('#deskResult [data-copy-sale]'),'hard limit');
  find('[data-reset-deal]').click();
  check(updateReview().cost===tr.Cost,'reset');
  const sat=S.Rows.find(r=>r.Key===review.key);
  sat.Trade.Start--;
  check(!updateReview()&&!find('#deskResult [data-copy-sale]')&&find('#deskInputs').hidden,'silent lot swap');
  sat.Trade.Start++;
  check(!updateReview(),'blocked until reviewed again');
  find('#dialog [data-act="close"]').click();
  await wait(()=>!modal&&!review,'return to list');
  find('[data-filter="items"]').click();
  find('#itemView').value='lots';find('#itemView').dispatchEvent(new Event('change'));
  await wait(()=>itemOfferError&&find('#offerStatus.hasError'),'network error indicator');
  await wait(()=>!itemOfferError&&itemOfferRows?.length&&find('#itemOnly option[value="401j"]'),'poll and late options after initial error');
  find('#itemView').value='summary';find('#itemView').dispatchEvent(new Event('change'));
  const search=find('#tableQuery');
  search.value='подарок';search.dispatchEvent(new Event('input'));
  check(find('[data-item-id="j0gv7"]')&&find('[data-item-id="465r"]'),'both gifts');
  await capture('gifts');
  search.value='401j';search.dispatchEvent(new Event('input'));
  find('[data-item-id="401j"]').click();
  const pick=itemOfferRows.find(o=>o.id==='401j'&&o.amount===50&&o.price===10005);
  check(pick&&itemView==='lots','choose exact lot');
  const row=Array.from(document.querySelectorAll('tr[data-lot-key]')).find(el=>el.dataset.lotKey===pick.key);
  check(row,'lot in table');
  await capture('lots');
  check(row.isConnected,'new item rows replaced before next refresh');
  row.click();
  check(view==='market','switch to market '+find('#toast').innerText);
  await wait(()=>D?.Row.Key===pick.row_key&&!selectedOffer,'selected key '+key+' instead of '+pick.row_key);
  check(D.Offers[selectedIndex()]?.Price===pick.price,'chosen lot '+manualLot+' '+selectedIndex()+' vs '+pick.price);
  find('[data-nav="flip"]').click();
  check(pageFilter==='best','default resale page');
  find('[data-filter="offers"]').click();
  await wait(()=>offerRows&&!offerLoading,'artifact offers');
  await loadArtifactOffers(true,true);
  check(offerError&&!find('#offerStatus').hidden&&offerRows,'retain rows on failure');
  await wait(()=>!offerError&&!offerLoading,'poll after artifact failure');
  find('[data-nav="signals"]').click();
  check(find('#tableSort [value="error"]'),'signals filters');
  find('[data-nav="market"]').click();
  await wait(()=>!find('#content').hidden,'return to item');
  find('#statusButton').click();
  check(find('#modal').innerText.includes('Успешных загрузок'),'status dialog');
  find('[data-act="syncCloud"]').click();
  for(let i=0;i<80&&S.Cloud.Successes<2;i++){
   await new Promise(r=>setTimeout(r,40));
   await sync(true);
  }
  check(S.Cloud.Successes===2,'second cloud download');
  close();
  lastStateAt-=1250;
  ageDisconnectedState();
  check(!S.Rows.length&&itemOfferRows.every(o=>o.stale),'age disconnected prices');
  await sync(true);
  check(S.Rows.length>0,'recover after disconnect');
  function viewIsPeriod(){return pageFilter==='period'&&find('#page tbody tr')&&!find('#periodFilters').hidden}
 }catch(e){result=e.message+' at '+e.line}
 await fetch('/test-result?status='+encodeURIComponent(result));
})();
`
