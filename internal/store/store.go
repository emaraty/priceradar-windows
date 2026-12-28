package store

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"priceradar/internal/search"
)

type PricePoint struct {
	Timestamp string  `json:"timestamp"`
	Price     float64 `json:"price"`
	AvgPrice  float64 `json:"avgPrice"`
	Store     string  `json:"store"`
	URL       string  `json:"url"`
}

type TrackedProduct struct {
	ID             string       `json:"id"`
	Title          string       `json:"title"`
	Query          string       `json:"query"`
	TrackMode      string       `json:"trackMode"` // "search" | "url"
	DirectURL      string       `json:"directUrl,omitempty"`
	CountryCode    string       `json:"countryCode"`
	Currency       string       `json:"currency"`
	Image          string       `json:"image"`
	BestStore      string       `json:"bestStore"`
	BestURL        string       `json:"bestUrl"`
	TargetPrice    float64      `json:"targetPrice"`
	CurrentPrice   float64      `json:"currentPrice"`
	LowestPrice    float64      `json:"lowestPrice"`
	HighestPrice   float64      `json:"highestPrice"`
	AveragePrice   float64      `json:"averagePrice"`
	ChangePct      float64      `json:"changePct"`
	BuySignal      string       `json:"buySignal"` // "great" | "fair" | "high"
	AlertTriggered bool         `json:"alertTriggered"`
	CreatedAt      string       `json:"createdAt"`
	LastCheckedAt  string       `json:"lastCheckedAt"`
	History        []PricePoint `json:"history"`
}

type RecentSearch struct {
	Query       string  `json:"query"`
	CountryCode string  `json:"countryCode"`
	LowestPrice float64 `json:"lowestPrice"`
	Currency    string  `json:"currency"`
	OfferCount  int     `json:"offerCount"`
	SearchedAt  string  `json:"searchedAt"`
}

type AppSettings struct {
	DefaultCountry       string                 `json:"defaultCountry"`
	Lang                 string                 `json:"lang"`  // "ar" | "en"
	Theme                string                 `json:"theme"` // "dark" | "light"
	CheckIntervalMinutes int                    `json:"checkIntervalMinutes"`
	NotificationsEnabled bool                   `json:"notificationsEnabled"`
	SerperAPIKey         string                 `json:"serperApiKey"`
	Countries            []search.CountryConfig `json:"countries"`
}

type Database struct {
	Settings      AppSettings      `json:"settings"`
	Tracked       []TrackedProduct `json:"tracked"`
	Recent        []RecentSearch   `json:"recent"`
}

type Store struct {
	mu   sync.RWMutex
	path string
	db   Database
}

func NewStore(dataPath string) *Store {
	s := &Store{
		path: dataPath,
		db: Database{
			Settings: AppSettings{
				DefaultCountry:       "AE",
				Lang:                 "ar",
				Theme:                "dark",
				CheckIntervalMinutes: 60,
				NotificationsEnabled: true,
				Countries:            search.DefaultCountries(),
			},
			Tracked: []TrackedProduct{},
			Recent:  []RecentSearch{},
		},
	}
	s.load()
	return s
}

func (s *Store) load() {
	raw, err := os.ReadFile(s.path)
	if err != nil {
		return
	}
	var loaded Database
	if err := json.Unmarshal(raw, &loaded); err != nil {
		return
	}
	if len(loaded.Settings.Countries) == 0 {
		loaded.Settings.Countries = search.DefaultCountries()
	}
	if loaded.Settings.DefaultCountry == "" {
		loaded.Settings.DefaultCountry = "AE"
	}
	if loaded.Settings.Lang == "" {
		loaded.Settings.Lang = "ar"
	}
	if loaded.Settings.Theme == "" {
		loaded.Settings.Theme = "dark"
	}
	if loaded.Settings.CheckIntervalMinutes < 5 {
		loaded.Settings.CheckIntervalMinutes = 60
	}
	if loaded.Tracked == nil {
		loaded.Tracked = []TrackedProduct{}
	}
	if loaded.Recent == nil {
		loaded.Recent = []RecentSearch{}
	}
	s.db = loaded
}

