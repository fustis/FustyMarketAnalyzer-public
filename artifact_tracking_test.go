package main

import "testing"

func TestReconcileArtifactOffersMarksSoldGoneExpired(t *testing.T) {
	now := int64(1800000000)
	a := &App{}
	current := []ArtifactOffer{
		{Key: "sold", ID: "k", Variant: "v-sold", Amount: 1, Price: 100, End: now + 1000},
		{Key: "gone", ID: "k", Variant: "v-gone", Amount: 1, Price: 200, End: now + 1000},
		{Key: "expired", ID: "k", Variant: "v-exp", Amount: 1, Price: 300, End: now - 1},
	}
	pages := map[string]offerPage[artifactPage]{"k": {data: artifactPage{complete: true, observed: now}}}
	if gone := a.reconcileArtifactOffers("RU", current, pages, now); len(gone) != 0 {
		t.Fatalf("initial reconcile gone = %d, want 0", len(gone))
	}
	pages["k"] = offerPage[artifactPage]{data: artifactPage{complete: true, observed: now + 10, sales: []Sale{
		{Variant: "v-sold", Amount: 1, Price: 100, Time: now + 5},
		{Variant: "v-gone", Amount: 1, Price: 200, Time: now - 5},
	}}}
	gone := a.reconcileArtifactOffers("RU", nil, pages, now+10)
	if len(gone) != 3 {
		t.Fatalf("gone = %d, want 3 (%+v)", len(gone), gone)
	}
	status := map[string]string{}
	for _, o := range gone {
		status[o.Key] = o.Status
		if o.GoneAt != now+10 {
			t.Fatalf("goneAt = %d, want %d", o.GoneAt, now+10)
		}
	}
	if status["sold"] != "sold" || status["gone"] != "gone" || status["expired"] != "expired" {
		t.Fatalf("statuses = %+v", status)
	}
	if got := a.reconcileArtifactOffers("RU", nil, pages, now+10+artifactGoneRetention+1); len(got) != 0 {
		t.Fatalf("expired gone entries kept: %+v", got)
	}
	back := a.reconcileArtifactOffers("RU", []ArtifactOffer{current[0]}, pages, now+20)
	if len(back) != 0 {
		t.Fatalf("reappearing offer must drop gone mark: %+v", back)
	}
}

func TestArtifactTrackingRequiresCompleteNewPageAndDistinctSales(t *testing.T) {
	a := &App{}
	const now int64 = 1800000000
	p := artifactPage{complete: true, observed: now}
	run := func(region string, offset int64, rows []ArtifactOffer) []ArtifactOffer {
		return a.reconcileArtifactOffers(region, rows, map[string]offerPage[artifactPage]{"k": {data: p}}, now+offset)
	}
	first := ArtifactOffer{Key: "one", ID: "k", Variant: "v", Amount: 1, Price: 123, End: now + 600}
	second := first
	second.Key = "two"
	run("RU", 0, []ArtifactOffer{first, second})
	if got := run("RU", 1, nil); len(got) != 0 {
		t.Fatal("unchanged snapshot", got)
	}
	p.complete = false
	p.observed = now + 2
	if got := run("RU", 2, nil); len(got) != 0 {
		t.Fatal("partial page", got)
	}
	p.complete = true
	p.observed = now + 10
	if got := run("RU", 10, nil); len(got) != 2 || got[0].Status != "gone" {
		t.Fatal(got)
	}
	p.sales = []Sale{{Time: now + 3, Price: 123, Variant: "v", Amount: 1}}
	p.observed = now + 20
	for _, offset := range []int64{20, 21} {
		got := run("RU", offset, nil)
		if len(got) != 2 || got[0].Status == got[1].Status || got[0].Status != "sold" && got[1].Status != "sold" {
			t.Fatal("one late sale, two disappearances", got)
		}
	}
	if got := run("RU", 22, []ArtifactOffer{first, second}); len(got) != 0 {
		t.Fatal("reappeared", got)
	}
	if got := run("EU", 23, nil); len(got) != 0 {
		t.Fatal("cross-region history", got)
	}
}
