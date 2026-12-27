package main

import (
	"bytes"
	"crypto/sha256"
	"database/sql"
	"fmt"
)

// Only the owning responseCache.get calls read. Keep projections per item,
// so polling one view doesn't decompress years of unchanged sales or hold
// the single SQLite connection during pricing and JSON compression.
type offerIndex[T any] struct {
	region string
	pages  map[string]offerPage[T]
}
type offerPage[T any] struct {
	sum         [32]byte
	from, until int64
	data        T
}

func (index *offerIndex[T]) read(db *Storage, region string, items map[string]Item, now int64, project func(Item, Snapshot) T) (map[string]offerPage[T], error) {
	rows, err := db.db.Query("SELECT item,body FROM snapshots WHERE region=?", region)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	next := make(map[string]offerPage[T], len(items))
	type changed struct {
		id   string
		body []byte
		sum  [32]byte
	}
	var changedPages []changed
	for rows.Next() {
		var id string
		var b sql.RawBytes
		if err := rows.Scan(&id, &b); err != nil {
			return nil, err
		}
		if _, ok := items[id]; !ok {
			continue
		}
		sum := sha256.Sum256(b)
		if page, ok := index.pages[id]; ok && index.region == region && page.sum == sum && now >= page.from && now < page.until {
			next[id] = page
		} else {
			changedPages = append(changedPages, changed{id, bytes.Clone(b), sum})
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if err := rows.Close(); err != nil {
		return nil, err
	}
	for _, page := range changedPages {
		s, e := unpack(page.body)
		if e != nil || s.ID != page.id {
			return nil, fmt.Errorf("ошибка чтения снимка предмета %s", page.id)
		}
		item := items[page.id]
		if outdated(s, item) {
			continue
		}
		next[page.id] = offerPage[T]{sum: page.sum, from: now, until: nextOfferChange(s, now), data: project(item, s)}
	}
	index.pages, index.region = next, region
	return next, nil
}

func nextOfferChange(s Snapshot, now int64) int64 {
	// Respect expirations, data freshness and moving price windows even
	// when the source has not sent a new page since the previous read.
	next := now + staleFeedAfter
	consider := func(at int64) {
		if at > now && at < next {
			next = at
		}
	}
	stamp, _ := offerFreshness(s, now)
	consider(stamp + staleFeedAfter + 1)
	for _, l := range s.Lots {
		consider(l.End)
	}
	for _, x := range s.Sales {
		if x.Time <= now-7*day {
			break
		}
		consider(x.Time)
		consider(x.Time + 2*hour)
		consider(x.Time + day)
		consider(x.Time + 7*day)
	}
	return next
}

type itemPage struct {
	offers         []ItemOffer
	pooled         *OfferTarget
	checked        int64
	stale, partial bool
	read, total    int64
}
type artifactPage struct {
	offers   []ArtifactOffer
	observed int64
	complete bool
	sales    []Sale
}

func projectArtifacts(item Item, s Snapshot, now int64) artifactPage {
	_, stale := offerFreshness(s, now)
	stamp := s.LotsAsOf
	if stamp == 0 {
		stamp = s.LotChecked
	}
	p := artifactPage{offers: buildArtifactOffersForItem(item, s, now), observed: stamp, complete: !stale && !s.LotsPartial}
	// Only recent sales can explain disappearances. Copy the slice so it
	// does not retain the entire history in the offers cache.
	for _, x := range s.Sales {
		if x.Time < now-artifactGoneRetention {
			break
		}
		if x.Time <= now && x.Amount > 0 && x.Price > 0 && x.Variant != "" && x.Variant != "?" {
			p.sales = append(p.sales, x)
		}
	}
	return p
}
