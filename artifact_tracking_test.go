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
	if gone := a.reconcileArtifactOffers(current, nil, now); len(gone) != 0 {
		t.Fatalf("initial reconcile gone = %d, want 0", len(gone))
	}
	recent := map[string]int64{
		offerSaleKey("k", "v-sold", 1, 100): now + 5,
		offerSaleKey("k", "v-gone", 1, 200): now - 500, // too old, not this disappearance
	}
	gone := a.reconcileArtifactOffers(nil, recent, now+10)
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
	if got := a.reconcileArtifactOffers(nil, nil, now+10+artifactGoneRetention+1); len(got) != 0 {
		t.Fatalf("expired gone entries kept: %+v", got)
	}
	back := a.reconcileArtifactOffers([]ArtifactOffer{current[0]}, nil, now+20)
	if len(back) != 0 {
		t.Fatalf("reappearing offer must drop gone mark: %+v", back)
	}
}
