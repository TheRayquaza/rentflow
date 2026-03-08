// Package leboncoin implements the LeBonCoin scraper using their JSON API
// reverse-engineered from the iOS mobile app.
//
// Anti-bot: LeBonCoin uses DataDome. Requests work without a cookie in low-volume
// usage. If you hit a 403, set the LEBONCOIN_COOKIE env var to the value of your
// browser's "datadome" cookie (DevTools → Application → Cookies → leboncoin.fr).
package leboncoin

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"rentflow/backend/internal/models"
	"rentflow/backend/internal/plugins"
)

const (
	searchURL = "https://api.leboncoin.fr/finder/search"
	apiKey    = "ba0c2dad52b3ec"
	userAgent = "LBC;iOS;16.4.1;iPhone;phone;AFACB532-200B-476A-98B3-B2346A97EA54;wifi;6.102.0;24.32.1930"
)

type Plugin struct {
	client *http.Client
}

func New() plugins.Plugin {
	return &Plugin{
		client: &http.Client{Timeout: 30 * time.Second},
	}
}

func (p *Plugin) Name() string        { return "leboncoin" }
func (p *Plugin) Description() string { return "LeBonCoin — classifieds & direct-owner listings" }

func (p *Plugin) BuildSearchURL(constraints []models.Constraint) string {
	city := extractCity(constraints)
	base := fmt.Sprintf("https://www.leboncoin.fr/locations/offres/%s/", slugify(city))
	var parts []string
	for _, c := range constraints {
		switch c.Name {
		case models.ConstraintPriceMax:
			parts = append(parts, "price=max-"+c.Value)
		case models.ConstraintSurfaceMin:
			parts = append(parts, "square="+c.Value+"-max")
		case models.ConstraintRoomsMin:
			parts = append(parts, "rooms="+c.Value+"-max")
		}
	}
	if len(parts) > 0 {
		return base + "?" + strings.Join(parts, "&")
	}
	return base
}

// ---- API request/response types ----

type searchReq struct {
	Limit     int     `json:"limit"`
	Pivot     string  `json:"pivot"`
	SortBy    string  `json:"sort_by"`
	SortOrder string  `json:"sort_order"`
	OwnerType string  `json:"owner_type"`
	Filters   lbcFilters `json:"filters"`
}

type lbcFilters struct {
	Category lbcCategory `json:"category"`
	Enums    lbcEnums    `json:"enums"`
	Ranges   lbcRanges   `json:"ranges"`
	Location lbcLocation `json:"location"`
	Keywords struct {
		Type string `json:"type"`
	} `json:"keywords"`
}

type lbcCategory struct {
	ID string `json:"id"`
}

type lbcEnums struct {
	AdType         []string `json:"ad_type"`
	RealEstateType []string `json:"real_estate_type"`
	Furnished      []string `json:"furnished,omitempty"`
}

type lbcRanges struct {
	Price  *lbcRange `json:"price,omitempty"`
	Square *lbcRange `json:"square,omitempty"`
	Rooms  *lbcRange `json:"rooms,omitempty"`
}

type lbcRange struct {
	Min *float64 `json:"min,omitempty"`
	Max *float64 `json:"max,omitempty"`
}

type lbcLocation struct {
	Locations []lbcLocItem `json:"locations"`
}

type lbcLocItem struct {
	City         string `json:"city,omitempty"`
	DepartmentID string `json:"department_id,omitempty"`
	LocationType string `json:"locationType"`
}

type searchResp struct {
	Total int    `json:"total"`
	Pivot string `json:"pivot"`
	Ads   []lbcAd `json:"ads"`
}

type lbcAd struct {
	ListID     int64         `json:"list_id"`
	Subject    string        `json:"subject"`
	Body       string        `json:"body"`
	URL        string        `json:"url"`
	Price      []float64     `json:"price"`
	Images     lbcImages     `json:"images"`
	Attributes []lbcAttr     `json:"attributes"`
	Location   lbcAdLoc      `json:"location"`
	Owner      lbcOwner      `json:"owner"`
}

type lbcImages struct {
	URLsLarge []string `json:"urls_large"`
	ThumbURL  string   `json:"thumb_url"`
}

type lbcAttr struct {
	Key        string `json:"key"`
	Value      string `json:"value"`
	ValueLabel string `json:"value_label"`
}

type lbcAdLoc struct {
	City        string  `json:"city"`
	CityLabel   string  `json:"city_label"`
	Zipcode     string  `json:"zipcode"`
	RegionName  string  `json:"region_name"`
	Lat         float64 `json:"lat"`
	Lng         float64 `json:"lng"`
}

type lbcOwner struct {
	Name string `json:"name"`
	Type string `json:"type"`
}

// ---- Scrape ----

