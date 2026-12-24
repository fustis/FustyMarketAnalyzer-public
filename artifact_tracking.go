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
	Offer  ArtifactOffer
	GoneAt int64
}

func offerSaleKey(id, variant string, amount, price int64) string {
	return fmt.Sprintf("%s|%s|%d|%d", id, variant, amount, price)
}

func (a *App) artifactOfferTrackingActive() bool {
	a.artifactTrackMu.Lock()
	defer a.artifactTrackMu.Unlock()
	return len(a.artifactOfferSeen) > 0
}

// reconcileArtifactOffers remembers active lots between response rebuilds and
// reports recently disappeared ones as sold, expired or merely gone. A lot is
// marked sold only when a matching completed sale appeared after it was seen.
func (a *App) reconcileArtifactOffers(current []ArtifactOffer, recentSales map[string]int64, now int64) []ArtifactOffer {
	a.artifactTrackMu.Lock()
	defer a.artifactTrackMu.Unlock()
	if a.artifactOfferSeen == nil {
		a.artifactOfferSeen = make(map[string]trackedArtifactOffer)
	}
	if a.artifactOfferGone == nil {
		a.artifactOfferGone = make(map[string]trackedArtifactGone)
	}
	active := make(map[string]bool, len(current))
	for i := range current {
		o := current[i]
		active[o.Key] = true
		delete(a.artifactOfferGone, o.Key)
		a.artifactOfferSeen[o.Key] = trackedArtifactOffer{Offer: o, LastSeen: now}
	}
	for key, tr := range a.artifactOfferSeen {
		if active[key] {
			continue
		}
		delete(a.artifactOfferSeen, key)
		o := tr.Offer
		status := "gone"
		switch {
		case o.End > 0 && o.End <= now:
			status = "expired"
		default:
			if at, ok := recentSales[offerSaleKey(o.ID, o.Variant, o.Amount, o.Price)]; ok && at >= tr.LastSeen-120 && at <= now+120 {
				status = "sold"
			}
		}
		o.Status = status
		o.GoneAt = now
		a.artifactOfferGone[key] = trackedArtifactGone{Offer: o, GoneAt: now}
	}
	gone := make([]ArtifactOffer, 0, len(a.artifactOfferGone))
	for key, g := range a.artifactOfferGone {
		if now-g.GoneAt > artifactGoneRetention {
			delete(a.artifactOfferGone, key)
			continue
		}
		gone = append(gone, g.Offer)
	}
	sort.SliceStable(gone, func(i, j int) bool {
		if gone[i].GoneAt != gone[j].GoneAt {
			return gone[i].GoneAt > gone[j].GoneAt
		}
		return gone[i].Key < gone[j].Key
	})
	return gone
}
