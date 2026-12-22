//go:build desktoptest && desktop && cgo

package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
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
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()
	result := make(chan string, 1)
	script, e := files.ReadFile("web/app.js")
	if e != nil {
		t.Fatal(e)
	}
	srv := httptest.NewUnstartedServer(nil)
	handler := a.handler(srv.Listener.Addr().String(), false, cancel)
	srv.Config.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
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
   for(let i=0;i<120;i++){if(f())return;await new Promise(r=>setTimeout(r,40))}
   throw Error(why);
 };
 const view=async name=>{await new Promise(r=>setTimeout(r,200));await fetch('/test-view?name='+name)};
 let result='ok';
 try{
  await wait(()=>D&&find('#dayNight .periodGrid')&&find('#chart svg'),'item detail');
  check(find('#statusLink').textContent.includes('1/1'),'cloud status');
  check(!find('#dayNight').hidden&&find('#dayNight').innerText.includes('22:00'),'day and night panel');
  find('[data-book="sales"]').click();
  check(find('#bookdata .timeTag.sun')&&find('#bookdata .timeTag.moon'),'sale times');
  await view('item');
  find('[data-act="hours"]').click();
  check(document.querySelectorAll('#hourBars button').length===24,'hourly chart');
  find('[data-hour-mode="Median"]').click();
  find('[data-hour="22"]').click();
  check(find('#hourReadout').innerText.includes('22:00'),'hourly readout');
  await view('hours');
  find('[data-act="comparePeriods"]').click();
  await wait(()=>viewIsPeriod(),'comparison table');
  find('#buyPeriod').value='day';
  find('#buyPeriod').dispatchEvent(new Event('change',{bubbles:true}));
  check(find('#page tbody tr')&&find('#page').innerText.includes('День → ночь'),'day filter');
  await view('comparison');
  find('[data-filter="all"]').click();
  check(find('#periodFilters').hidden,'return to immediate resale');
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
  function viewIsPeriod(){return pageFilter==='period'&&find('#page tbody tr')&&!find('#periodFilters').hidden}
 }catch(e){result=e.message+' at '+e.line}
 await fetch('/test-result?status='+encodeURIComponent(result));
})();
`
