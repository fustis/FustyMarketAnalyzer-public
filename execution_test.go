package main

import (
	"math"
	"math/big"
	"math/rand/v2"
	"testing"
	"time"
)

func checkedRow(t *testing.T, s Snapshot, it Item, qty int64, now int64) Row {
	t.Helper()
	s.normalize(now)
	for _, r := range rowsFor(s, it, defaults(), now) {
		if r.Pack == qty {
			return r
		}
	}
	t.Fatalf("no matching pack %s x%d", it.ID, qty)
	return Row{}
}

func TestCheaperOtherPackTurnsPhantomPlusIntoLoss(t *testing.T) {
	s := fixture(anchor)
	s.Sales = history(anchor, 64, 1875, 30, 1800, "")
	s.Lots = append(book(anchor, 64, "", 100000, 120064, 124000), book(anchor, 20, "", 20000)...)
	s.Lots[len(s.Lots)-1].End = anchor + 93
	r := checkedRow(t, s, itemTest, 64, anchor)
	p, x := r.Trade, r.Exit
	if x == nil || x.RivalAmount != 20 || x.RivalTotal != 20000 || x.BookMax != 63936 || x.OwnMax != 63936 || r.QuoteUntil != anchor+93 || p == nil || p.Gross != 63936 || p.Fee != 3197 || p.Gain != -39261 || p.Best || p.Qualifies {
		t.Fatalf("wrong cross-pack economics %+v %+v", x, p)
	}
	if r.Sales != 30 || r.Offers != 3 || r.Median != 1875 {
		t.Fatal("different sizes leaked into demand")
	}
	for _, o := range buildItemOffersForItem(itemTest, s, defaults(), anchor) {
		if o.Price != 100000 {
			continue
		}
		v := o.Target
		if v.Rival != 1000 || v.RivalAmount != 20 || v.RivalEnd != anchor+93 || v.Support == nil || v.Support.Gross != 120000 || v.Support.Until != anchor+5400 {
			t.Fatalf("raw offer bypassed cap: %+v", v)
		}
		return
	}
	t.Fatal("missing raw lot")
}

func TestCheapestCopiesExpiryAndArtifactRolls(t *testing.T) {
	s := fixture(anchor)
	v := "Кач. 2 · +10 · Набор orig"
	it := Item{ID: s.ID, Cat: "artefact"}
	s.Sales = history(anchor, 1, 16000, 30, 1800, v)
	s.Lots = book(anchor, 1, v, 9000, 14000, 15000)
	other := book(anchor, 1, "Кач. 2 · +10 · Набор cheaper", 10800)[0]
	s.Lots = append(s.Lots, other, book(anchor, 1, "Кач. 2 · +0 · Набор cheap", 1)[0], book(anchor, 1, "Кач. 1 · +10 · Набор low", 2)[0])
	if r := checkedRow(t, s, it, 1, anchor); r.Trade.Gross != 10799 || !r.Exit.OtherRoll || r.Sales != 30 || r.Exit.OwnMax != 8999 {
		t.Fatalf("wrong roll %#v", r.Exit)
	}
	s.Lots = append(s.Lots, book(anchor, 1, v, 9000)[0])
	if r := checkedRow(t, s, it, 1, anchor); r.Trade.Gross != 8999 || r.Trade.Gain >= 0 || r.Exit.OtherRoll {
		t.Fatal("tie or roll identity")
	}
}

