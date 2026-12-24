package main

import (
	"math"
	"testing"
)

func TestMSKDayStart(t *testing.T) {
	// 21:00 UTC is midnight in Moscow (UTC+3).
	const mskMidnight = int64(1780000000) - int64(1780000000)%day + 21*hour
	if got := mskDayStart(mskMidnight); got != mskMidnight {
		t.Fatalf("mskDayStart(midnight) = %d, want %d", got, mskMidnight)
	}
	if got := mskDayStart(mskMidnight - 1); got != mskMidnight-day {
		t.Fatalf("mskDayStart(before midnight) = %d, want %d", got, mskMidnight-day)
	}
	if got := mskDayStart(mskMidnight + 1); got != mskMidnight {
		t.Fatalf("mskDayStart(after midnight) = %d, want %d", got, mskMidnight)
	}
}

func TestDailyPricesAndWeekChange(t *testing.T) {
	now := mskDayStart(1780000000) + 15*hour
	today := mskDayStart(now)
	weekAgo := today - 7*day
	sales := []Sale{
		{Time: today + hour, Amount: 1, Price: 400},
		{Time: today + 2*hour, Amount: 1, Price: 300},
		{Time: weekAgo + 3*hour, Amount: 1, Price: 100},
		{Time: weekAgo + 4*hour, Amount: 1, Price: 200},
		{Time: today - 14*day, Amount: 1, Price: 999}, // outside window
	}
	daily := dailyPrices(sales, now, 14)
	if len(daily) != 14 {
		t.Fatalf("days = %d, want 14", len(daily))
	}
	if daily[0].Day != today-13*day || daily[13].Day != today {
		t.Fatalf("calendar order: first=%d last=%d", daily[0].Day, daily[13].Day)
	}
	if daily[6].Sales != 2 || daily[6].Median != 150 || daily[6].Volume != 2 {
		t.Fatalf("week ago day = %+v", daily[6])
	}
	if daily[13].Sales != 2 || daily[13].Median != 350 {
		t.Fatalf("today = %+v", daily[13])
	}
	if daily[12].Sales != 0 || daily[12].Median != 0 {
		t.Fatalf("empty day should stay empty: %+v", daily[12])
	}

	r := Row{Key: "k|", ID: "k", Name: "Гелий", Cat: "artefact", Variant: "", Pack: 1, Median: 350}
	s := Snapshot{ID: "k", Sales: sales}
	d := detailFor(s, r, now, day)
	if len(d.Daily) != 14 || d.WeekAgoMedian != 150 || d.WeekAgoSales != 2 {
		t.Fatalf("detail week fields: %+v", d)
	}
	if math.Abs(d.WeekChangePct-(100*(350.0/150.0-1))) > 1e-6 {
		t.Fatalf("week change = %v", d.WeekChangePct)
	}
}
