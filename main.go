package main

import (
	"context"
	"embed"
	"encoding/json"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"priceradar/internal/notify"
	"priceradar/internal/search"
	"priceradar/internal/store"
)

//go:embed web/*
var webFS embed.FS

func main() {
	noBrowser := flag.Bool("no-browser", false, "Start server without launching desktop app window")
	portFlag := flag.Int("port", 0, "Fixed localhost port (0 = auto)")
	flag.Parse()

	exePath, err := os.Executable()
	dataDir := "."
	if err == nil {
		dataDir = filepath.Dir(exePath)
	}
	if strings.Contains(dataDir, "go-build") {
		dataDir, _ = os.Getwd()
	}

	dataFile := filepath.Join(dataDir, "priceradar_data.json")
	db := store.NewStore(dataFile)
	engine := search.NewEngine()

	var lastOffersMu sync.RWMutex
	var lastOffers []search.Offer

	// Helper to refresh a single tracked item
	refreshTracked := func(ctx context.Context, id string) (store.TrackedProduct, error) {
		item, ok := db.GetTrackedByID(id)
		if !ok {
			return store.TrackedProduct{}, fmt.Errorf("not found")
		}
		country := db.GetCountry(item.CountryCode)
		var newPrice, avgPrice float64
		var bestStore, bestURL, img string

		if item.TrackMode == "url" && item.DirectURL != "" {
			offer, err := engine.InspectURL(ctx, item.DirectURL, country)
			if err != nil {
				return item, err
			}
			newPrice = offer.Price
			avgPrice = offer.Price
			bestStore = offer.Store
			bestURL = offer.URL
			img = offer.Image
		} else {
			res := engine.Search(ctx, item.Query, country, db.GetSerperKey())
			if len(res.Offers) == 0 || res.Analysis.LowestPrice <= 0 {
				return item, fmt.Errorf("لم يتم العثور على تحديث سعر حالياً")
			}
			newPrice = res.Analysis.LowestPrice
			avgPrice = res.Analysis.AveragePrice
			bestStore = res.Analysis.BestStore
			bestURL = res.Analysis.BestURL
			for _, o := range res.Offers {
				if o.IsBestPrice && o.Image != "" {
					img = o.Image
					break
				}
			}
		}

		updated, _, newlyTriggered := db.RecordPricePoint(id, newPrice, avgPrice, bestStore, bestURL, img)
		snap := db.Snapshot()
		if newlyTriggered && snap.Settings.NotificationsEnabled {
			notify.Send(
				"🔔 انخفاض السعر — PriceRadar",
				fmt.Sprintf("%s وصل إلى %.2f %s في %s", updated.Title, updated.CurrentPrice, updated.Currency, updated.BestStore),
			)
		}
		return updated, nil
	}

	// Background Auto-Tracker Scheduler
	go func() {
		for {
			snap := db.Snapshot()
			mins := snap.Settings.CheckIntervalMinutes
			if mins < 5 {
				mins = 60
			}
			time.Sleep(time.Duration(mins) * time.Minute)
			tracked := db.ListTracked()
			for _, t := range tracked {
				ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
				_, _ = refreshTracked(ctx, t.ID)
				cancel()
			}
		}
	}()

	mux := http.NewServeMux()

	// API: State & Settings
	mux.HandleFunc("/api/state", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, db.Snapshot())
	})

	mux.HandleFunc("/api/settings", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		var next store.AppSettings
		if err := json.NewDecoder(r.Body).Decode(&next); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json"})
			return
		}
		saved := db.UpdateSettings(next)
		writeJSON(w, http.StatusOK, saved)
	})

	mux.HandleFunc("/api/countries", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		var c search.CountryConfig
		if err := json.NewDecoder(r.Body).Decode(&c); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json"})
			return
		}
		list := db.AddOrToggleCountry(c)
		writeJSON(w, http.StatusOK, map[string]any{"countries": list})
	})

	// API: Broad Open-Web Price Search
	mux.HandleFunc("/api/search", func(w http.ResponseWriter, r *http.Request) {
		q := strings.TrimSpace(r.URL.Query().Get("q"))
		cc := strings.TrimSpace(r.URL.Query().Get("country"))
		if cc == "" {
			cc = db.Snapshot().Settings.DefaultCountry
		}
		country := db.GetCountry(cc)
		ctx, cancel := context.WithTimeout(r.Context(), 22*time.Second)
		defer cancel()

		res := engine.Search(ctx, q, country, db.GetSerperKey())

		lastOffersMu.Lock()
		lastOffers = res.Offers
		lastOffersMu.Unlock()

		if len(res.Offers) > 0 {
			db.RecordRecentSearch(store.RecentSearch{
				Query:       q,
				CountryCode: country.Code,
				LowestPrice: res.Analysis.LowestPrice,
				Currency:    country.Currency,
				OfferCount:  len(res.Offers),
				SearchedAt:  res.SearchedAt,
			})
		}
		writeJSON(w, http.StatusOK, res)
	})

	// API: Inspect Direct Product URL
	mux.HandleFunc("/api/inspect-url", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		var body struct {
			URL     string `json:"url"`
			Country string `json:"country"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json"})
			return
		}
		if body.Country == "" {
			body.Country = db.Snapshot().Settings.DefaultCountry
		}
		country := db.GetCountry(body.Country)
		ctx, cancel := context.WithTimeout(r.Context(), 14*time.Second)
		defer cancel()
		offer, err := engine.InspectURL(ctx, body.URL, country)
		if err != nil {
			writeJSON(w, http.StatusOK, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"offer": offer})
	})

	// API: Tracked Products CRUD + Refresh
	mux.HandleFunc("/api/tracked", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			writeJSON(w, http.StatusOK, map[string]any{"tracked": db.ListTracked()})
		case http.MethodPost:
			var item store.TrackedProduct
			if err := json.NewDecoder(r.Body).Decode(&item); err != nil {
				writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json"})
				return
			}
			saved := db.AddTracked(item)
			writeJSON(w, http.StatusOK, saved)
		case http.MethodPatch:
			var req struct {
				ID          string  `json:"id"`
				TargetPrice float64 `json:"targetPrice"`
			}
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json"})
				return
			}
			updated, ok := db.UpdateTrackedTarget(req.ID, req.TargetPrice)
			if !ok {
				writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
				return
			}
			writeJSON(w, http.StatusOK, updated)
		case http.MethodDelete:
			id := r.URL.Query().Get("id")
			db.DeleteTracked(id)
			writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})

	mux.HandleFunc("/api/tracked/refresh", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		var req struct {
			ID string `json:"id"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		ctx, cancel := context.WithTimeout(r.Context(), 25*time.Second)
		defer cancel()

		if req.ID != "" {
			updated, err := refreshTracked(ctx, req.ID)
			if err != nil {
				writeJSON(w, http.StatusOK, map[string]any{"error": err.Error(), "item": updated})
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{"item": updated})
			return
		}

		// Refresh all tracked items
		items := db.ListTracked()
		var refreshed []store.TrackedProduct
		for _, it := range items {
			u, _ := refreshTracked(ctx, it.ID)
			refreshed = append(refreshed, u)
		}
		writeJSON(w, http.StatusOK, map[string]any{"tracked": refreshed})
	})

	// API: Load Demo Preview Data (optional for instant UI preview / offline demo)
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		tracked := db.SeedDemoData()
		country := db.GetCountry("AE")
		now := time.Now().Format(time.RFC3339)
		demoOffers := []search.Offer{
			{ID: "d1", Title: "Apple iPhone 16 Pro 256GB Desert Titanium (UAE)", Price: 4149, Currency: "AED", Store: "Noon UAE", Domain: "noon.com", URL: "https://www.noon.com/uae-en/", Rating: 4.8, Source: "demo", FetchedAt: now},
			{ID: "d2", Title: "Apple iPhone 16 Pro 256GB — Official UAE Warranty", Price: 4299, Currency: "AED", Store: "Amazon.ae", Domain: "amazon.ae", URL: "https://www.amazon.ae/", Rating: 4.7, Source: "demo", FetchedAt: now},
			{ID: "d3", Title: "Apple iPhone 16 Pro 256GB 5G Smartphone", Price: 4499, Currency: "AED", Store: "Sharaf DG", Domain: "uae.sharafdg.com", URL: "https://uae.sharafdg.com/", Rating: 4.6, Source: "demo", FetchedAt: now},
			{ID: "d4", Title: "iPhone 16 Pro 256GB Natural Titanium", Price: 4549, Currency: "AED", Store: "Jumbo Electronics", Domain: "jumbo.ae", URL: "https://www.jumbo.ae/", Rating: 4.5, Source: "demo", FetchedAt: now},
			{ID: "d5", Title: "Apple iPhone 16 Pro 256GB Middle East Version", Price: 4599, Currency: "AED", Store: "Virgin Megastore", Domain: "virginmegastore.ae", URL: "https://www.virginmegastore.ae/", Rating: 4.6, Source: "demo", FetchedAt: now},
			{ID: "d6", Title: "Apple iPhone 16 Pro 256GB Unlocked", Price: 4699, Currency: "AED", Store: "Carrefour UAE", Domain: "carrefouruae.com", URL: "https://www.carrefouruae.com/", Rating: 4.4, Source: "demo", FetchedAt: now},
			{ID: "d7", Title: "MagSafe Clear Case Cover for iPhone 16 Pro", Price: 59, Currency: "AED", Store: "Amazon.ae", Domain: "amazon.ae", URL: "https://www.amazon.ae/", Rating: 4.3, Source: "demo", FetchedAt: now},
		}
		analysis := search.AnalyzeOffers("iPhone 16 Pro 256GB", demoOffers)
		lastOffersMu.Lock()
		lastOffers = demoOffers
		lastOffersMu.Unlock()

		writeJSON(w, http.StatusOK, map[string]any{
			"tracked": tracked,
			"search": search.SearchResponse{
				Query:      "iPhone 16 Pro 256GB",
				Country:    country,
				Mode:       "demo_preview",
				Offers:     demoOffers,
				Analysis:   analysis,
				DurationMs: 42,
				SearchedAt: now,
			},
		})
	})

	// API: Export Last Search to CSV (Excel UTF-8 BOM)
	mux.HandleFunc("/api/export-csv", func(w http.ResponseWriter, r *http.Request) {
		lastOffersMu.RLock()
		offersCopy := make([]search.Offer, len(lastOffers))
		copy(offersCopy, lastOffers)
		lastOffersMu.RUnlock()

		w.Header().Set("Content-Type", "text/csv; charset=utf-8")
		w.Header().Set("Content-Disposition", `attachment; filename="priceradar_prices.csv"`)
		_, _ = w.Write(store.ExportOffersCSV(offersCopy))
	})

	// Static Embedded Web UI
	subFS, err := fs.Sub(webFS, "web")
	if err != nil {
		log.Fatal(err)
	}
	mux.Handle("/", http.FileServer(http.FS(subFS)))

	addr := fmt.Sprintf("127.0.0.1:%d", *portFlag)
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatalf("listen failed: %v", err)
	}
	urlStr := "http://" + ln.Addr().String()
	log.Printf("PriceRadar UAE running at %s (data: %s)", urlStr, dataFile)

	if !*noBrowser {
		go func() {
			time.Sleep(250 * time.Millisecond)
			launchDesktopWindow(urlStr)
		}()
	}

	srv := &http.Server{Handler: mux}
	log.Fatal(srv.Serve(ln))
}

