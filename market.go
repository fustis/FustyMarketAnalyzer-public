package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"
)

type Source struct {
	auth *Session
	rate *Limiter
	base string
	// Publish a current, explicitly partial snapshot before doing deep scans.
	compact bool
}
type MarketError struct {
	Code  int
	Title string
}

func (e *MarketError) Error() string { return e.Title }

type rawPrice struct {
	Amount, Price int64
	Time          time.Time
	Additional    map[string]any
}
type rawLot struct {
	ItemID              string
	Amount, BuyoutPrice int64
	StartTime, EndTime  time.Time
	Additional          map[string]any
}
type Listing struct {
	Total  *int64
	Prices []rawPrice
	Lots   []rawLot
}
type Page struct {
	total, asOf, count int64
	sales              []Sale
	lots               []Lot
	invalid, unknown   int
}

func transportError(err error) string {
	var dns *net.DNSError
	switch {
	case errors.As(err, &dns):
		return "Не удалось найти сервер EXBO. Проверим связь повторно."
	case errors.Is(err, context.DeadlineExceeded):
		return "Сервер EXBO не успел передать ответ. Повторим запрос."
	case errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF):
		return "EXBO передал незавершённый ответ. Повторим запрос."
	default:
		return "Прервалась связь с EXBO. Проверим соединение повторно."
	}
}
func (s *Source) fetch(ctx context.Context, region string, item Item, kind string, offset int) (Page, error) {
	// Retry a single dropped connection through the same shared limiter.
	// An invalid payload, rejected credential or quota response isn't a drop.
	p, err := s.fetchOnce(ctx, region, item, kind, offset)
	var failure *MarketError
	if !errors.As(err, &failure) || failure.Code != 0 || ctx.Err() != nil {
		return p, err
	}
	state := s.rate.state()
	if state.ConnectivityIssue || state.PausedUntil > time.Now().Unix() {
		return p, err
	}
	p, err = s.fetchOnce(ctx, region, item, kind, offset)
	if err == nil {
		s.rate.recovered()
	}
	return p, err
}

func (s *Source) fetchOnce(ctx context.Context, region string, item Item, kind string, offset int) (Page, error) {
	var p Page
	best := kind == "best"
	if best {
		kind = "lots"
	}
	if !safeID.MatchString(item.ID) || (kind != "history" && kind != "lots") {
		return p, errors.New("неверный запрос к аукциону")
	}
	qs := url.Values{"limit": {"200"}, "offset": {strconv.Itoa(offset)}, "additional": {"true"}}
	if kind == "lots" {
		qs.Set("sort", "time_created")
		qs.Set("order", "desc")
		if best {
			qs.Set("sort", "buyout_price")
			qs.Set("order", "asc")
		}
	}
	addr := s.base + "/" + region + "/auction/" + item.ID + "/" + kind + "?" + qs.Encode()
	token, err := s.auth.access(ctx)
	if err != nil {
		return p, err
	}
	if err = s.rate.wait(ctx); err != nil {
		return p, err
	}
	req, err := http.NewRequestWithContext(ctx, "GET", addr, nil)
	if err != nil {
		s.rate.abandoned()
		return p, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("User-Agent", ua)
	req.Header.Set("Accept", "application/json")
	res, err := s.auth.http.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			s.rate.abandoned()
			return p, ctx.Err()
		}
		s.rate.observe(http.Header{}, 0, time.Now())
		return p, &MarketError{0, transportError(err)}
	}
	defer res.Body.Close()
	now := time.Now()
	if res.StatusCode != 200 {
		s.rate.observe(res.Header, res.StatusCode, now)
		title := fmt.Sprintf("Аукцион EXBO вернул HTTP %d", res.StatusCode)
		switch res.StatusCode {
		case 400:
			var msg struct{ Title string }
			_ = json.NewDecoder(io.LimitReader(res.Body, 4096)).Decode(&msg)
			if strings.Contains(strings.ToLower(msg.Title), "item") || strings.Contains(strings.ToLower(msg.Title), "trad") {
				title = "Этот предмет недоступен на аукционе"
			}
		case 401:
			s.auth.clearToken(token)
			title = "EXBO отклонил токен приложения."
		case 403:
			title = "Сервер отклонил доступ (403). Сбор приостановлен."
		case 429:
			title = "Пауза по лимиту EXBO"
		}
		return p, &MarketError{res.StatusCode, title}
	}
	body, readErr := io.ReadAll(io.LimitReader(res.Body, 5<<20))
	if ctx.Err() != nil {
		s.rate.abandoned()
		return p, ctx.Err()
	}
	if readErr != nil {
		s.rate.observe(res.Header, 0, time.Now())
		return p, &MarketError{0, transportError(readErr)}
	}
	var b Listing
	if err = json.Unmarshal(body, &b); err != nil || b.Total == nil || *b.Total < 0 || (kind == "history" && b.Prices == nil) || (kind == "lots" && b.Lots == nil) {
		s.rate.observe(res.Header, 502, time.Now())
		return p, &MarketError{502, "EXBO вернул неполный или неизвестный ответ"}
	}
	s.rate.observe(res.Header, res.StatusCode, time.Now())
	p.total = *b.Total
	age, _ := strconv.ParseInt(res.Header.Get("Age"), 10, 64)
	p.asOf = now.Unix() - max(int64(0), min(age, 3600*24*30))
	if kind == "history" {
		p.count = int64(len(b.Prices))
		for _, x := range b.Prices {
			if x.Amount <= 0 || x.Price <= 0 || x.Time.IsZero() || x.Time.Unix() > now.Unix()+60 {
				p.invalid++
				continue
			}
			v := variant(item, x.Additional)
			if v == "?" {
				p.unknown++
			}
			p.sales = append(p.sales, Sale{x.Time.Unix(), x.Amount, x.Price, v})
		}
		sort.SliceStable(p.sales, func(i, j int) bool { return p.sales[i].Time > p.sales[j].Time })
	} else {
		p.count = int64(len(b.Lots))
		for _, x := range b.Lots {
			if x.ItemID != item.ID || x.Amount <= 0 || x.StartTime.IsZero() || x.EndTime.IsZero() {
				p.invalid++
				continue
			}
			if x.BuyoutPrice <= 0 || x.EndTime.Unix() <= now.Unix() {
				continue
			}
			v := variant(item, x.Additional)
			if v == "?" {
				p.unknown++
			}
			p.lots = append(p.lots, Lot{x.StartTime.Unix(), x.EndTime.Unix(), x.Amount, x.BuyoutPrice, v})
		}
	}
	return p, nil
}

