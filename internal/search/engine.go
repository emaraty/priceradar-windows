package search

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"html"
	"io"
	"math"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

type Offer struct {
	ID            string  `json:"id"`
	Title         string  `json:"title"`
	Price         float64 `json:"price"`
	Currency      string  `json:"currency"`
	OriginalPrice float64 `json:"originalPrice,omitempty"`
	OriginalCurr  string  `json:"originalCurrency,omitempty"`
	Store         string  `json:"store"`
	Domain        string  `json:"domain"`
	URL           string  `json:"url"`
	Image         string  `json:"image"`
	Rating        float64 `json:"rating,omitempty"`
	Availability  string  `json:"availability,omitempty"`
	Source        string  `json:"source"`
	IsAccessory   bool    `json:"isAccessory"`
	IsBestPrice   bool    `json:"isBestPrice"`
	DiffVsAvgPct  float64 `json:"diffVsAvgPct"`
	FetchedAt     string  `json:"fetchedAt"`
}

type PriceAnalysis struct {
	OfferCount      int     `json:"offerCount"`
	CoreOfferCount  int     `json:"coreOfferCount"`
	AccessoryCount  int     `json:"accessoryCount"`
	LowestPrice     float64 `json:"lowestPrice"`
	HighestPrice    float64 `json:"highestPrice"`
	AveragePrice    float64 `json:"averagePrice"`
	MedianPrice     float64 `json:"medianPrice"`
	PotentialSaving float64 `json:"potentialSaving"`
	SpreadPct       float64 `json:"spreadPct"`
	BuySignal       string  `json:"buySignal"` // "great" | "fair" | "high" | "unknown"
	SignalReasonAr  string  `json:"signalReasonAr"`
	SignalReasonEn  string  `json:"signalReasonEn"`
	BestStore       string  `json:"bestStore"`
	BestURL         string  `json:"bestUrl"`
}

type SearchResponse struct {
	Query       string        `json:"query"`
	Country     CountryConfig `json:"country"`
	Mode        string        `json:"mode"` // "free_open_web" | "serper_shopping" | "url_direct"
	Offers      []Offer       `json:"offers"`
	Analysis    PriceAnalysis `json:"analysis"`
	DurationMs  int64         `json:"durationMs"`
	Warning     string        `json:"warning,omitempty"`
	SearchedAt  string        `json:"searchedAt"`
}

type Engine struct {
	client *http.Client
}

func NewEngine() *Engine {
	return &Engine{
		client: &http.Client{
			Timeout: 9 * time.Second,
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				if len(via) >= 6 {
					return http.ErrUseLastResponse
				}
				return nil
			},
		},
	}
}

var (
	blockedDomains = []string{
		"youtube.com", "youtu.be", "wikipedia.org", "facebook.com", "instagram.com",
		"tiktok.com", "twitter.com", "x.com", "reddit.com", "pinterest.com",
		"linkedin.com", "quora.com", "gsmarena.com", "91mobiles.com", "kimovil.com",
		"versus.com", "nanoreview.net", "notebookcheck.net", "techradar.com",
		"tomsguide.com", "theverge.com", "cnet.com", "pcmag.com", "forbes.com",
		"bing.com", "google.com", "duckduckgo.com", "yahoo.com", "microsoft.com",
	}

	accessoryWords = []string{
		"case", "cover", "screen protector", "tempered glass", "charger", "cable",
		"adapter", "strap", "band", "pouch", "sleeve", "sticker", "skin", "stand",
		"holder", "mount", "silicone", "bumper", "glass film", "lens protector",
		"كفر", "غطاء", "حافظة", "واقي شاشة", "شاحن", "كيبل", "سلك", "حامل", "سوار", "ستيكر",
	}

	reJSONLD      = regexp.MustCompile(`(?is)<script[^>]+type=["']application/ld\+json["'][^>]*>(.*?)</script>`)
	reTitleTag    = regexp.MustCompile(`(?is)<title[^>]*>(.*?)</title>`)
	reMetaTag     = regexp.MustCompile(`(?is)<meta\s+[^>]*>`)
	reAttr        = regexp.MustCompile(`(?i)([a-zA-Z0-9:_-]+)\s*=\s*(?:"([^"]*)"|'([^']*)')`)
	reMicroPrice  = regexp.MustCompile(`(?i)itemprop=["']price["'][^>]*content=["']([0-9][0-9,\.]*)["']`)
	reMicroCurr   = regexp.MustCompile(`(?i)itemprop=["']priceCurrency["'][^>]*content=["']([A-Z]{3})["']`)
	reNumber      = regexp.MustCompile(`[0-9]{1,3}(?:,[0-9]{3})*(?:\.[0-9]{1,2})?|[0-9]+(?:\.[0-9]{1,2})?`)
	reHTMLTags    = regexp.MustCompile(`(?s)<[^>]+>`)
	reSpace       = regexp.MustCompile(`\s+`)

	// Broad search result extractors
	reDDGResult   = regexp.MustCompile(`(?is)<a[^>]+class="[^"]*result__a[^"]*"[^>]+href="([^"]+)"[^>]*>(.*?)</a>.*?<a[^>]+class="[^"]*result__snippet[^"]*"[^>]*>(.*?)</a>`)
	reBingResult  = regexp.MustCompile(`(?is)<li[^>]+class="[^"]*b_algo[^"]*"[^>]*>.*?<h2[^>]*><a[^>]+href="(https?://[^"]+)"[^>]*>(.*?)</a></h2>(.*?)</li>`)
	reYahooResult = regexp.MustCompile(`(?is)<h3[^>]+class="[^"]*title[^"]*"[^>]*>.*?<a[^>]+href="(https?://[^"]+)"[^>]*>(.*?)</a>.*?</h3>(.*?)</(?:div|li)>`)
)

