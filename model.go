package main

import (
	"crypto/sha256"
	"embed"
	"encoding/json"
	"fmt"
	"math"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"
)

//go:embed web assets/ru.json assets/global.json
var files embed.FS

type Item struct{ ID, Name, Cat, Icon, State string }
type Config struct {
	Region                            string
	Sales, Hours, FreshHours, Buyouts int
	Fee, MinROI                       float64
	Extra, Step, Budget, MinProfit    int64
	Favorites                         []string
}

func defaults() Config {
	return Config{Region: "RU", Sales: 20, Hours: 6, FreshHours: 2, Buyouts: 3, Fee: 5, MinROI: 10, Step: 1, Favorites: []string{}}
}
func (c Config) valid() bool {
	return slices.Contains([]string{"RU", "EU", "NA", "SEA", "NEA"}, c.Region) && c.Sales >= 10 && c.Sales <= 1000 && c.Hours >= 3 && c.Hours <= 24 && c.FreshHours >= 1 && c.FreshHours <= 6 && c.Buyouts >= 2 && c.Buyouts <= 100 && c.Fee >= 0 && c.Fee <= 50 && c.Extra >= 0 && c.Extra <= 1e10 && c.Step >= 1 && c.Step <= 1e9 && c.Budget >= 0 && c.Budget <= 1e13 && c.MinProfit >= 0 && c.MinProfit <= 1e13 && c.MinROI >= 0 && c.MinROI <= 10000 && len(c.Favorites) <= 200
}
func realm(region string) string {
	if region == "RU" {
		return "ru"
	}
	return "global"
}

var safeID = regexp.MustCompile(`^[a-zA-Z0-9_-]{1,60}$`)
var priority = strings.Fields("y3nmw 4q7pl 9dk7y l0og1 qjqw9 wjlrd knp93 j0w96 7l127 401j 9mmq 1rl71 z7pn 9d3gy prl2 5n51 964ow 96mj0 gyq5 y5w3 jkq7")

// Auctionable event items missing from the public catalogue snapshot.
var extraCatalog = []Item{
	{ID: "465r", Name: "Большой подарок", Cat: "misc", Icon: "/icons/misc/465r.png", State: "NONE"},
	{ID: "j0gv7", Name: "Огромный подарок", Cat: "misc", Icon: "/icons/misc/j0gv7.png", State: "NONE"},
}

var trackedGiftIDs = map[string]bool{"465r": true, "j0gv7": true}

func isTrackedGift(id string) bool { return trackedGiftIDs[id] }

var priorityCats = []string{"weapon_modules", "artefact", "weapon", "armor", "attachment", "containers", "backpacks", "device", "bullet", "supply", "medicine", "misc", "other", "grenade"}

func catalog(region string) ([]Item, map[string]Item) {
	b, err := files.ReadFile("assets/" + realm(region) + ".json")
	if err != nil {
		panic(err)
	}
	var all []Item
	if err = json.Unmarshal(b, &all); err != nil {
		panic(err)
	}
	all = append(all, extraCatalog...)
	dict := map[string]Item{}
	// Personal-on-receipt items cannot be offered on the auction.
	var pool []Item
	for _, i := range all {
		if !safeID.MatchString(i.ID) || strings.HasSuffix(i.State, "_ON_GET") {
			continue
		}
		if _, ok := dict[i.ID]; ok {
			continue
		}
		dict[i.ID] = i
		pool = append(pool, i)
	}
	score := func(i Item) int {
		if rank := slices.Index(priority, i.ID); rank >= 0 {
			return rank
		}
		// Start with the categories most likely to contain valuable liquid
		// positions (modules, artefacts, gear, attachments, ammo, supplies).
		rank := slices.Index(priorityCats, i.Cat)
		if rank < 0 {
			rank = len(priorityCats)
		}
		state := 2
		if i.State == "NON_DROP" {
			state = 0
		} else if i.State == "NONE" {
			state = 1
		}
		return 100 + rank*10 + state
	}
	sort.SliceStable(pool, func(a, b int) bool { return score(pool[a]) < score(pool[b]) })
	return pool, dict
}

type Sale struct {
	Time, Amount, Price int64
	Variant             string `json:",omitempty"`
}
type Lot struct {
	Start, End, Amount, Price int64
	Variant                   string `json:",omitempty"`
}

func (s Sale) Unit() float64 { return float64(s.Price) / float64(s.Amount) }
func (l Lot) Unit() float64  { return float64(l.Price) / float64(l.Amount) }