func (p *Plugin) Scrape(ctx context.Context, constraints []models.Constraint) ([]models.Listing, error) {
	req := buildRequest(constraints)

	body, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("marshal: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, searchURL, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("build request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("api_key", apiKey)
	httpReq.Header.Set("User-Agent", userAgent)
	httpReq.Header.Set("Accept", "application/json, text/plain, */*")
	httpReq.Header.Set("Accept-Language", "fr-FR,fr;q=0.9")
	httpReq.Header.Set("Origin", "https://www.leboncoin.fr")
	httpReq.Header.Set("Referer", "https://www.leboncoin.fr/")

	if cookie := os.Getenv("LEBONCOIN_COOKIE"); cookie != "" {
		httpReq.Header.Set("Cookie", "datadome="+cookie)
	}

	resp, err := p.client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("HTTP: %w", err)
	}
	defer resp.Body.Close()

	switch resp.StatusCode {
	case http.StatusForbidden:
		return nil, fmt.Errorf("LeBonCoin DataDome bloqué (403) — définissez LEBONCOIN_COOKIE avec la valeur du cookie 'datadome' depuis votre navigateur (DevTools → Application → Cookies → leboncoin.fr)")
	case http.StatusOK:
		// ok
	default:
		return nil, fmt.Errorf("LeBonCoin status %d", resp.StatusCode)
	}

	var result searchResp
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("decode: %w", err)
	}

	return convertAds(result.Ads), nil
}

func buildRequest(constraints []models.Constraint) searchReq {
	req := searchReq{
		Limit:     50,
		Pivot:     "0,0,0",
		SortBy:    "date",
		SortOrder: "desc",
		OwnerType: "all",
	}
	req.Filters.Category.ID = "10" // Locations
	req.Filters.Enums.AdType = []string{"offer"}
	req.Filters.Enums.RealEstateType = []string{"2"} // Appartement
	req.Filters.Keywords.Type = "all"

	city := extractCity(constraints)
	req.Filters.Location.Locations = []lbcLocItem{{City: city, LocationType: "city"}}

	for _, c := range constraints {
		v, _ := strconv.ParseFloat(c.Value, 64)
		switch c.Name {
		case models.ConstraintPriceMax:
			req.Filters.Ranges.Price = &lbcRange{Max: &v}
		case models.ConstraintSurfaceMin:
			req.Filters.Ranges.Square = &lbcRange{Min: &v}
		case models.ConstraintRoomsMin:
			req.Filters.Ranges.Rooms = &lbcRange{Min: &v}
		case models.ConstraintFurnished:
			if c.Value == "true" || c.Value == "1" || c.Value == "oui" {
				req.Filters.Enums.Furnished = []string{"1"}
			} else {
				req.Filters.Enums.Furnished = []string{"2"}
			}
		}
	}
	return req
}

func convertAds(ads []lbcAd) []models.Listing {
	out := make([]models.Listing, 0, len(ads))
	for _, ad := range ads {
		l := models.Listing{
			Source:      "leboncoin",
			ExternalID:  strconv.FormatInt(ad.ListID, 10),
			Title:       ad.Subject,
			Description: ad.Body,
			URL:         ad.URL,
			City:        ad.Location.City,
			District:    ad.Location.CityLabel,
			Address:     ad.Location.Zipcode,
			Latitude:    ad.Location.Lat,
			Longitude:   ad.Location.Lng,
			Contact:     fmt.Sprintf("%s (%s)", ad.Owner.Name, ad.Owner.Type),
		}
		if len(ad.Price) > 0 {
			l.Price = ad.Price[0]
		}
		if len(ad.Images.URLsLarge) > 0 {
			if b, err := json.Marshal(ad.Images.URLsLarge); err == nil {
				l.Images = string(b)
			}
		}
		for _, attr := range ad.Attributes {
			switch attr.Key {
			case "square":
				if v, err := strconv.ParseFloat(attr.Value, 64); err == nil {
					l.Surface = v
				}
			case "rooms":
				if v, err := strconv.Atoi(attr.Value); err == nil {
					l.Rooms = v
				}
			case "bedrooms":
				if v, err := strconv.Atoi(attr.Value); err == nil {
					l.Bedrooms = v
				}
			case "floor_number":
				if v, err := strconv.Atoi(attr.Value); err == nil {
					l.Floor = v
				}
			case "furnished":
				l.Furnished = attr.Value == "1"
			}
		}
		out = append(out, l)
	}
	return out
}

// ---- Helpers ----

func extractCity(constraints []models.Constraint) string {
	for _, c := range constraints {
		if c.Name == models.ConstraintCity && c.Value != "" {
			return c.Value
		}
	}
	return "Paris"
}

func slugify(s string) string {
	return strings.ToLower(strings.ReplaceAll(s, " ", "-"))
}
