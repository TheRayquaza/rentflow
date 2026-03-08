// Package studapart implements the Studapart scraper.
//
// Studapart has no documented or reverse-engineered JSON API. Their website is
// a Next.js application that embeds all server-rendered data inside a
// <script id="__NEXT_DATA__" type="application/json"> tag.
//
// This scraper:
//  1. Builds the search URL from constraints
//  2. Fetches the HTML with browser-like headers
//  3. Extracts the __NEXT_DATA__ JSON blob
//  4. Navigates the props tree to find listings
//
// If the page structure changes (Studapart redeploys), update extractListings().
package studapart

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"rentflow/backend/internal/models"
	"rentflow/backend/internal/plugins"
)

const (
	baseURL   = "https://www.studapart.com/fr/logements"
	userAgent = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/122.0.0.0 Safari/537.36"
)

type Plugin struct {
	client *http.Client
}

func New() plugins.Plugin {
	return &Plugin{
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

func (p *Plugin) Name() string        { return "studapart" }
func (p *Plugin) Description() string { return "Studapart — appartements meublés et logements étudiants" }

func (p *Plugin) BuildSearchURL(constraints []models.Constraint) string {
	return buildURL(constraints)
}

func buildURL(constraints []models.Constraint) string {
	city := extractCity(constraints)
	var qp []string
	qp = append(qp, "destination="+city)
	qp = append(qp, "type=appartement")
	for _, c := range constraints {
		switch c.Name {
		case models.ConstraintPriceMax:
			qp = append(qp, "budget_max="+c.Value)
		case models.ConstraintSurfaceMin:
			qp = append(qp, "surface_min="+c.Value)
		case models.ConstraintRoomsMin:
			qp = append(qp, "pieces_min="+c.Value)
		case models.ConstraintFurnished:
			if c.Value == "true" || c.Value == "1" || c.Value == "oui" {
				qp = append(qp, "meuble=1")
			}
		}
	}
	return baseURL + "?" + strings.Join(qp, "&")
}

// ---- Scrape ----

func (p *Plugin) Scrape(ctx context.Context, constraints []models.Constraint) ([]models.Listing, error) {
	url := buildURL(constraints)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8")
	req.Header.Set("Accept-Language", "fr-FR,fr;q=0.9,en;q=0.8")
	req.Header.Set("Accept-Encoding", "identity") // disable gzip so we read plain HTML
	req.Header.Set("Cache-Control", "no-cache")
	req.Header.Set("Sec-Fetch-Dest", "document")
	req.Header.Set("Sec-Fetch-Mode", "navigate")
	req.Header.Set("Sec-Fetch-Site", "none")
	req.Header.Set("Upgrade-Insecure-Requests", "1")

	resp, err := p.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("Studapart HTTP: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusForbidden || resp.StatusCode == http.StatusUnauthorized {
		return nil, fmt.Errorf("Studapart bloqué (%d) — authentification peut-être requise", resp.StatusCode)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Studapart status %d", resp.StatusCode)
	}

	// Read body as string for parsing
	buf := new(strings.Builder)
	limit := int64(5 * 1024 * 1024) // 5 MB max
	if _, err := limitedCopy(buf, resp.Body, limit); err != nil {
		return nil, fmt.Errorf("read body: %w", err)
	}
	html := buf.String()

	raw, err := extractNextData(html)
	if err != nil {
		return nil, fmt.Errorf("Studapart __NEXT_DATA__: %w — le site a peut-être changé de structure", err)
	}

	return extractListings(raw, constraints), nil
}

// extractNextData pulls the JSON blob from <script id="__NEXT_DATA__"...>
func extractNextData(html string) (map[string]interface{}, error) {
	const marker = `<script id="__NEXT_DATA__" type="application/json">`
	start := strings.Index(html, marker)
	if start < 0 {
		// Fallback: try without attributes in exact order
		alt := `__NEXT_DATA__`
		idx := strings.Index(html, alt)
		if idx < 0 {
			return nil, fmt.Errorf("balise __NEXT_DATA__ introuvable")
		}
		// Find opening > after the script tag
		gt := strings.Index(html[idx:], ">")
		if gt < 0 {
			return nil, fmt.Errorf("malformed __NEXT_DATA__ tag")
		}
		start = idx + gt + 1
	} else {
		start += len(marker)
	}

	end := strings.Index(html[start:], "</script>")
	if end < 0 {
		return nil, fmt.Errorf("closing </script> introuvable")
	}

	raw := strings.TrimSpace(html[start : start+end])
	var data map[string]interface{}
	if err := json.Unmarshal([]byte(raw), &data); err != nil {
		return nil, fmt.Errorf("JSON invalide: %w", err)
	}
	return data, nil
}

// extractListings navigates the Next.js props tree to find listing data.
// Studapart's exact prop path may vary — we try several known patterns.
func extractListings(data map[string]interface{}, constraints []models.Constraint) []models.Listing {
	// Try multiple paths where listings might live in the Next.js tree
	paths := [][]string{
		{"props", "pageProps", "listings"},
		{"props", "pageProps", "searchResults", "listings"},
		{"props", "pageProps", "initialData", "listings"},
		{"props", "pageProps", "data", "listings"},
		{"props", "pageProps", "logements"},
		{"props", "pageProps", "results"},
	}

	for _, path := range paths {
		if items, ok := walkJSON(data, path); ok {
			if listings := parseStudapartListings(items, constraints); len(listings) > 0 {
				return listings
			}
		}
	}

	// Fallback: scan all JSON for array of objects with "price" and "title" keys
	return scanForListings(data, constraints)
}

// walkJSON navigates a nested map by key path.
func walkJSON(data interface{}, path []string) (interface{}, bool) {
	current := data
	for _, key := range path {
		m, ok := current.(map[string]interface{})
		if !ok {
			return nil, false
		}
		current, ok = m[key]
		if !ok {
			return nil, false
		}
	}
	return current, true
}

// parseStudapartListings converts a JSON array of listing objects.
func parseStudapartListings(raw interface{}, constraints []models.Constraint) []models.Listing {
	arr, ok := raw.([]interface{})
	if !ok {
		return nil
	}

	var out []models.Listing
	for _, item := range arr {
		m, ok := item.(map[string]interface{})
		if !ok {
			continue
		}
		l := mapToListing(m)
		if l == nil {
			continue
		}
		out = append(out, *l)
	}
	return out
}

func mapToListing(m map[string]interface{}) *models.Listing {
	l := &models.Listing{
		Source:    "studapart",
		Furnished: true, // Studapart specialises in furnished rentals
	}

	// Extract common field names used by Studapart
	l.ExternalID = strVal(m, "id", "slug", "reference")
	l.Title = strVal(m, "title", "titre", "name", "label")
	l.Description = strVal(m, "description", "body", "texte")
	l.URL = strVal(m, "url", "link", "permalink", "canonical_url")
	l.City = strVal(m, "city", "ville", "location_city")
	l.District = strVal(m, "district", "arrondissement", "neighborhood")
	l.Address = strVal(m, "address", "adresse", "street")
	l.Contact = strVal(m, "contact", "landlord_name", "owner")

	if p := floatVal(m, "price", "prix", "rent", "loyer"); p > 0 {
		l.Price = p
	}
	if p := floatVal(m, "charges", "extra_fees"); p > 0 {
		l.Charges = p
	}
	if s := floatVal(m, "surface", "area", "size"); s > 0 {
		l.Surface = s
	}
	if r := intVal(m, "rooms", "pieces", "nb_pieces"); r > 0 {
		l.Rooms = r
	}
	if b := intVal(m, "bedrooms", "chambres", "nb_chambres"); b > 0 {
		l.Bedrooms = b
	}
	if f := intVal(m, "floor", "etage"); f >= 0 {
		l.Floor = f
	}

	// Images
	if imgs := rawVal(m, "images", "photos", "pictures"); imgs != nil {
		if b, err := json.Marshal(imgs); err == nil {
			l.Images = string(b)
		}
	}

	// Lat/lng
	if lat := floatVal(m, "latitude", "lat"); lat != 0 {
		l.Latitude = lat
	}
	if lng := floatVal(m, "longitude", "lng", "lon"); lng != 0 {
		l.Longitude = lng
	}

	// Must have at least a title or price to be useful
	if l.Title == "" && l.Price == 0 {
		return nil
	}
	return l
}

// scanForListings is a last-resort fallback that recursively walks the JSON
// tree looking for arrays of objects that look like property listings.
func scanForListings(data interface{}, constraints []models.Constraint) []models.Listing {
	var results []models.Listing
	var walk func(v interface{}, depth int)
	walk = func(v interface{}, depth int) {
		if depth > 8 {
			return
		}
		switch t := v.(type) {
		case map[string]interface{}:
			for _, val := range t {
				walk(val, depth+1)
			}
		case []interface{}:
			if len(t) > 0 {
				if first, ok := t[0].(map[string]interface{}); ok {
					// Heuristic: array of objects with price/title/surface keys
					_, hasPrice := first["price"]
					_, hasPrix := first["prix"]
					_, hasTitle := first["title"]
					_, hasTitre := first["titre"]
					if (hasPrice || hasPrix) && (hasTitle || hasTitre) {
						listings := parseStudapartListings(t, constraints)
						if len(listings) > len(results) {
							results = listings
						}
						return
					}
				}
			}
			for _, item := range t {
				walk(item, depth+1)
			}
		}
	}
	walk(data, 0)
	return results
}

// ---- JSON navigation helpers ----

func strVal(m map[string]interface{}, keys ...string) string {
	for _, k := range keys {
		if v, ok := m[k]; ok {
			if s, ok := v.(string); ok && s != "" {
				return s
			}
			if n, ok := v.(float64); ok {
				return strconv.FormatFloat(n, 'f', 0, 64)
			}
		}
	}
	return ""
}

func floatVal(m map[string]interface{}, keys ...string) float64 {
	for _, k := range keys {
		if v, ok := m[k]; ok {
			switch n := v.(type) {
			case float64:
				return n
			case string:
				if f, err := strconv.ParseFloat(n, 64); err == nil {
					return f
				}
			}
		}
	}
	return 0
}

func intVal(m map[string]interface{}, keys ...string) int {
	for _, k := range keys {
		if v, ok := m[k]; ok {
			switch n := v.(type) {
			case float64:
				return int(n)
			case string:
				if i, err := strconv.Atoi(n); err == nil {
					return i
				}
			}
		}
	}
	return 0
}

func rawVal(m map[string]interface{}, keys ...string) interface{} {
	for _, k := range keys {
		if v, ok := m[k]; ok && v != nil {
			return v
		}
	}
	return nil
}

// limitedCopy copies at most n bytes from r into w.
func limitedCopy(w *strings.Builder, r io.Reader, n int64) (int64, error) {
	written, err := io.Copy(w, io.LimitReader(r, n))
	if errors.Is(err, io.EOF) {
		return written, nil
	}
	return written, err
}

func extractCity(constraints []models.Constraint) string {
	for _, c := range constraints {
		if c.Name == models.ConstraintCity && c.Value != "" {
			return c.Value
		}
	}
	return "Paris"
}

var _ plugins.Plugin = (*Plugin)(nil)