func (s *Store) saveLocked() error {
	dir := filepath.Dir(s.path)
	if dir != "" && dir != "." {
		_ = os.MkdirAll(dir, 0o755)
	}
	raw, err := json.MarshalIndent(s.db, "", "  ")
	if err != nil {
		return err
	}
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, raw, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, s.path)
}

func (s *Store) Snapshot() Database {
	s.mu.RLock()
	defer s.mu.RUnlock()
	b, _ := json.Marshal(s.db)
	var copyDB Database
	_ = json.Unmarshal(b, &copyDB)
	return copyDB
}

func (s *Store) GetCountry(code string) search.CountryConfig {
	s.mu.RLock()
	defer s.mu.RUnlock()
	code = strings.ToUpper(strings.TrimSpace(code))
	for _, c := range s.db.Settings.Countries {
		if strings.EqualFold(c.Code, code) {
			return c
		}
	}
	if len(s.db.Settings.Countries) > 0 {
		return s.db.Settings.Countries[0]
	}
	return search.DefaultCountries()[0]
}

func (s *Store) GetSerperKey() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.db.Settings.SerperAPIKey
}

func (s *Store) UpdateSettings(next AppSettings) AppSettings {
	s.mu.Lock()
	defer s.mu.Unlock()
	if next.DefaultCountry != "" {
		s.db.Settings.DefaultCountry = strings.ToUpper(next.DefaultCountry)
	}
	if next.Lang == "ar" || next.Lang == "en" {
		s.db.Settings.Lang = next.Lang
	}
	if next.Theme == "dark" || next.Theme == "light" {
		s.db.Settings.Theme = next.Theme
	}
	if next.CheckIntervalMinutes >= 5 {
		s.db.Settings.CheckIntervalMinutes = next.CheckIntervalMinutes
	}
	s.db.Settings.NotificationsEnabled = next.NotificationsEnabled
	s.db.Settings.SerperAPIKey = strings.TrimSpace(next.SerperAPIKey)
	if len(next.Countries) > 0 {
		s.db.Settings.Countries = next.Countries
	}
	_ = s.saveLocked()
	return s.db.Settings
}

func (s *Store) AddOrToggleCountry(c search.CountryConfig) []search.CountryConfig {
	s.mu.Lock()
	defer s.mu.Unlock()
	c.Code = strings.ToUpper(strings.TrimSpace(c.Code))
	c.Currency = strings.ToUpper(strings.TrimSpace(c.Currency))
	if c.USDToLocal <= 0 {
		c.USDToLocal = 1.0
	}
	if len(c.CurrencyTokens) == 0 {
		c.CurrencyTokens = []string{c.Currency, c.CurrencySymbol}
	}
	found := false
	for i := range s.db.Settings.Countries {
		if s.db.Settings.Countries[i].Code == c.Code {
			s.db.Settings.Countries[i].Enabled = c.Enabled
			if c.NameAr != "" {
				s.db.Settings.Countries[i].NameAr = c.NameAr
			}
			if c.NameEn != "" {
				s.db.Settings.Countries[i].NameEn = c.NameEn
			}
			found = true
			break
		}
	}
	if !found && c.Code != "" {
		c.Enabled = true
		s.db.Settings.Countries = append(s.db.Settings.Countries, c)
	}
	_ = s.saveLocked()
	out := make([]search.CountryConfig, len(s.db.Settings.Countries))
	copy(out, s.db.Settings.Countries)
	return out
}

func (s *Store) RecordRecentSearch(r RecentSearch) {
	s.mu.Lock()
	defer s.mu.Unlock()
	filtered := []RecentSearch{r}
	for _, old := range s.db.Recent {
		if strings.EqualFold(old.Query, r.Query) && old.CountryCode == r.CountryCode {
			continue
		}
		filtered = append(filtered, old)
		if len(filtered) >= 12 {
			break
		}
	}
	s.db.Recent = filtered
	_ = s.saveLocked()
}

