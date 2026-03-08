package reports

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/xuri/excelize/v2"
	"rentflow/backend/internal/models"
)

// GenerateFlowReport builds an Excel workbook for the given flow.
// Returns an *excelize.File that the caller can stream or save.
func GenerateFlowReport(flow *models.Flow, listings []models.Listing) (*excelize.File, error) {
	f := excelize.NewFile()

	if err := buildSummarySheet(f, flow, listings); err != nil {
		return nil, fmt.Errorf("summary sheet: %w", err)
	}
	if err := buildListingsSheet(f, "All Listings", listings); err != nil {
		return nil, fmt.Errorf("all listings sheet: %w", err)
	}

	var selected []models.Listing
	for _, l := range listings {
		if l.Status == models.ListingStatusSelected {
			selected = append(selected, l)
		}
	}
	if err := buildListingsSheet(f, "Selected", selected); err != nil {
		return nil, fmt.Errorf("selected sheet: %w", err)
	}

	f.DeleteSheet("Sheet1")
	return f, nil
}

// ---- Summary sheet ----

func buildSummarySheet(f *excelize.File, flow *models.Flow, listings []models.Listing) error {
	sheet := "Summary"
	f.NewSheet(sheet)

	titleStyle, _ := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{Bold: true, Size: 16, Color: "FFFFFF"},
		Fill: excelize.Fill{Type: "pattern", Color: []string{"1F4E79"}, Pattern: 1},
	})
	headerStyle, _ := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{Bold: true, Color: "FFFFFF"},
		Fill: excelize.Fill{Type: "pattern", Color: []string{"2E75B6"}, Pattern: 1},
	})
	labelStyle, _ := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{Bold: true},
	})

	f.MergeCell(sheet, "A1", "D1")
	f.SetCellValue(sheet, "A1", "RentFlow — Rapport de recherche")
	f.SetCellStyle(sheet, "A1", "D1", titleStyle)

	rows := [][]interface{}{
		{"Nom du flow", flow.Name},
		{"Description", flow.Description},
		{"Généré le", time.Now().Format("02/01/2006 15:04")},
		{"Statut", string(flow.Status)},
	}
	for i, row := range rows {
		r := fmt.Sprintf("%d", i+3)
		f.SetCellValue(sheet, "A"+r, row[0])
		f.SetCellStyle(sheet, "A"+r, "A"+r, labelStyle)
		f.SetCellValue(sheet, "B"+r, row[1])
	}

	// Stats
	var selected, reviewed, rejected, contacted int
	for _, l := range listings {
		switch l.Status {
		case models.ListingStatusSelected:
			selected++
		case models.ListingStatusReviewed:
			reviewed++
		case models.ListingStatusRejected:
			rejected++
		case models.ListingStatusContacted:
			contacted++
		}
	}

	f.MergeCell(sheet, "A8", "D8")
	f.SetCellValue(sheet, "A8", "Statistiques")
	f.SetCellStyle(sheet, "A8", "D8", headerStyle)

	stats := [][]interface{}{
		{"Total annonces", len(listings)},
		{"Sélectionnées", selected},
		{"Examinées", reviewed},
		{"Rejetées", rejected},
		{"Contactées", contacted},
	}
	for i, s := range stats {
		r := fmt.Sprintf("%d", i+9)
		f.SetCellValue(sheet, "A"+r, s[0])
		f.SetCellStyle(sheet, "A"+r, "A"+r, labelStyle)
		f.SetCellValue(sheet, "B"+r, s[1])
	}

	// Constraints
	f.MergeCell(sheet, "A15", "D15")
	f.SetCellValue(sheet, "A15", "Critères de recherche")
	f.SetCellStyle(sheet, "A15", "D15", headerStyle)

	colHeaders := map[string]string{"A16": "Type", "B16": "Nom", "C16": "Valeur", "D16": "Importance"}
	for cell, val := range colHeaders {
		f.SetCellValue(sheet, cell, val)
		f.SetCellStyle(sheet, cell, cell, labelStyle)
	}
	for i, c := range flow.Constraints {
		r := fmt.Sprintf("%d", i+17)
		f.SetCellValue(sheet, "A"+r, string(c.Type))
		f.SetCellValue(sheet, "B"+r, c.Name)
		f.SetCellValue(sheet, "C"+r, c.Value)
		f.SetCellValue(sheet, "D"+r, fmt.Sprintf("%.0f/5", c.Weight))
	}

	f.SetColWidth(sheet, "A", "A", 22)
	f.SetColWidth(sheet, "B", "B", 35)
	f.SetColWidth(sheet, "C", "C", 45)
	f.SetColWidth(sheet, "D", "D", 12)

	return nil
}