func (e *Engine) Search(ctx context.Context, query string, country CountryConfig, serperKey string) SearchResponse {
	start := time.Now()
	query = strings.TrimSpace(query)
	resp := SearchResponse{
		Query:      query,
		Country:    country,
		Mode:       "free_open_web",
		Offers:     []Offer{},
		SearchedAt: time.Now().Format(time.RFC3339),
	}

	if query == "" {
		resp.Warning = "يرجى كتابة اسم منتج للبحث"
		return resp
	}

	// Optional Serper.dev Google Shopping turbo mode (if user added key in settings)
	if strings.TrimSpace(serperKey) != "" {
		offers, err := e.searchSerperShopping(ctx, query, country, strings.TrimSpace(serperKey))
		if err == nil && len(offers) > 0 {
			resp.Mode = "serper_shopping"
			resp.Offers = offers
			resp.Analysis = AnalyzeOffers(query, resp.Offers)
			resp.DurationMs = time.Since(start).Milliseconds()
			return resp
		}
	}

	// Default 100% FREE Open-Web Broad Discovery across all stores in the country
	candidates := e.discoverWebCandidates(ctx, query, country)

	// Concurrently inspect discovered product pages via Schema.org JSON-LD / OpenGraph / Regex
	offers := e.extractOffersConcurrently(ctx, query, candidates, country)

	if len(offers) == 0 {
		resp.Warning = "لم يتم العثور على أسعار مباشرة حالياً — تأكد من اتصال الإنترنت أو جرّب كتابة اسم المنتج بالإنجليزية (مثلاً: iPhone 16 Pro) أو الصق رابط المنتج مباشرة."
	}

	resp.Offers = offers
	resp.Analysis = AnalyzeOffers(query, resp.Offers)
	resp.DurationMs = time.Since(start).Milliseconds()
	return resp
}

type webCandidate struct {
	URL     string
	Title   string
	Snippet string
	Source  string
}

func (e *Engine) discoverWebCandidates(ctx context.Context, query string, country CountryConfig) []webCandidate {
	hasArabic := containsArabic(query)
	queries := []string{
		fmt.Sprintf("%s %s", query, country.QuerySuffixEn),
		fmt.Sprintf("%s buy online %s", query, country.NameEn),
	}
	if hasArabic && country.QuerySuffixAr != "" {
		queries = append(queries, fmt.Sprintf("%s %s", query, country.QuerySuffixAr))
	}

	var mu sync.Mutex
	var all []webCandidate
	var wg sync.WaitGroup

	for _, q := range queries {
		qCopy := q
		wg.Add(3)
		go func() {
			defer wg.Done()
			res := e.queryBing(ctx, qCopy, country)
			mu.Lock()
			all = append(all, res...)
			mu.Unlock()
		}()
		go func() {
			defer wg.Done()
			res := e.queryDuckDuckGo(ctx, qCopy)
			mu.Lock()
			all = append(all, res...)
			mu.Unlock()
		}()
		go func() {
			defer wg.Done()
			res := e.queryYahoo(ctx, qCopy)
			mu.Lock()
			all = append(all, res...)
			mu.Unlock()
		}()
	}
	wg.Wait()

	// Deduplicate by URL and limit max pages per domain to ensure broad multi-store diversity!
	seenURL := map[string]bool{}
	domainCount := map[string]int{}
	var filtered []webCandidate

	for _, c := range all {
		cleanURL := normalizeCandidateURL(c.URL)
		if cleanURL == "" || seenURL[cleanURL] {
			continue
		}
		dom := extractDomain(cleanURL)
		if dom == "" || isBlockedDomain(dom) {
			continue
		}
		if domainCount[dom] >= 2 {
			continue
		}
		seenURL[cleanURL] = true
		domainCount[dom]++
		c.URL = cleanURL
		filtered = append(filtered, c)
		if len(filtered) >= 20 {
			break
		}
	}

	return filtered
}