func (s *Store) AddTracked(item TrackedProduct) TrackedProduct {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now().Format(time.RFC3339)
	if item.ID == "" {
		item.ID = fmt.Sprintf("trk-%d", time.Now().UnixNano())
	}
	if item.CreatedAt == "" {
		item.CreatedAt = now
	}
	item.LastCheckedAt = now
	if len(item.History) == 0 && item.CurrentPrice > 0 {
		avg := item.AveragePrice
		if avg <= 0 {
			avg = item.CurrentPrice
		}
		item.History = []PricePoint{{
			Timestamp: now,
			Price:     item.CurrentPrice,
			AvgPrice:  avg,
			Store:     item.BestStore,
			URL:       item.BestURL,
		}}
	}
	recomputeStats(&item)
	s.db.Tracked = append([]TrackedProduct{item}, s.db.Tracked...)
	_ = s.saveLocked()
	return item
}

func (s *Store) UpdateTrackedTarget(id string, targetPrice float64) (TrackedProduct, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.db.Tracked {
		if s.db.Tracked[i].ID == id {
			s.db.Tracked[i].TargetPrice = math.Round(targetPrice*100) / 100
			s.db.Tracked[i].AlertTriggered = targetPrice > 0 && s.db.Tracked[i].CurrentPrice > 0 && s.db.Tracked[i].CurrentPrice <= targetPrice
			_ = s.saveLocked()
			return s.db.Tracked[i], true
		}
	}
	return TrackedProduct{}, false
}

func (s *Store) DeleteTracked(id string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.db.Tracked {
		if s.db.Tracked[i].ID == id {
			s.db.Tracked = append(s.db.Tracked[:i], s.db.Tracked[i+1:]...)
			_ = s.saveLocked()
			return true
		}
	}
	return false
}

func (s *Store) RecordPricePoint(id string, price, avgPrice float64, storeName, bestURL, image string) (TrackedProduct, bool, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.db.Tracked {
		if s.db.Tracked[i].ID == id {
			p := &s.db.Tracked[i]
			now := time.Now().Format(time.RFC3339)
			p.LastCheckedAt = now
			if price > 0 {
				p.CurrentPrice = math.Round(price*100) / 100
				if storeName != "" {
					p.BestStore = storeName
				}
				if bestURL != "" {
					p.BestURL = bestURL
				}
				if image != "" && p.Image == "" {
					p.Image = image
				}
				if avgPrice <= 0 {
					avgPrice = price
				}
				p.History = append(p.History, PricePoint{
					Timestamp: now,
					Price:     p.CurrentPrice,
					AvgPrice:  math.Round(avgPrice*100) / 100,
					Store:     p.BestStore,
					URL:       p.BestURL,
				})
				if len(p.History) > 120 {
					p.History = p.History[len(p.History)-120:]
				}
			}
			wasTriggered := p.AlertTriggered
			recomputeStats(p)
			newlyTriggered := p.AlertTriggered && !wasTriggered
			_ = s.saveLocked()
			return *p, true, newlyTriggered
		}
	}
	return TrackedProduct{}, false, false
}

func (s *Store) GetTrackedByID(id string) (TrackedProduct, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, t := range s.db.Tracked {
		if t.ID == id {
			return t, true
		}
	}
	return TrackedProduct{}, false
}

func (s *Store) ListTracked() []TrackedProduct {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]TrackedProduct, len(s.db.Tracked))
	copy(out, s.db.Tracked)
	return out
}