type Snapshot struct {
	LastLiquid                                                        int64            `json:",omitempty"`
	VariantSchema                                                     int              `json:",omitempty"`
	Changes                                                           map[string]int64 `json:",omitempty"`
	ID                                                                string
	Sales                                                             []Sale
	Lots                                                              []Lot
	Checked, LotChecked, HistoryAsOf, LotsAsOf, Changed, Next, LotDue int64
	HistoryFrom, TotalHistory, TotalLots, ReadLots                    int64
	HistoryPartial, LotsPartial                                       bool
	HistoryIssue, LotsIssue, Failure                                  string
	Retry                                                             int
}
type Event struct {
	Seq                          int64 `json:",omitempty"`
	Pack                         int64
	Time                         int64
	Key, ID, Name, Kind, Variant string
	Price, Before                float64
	Amount, At, Total            int64
}
type Trade struct {
	ConfirmedUntil int64
	RecentMoments  int
	// StressGain is the net result at the lower quartile of same-pack sales,
	// capped by the actual exit ask. It is not a guaranteed sale price.
	StressGain, StressGross                   int64
	Best                                      bool
	BuyLimit                                  int64
	Qualifies                                 bool
	SoldAtTarget, RecentAtTarget, RecentSales int
	Qty, Cost, Gross, Fee, Gain               int64
	Resell, BreakEven                         float64
	ROI                                       float64
	Start, End                                int64
}
type Trend struct {
	LatestShift, WeightedShift                   float64
	MedianError, Rebound                         float64
	Reference, Latest, ModelError, BaselineError float64
	Direction, Why                               string
	Window                                       int64
	Change, Target, Projected                    float64
	Previous, Recent                             int
	Trials, Hits                                 int
}
type Row struct {
	Exit                                                                             *ExitLimits `json:",omitempty"`
	QuoteUntil                                                                       int64
	Scenario                                                                         *ResaleScenario `json:",omitempty"`
	DayNight                                                                         DayNight
	Pack                                                                             int64
	ID, Name, Cat, Key, Variant                                                      string
	Checked, LotChecked, HistoryAsOf, LotsAsOf, Changed, Next, LotDue, Last, LastLot int64
	TotalLots, ReadLots                                                              int64
	Partial, PartialLots, ActiveBurst, Stale                                         bool
	Sales, Hours, Offers                                                             int
	Volume, Stock                                                                    int64
	Mean, Median, Min, Max, Ask, Change                                              float64
	Chart                                                                            []float64
	Trend                                                                            Trend
	Trade                                                                            *Trade
	Reason                                                                           string
	Quality                                                                          string `json:",omitempty"`
	QualityRank                                                                      int
}
type Point struct {
	Time, Volume           int64
	Mean, Median, Min, Max float64
	Count                  int
}
type Stats struct {
	Mean, Median, Min, Max float64
	Count                  int
	Volume                 int64
}
type SaleLevel struct {
	Total         int64
	Count, Recent int
}
type DailyPrice struct {
	Day                    int64
	Sales                  int
	Volume                 int64
	Mean, Median, Min, Max float64
}

type Detail struct {
	Hourly                            [24]PeriodSales
	DayLevels                         []SaleLevel
	Row                               Row
	Stats                             Stats
	Partial                           bool
	Points                            []Point
	Offers                            []Lot
	Sales                             []Sale
	Daily                             []DailyPrice
	WeekAgoMedian                     float64
	WeekAgoSales                      int
	WeekChangePct                     float64
	HistoryIssue, LotsIssue           string
	HistoryFrom, TotalHistory, Stored int64
}

func (s *Snapshot) normalize(now int64) {
	s.Sales = slices.DeleteFunc(s.Sales, func(x Sale) bool { return x.Time < now-30*day || x.Amount <= 0 || x.Price <= 0 })
	sort.Slice(s.Sales, func(i, j int) bool { return s.Sales[i].Time > s.Sales[j].Time })
	if len(s.Sales) > 60000 {
		s.Sales = s.Sales[:60000]
		s.HistoryFrom = max(s.HistoryFrom, s.Sales[len(s.Sales)-1].Time)
	}
	s.Lots = slices.DeleteFunc(s.Lots, func(l Lot) bool { return l.End <= now || l.Amount <= 0 || l.Price <= 0 })
	sort.SliceStable(s.Lots, func(i, j int) bool {
		if s.Lots[i].Unit() == s.Lots[j].Unit() {
			return s.Lots[i].Start > s.Lots[j].Start
		}
		return s.Lots[i].Unit() < s.Lots[j].Unit()
	})
}