func (e *Engine) fetchHTML(ctx context.Context, rawURL string, maxBytes int64) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36")
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8")
	req.Header.Set("Accept-Language", "en-AE,en-US;q=0.9,ar-AE;q=0.8")

	res, err := e.client.Do(req)
	if err != nil {
		return "", err
	}
	defer res.Body.Close()
	if res.StatusCode >= 400 {
		return "", fmt.Errorf("http %d", res.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(res.Body, maxBytes))
	if err != nil {
		return "", err
	}
	return string(body), nil
}

func (e *Engine) queryBing(ctx context.Context, q string, country CountryConfig) []webCandidate {
	u := fmt.Sprintf("https://www.bing.com/search?q=%s&setlang=en&cc=%s&count=15", url.QueryEscape(q), strings.ToUpper(country.Code))
	body, err := e.fetchHTML(ctx, u, 350*1024)
	if err != nil {
		return nil
	}
	matches := reBingResult.FindAllStringSubmatch(body, 15)
	var out []webCandidate
	for _, m := range matches {
		out = append(out, webCandidate{
			URL:     html.UnescapeString(m[1]),
			Title:   cleanText(m[2]),
			Snippet: cleanText(m[3]),
			Source:  "bing",
		})
	}
	return out
}

func (e *Engine) queryDuckDuckGo(ctx context.Context, q string) []webCandidate {
	u := "https://html.duckduckgo.com/html/?q=" + url.QueryEscape(q)
	body, err := e.fetchHTML(ctx, u, 300*1024)
	if err != nil {
		return nil
	}
	matches := reDDGResult.FindAllStringSubmatch(body, 15)
	var out []webCandidate
	for _, m := range matches {
		rawHref := html.UnescapeString(m[1])
		// Unwrap DuckDuckGo uddg redirect
		if parsed, err := url.Parse(rawHref); err == nil {
			if uddg := parsed.Query().Get("uddg"); uddg != "" {
				rawHref = uddg
			}
		}
		out = append(out, webCandidate{
			URL:     rawHref,
			Title:   cleanText(m[2]),
			Snippet: cleanText(m[3]),
			Source:  "ddg",
		})
	}
	return out
}

func (e *Engine) queryYahoo(ctx context.Context, q string) []webCandidate {
	u := "https://search.yahoo.com/search?p=" + url.QueryEscape(q)
	body, err := e.fetchHTML(ctx, u, 300*1024)
	if err != nil {
		return nil
	}
	matches := reYahooResult.FindAllStringSubmatch(body, 12)
	var out []webCandidate
	for _, m := range matches {
		rawHref := unwrapYahooURL(html.UnescapeString(m[1]))
		out = append(out, webCandidate{
			URL:     rawHref,
			Title:   cleanText(m[2]),
			Snippet: cleanText(m[3]),
			Source:  "yahoo",
		})
	}
	return out
}

func unwrapYahooURL(raw string) string {
	idx := strings.Index(raw, "/RU=")
	if idx < 0 {
		return raw
	}
	rest := raw[idx+4:]
	end := strings.Index(rest, "/RK=")
	if end > 0 {
		rest = rest[:end]
	}
	if decoded, err := url.QueryUnescape(rest); err == nil && strings.HasPrefix(decoded, "http") {
		return decoded
	}
	return raw
}