// ---- Listings sheet ----

var listingColumns = []struct {
	header string
	width  float64
}{
	{"Score IA", 9},
	{"Statut", 12},
	{"Source", 11},
	{"Titre", 45},
	{"Loyer (€)", 10},
	{"Charges (€)", 11},
	{"Surface (m²)", 12},
	{"Pièces", 8},
	{"Chambres", 9},
	{"Étage", 8},
	{"Meublé", 8},
	{"Ville", 14},
	{"Arrondissement", 16},
	{"Adresse", 38},
	{"Lien", 14},
	{"Avis IA", 55},
	{"Avantages", 35},
	{"Inconvénients", 35},
	{"Notes", 30},
	{"Date ajout", 12},
}

func colLetter(i int) string {
	if i < 26 {
		return string(rune('A' + i))
	}
	return string(rune('A'+i/26-1)) + string(rune('A'+i%26))
}

func buildListingsSheet(f *excelize.File, sheetName string, listings []models.Listing) error {
	f.NewSheet(sheetName)

	headerStyle, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Color: "FFFFFF"},
		Fill:      excelize.Fill{Type: "pattern", Color: []string{"1F4E79"}, Pattern: 1},
		Alignment: &excelize.Alignment{Horizontal: "center", WrapText: true},
	})
	greenStyle, _ := f.NewStyle(&excelize.Style{Fill: excelize.Fill{Type: "pattern", Color: []string{"C6EFCE"}, Pattern: 1}})
	yellowStyle, _ := f.NewStyle(&excelize.Style{Fill: excelize.Fill{Type: "pattern", Color: []string{"FFEB9C"}, Pattern: 1}})
	redStyle, _ := f.NewStyle(&excelize.Style{Fill: excelize.Fill{Type: "pattern", Color: []string{"FFC7CE"}, Pattern: 1}})
	wrapStyle, _ := f.NewStyle(&excelize.Style{Alignment: &excelize.Alignment{WrapText: true, Vertical: "top"}})

	// Headers
	for i, col := range listingColumns {
		cell := colLetter(i) + "1"
		f.SetCellValue(sheetName, cell, col.header)
		f.SetCellStyle(sheetName, cell, cell, headerStyle)
		f.SetColWidth(sheetName, colLetter(i), colLetter(i), col.width)
	}
	f.SetRowHeight(sheetName, 1, 36)

	if len(listings) == 0 {
		f.SetCellValue(sheetName, "A2", "Aucune annonce.")
		return nil
	}

	for i, l := range listings {
		row := i + 2
		r := fmt.Sprintf("%d", row)

		pros, cons := parseJSONArray(l.AIPros), parseJSONArray(l.AICons)

		values := []interface{}{
			l.AIScore,
			string(l.Status),
			l.Source,
			l.Title,
			l.Price,
			l.Charges,
			l.Surface,
			l.Rooms,
			l.Bedrooms,
			l.Floor,
			l.Furnished,
			l.City,
			l.District,
			l.Address,
			nil, // URL handled separately
			l.AIReview,
			strings.Join(pros, "\n• "),
			strings.Join(cons, "\n• "),
			l.Notes,
			l.CreatedAt.Format("02/01/2006"),
		}

		for j, v := range values {
			cell := colLetter(j) + r
			if v != nil {
				f.SetCellValue(sheetName, cell, v)
			}
			f.SetCellStyle(sheetName, cell, cell, wrapStyle)
		}

		// Hyperlink for URL column (index 14 = column O)
		if l.URL != "" {
			urlCell := colLetter(14) + r
			f.SetCellHyperLink(sheetName, urlCell, l.URL, "External")
			f.SetCellValue(sheetName, urlCell, "Voir l'annonce")
		}

		// Color-code score cell
		scoreCell := colLetter(0) + r
		switch {
		case l.AIScore >= 70:
			f.SetCellStyle(sheetName, scoreCell, scoreCell, greenStyle)
		case l.AIScore >= 40:
			f.SetCellStyle(sheetName, scoreCell, scoreCell, yellowStyle)
		default:
			f.SetCellStyle(sheetName, scoreCell, scoreCell, redStyle)
		}
	}

	return nil
}

func parseJSONArray(s string) []string {
	if s == "" {
		return nil
	}
	var arr []string
	if err := json.Unmarshal([]byte(s), &arr); err != nil {
		return []string{s}
	}
	return arr
}
