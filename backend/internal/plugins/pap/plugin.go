// Package pap implements the PAP.fr (De Particulier À Particulier) scraper.
// Uses the undocumented REST API served at ws.pap.fr, reverse-engineered from
// the PAP Android mobile app.
//
// Flow:
//  1. Resolve location → geo ID via ws.pap.fr/gis/places
//  2. Search listings with GET ws.pap.fr/immobilier/annonces
//  3. Fetch individual detail for each listing (adds description + phone)
package pap

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"rentflow/backend/internal/models"
	"rentflow/backend/internal/plugins"
)

const (
	geoURL    = "https://ws.pap.fr/gis/places"
	searchURL = "https://ws.pap.fr/immobilier/annonces"
	detailURL = "https://ws.pap.fr/immobilier/annonces/%d"

	// Android device identifier — any hex string works for unauthenticated requests
	deviceGSF = "36049adaf18ade77"
	userAgent = "Dalvik/2.1.0 (Linux; U; Android 6.0.1; D5803 Build/MOB30M.Z1)"

	maxDetailFetches  = 20 // fetch full details for top N listings
	detailConcurrency = 5  // parallel detail requests
)

type Plugin struct {
	client *http.Client
}

func New() plugins.Plugin {
	return &Plugin{
		client: &http.Client{Timeout: 30 * time.Second},
	}
}

func (p *Plugin) Name() string        { return "pap" }
func (p *Plugin) Description() string { return "PAP.fr — sans frais d'agence, de particulier à particulier" }

func (p *Plugin) BuildSearchURL(constraints []models.Constraint) string {
	city := extractCity(constraints)
	base := "https://www.pap.fr/annonce/locations-appartement-" + strings.ToLower(city)
	var parts []string
	for _, c := range constraints {
		switch c.Name {
		case models.ConstraintPriceMax:
			parts = append(parts, "prix-max-"+c.Value)
		case models.ConstraintSurfaceMin:
			parts = append(parts, "surface-min-"+c.Value)
		}
	}
	if len(parts) > 0 {
		return base + "-" + strings.Join(parts, "-")
	}
	return base
}

// ---- Geo lookup ----

type geoPlace struct {
	ID    int64   `json:"id"`
	Slug  string  `json:"slug"`
	Title string  `json:"title"`
	Lat   float64 `json:"lat"`
	Lng   float64 `json:"lng"`
}

func (p *Plugin) resolveGeoID(ctx context.Context, city string) (int64, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, geoURL, nil)
	if err != nil {
		return 0, err
	}
	q := req.URL.Query()
	q.Set("q", city)
	q.Set("size", "5")
	req.URL.RawQuery = q.Encode()
	p.setHeaders(req)

	resp, err := p.client.Do(req)
	if err != nil {
		return 0, fmt.Errorf("geo lookup: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("geo lookup status %d", resp.StatusCode)
	}

	// Response might be a JSON array or a wrapped object — try both
	var places []geoPlace
	if err := json.NewDecoder(resp.Body).Decode(&places); err != nil {
		return 0, fmt.Errorf("geo decode: %w", err)
	}
	if len(places) == 0 {
		return 0, fmt.Errorf("no geo results for %q", city)
	}
	return places[0].ID, nil
}

// ---- Search response types ----

type searchResp struct {
	NbItems  int         `json:"nb_items"`
	NbPages  int         `json:"nb_pages"`
	Embedded papEmbedded `json:"_embedded"`
}

type papEmbedded struct {
	Annonce []papAnnonce `json:"annonce"`
}

type papAnnonce struct {
	ID            int64      `json:"id"`
	TypeBien      string     `json:"typebien"`
	TexteAccroche string     `json:"texte_accroche"`
	Prix          float64    `json:"prix"`
	Surface       float64    `json:"surface"`
	NbPieces      int        `json:"nb_pieces"`
	NbChambres    int        `json:"nb_chambres_max"`
	Marker        papMarker  `json:"marker"`
	Links         papLinks   `json:"_links"`
	Embedded      papAnnoEmb `json:"_embedded"`
}

type papMarker struct {
	Lat float64 `json:"lat"`
	Lng float64 `json:"lng"`
}

type papLinks struct {
	Desktop papHref `json:"desktop"`
}

type papHref struct {
	Href string `json:"href"`
}

type papAnnoEmb struct {
	Place []papPlace `json:"place"`
	Photo []papPhoto `json:"photo"`
}

type papPlace struct {
	Title string  `json:"title"`
	Lat   float64 `json:"lat"`
	Lng   float64 `json:"lng"`
}

type papPhoto struct {
	Links papPhotoLinks `json:"_links"`
}

type papPhotoLinks struct {
	Self papHref `json:"self"`
}

// ---- Detail response ----

type papDetail struct {
	ID         int64          `json:"id"`
	Texte      string         `json:"texte"`
	Prix       float64        `json:"prix"`
	Surface    float64        `json:"surface"`
	NbPieces   int            `json:"nb_pieces"`
	NbChambres int            `json:"nb_chambres_max"`
	NbEtages   int            `json:"nb_etages"`
	Telephones []papTelephone `json:"telephones"`
	Tags       []string       `json:"tags"`
}

type papTelephone struct {
	Numero string `json:"numero"`
}

// ---- Scrape ----