func (e *Engine) extractOffersConcurrently(ctx context.Context, query string, candidates []webCandidate, country CountryConfig) []Offer {
	var mu sync.Mutex
	var offers []Offer
	var wg sync.WaitGroup
	sem := make(chan struct{}, 8)

	for _, cand := range candidates {
		c := cand
		wg.Add(1)
		go func() {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			pageCtx, cancel := context.WithTimeout(ctx, 6*time.Second)
			defer cancel()

			offer, ok := e.InspectCandidate(pageCtx, c, country)
			if ok && offer.Price > 0 {
				mu.Lock()
				offers = append(offers, offer)
				mu.Unlock()
			}
		}()
	}
	wg.Wait()

	return deduplicateOffers(offers)
}

func (e *Engine) InspectURL(ctx context.Context, rawURL string, country CountryConfig) (Offer, error) {
	cand := webCandidate{
		URL:    strings.TrimSpace(rawURL),
		Source: "direct_url",
	}
	offer, ok := e.InspectCandidate(ctx, cand, country)
	if !ok || offer.Price <= 0 {
		return Offer{}, fmt.Errorf("لم نتمكن من قراءة السعر تلقائياً من هذا الرابط (قد يكون محمياً أو يحتاج جافاسكربت)")
	}
	return offer, nil
}

func (e *Engine) InspectCandidate(ctx context.Context, cand webCandidate, country CountryConfig) (Offer, bool) {
	dom := extractDomain(cand.URL)
	storeName := friendlyStoreName(dom)
	nowStr := time.Now().Format(time.RFC3339)

	body, err := e.fetchHTML(ctx, cand.URL, 450*1024)
	if err == nil && len(body) > 200 {
		// 1. Try JSON-LD Schema.org Product/Offer (most accurate across all e-commerce platforms!)
		if o, ok := extractFromJSONLD(body, cand, dom, storeName, country, nowStr); ok {
			return o, true
		}
		// 2. Try OpenGraph / Product Meta Tags
		if o, ok := extractFromMetaTags(body, cand, dom, storeName, country, nowStr); ok {
			return o, true
		}
		// 3. Try Microdata itemprop="price"
		if o, ok := extractFromMicrodata(body, cand, dom, storeName, country, nowStr); ok {
			return o, true
		}
		// 4. Contextual currency regex on page text (for pages without schema)
		if price, curr, ok := extractPriceFromText(cleanText(body), country); ok {
			title := extractPageTitle(body)
			if title == "" {
				title = cand.Title
			}
			img := extractOGImage(body)
			return buildNormalizedOffer(title, price, curr, dom, storeName, cand.URL, img, 0, "page_text", country, nowStr), true
		}
	}

	// 5. Fallback: Extract price directly from search engine snippet (works even if store blocks scraping!)
	if cand.Snippet != "" || cand.Title != "" {
		combined := cand.Title + " " + cand.Snippet
		if price, curr, ok := extractPriceFromText(combined, country); ok {
			return buildNormalizedOffer(cand.Title, price, curr, dom, storeName, cand.URL, "", 0, "search_snippet", country, nowStr), true
		}
	}

	return Offer{}, false
}

func buildNormalizedOffer(title string, rawPrice float64, rawCurr, dom, storeName, link, img string, rating float64, source string, country CountryConfig, nowStr string) Offer {
	curr := strings.ToUpper(strings.TrimSpace(rawCurr))
	price := rawPrice
	origPrice := 0.0
	origCurr := ""

	if curr == "" {
		curr = country.Currency
	}
	if curr == "USD" && country.Currency != "USD" && country.USDToLocal > 0 {
		origPrice = rawPrice
		origCurr = "USD"
		price = math.Round(rawPrice*country.USDToLocal*100) / 100
		curr = country.Currency
	}

	title = strings.TrimSpace(title)
	if len(title) > 130 {
		title = title[:127] + "..."
	}
	if title == "" {
		title = storeName
	}

	return Offer{
		ID:            fmt.Sprintf("%s-%d", dom, int(price*100)),
		Title:         title,
		Price:         math.Round(price*100) / 100,
		Currency:      curr,
		OriginalPrice: origPrice,
		OriginalCurr:  origCurr,
		Store:         storeName,
		Domain:        dom,
		URL:           link,
		Image:         img,
		Rating:        rating,
		Source:        source,
		FetchedAt:     nowStr,
	}
}

// ---------- STRUCTURED EXTRACTORS (JSON-LD, OpenGraph, Microdata, Regex) ----------