func (s *Store) SeedDemoData() []TrackedProduct {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now()
	makeHist := func(prices []float64, storeName, u string) []PricePoint {
		pts := make([]PricePoint, 0, len(prices))
		for idx, pr := range prices {
			ts := now.AddDate(0, 0, -(len(prices) - 1 - idx)).Format(time.RFC3339)
			pts = append(pts, PricePoint{
				Timestamp: ts,
				Price:     pr,
				AvgPrice:  math.Round(pr*1.08*100) / 100,
				Store:     storeName,
				URL:       u,
			})
		}
		return pts
	}

	demos := []TrackedProduct{
		{
			ID:           "demo-iphone16pro",
			Title:        "Apple iPhone 16 Pro 256GB (UAE Version)",
			Query:        "iPhone 16 Pro 256GB",
			TrackMode:    "search",
			CountryCode:  "AE",
			Currency:     "AED",
			BestStore:    "Noon UAE",
			BestURL:      "https://www.noon.com/uae-en/",
			TargetPrice:  4200,
			CurrentPrice: 4149,
			CreatedAt:    now.AddDate(0, 0, -7).Format(time.RFC3339),
			LastCheckedAt: now.Format(time.RFC3339),
			History:      makeHist([]float64{4599, 4549, 4490, 4399, 4320, 4249, 4199, 4149}, "Noon UAE", "https://www.noon.com/uae-en/"),
		},
		{
			ID:           "demo-esp32amoled",
			Title:        "Waveshare ESP32-S3 1.75\" AMOLED Aluminum Case",
			Query:        "ESP32-S3 Touch AMOLED 1.75",
			TrackMode:    "search",
			CountryCode:  "AE",
			Currency:     "AED",
			BestStore:    "Amazon.ae",
			BestURL:      "https://www.amazon.ae/",
			TargetPrice:  155,
			CurrentPrice: 168,
			CreatedAt:    now.AddDate(0, 0, -6).Format(time.RFC3339),
			LastCheckedAt: now.Format(time.RFC3339),
			History:      makeHist([]float64{189, 185, 179, 182, 174, 170, 168}, "Amazon.ae", "https://www.amazon.ae/"),
		},
		{
			ID:           "demo-sonywh",
			Title:        "Sony WH-1000XM5 Wireless Noise Cancelling Headphones",
			Query:        "Sony WH-1000XM5",
			TrackMode:    "search",
			CountryCode:  "AE",
			Currency:     "AED",
			BestStore:    "Sharaf DG",
			BestURL:      "https://uae.sharafdg.com/",
			TargetPrice:  1050,
			CurrentPrice: 1249,
			CreatedAt:    now.AddDate(0, 0, -6).Format(time.RFC3339),
			LastCheckedAt: now.Format(time.RFC3339),
			History:      makeHist([]float64{1149, 1179, 1199, 1210, 1229, 1249}, "Sharaf DG", "https://uae.sharafdg.com/"),
		},
	}

	for i := range demos {
		recomputeStats(&demos[i])
		exists := false
		for _, ex := range s.db.Tracked {
			if ex.ID == demos[i].ID {
				exists = true
				break
			}
		}
		if !exists {
			s.db.Tracked = append(s.db.Tracked, demos[i])
		}
	}
	_ = s.saveLocked()
	out := make([]TrackedProduct, len(s.db.Tracked))
	copy(out, s.db.Tracked)
	return out
}

func recomputeStats(p *TrackedProduct) {
	if len(p.History) == 0 {
		return
	}
	low, high, sum := p.History[0].Price, p.History[0].Price, 0.0
	for _, pt := range p.History {
		if pt.Price < low {
			low = pt.Price
		}
		if pt.Price > high {
			high = pt.Price
		}
		sum += pt.Price
	}
	avg := sum / float64(len(p.History))
	cur := p.History[len(p.History)-1].Price
	first := p.History[0].Price

	p.CurrentPrice = math.Round(cur*100) / 100
	p.LowestPrice = math.Round(low*100) / 100
	p.HighestPrice = math.Round(high*100) / 100
	p.AveragePrice = math.Round(avg*100) / 100
	if first > 0 {
		p.ChangePct = math.Round(((cur-first)/first)*1000) / 10
	}

	p.AlertTriggered = p.TargetPrice > 0 && cur <= p.TargetPrice

	if cur <= low*1.03 || (avg > 0 && cur <= avg*0.93) {
		p.BuySignal = "great"
	} else if avg > 0 && cur <= avg*1.03 {
		p.BuySignal = "fair"
	} else {
		p.BuySignal = "high"
	}
}

func ExportOffersCSV(offers []search.Offer) []byte {
	var sb strings.Builder
	// UTF-8 BOM so Microsoft Excel displays Arabic perfectly!
	sb.WriteString("\xEF\xBB\xBF")
	w := csv.NewWriter(&sb)
	_ = w.Write([]string{"Store", "Title", "Price", "Currency", "VsAverage%", "Accessory", "Rating", "URL"})
	for _, o := range offers {
		_ = w.Write([]string{
			o.Store,
			o.Title,
			fmt.Sprintf("%.2f", o.Price),
			o.Currency,
			fmt.Sprintf("%.1f%%", o.DiffVsAvgPct),
			fmt.Sprintf("%v", o.IsAccessory),
			fmt.Sprintf("%.1f", o.Rating),
			o.URL,
		})
	}
	w.Flush()
	return []byte(sb.String())
}