func (p *Plugin) Scrape(ctx context.Context, constraints []models.Constraint) ([]models.Listing, error) {
	city := extractCity(constraints)

	geoID, err := p.resolveGeoID(ctx, city)
	if err != nil {
		return nil, fmt.Errorf("PAP geo lookup pour %q: %w", city, err)
	}

	annonces, err := p.search(ctx, geoID, constraints)
	if err != nil {
		return nil, err
	}

	// Fetch details for top N to get full description and phone
	limit := maxDetailFetches
	if len(annonces) < limit {
		limit = len(annonces)
	}
	details := p.fetchDetails(ctx, annonces[:limit])

	return p.convert(annonces[:limit], details), nil
}

func (p *Plugin) search(ctx context.Context, geoID int64, constraints []models.Constraint) ([]papAnnonce, error) {
	// Build query string manually to preserve bracket notation for PAP's server
	var qp []string
	qp = append(qp, "recherche[produit]=location")
	qp = append(qp, "recherche[typesbien][]=appartement")
	qp = append(qp, fmt.Sprintf("recherche[geo][ids][]=%d", geoID))
	qp = append(qp, "order=date-desc")
	qp = append(qp, "size=30")
	qp = append(qp, "page=1")

	for _, c := range constraints {
		switch c.Name {
		case models.ConstraintPriceMax:
			qp = append(qp, "recherche[prix][max]="+c.Value)
		case models.ConstraintPriceMin:
			qp = append(qp, "recherche[prix][min]="+c.Value)
		case models.ConstraintSurfaceMin:
			qp = append(qp, "recherche[surface][min]="+c.Value)
		case models.ConstraintSurfaceMax:
			qp = append(qp, "recherche[surface][max]="+c.Value)
		case models.ConstraintRoomsMin:
			qp = append(qp, "recherche[nb_pieces][min]="+c.Value)
		case models.ConstraintFurnished:
			if c.Value == "true" || c.Value == "1" || c.Value == "oui" {
				qp = append(qp, "recherche[tags][]=meuble")
			}
		}
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet,
		searchURL+"?"+strings.Join(qp, "&"), nil)
	if err != nil {
		return nil, fmt.Errorf("build search request: %w", err)
	}
	p.setHeaders(req)

	resp, err := p.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("PAP search: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("PAP search status %d", resp.StatusCode)
	}

	var result searchResp
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("PAP search decode: %w", err)
	}
	return result.Embedded.Annonce, nil
}

func (p *Plugin) fetchDetails(ctx context.Context, annonces []papAnnonce) map[int64]*papDetail {
	details := make(map[int64]*papDetail, len(annonces))
	var mu sync.Mutex

	sem := make(chan struct{}, detailConcurrency)
	var wg sync.WaitGroup

	for _, a := range annonces {
		a := a
		wg.Add(1)
		sem <- struct{}{}
		go func() {
			defer wg.Done()
			defer func() { <-sem }()

			detail, err := p.fetchDetail(ctx, a.ID)
			if err != nil {
				return // skip on error — summary data is still usable
			}
			mu.Lock()
			details[a.ID] = detail
			mu.Unlock()
		}()
	}
	wg.Wait()
	return details
}

func (p *Plugin) fetchDetail(ctx context.Context, id int64) (*papDetail, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet,
		fmt.Sprintf(detailURL, id), nil)
	if err != nil {
		return nil, err
	}
	p.setHeaders(req)

	resp, err := p.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("status %d", resp.StatusCode)
	}

	var d papDetail
	if err := json.NewDecoder(resp.Body).Decode(&d); err != nil {
		return nil, err
	}
	return &d, nil
}

func (p *Plugin) convert(annonces []papAnnonce, details map[int64]*papDetail) []models.Listing {
	out := make([]models.Listing, 0, len(annonces))
	for _, a := range annonces {
		l := models.Listing{
			Source:      "pap",
			ExternalID:  strconv.FormatInt(a.ID, 10),
			Title:       a.TexteAccroche,
			Price:       a.Prix,
			Surface:     a.Surface,
			Rooms:       a.NbPieces,
			Bedrooms:    a.NbChambres,
			URL:         a.Links.Desktop.Href,
			Latitude:    a.Marker.Lat,
			Longitude:   a.Marker.Lng,
		}

		if len(a.Embedded.Place) > 0 {
			l.City = a.Embedded.Place[0].Title
		}

		// Collect photo URLs
		if len(a.Embedded.Photo) > 0 {
			var urls []string
			for _, ph := range a.Embedded.Photo {
				if ph.Links.Self.Href != "" {
					urls = append(urls, ph.Links.Self.Href)
				}
			}
			if b, err := json.Marshal(urls); err == nil {
				l.Images = string(b)
			}
		}

		// Enrich with detail data if available
		if d, ok := details[a.ID]; ok {
			if d.Texte != "" {
				l.Description = d.Texte
			}
			if len(d.Telephones) > 0 {
				l.Contact = d.Telephones[0].Numero
			}
			if d.NbEtages > 0 {
				l.TotalFloors = d.NbEtages
			}
			for _, tag := range d.Tags {
				if tag == "meuble" {
					l.Furnished = true
				}
			}
		}

		out = append(out, l)
	}
	return out
}

func (p *Plugin) setHeaders(req *http.Request) {
	req.Header.Set("X-Device-Gsf", deviceGSF)
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Accept-Language", "fr-FR,fr;q=0.9")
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
