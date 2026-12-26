package main

import (
	"fmt"
	"sort"
)

const artifactGoneRetention = 30 * 60

type trackedArtifactOffer struct {
	Offer    ArtifactOffer
	LastSeen int64
}
type trackedArtifactGone struct {
	Offer                      ArtifactOffer
	GoneAt, LastSeen, AbsentAt int64
}

func offerSaleKey(id, variant string, amount, price int64) string {
	return fmt.Sprintf("%s|%s|%d|%d", id, variant, amount, price)
}

// A missing row on an incomplete page does not mean a withdrawal. The
// window is measured from the last EXBO observation, not from opening the
// tab. A matching sale can arrive on a later refresh and is used only once.
func (a *App) reconcileArtifactOffers(region string, current []ArtifactOffer, pages map[string]offerPage[artifactPage], now int64) []ArtifactOffer {
	a.artifactTrackMu.Lock()
	defer a.artifactTrackMu.Unlock()
	if a.artifactTrackRegion != region || a.artifactOfferSeen == nil {
		a.artifactTrackRegion = region
		a.artifactOfferSeen = make(map[string]trackedArtifactOffer)
		a.artifactOfferGone = make(map[string]trackedArtifactGone)
	}
	active := make(map[string]bool, len(current))
	for _, o := range current {
		active[o.Key] = true
		delete(a.artifactOfferGone, o.Key)
		if o.Stale {
			delete(a.artifactOfferSeen, o.Key)
			continue
		}
		at := pages[o.ID].data.observed
		if at <= 0 {
			at = now
		}
		a.artifactOfferSeen[o.Key] = trackedArtifactOffer{o, at}
	}
	for key, tr := range a.artifactOfferSeen {
		if active[key] {
			continue
		}
		o := tr.Offer
		page := pages[o.ID].data
		if now-tr.LastSeen > artifactGoneRetention {
			delete(a.artifactOfferSeen, key)
			continue
		}
		expired := o.End > 0 && o.End <= now
		if !expired && (!page.complete || page.observed <= tr.LastSeen) {
			continue
		}
		delete(a.artifactOfferSeen, key)
		o.Status = "gone"
		o.GoneAt = now
		absent := page.observed
		if expired {
			o.Status = "expired"
			absent = o.End
		}
		a.artifactOfferGone[key] = trackedArtifactGone{o, now, tr.LastSeen, absent}
	}
	gone := make([]ArtifactOffer, 0, len(a.artifactOfferGone))
	for k, g := range a.artifactOfferGone {
		if now-g.GoneAt > artifactGoneRetention {
			delete(a.artifactOfferGone, k)
			continue
		}
		gone = append(gone, g.Offer)
	}
	if len(gone) == 0 {
		return gone
	}
	sort.Slice(gone, func(i, j int) bool {
		if gone[i].GoneAt != gone[j].GoneAt {
			return gone[i].GoneAt > gone[j].GoneAt
		}
		return gone[i].Key < gone[j].Key
	})
	sales := make(map[string][]int64)
	for id, page := range pages {
		for _, x := range page.data.sales {
			if x.Time < now-artifactGoneRetention || x.Time > now {
				continue
			}
			k := offerSaleKey(id, x.Variant, x.Amount, x.Price)
			sales[k] = append(sales[k], x.Time)
		}
	}
	for i := len(gone) - 1; i >= 0; i-- {
		o := &gone[i]
		g := a.artifactOfferGone[o.Key]
		k := offerSaleKey(o.ID, o.Variant, o.Amount, o.Price)
		matches := sales[k]
		for j := len(matches) - 1; j >= 0; j-- {
			if matches[j] <= g.LastSeen || matches[j] > g.AbsentAt || matches[j] < o.Start {
				continue
			}
			sales[k] = append(matches[:j], matches[j+1:]...)
			o.Status = "sold"
			break
		}
	}
	return gone
}