func extractFromJSONLD(body string, cand webCandidate, dom, storeName string, country CountryConfig, nowStr string) (Offer, bool) {
	scripts := reJSONLD.FindAllStringSubmatch(body, 12)
	for _, m := range scripts {
		raw := strings.TrimSpace(m[1])
		if raw == "" {
			continue
		}
		var parsed any
		if err := json.Unmarshal([]byte(raw), &parsed); err != nil {
			continue
		}
		if o, ok := walkJSONLD(parsed, cand, dom, storeName, country, nowStr); ok {
			if o.Image == "" {
				o.Image = extractOGImage(body)
			}
			return o, true
		}
	}
	return Offer{}, false
}

func walkJSONLD(node any, cand webCandidate, dom, storeName string, country CountryConfig, nowStr string) (Offer, bool) {
	switch v := node.(type) {
	case []any:
		for _, item := range v {
			if o, ok := walkJSONLD(item, cand, dom, storeName, country, nowStr); ok {
				return o, true
			}
		}
	case map[string]any:
		if graph, ok := v["@graph"]; ok {
			if o, found := walkJSONLD(graph, cand, dom, storeName, country, nowStr); found {
				return o, true
			}
		}
		typ := strings.ToLower(fmt.Sprintf("%v", v["@type"]))
		if strings.Contains(typ, "product") || v["offers"] != nil {
			name := asString(v["name"])
			if name == "" {
				name = cand.Title
			}
			img := extractJSONImage(v["image"])
			rating := extractJSONRating(v["aggregateRating"])
			price, curr := extractJSONOfferPrice(v["offers"])
			if price > 0 {
				return buildNormalizedOffer(name, price, curr, dom, storeName, cand.URL, img, rating, "json_ld", country, nowStr), true
			}
		}
	}
	return Offer{}, false
}

func extractJSONOfferPrice(offers any) (float64, string) {
	switch ov := offers.(type) {
	case map[string]any:
		curr := asString(ov["priceCurrency"])
		for _, key := range []string{"price", "lowPrice"} {
			if p := parseFloatAny(ov[key]); p > 0 {
				return p, curr
			}
		}
		if nested, ok := ov["offers"]; ok {
			return extractJSONOfferPrice(nested)
		}
	case []any:
		best := 0.0
		bestCurr := ""
		for _, item := range ov {
			p, c := extractJSONOfferPrice(item)
			if p > 0 && (best == 0 || p < best) {
				best = p
				bestCurr = c
			}
		}
		return best, bestCurr
	}
	return 0, ""
}

func extractJSONImage(img any) string {
	switch iv := img.(type) {
	case string:
		if strings.HasPrefix(iv, "http") {
			return iv
		}
	case []any:
		for _, it := range iv {
			if s := extractJSONImage(it); s != "" {
				return s
			}
		}
	case map[string]any:
		if s := asString(iv["url"]); strings.HasPrefix(s, "http") {
			return s
		}
	}
	return ""
}

func extractJSONRating(ar any) float64 {
	if m, ok := ar.(map[string]any); ok {
		r := parseFloatAny(m["ratingValue"])
		if r > 0 && r <= 5 {
			return math.Round(r*10) / 10
		}
	}
	return 0
}

func extractFromMetaTags(body string, cand webCandidate, dom, storeName string, country CountryConfig, nowStr string) (Offer, bool) {
	metas := parseMetaMap(body)
	var price float64
	for _, k := range []string{"product:price:amount", "og:price:amount", "twitter:data1"} {
		if val, ok := metas[k]; ok {
			if p := parseNumberString(val); p > 0 {
				price = p
				break
			}
		}
	}
	if price <= 0 {
		return Offer{}, false
	}
	curr := metas["product:price:currency"]
	if curr == "" {
		curr = metas["og:price:currency"]
	}
	title := metas["og:title"]
	if title == "" {
		title = cand.Title
	}
	img := metas["og:image"]
	return buildNormalizedOffer(title, price, curr, dom, storeName, cand.URL, img, 0, "opengraph", country, nowStr), true
}