func TestUndercutHasNoOverflowOrUnitRounding(t *testing.T) {
	// Even a single ruble at the pack level can reverse a profit.
	rng := rand.New(rand.NewPCG(8, 93))
	for i := range 4000 {
		q := rng.Int64N(1e8) + 1
		l := Lot{Price: rng.Int64N(1e14) + 1, Amount: rng.Int64N(1e7) + 1}
		step := rng.Int64N(1e6) + 1
		if i%10 == 0 {
			l.Price = math.MaxInt64
			q = math.MaxInt64
		}
		if i%13 == 0 {
			l.Amount = math.MaxInt64
		}
		var a, b big.Int
		a.Mul(big.NewInt(l.Price), big.NewInt(q))
		a.Quo(&a, big.NewInt(l.Amount))
		a.Sub(&a, b.Mul(big.NewInt(step), big.NewInt(q)))
		expected := int64(0)
		if a.Sign() > 0 {
			expected = maxSafePrice
			if a.IsInt64() {
				expected = min(a.Int64(), int64(maxSafePrice))
			}
		}
		if got := undercut(l, q, step); got != expected {
			t.Fatalf("price=%d pack=%d step=%d qty=%d got %d want %d", l.Price, l.Amount, step, q, got, expected)
		}
	}
}

func TestDemandNeedsDifferentTimesAndStressBuffer(t *testing.T) {
	s := fixture(anchor)
	for k, x := range s.Sales {
		if x.Amount == 50 && x.Time > anchor-2*hour {
			s.Sales[k].Time = anchor
		}
	}
	r := checkedRow(t, s, itemTest, 50, anchor)
	if !r.Trade.Qualifies || r.Trade.Best || r.Trade.RecentAtTarget != 4 || r.Trade.RecentMoments != 1 || supports(s, anchor)[bucket("", 50)] != nil {
		t.Fatalf("single timestamp counted as recurrent demand %+v", r.Trade)
	}
	s = fixture(anchor)
	for k, x := range s.Sales {
		if x.Amount == 50 && x.Time <= anchor-6*hour && x.Time >= anchor-11*hour {
			s.Sales[k].Price = 7500
		}
	}
	r = checkedRow(t, s, itemTest, 50, anchor)
	if r.Trade.StressGain >= 0 || r.Trade.Gain <= 0 || r.Trade.Best || r.Trade.Qualifies || r.Trade.BuyLimit != 7124 {
		t.Fatalf("quarter-price loss incorrectly endorsed %+v", r.Trade)
	}
}

func TestTimingUsesFutureSessionAndTodayCeiling(t *testing.T) {
	// 21:00 Moscow. Three nights followed by three profitable days.
	now := time.Date(2026, time.December, 22, 18, 0, 0, 0, time.UTC).Unix()
	s := fixture(now)
	s.Sales = nil
	for i := range 3 {
		at := now - int64(i)*day
		s.Sales = append(s.Sales, history(at, 10, 180, 18, 1800, "")...)
		s.Sales = append(s.Sales, history(at-15*hour, 10, 100, 6, 1800, "")...)
	}
	s.Lots = book(now, 10, "", 750, 1500, 1650)
	r := checkedRow(t, s, itemTest, 10, now)
	d := r.DayNight
	if !d.TimingOK || d.NetWins != 3 || d.ForwardPairs != 3 || d.BuyPeriod != "night" || !d.Capped || d.PlanBuy > 1000 || d.PlanBuy <= 0 || d.Gross != 1490 || d.PlanGain != d.Gross-d.Fee-d.PlanBuy || !d.MeetsGoal || !r.Trade.Best {
		t.Fatalf("bad plan %+v exit %+v trade %+v", d, r.Exit, r.Trade)
	}
	z := buildLatest(State{Rows: []Row{r}, Config: defaults()}, now).Items[0]
	if z.DayNight.PlanBuy != d.PlanBuy || !z.DayNight.TimingOK || z.DayNight.PlanGain != d.PlanGain || z.DayNight.NetWins != 3 || z.Trade.RecentMoments < 2 {
		t.Fatal("lost cloud timing")
	}
	s.Lots = append(s.Lots, book(now, 1, "", 90)...)
	capped := checkedRow(t, s, itemTest, 10, now)
	if capped.DayNight.TimingOK || capped.DayNight.Gross > 890 || capped.DayNight.MeetsGoal || capped.DayNight.PlanBuy != 0 {
		t.Fatal("historical profits made executable despite lower ask")
	}
	s.Lots = book(now, 10, "", 750, 1500, 1650)
	s.LotsPartial = true
	if p := checkedRow(t, s, itemTest, 10, now); p.DayNight.TimingOK || p.DayNight.MeetsGoal || p.Trade.Best {
		t.Fatal("partial page endorsed")
	}
}

