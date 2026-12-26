package main

import "fmt"

// EXBO does not supply an immutable lot ID. A page position is not part
// of a lot's identity. Count only indistinguishable copies of that lot.
type lotSequence map[Lot]int

func (seq lotSequence) key(id string, l Lot) string {
	n := seq[l]
	seq[l]++
	return fmt.Sprintf("%s|%s|%d|%d|%d|%d|%d", id, l.Variant, l.Start, l.End, l.Amount, l.Price, n)
}

// Do not mistake a recent HTTP response for fresh prices if the source
// served an old page. Old snapshots may lack the source time.
func offerFreshness(s Snapshot, now int64) (int64, bool) {
	checked := s.LotChecked
	if checked == 0 {
		checked = s.Checked
	}
	for _, at := range []int64{s.LotsAsOf, s.HistoryAsOf, s.Checked} {
		if at > 0 && (checked == 0 || at < checked) {
			checked = at
		}
	}
	return checked, s.Failure != "" || s.LotChecked == 0 || checked <= 0 ||
		checked > now+120 || now-checked > staleFeedAfter
}

// Keep the two lowest asks including ties. When valuing a purchase,
// exclude only the copy being bought, never the entire cheapest level.
type competingAsks struct{ first, second float64 }

func (a *competingAsks) add(unit float64) {
	if a.first == 0 || unit < a.first {
		a.second, a.first = a.first, unit
	} else if a.second == 0 || unit < a.second {
		a.second = unit
	}
}

func (a competingAsks) other(unit float64) float64 {
	if a.first == unit {
		return a.second
	}
	return a.first
}