func extractFromMicrodata(body string, cand webCandidate, dom, storeName string, country CountryConfig, nowStr string) (Offer, bool) {
	m := reMicroPrice.FindStringSubmatch(body)
	if len(m) < 2 {
		return Offer{}, false
	}
	p := parseNumberString(m[1])
	if p <= 0 {
		return Offer{}, false
	}
	curr := ""
	if cm := reMicroCurr.FindStringSubmatch(body); len(cm) >= 2 {
		curr = cm[1]
	}
	title := extractPageTitle(body)
	if title == "" {
		title = cand.Title
	}
	return buildNormalizedOffer(title, p, curr, dom, storeName, cand.URL, extractOGImage(body), 0, "microdata", country, nowStr), true
}

func extractPriceFromText(text string, country CountryConfig) (float64, string, bool) {
	// Build regex dynamically for the target country's currency tokens first
	for _, tok := range country.CurrencyTokens {
		esc := regexp.QuoteMeta(tok)
		// Pattern 1: AED 1,299.00
		rePre := regexp.MustCompile(`(?i)(?:^|[\s(:>])` + esc + `\s*([0-9]{1,3}(?:,[0-9]{3})*(?:\.[0-9]{1,2})?|[0-9]{2,6}(?:\.[0-9]{1,2})?)`)
		if m := rePre.FindStringSubmatch(text); len(m) >= 2 {
			if p := parseNumberString(m[1]); p >= 5 && p <= 500000 {
				return p, country.Currency, true
			}
		}
		// Pattern 2: 1,299.00 AED or 1299 درهم
		rePost := regexp.MustCompile(`(?i)([0-9]{1,3}(?:,[0-9]{3})*(?:\.[0-9]{1,2})?|[0-9]{2,6}(?:\.[0-9]{1,2})?)\s*` + esc + `(?:$|[\s),.<])`)
		if m := rePost.FindStringSubmatch(text); len(m) >= 2 {
			if p := parseNumberString(m[1]); p >= 5 && p <= 500000 {
				return p, country.Currency, true
			}
		}
	}
	// Secondary fallback: USD $ price
	reUSD := regexp.MustCompile(`(?i)(?:\$|USD\s*)([0-9]{1,3}(?:,[0-9]{3})*(?:\.[0-9]{1,2})?|[0-9]{2,5}(?:\.[0-9]{1,2})?)`)
	if m := reUSD.FindStringSubmatch(text); len(m) >= 2 {
		if p := parseNumberString(m[1]); p >= 3 && p <= 100000 {
			return p, "USD", true
		}
	}
	return 0, "", false
}

// ---------- OPTIONAL SERPER.DEV GOOGLE SHOPPING BOOST ----------

func (e *Engine) searchSerperShopping(ctx context.Context, query string, country CountryConfig, apiKey string) ([]Offer, error) {
	payload := map[string]any{
		"q":   query,
		"gl":  strings.ToLower(country.Code),
		"hl":  "en",
		"num": 24,
	}
	b, _ := json.Marshal(payload)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://google.serper.dev/shopping", bytes.NewReader(b))
	if err != nil {
		return nil, err
	}
	req.Header.Set("X-API-KEY", apiKey)
	req.Header.Set("Content-Type", "application/json")

	res, err := e.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode >= 400 {
		return nil, fmt.Errorf("serper status %d", res.StatusCode)
	}

	var parsed struct {
		Shopping []struct {
			Title    string  `json:"title"`
			Source   string  `json:"source"`
			Link     string  `json:"link"`
			Price    string  `json:"price"`
			ImageURL string  `json:"imageUrl"`
			Rating   float64 `json:"rating"`
		} `json:"shopping"`
	}
	if err := json.NewDecoder(res.Body).Decode(&parsed); err != nil {
		return nil, err
	}

	nowStr := time.Now().Format(time.RFC3339)
	var offers []Offer
	for _, it := range parsed.Shopping {
		p, curr, ok := extractPriceFromText(it.Price, country)
		if !ok {
			p = parseNumberString(it.Price)
			curr = country.Currency
		}
		if p <= 0 {
			continue
		}
		dom := extractDomain(it.Link)
		store := it.Source
		if store == "" {
			store = friendlyStoreName(dom)
		}
		offers = append(offers, buildNormalizedOffer(it.Title, p, curr, dom, store, it.Link, it.ImageURL, it.Rating, "serper_shopping", country, nowStr))
	}
	return deduplicateOffers(offers), nil
}

// ---------- STATISTICAL PRICE ANALYSIS & ACCESSORY DETECTION ----------