func TestSupportExpiresWhenSecondSaleLeavesWindow(t *testing.T) {
	p := history(anchor, 1, 100, 5, 2200, "")
	p[1].Time = anchor - 2*hour + 2
	p[2].Time, p[3].Time, p[4].Time = anchor-3*hour, anchor-4*hour, anchor-5*hour
	s := Snapshot{Sales: p}
	a := supports(s, anchor)[bucket("", 1)]
	if a == nil || a.Until != anchor+2 || nextOfferChange(s, anchor) != anchor+2 || supports(s, anchor+2)[bucket("", 1)] != nil {
		t.Fatal("stale 2h proof")
	}
}

func TestForecastTrendContradictedByFreshPrices(t *testing.T) {
	v := sample{latest: 100, reference: 120, latestShift: -2, weightedShift: -1, short: true}
	if reboundPrice(v, .8) != 0 {
		t.Fatal("predicted recovery despite both recent medians falling")
	}
	v.latestShift, v.weightedShift = 0, 0
	if reboundPrice(v, .12) != 0 {
		t.Fatal("sub-1% move shown")
	}
	v.latestShift, v.weightedShift = 20, 20
	if result := reboundPrice(v, .8); result < 10 || result > 20 {
		t.Fatalf("out-of-band projection %v", result)
	}
}

func TestWaitPriceRequiresRealOrderedFillsAndAllCurrentRivals(t *testing.T) {
	now := time.Date(2026, time.December, 22, 18, 0, 0, 0, time.UTC).Unix()
	s := fixture(now)
	s.Sales = nil
	for i := range 3 {
		at := now - int64(i)*day
		s.Sales = append(s.Sales, history(at, 10, 180, 18, 1800, "")...)
		s.Sales = append(s.Sales, history(at-15*hour, 10, 100, 7, 1800, "")...)
		s.Sales[len(s.Sales)-1].Price = 800
	}
	s.Lots = book(now, 10, "", 1500, 1720, 1900)
	r := checkedRow(t, s, itemTest, 10, now)
	w := r.DayNight.Watch
	if w == nil || r.Trade.Best || !r.DayNight.TimingOK || w.Matches != 3 || w.Sell != 1490 || w.Buy != 863 || w.Gain != 552 || w.StressGain != 87 {
		t.Fatalf("unrealistic watch plan %+v day %+v", w, r.DayNight)
	}
	x := buildLatest(State{Rows: []Row{r}, Config: defaults()}, now).Items[0]
	if x.DayNight.Watch == nil || *x.DayNight.Watch != *w {
		t.Fatal("missing wait price")
	}
	// Remove matching entries in two nights; unrelated lows are no evidence.
	for i, sale := range s.Sales {
		if sale.Price == 800 && sale.Time <= now-day {
			s.Sales[i].Price = 1000
		}
	}
	s.Sales = append(s.Sales, history(now-15*hour, 10, 50, 5, day, "other")...)
	if r := checkedRow(t, s, itemTest, 10, now); r.DayNight.Watch != nil {
		t.Fatal("missing second actual entry")
	}
}
func TestLadderRequiresExactRollSalesAndActiveCompetition(t *testing.T) {
	v := "Кач. 2 · +0 · Набор a"
	up := "Кач. 2 · +10 · Набор a"
	other := "Кач. 2 · +10 · Набор b"
	it := Item{ID: "test", Cat: "artefact"}
	s := fixture(anchor)
	s.Lots = append(book(anchor, 1, v, 900, 1100), book(anchor, 1, other, 1700)...)
	s.Lots = append(s.Lots, book(anchor, 3, v, 2200)...)
	s.Sales = history(anchor, 1, 1900, 10, 500, up)
	get := func() LadderLevel {
		a := buildArtifactLadder(it, s, anchor)
		a.addQuotes(s)
		for _, l := range a.Levels {
			if l.Upgrade == 10 {
				return l
			}
		}
		t.Fatal("missing upgrade")
		return LadderLevel{}
	}
	if l := get(); l.BaseLot == nil || l.BaseLot.Price != 900 || l.TargetQuote == nil || l.TargetQuote.Support == nil || l.TargetQuote.RivalTotal != 1700 {
		t.Fatalf("bad ladder %+v", l)
	}
	s.LotsPartial = true
	if get().TargetQuote != nil {
		t.Fatal("partial order book")
	}
	s.LotsPartial = false
	s.Sales = history(anchor, 1, 1900, 10, 500, other)
	if get().TargetQuote != nil {
		t.Fatal("unknown target properties")
	}
}

