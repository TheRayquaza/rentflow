// Package seloger implements the SeLoger scraper using their legacy XML API
// at ws.seloger.com — no authentication required.
//
// Docs reconstructed from: github.com/bodinsamuel/seloger-php,
// github.com/pasnox/housing, and github.com/kakwa/fradomus.
//
// INSEE city codes for Paris:
//   - Whole city:   750056
//   - Arrondissement N (1–20): 7500NN  (e.g. 11ème → 750011)
package seloger

import (
	"context"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"rentflow/backend/internal/models"
	"rentflow/backend/internal/plugins"
)

const (
	searchURL = "https://ws.seloger.com/search_4.0.xml"
	userAgent = "Dalvik/2.1.0 (Linux; U; Android 6.0.1; D5803 Build/MOB30M.Z1)"

	defaultCityCode = "750056" // Paris overall
)

type Plugin struct {
	client *http.Client
}

func New() plugins.Plugin {
	return &Plugin{
		client: &http.Client{Timeout: 30 * time.Second},
	}
}

func (p *Plugin) Name() string        { return "seloger" }
func (p *Plugin) Description() string { return "SeLoger.com — premier portail immobilier français" }

func (p *Plugin) BuildSearchURL(constraints []models.Constraint) string {
	base := "https://www.seloger.com/list.htm?types=1&projects=1"
	ci := buildCityCode(constraints)
	base += "&ci=" + ci
	for _, c := range constraints {
		switch c.Name {
		case models.ConstraintPriceMax:
			base += "&px_loyermax=" + c.Value
		case models.ConstraintSurfaceMin:
			base += "&surfacemin=" + c.Value
		case models.ConstraintRoomsMin:
			base += "&nb_pieces=" + c.Value
		}
	}
	return base
}

// ---- XML response types ----

type xmlResult struct {
	XMLName   xml.Name       `xml:"recherche"`
	NbResults int            `xml:"nb_trouvees"`
	Annonces  []xmlAnnonce   `xml:"annonces>annonce"`
}

type xmlAnnonce struct {
	ID         int64     `xml:"idAnnonce"`
	Titre      string    `xml:"titre"`
	Prix       float64   `xml:"prix"`
	NbPiece    int       `xml:"nbPiece"`
	NbChambre  int       `xml:"nbChambre"`
	Surface    float64   `xml:"surface"`
	CP         string    `xml:"cp"`
	Ville      string    `xml:"ville"`
	PermaLien  string    `xml:"permaLien"`
	Latitude   float64   `xml:"latitude"`
	Longitude  float64   `xml:"longitude"`
	Descriptif string    `xml:"descriptif"`
	Meuble     int       `xml:"meuble"`
	Etage      int       `xml:"etage"`
	NbEtage    int       `xml:"nbEtage"`
	Charges    float64   `xml:"charges"`
	Contact    string    `xml:"contact"`
	Photos     xmlPhotos `xml:"photos"`
}

type xmlPhotos struct {
	Photos []xmlPhoto `xml:"photo"`
}

type xmlPhoto struct {
	BigURL string `xml:"bigUrl"`
}

// ---- Scrape ----

func (p *Plugin) Scrape(ctx context.Context, constraints []models.Constraint) ([]models.Listing, error) {
	ci := buildCityCode(constraints)

	// Build query params manually — all values are simple strings
	var qp []string
	qp = append(qp, "idtt=1")      // transaction type: location
	qp = append(qp, "idtypebien=1") // property type: appartement
	qp = append(qp, "ci="+ci)
	qp = append(qp, "photo=10")    // with photos only
	qp = append(qp, "SEARCHpg=1")
	qp = append(qp, "tri=a_dt_crea") // newest first

	for _, c := range constraints {
		switch c.Name {
		case models.ConstraintPriceMax:
			qp = append(qp, "px_loyermax="+c.Value)
		case models.ConstraintPriceMin:
			qp = append(qp, "px_loyermin="+c.Value)
		case models.ConstraintSurfaceMin:
			qp = append(qp, "surfacemin="+c.Value)
		case models.ConstraintSurfaceMax:
			qp = append(qp, "surfacemax="+c.Value)
		case models.ConstraintRoomsMin:
			// SeLoger expects comma-separated room counts for exact matches
			n, err := strconv.Atoi(c.Value)
			if err == nil {
				var rooms []string
				for i := n; i <= 8; i++ {
					rooms = append(rooms, strconv.Itoa(i))
				}
				qp = append(qp, "nb_pieces="+strings.Join(rooms, ","))
			}
		case models.ConstraintFurnished:
			if c.Value == "true" || c.Value == "1" || c.Value == "oui" {
				qp = append(qp, "si_meuble=1")
			}
		}
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet,
		searchURL+"?"+strings.Join(qp, "&"), nil)
	if err != nil {
		return nil, fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Cache-Control", "max-age=0,no-cache")
	req.Header.Set("Pragma", "no-cache")
	req.Header.Set("Accept", "application/xml, text/xml, */*")

	resp, err := p.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("SeLoger HTTP: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("SeLoger status %d", resp.StatusCode)
	}

	var result xmlResult
	if err := xml.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("SeLoger XML decode: %w", err)
	}

	return convertXML(result.Annonces), nil
}

func convertXML(annonces []xmlAnnonce) []models.Listing {
	out := make([]models.Listing, 0, len(annonces))
	for _, a := range annonces {
		l := models.Listing{
			Source:      "seloger",
			ExternalID:  strconv.FormatInt(a.ID, 10),
			Title:       a.Titre,
			Description: a.Descriptif,
			Price:       a.Prix,
			Charges:     a.Charges,
			Surface:     a.Surface,
			Rooms:       a.NbPiece,
			Bedrooms:    a.NbChambre,
			Floor:       a.Etage,
			TotalFloors: a.NbEtage,
			Furnished:   a.Meuble == 1,
			Address:     a.CP,
			City:        a.Ville,
			District:    a.CP,
			Latitude:    a.Latitude,
			Longitude:   a.Longitude,
			URL:         a.PermaLien,
			Contact:     a.Contact,
		}
		var urls []string
		for _, ph := range a.Photos.Photos {
			if ph.BigURL != "" {
				urls = append(urls, ph.BigURL)
			}
		}
		if len(urls) > 0 {
			if b, err := json.Marshal(urls); err == nil {
				l.Images = string(b)
			}
		}
		out = append(out, l)
	}
	return out
}

// buildCityCode returns SeLoger INSEE-style city codes.
// Paris overall = 750056; arrondissement N = 7500NN.
func buildCityCode(constraints []models.Constraint) string {
	for _, c := range constraints {
		if c.Name == models.ConstraintDistrict && c.Value != "" {
			if code := districtToCode(c.Value); code != "" {
				return defaultCityCode + "," + code
			}
		}
	}
	return defaultCityCode
}

var digitRe = regexp.MustCompile(`\d+`)

func districtToCode(district string) string {
	m := digitRe.FindString(district)
	if m == "" {
		return ""
	}
	n, err := strconv.Atoi(m)
	if err != nil || n < 1 || n > 20 {
		return ""
	}
	return fmt.Sprintf("7500%02d", n)
}

var _ plugins.Plugin = (*Plugin)(nil)