func AnalyzeOffers(query string, offers []Offer) PriceAnalysis {
	an := PriceAnalysis{
		OfferCount: len(offers),
		BuySignal:  "unknown",
	}
	if len(offers) == 0 {
		return an
	}

	qLower := strings.ToLower(query)
	queryWantsAccessory := false
	for _, aw := range accessoryWords {
		if strings.Contains(qLower, aw) {
			queryWantsAccessory = true
			break
		}
	}

	// Sort offers by price ascending first
	sort.SliceStable(offers, func(i, j int) bool {
		return offers[i].Price < offers[j].Price
	})

	// Estimate core product price using upper-half median so cheap accessories don't skew average
	var prices []float64
	for _, o := range offers {
		prices = append(prices, o.Price)
	}
	upperMedian := prices[len(prices)/2]
	if len(prices) >= 4 {
		upperHalf := prices[len(prices)/3:]
		upperMedian = upperHalf[len(upperHalf)/2]
	}

	// Flag likely accessories/outliers
	var corePrices []float64
	for i := range offers {
		tLower := strings.ToLower(offers[i].Title)
		isAcc := false
		if !queryWantsAccessory {
			for _, aw := range accessoryWords {
				if strings.Contains(tLower, aw) {
					isAcc = true
					break
				}
			}
			if !isAcc && len(offers) >= 4 && offers[i].Price < upperMedian*0.28 {
				isAcc = true
			}
		}
		offers[i].IsAccessory = isAcc
		if !isAcc {
			corePrices = append(corePrices, offers[i].Price)
		}
	}

	// Fallback if all flagged
	if len(corePrices) == 0 {
		for i := range offers {
			offers[i].IsAccessory = false
			corePrices = append(corePrices, offers[i].Price)
		}
	}

	sort.Float64s(corePrices)
	sum := 0.0
	for _, p := range corePrices {
		sum += p
	}
	avg := sum / float64(len(corePrices))
	med := corePrices[len(corePrices)/2]
	low := corePrices[0]
	high := corePrices[len(corePrices)-1]

	an.CoreOfferCount = len(corePrices)
	an.AccessoryCount = len(offers) - len(corePrices)
	an.LowestPrice = math.Round(low*100) / 100
	an.HighestPrice = math.Round(high*100) / 100
	an.AveragePrice = math.Round(avg*100) / 100
	an.MedianPrice = math.Round(med*100) / 100
	an.PotentialSaving = math.Round((avg-low)*100) / 100
	if low > 0 {
		an.SpreadPct = math.Round(((high-low)/low)*1000) / 10
	}

	// Mark best price card and compute % diff vs market average
	bestMarked := false
	for i := range offers {
		if avg > 0 {
			offers[i].DiffVsAvgPct = math.Round(((offers[i].Price-avg)/avg)*1000) / 10
		}
		if !offers[i].IsAccessory && !bestMarked {
			offers[i].IsBestPrice = true
			bestMarked = true
			an.BestStore = offers[i].Store
			an.BestURL = offers[i].URL
		} else {
			offers[i].IsBestPrice = false
		}
	}

	// Smart Buy Signal
	savingPct := 0.0
	if avg > 0 {
		savingPct = ((avg - low) / avg) * 100
	}
	if savingPct >= 10 {
		an.BuySignal = "great"
		an.SignalReasonAr = fmt.Sprintf("فرصة شراء ممتازة! أرخص متجر (%s) أقل من متوسط السوق بـ %.1f%%", an.BestStore, savingPct)
		an.SignalReasonEn = fmt.Sprintf("Great deal! Best store (%s) is %.1f%% below market average", an.BestStore, savingPct)
	} else if savingPct >= 3 {
		an.BuySignal = "fair"
		an.SignalReasonAr = fmt.Sprintf("سعر عادل ومناسب — يمكنك الشراء من %s أو تتبّع السعر لانتظار عرض أقوى", an.BestStore)
		an.SignalReasonEn = fmt.Sprintf("Fair market price — buy from %s or track for a deeper drop", an.BestStore)
	} else {
		an.BuySignal = "high"
		an.SignalReasonAr = "الأسعار متقاربة ومرتفعة نسبياً — يُنصح بتتبّع المنتج وانتظار انخفاض السعر"
		an.SignalReasonEn = "Prices are tightly clustered — track this product to catch the next discount"
	}

	return an
}

// ---------- HELPERS ----------