func TestOnlyLiveOpportunitiesGetEarlierChecks(t *testing.T) {
	s := fixture(anchor)
	m := metaFor(s, itemTest, defaults(), anchor)
	s.Next = anchor + 600
	prioritizeDeals(&s, m, Snapshot{}, anchor)
	if s.Next != anchor+120 || m.due != s.Next || s.LotDue != s.Next || m.rows[0].Next != s.Next {
		t.Fatal("missed early check")
	}
	s.Next = anchor + 600
	prioritizeDeals(&s, m, s, anchor)
	if s.Next != anchor+600 {
		t.Fatal("polled cached page too aggressively")
	}
	s.Next = anchor + 30
	prioritizeDeals(&s, m, Snapshot{}, anchor)
	if s.Next != anchor+30 {
		t.Fatal("delayed focused item")
	}
	s.Next = anchor + 900
	s.Failure = "paused"
	prioritizeDeals(&s, m, Snapshot{}, anchor)
	if s.Next != anchor+900 {
		t.Fatal("ignored backoff")
	}
	r := checkedRow(t, fixture(anchor), itemTest, 50, anchor)
	r.Trade.ConfirmedUntil = anchor + 2
	r.DayNight.TimingOK = true
	r.DayNight.Watch = &WatchPrice{Sell: 100}
	r.Scenario = &ResaleScenario{MeetsGoal: true}
	if !timedRow(r, anchor+1).Trade.Best {
		t.Fatal("removed still-live demand")
	}
	next := timedRow(r, anchor+2)
	if next.Trade.Best || next.Scenario.MeetsGoal || next.DayNight.Watch != nil || next.DayNight.TimingOK {
		t.Fatal("cached advice outlived supporting trades")
	}
	if !r.Trade.Best || !r.Scenario.MeetsGoal || !r.DayNight.TimingOK || r.DayNight.Watch == nil {
		t.Fatal("mutated cached data")
	}
}

func TestExactFeeAndROIBoundAtLargeTotals(t *testing.T) {
	rng := rand.New(rand.NewPCG(1234, 17))
	cfg := defaults()
	for i := range 5000 {
		net := rng.Int64N(maxSafePrice-1) + 1
		bp := rng.Int64N(5001)
		if i%3 == 0 {
			net = net / 10000 * 10000
		}
		cfg.Fee = float64(bp) / 100
		cfg.Extra = 17
		tax := new(big.Int).Mul(big.NewInt(net), big.NewInt(bp))
		tax.Add(tax, big.NewInt(9999))
		tax.Quo(tax, big.NewInt(10000))
		if g := feeOn(net, cfg.Fee, cfg.Extra); g != tax.Int64()+17 {
			t.Fatal("fee", g, tax)
		}
		bp = rng.Int64N(1000001)
		cfg.MinROI = float64(bp) / 100
		bound := new(big.Int).Mul(big.NewInt(net), big.NewInt(10000))
		bound.Quo(bound, big.NewInt(10000+bp))
		if got := buyLimit(net, cfg); got != max(int64(0), min(net-1, bound.Int64())) {
			t.Fatal("rate", got, bound)
		}
	}
}