const repeatedPage = "Сервер повторил страницу. Дубли не учитываются."

func (s *Source) readHistory(ctx context.Context, region string, item Item, old Snapshot, cfg Config, deep bool) (Snapshot, []Sale, error) {
	p, err := s.fetch(ctx, region, item, "history", 0)
	if err != nil {
		return old, nil, err
	}
	now := timestamp()
	if p.asOf < old.HistoryAsOf-2 && len(old.Sales) > 0 {
		return old, nil, &MarketError{409, "Сервер вернул более старую историю"}
	}
	block := p.sales
	read := p.count
	reason := ""
	if p.invalid > 0 {
		reason = "Пропущены некорректные сделки"
	}
	if p.unknown > 0 {
		reason = "Часть сделок без качества или заточки исключена"
	}
	recentQualifies := qualified(block, cfg, now)
	// A full page of very recent trades can cover less than a few minutes.
	// Check an older page before deciding that its hourly spread is too small.
	if !recentQualifies && len(block) >= 100 && block[len(block)-1].Time > now-day && now-block[0].Time <= int64(cfg.FreshHours)*hour {
		recentQualifies = true
	}
	// Normally discovery only reads one history page. Skip old trades on quiet items.
	if recentQualifies && read < p.total && len(block) > 0 && read > 0 {
		// Regular discovery only needs a complete 24-hour window for medians,
		// liquidity and demand. The open item and favorites read deeper (7
		// days), which also gives forecasts enough closed periods to verify.
		cutoff := now - 7*day
		if len(old.Sales) == 0 && !deep {
			cutoff = now - day
		}
		if len(old.Sales) > 0 && old.HistoryAsOf > 0 {
			cutoff = max(cutoff, old.Sales[0].Time-1)
		}
		limit := 5
		if isTrackedGift(item.ID) {
			limit = 2
		}
		if s.compact {
			// A watchlist build merges the most recent page into its cache.
			// Don't let the busiest items use up the budget before any lots arrive.
			limit = 1
		}
		if old.HistoryIssue == repeatedPage && old.HistoryAsOf/3600 == p.asOf/3600 {
			limit = 1
			reason = repeatedPage
		}
		for page := 1; page < limit && read < p.total && block[len(block)-1].Time > cutoff; page++ {
			next, e := s.fetch(ctx, region, item, "history", int(read))
			if e != nil {
				var er *MarketError
				if errors.As(e, &er) && (er.Code == 429 || er.Code == 403 || er.Code == 401) {
					return old, nil, e
				}
				reason = "Не удалось проверить следующую страницу"
				break
			}
			if next.count <= 0 || len(next.sales) == 0 {
				reason = "Следующая страница пуста"
				break
			}
			diff := available(next.sales, block)
			if len(diff) == 0 || diff[len(diff)-1].Time > block[len(block)-1].Time {
				reason = repeatedPage
				break
			}
			// A moving page boundary can repeat some trades. Add only unseen rows
			// and never treat overlapping pages as proof of full coverage.
			if len(diff) < len(next.sales) || next.sales[0].Time > block[len(block)-1].Time {
				reason = "Часть страниц сделок пересеклась. Дубли исключены."
			}
			if next.invalid+next.unknown > 0 {
				reason = "Часть сделок исключена при проверке признаков"
			}
			block = append(block, diff...)
			sort.SliceStable(block, func(i, j int) bool { return block[i].Time > block[j].Time })
			read += next.count
		}
	}
	r := old
	r.ID = item.ID
	r.Checked = now
	r.HistoryAsOf = p.asOf
	r.TotalHistory = p.total
	r.HistoryPartial = read < p.total || reason != ""
	if read < p.total && reason == "" {
		reason = "Доступна часть истории. Показываем подтверждённые сделки."
	}
	r.HistoryIssue = reason
	var newSales []Sale
	var overlap bool
	r.Sales, newSales, overlap = mergeSales(block, old.Sales)
	r.HistoryFrom = 0
	if r.HistoryPartial {
		r.HistoryFrom = now
		if len(block) > 0 {
			r.HistoryFrom = block[len(block)-1].Time
		}
		if overlap && old.HistoryAsOf > 0 && old.HistoryFrom > 0 {
			r.HistoryFrom = min(r.HistoryFrom, old.HistoryFrom)
		}
	}
	r.Lots = slices.Clone(old.Lots)
	r.normalize(now)
	if old.ID == "" || len(old.Sales) == 0 || len(newSales) == 0 {
		return r, nil, nil
	}
	newest := old.Sales[0].Time
	newSales = filterNew(newSales, newest)
	return r, newSales, nil
}
func filterNew(p []Sale, newest int64) []Sale {
	out := []Sale{}
	for _, v := range p {
		if v.Time >= newest {
			out = append(out, v)
		}
	}
	return out
}
func (s *Source) readLots(ctx context.Context, region string, item Item, old Snapshot) (Snapshot, []Lot, error) {
	p, err := s.fetch(ctx, region, item, "lots", 0)
	if err != nil {
		return old, nil, err
	}
	now := timestamp()
	if p.asOf < old.LotsAsOf-2 && len(old.Lots) > 0 {
		return old, nil, &MarketError{409, "Сервер вернул более старый список лотов"}
	}
	total := p.total
	count := p.count
	offers := p.lots
	reason := ""
	if p.invalid > 0 {
		reason = "Некорректные лоты исключены"
	}
	if p.unknown > 0 {
		reason = "Исключены лоты без признаков качества или заточки"
	}
	if total > count && count > 0 && !s.compact {
		if old.LotsIssue == repeatedPage && old.LotsAsOf/3600 == p.asOf/3600 {
			reason = repeatedPage
		} else {
			maxPages := 30
			if isTrackedGift(item.ID) {
				maxPages = 3
			}
			for n := 1; n < maxPages && count < total; n++ {
				page, e := s.fetch(ctx, region, item, "lots", int(count))
				if e != nil {
					var er *MarketError
					if errors.As(e, &er) && (er.Code == 429 || er.Code == 403 || er.Code == 401) {
						return old, nil, e
					}
					reason = "Не удалось проверить следующую страницу"
					break
				}
				diff := available(page.lots, offers)
				if page.count == 0 || len(page.lots) > 0 && len(diff) == 0 {
					reason = repeatedPage
					break
				}
				if len(diff) != len(page.lots) {
					reason = "Список лотов изменился во время проверки. Дубли исключены."
				}
				count += page.count
				offers = append(offers, diff...)
				if page.unknown+page.invalid > 0 {
					reason = "Часть лотов исключена при проверке признаков"
				}
			}
		}
	}
	// If the created-time list is truncated, request the first buyout-sorted
	// page as well. Keep the partial flag even when the pages overlap.
	if total > count && ctx.Err() == nil {
		best, e := s.fetch(ctx, region, item, "best", 0)
		if e != nil {
			var apiErr *MarketError
			if errors.As(e, &apiErr) && (apiErr.Code == 429 || apiErr.Code == 403 || apiErr.Code == 401) {
				return old, nil, e
			}
		} else if best.asOf >= p.asOf-60 && best.asOf <= p.asOf+120 {
			add := available(best.lots, offers)
			offers = append(offers, add...)
			count = min(total, count+int64(len(add)))
			if reason == "" {
				reason = "Показаны доступные страницы новых и дешёвых лотов."
			}
		}
	}
	r := old
	r.ID = item.ID
	now = timestamp()
	r.LotChecked = now
	r.LotsAsOf = p.asOf
	r.Lots = offers
	r.TotalLots = total
	r.ReadLots = count
	r.LotsPartial = count < total || reason != ""
	if reason == "" && r.LotsPartial {
		reason = "Доступны не все страницы лотов"
	}
	r.LotsIssue = reason
	var newLots []Lot
	if old.LotChecked != 0 {
		newLots = available(offers, old.Lots)
	}
	r.Sales = slices.Clone(old.Sales)
	r.normalize(now)
	return r, newLots, nil
}