func deduplicateOffers(in []Offer) []Offer {
	seen := map[string]bool{}
	var out []Offer
	for _, o := range in {
		key := fmt.Sprintf("%s|%d", o.Domain, int(math.Round(o.Price)))
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, o)
	}
	return out
}

func normalizeCandidateURL(raw string) string {
	raw = strings.TrimSpace(raw)
	if !strings.HasPrefix(raw, "http://") && !strings.HasPrefix(raw, "https://") {
		return ""
	}
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return ""
	}
	u.Fragment = ""
	return u.String()
}

func extractDomain(raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return ""
	}
	h := strings.ToLower(u.Hostname())
	h = strings.TrimPrefix(h, "www.")
	h = strings.TrimPrefix(h, "m.")
	return h
}

func isBlockedDomain(dom string) bool {
	for _, b := range blockedDomains {
		if dom == b || strings.HasSuffix(dom, "."+b) {
			return true
		}
	}
	return false
}

func friendlyStoreName(dom string) string {
	known := map[string]string{
		"amazon.ae":            "Amazon.ae",
		"noon.com":             "Noon UAE",
		"sharafdg.com":         "Sharaf DG",
		"uae.sharafdg.com":     "Sharaf DG",
		"jumbo.ae":             "Jumbo Electronics",
		"uae.microless.com":    "Microless UAE",
		"microless.com":        "Microless",
		"carrefouruae.com":     "Carrefour UAE",
		"virginmegastore.ae":   "Virgin Megastore",
		"emaxme.com":           "Emax UAE",
		"luluhypermarket.com":  "LuLu Hypermarket",
		"geekay.com":           "Geekay Games",
		"gear-up.me":           "Gear-Up.me",
		"aliexpress.com":       "AliExpress",
		"ubuy.ae":              "Ubuy UAE",
		"desertcart.ae":        "Desertcart UAE",
		"extra.com":            "eXtra",
		"jarir.com":            "Jarir Bookstore",
	}
	if name, ok := known[dom]; ok {
		return name
	}
	parts := strings.Split(dom, ".")
	if len(parts) > 0 && parts[0] != "" {
		w := parts[0]
		return strings.ToUpper(w[:1]) + w[1:]
	}
	return dom
}

func parseMetaMap(body string) map[string]string {
	out := map[string]string{}
	tags := reMetaTag.FindAllString(body, 250)
	for _, tag := range tags {
		attrs := reAttr.FindAllStringSubmatch(tag, -1)
		key, val := "", ""
		for _, a := range attrs {
			k := strings.ToLower(a[1])
			v := a[2]
			if v == "" {
				v = a[3]
			}
			v = html.UnescapeString(strings.TrimSpace(v))
			if k == "property" || k == "name" {
				key = strings.ToLower(v)
			} else if k == "content" {
				val = v
			}
		}
		if key != "" && val != "" {
			if _, exists := out[key]; !exists {
				out[key] = val
			}
		}
	}
	return out
}

func extractOGImage(body string) string {
	metas := parseMetaMap(body)
	for _, k := range []string{"og:image", "twitter:image", "og:image:secure_url"} {
		if v := metas[k]; strings.HasPrefix(v, "http") {
			return v
		}
	}
	return ""
}

func extractPageTitle(body string) string {
	if m := reTitleTag.FindStringSubmatch(body); len(m) >= 2 {
		return cleanText(m[1])
	}
	return ""
}

func cleanText(s string) string {
	s = reHTMLTags.ReplaceAllString(s, " ")
	s = html.UnescapeString(s)
	return strings.TrimSpace(reSpace.ReplaceAllString(s, " "))
}

func parseNumberString(s string) float64 {
	m := reNumber.FindString(s)
	if m == "" {
		return 0
	}
	m = strings.ReplaceAll(m, ",", "")
	f, err := strconv.ParseFloat(m, 64)
	if err != nil {
		return 0
	}
	return f
}

func parseFloatAny(v any) float64 {
	switch val := v.(type) {
	case float64:
		return val
	case int:
		return float64(val)
	case string:
		return parseNumberString(val)
	}
	return 0
}

func asString(v any) string {
	if s, ok := v.(string); ok {
		return strings.TrimSpace(html.UnescapeString(s))
	}
	return ""
}

func containsArabic(s string) bool {
	for _, r := range s {
		if r >= 0x0600 && r <= 0x06FF {
			return true
		}
	}
	return false
}