func launchDesktopWindow(appURL string) {
	if runtime.GOOS == "windows" {
		// Try native Microsoft Edge App Mode (clean desktop window without browser chrome!)
		edgePaths := []string{
			`C:\Program Files (x86)\Microsoft\Edge\Application\msedge.exe`,
			`C:\Program Files\Microsoft\Edge\Application\msedge.exe`,
		}
		for _, p := range edgePaths {
			if _, err := os.Stat(p); err == nil {
				cmd := exec.Command(p, "--app="+appURL, "--window-size=1280,840")
				if err := cmd.Start(); err == nil {
					return
				}
			}
		}
		// Fallback to Chrome App Mode
		chromePaths := []string{
			`C:\Program Files\Google\Chrome\Application\chrome.exe`,
			`C:\Program Files (x86)\Google\Chrome\Application\chrome.exe`,
		}
		for _, p := range chromePaths {
			if _, err := os.Stat(p); err == nil {
				cmd := exec.Command(p, "--app="+appURL, "--window-size=1280,840")
				if err := cmd.Start(); err == nil {
					return
				}
			}
		}
		// Final fallback: system default browser
		_ = exec.Command("rundll32", "url.dll,FileProtocolHandler", appURL).Start()
		return
	}
	_ = exec.Command("xdg-open", appURL).Start()
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