const variantSchema = 2

func outdated(s Snapshot, item Item) bool {
	return s.VariantSchema < variantSchema && s.LotChecked > 0 && (item.Cat == "artefact" || item.Cat == "weapon_modules" || item.Cat == "weapon" || item.Cat == "armor" || item.Cat == "attachment")
}
func variant(i Item, attrs map[string]any) string {
	// Only keep economic attributes. Player names and other metadata never go to disk.
	field := func(keys ...string) string {
		for _, k := range keys {
			if v, ok := attrs[k]; ok {
				switch x := v.(type) {
				case float64:
					return fmt.Sprintf("%g", x)
				case string:
					if safeID.MatchString(x) {
						return x
					}
				}
			}
		}
		return ""
	}
	q := field("qlt", "rarity", "quality")
	p := field("ptn", "upgrade_level", "level")
	if i.Cat == "artefact" {
		if q == "" {
			return "?"
		}
		// The API omits ptn for artifacts at upgrade level +0.
		if p == "" {
			p = "0"
		}
	}
	if i.Cat == "weapon_modules" && q == "" {
		return "?"
	}
	if i.ID == "1pyq" && attrs["attributes"] == nil {
		return "?"
	}
	var parts []string
	if q != "" {
		parts = append(parts, "Кач. "+q)
	}
	if p != "" {
		parts = append(parts, "+"+p)
	}
	// Preserve equality of rolled attributes without persisting player names,
	// item creation times or other metadata. Different rolls must each be liquid.
	roll := map[string]any{}
	for _, k := range []string{"attributes", "bonus_properties", "stats_random", "upgrade_bonus", "md_k", "ndmg"} {
		if v, ok := attrs[k]; ok && v != nil {
			if a, isArray := v.([]any); isArray && len(a) == 0 {
				continue
			}
			roll[k] = v
		}
	}
	if len(roll) > 0 {
		b, err := json.Marshal(roll)
		if err != nil {
			return "?"
		}
		h := sha256.Sum256(b)
		parts = append(parts, fmt.Sprintf("Набор %x", h[:8]))
	} else if i.ID == "1pyq" {
		return "?"
	}
	return strings.Join(parts, " · ")
}

var artifactQualityRE = regexp.MustCompile(`^Кач\.\s*(\d+)`)
var artifactQualityNames = []string{"Обычный", "Необычный", "Особый", "Редкий", "Исключительный", "Легендарный", "Уникальный"}

func artifactQuality(variant string) (int, string) {
	m := artifactQualityRE.FindStringSubmatch(variant)
	if m == nil {
		return 0, ""
	}
	n, err := strconv.Atoi(m[1])
	if err != nil {
		return 0, ""
	}
	if n >= 0 && n < len(artifactQualityNames) {
		return n, artifactQualityNames[n]
	}
	return n, "Кач. " + m[1]
}

func artifactUpgrade(variant string) (int, bool) {
	for _, part := range strings.Split(variant, "·") {
		p := strings.TrimSpace(part)
		if len(p) > 1 && p[0] == '+' {
			n, err := strconv.Atoi(p[1:])
			if err == nil && n >= 0 && n <= 99 {
				return n, true
			}
		}
	}
	return 0, false
}

// Merge by multiset. The API has no public sale ID. Two identical rows in one
// page are two trades, the same page arriving twice is a single observation.
func mergeSales(newest, stored []Sale) ([]Sale, []Sale, bool) {
	n := make(map[Sale]int, len(stored))
	for _, p := range stored {
		n[p]++
	}
	out := append([]Sale(nil), stored...)
	added := []Sale{}
	overlap := false
	for _, p := range newest {
		if n[p] > 0 {
			n[p]--
			overlap = true
			continue
		}
		out = append(out, p)
		added = append(added, p)
	}
	return out, added, overlap
}
func available[T comparable](a, prev []T) []T {
	n := make(map[T]int, len(prev))
	for _, p := range prev {
		n[p]++
	}
	var out []T
	for _, p := range a {
		if n[p] > 0 {
			n[p]--
			continue
		}
		out = append(out, p)
	}
	return out
}
func keyFor(id, v string) string {
	if v == "" {
		return id
	}
	return id + "|" + v
}
func safePrice(p float64) bool { return !math.IsNaN(p) && !math.IsInf(p, 0) && p > 0 }

const hour int64 = 3600
const day int64 = 24 * hour

func timestamp() int64 { return time.Now().Unix() }
