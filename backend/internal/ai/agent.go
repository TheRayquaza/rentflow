package ai

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"rentflow/backend/internal/models"
)

// ReviewResult holds the AI evaluation of a single listing.
type ReviewResult struct {
	Score  float64  `json:"score"`
	Review string   `json:"review"`
	Pros   []string `json:"pros"`
	Cons   []string `json:"cons"`
}

// Agent orchestrates listing reviews using Ollama.
type Agent struct {
	client *Client
}

func NewAgent(ollamaURL string) *Agent {
	model := os.Getenv("OLLAMA_MODEL")
	if model == "" {
		model = "llama3.2"
	}
	return &Agent{client: NewClient(ollamaURL, model)}
}

// ReviewListing scores a listing against the given constraints.
// If Ollama is unavailable it returns a graceful fallback result.
func (a *Agent) ReviewListing(ctx context.Context, listing *models.Listing, constraints []models.Constraint) (*ReviewResult, error) {
	prompt := buildPrompt(listing, constraints)

	raw, err := a.client.Generate(ctx, prompt)
	if err != nil {
		return fallback(fmt.Sprintf("AI indisponible: %s", err)), nil
	}

	// Models sometimes wrap JSON in markdown code fences — strip them
	raw = strings.TrimSpace(raw)
	raw = strings.TrimPrefix(raw, "```json")
	raw = strings.TrimPrefix(raw, "```")
	raw = strings.TrimSuffix(raw, "```")
	raw = strings.TrimSpace(raw)

	var result ReviewResult
	if err := json.Unmarshal([]byte(raw), &result); err != nil {
		// Return raw text as review so it's not silently lost
		return fallback(raw), nil
	}

	// Clamp score to valid range
	if result.Score < 0 {
		result.Score = 0
	}
	if result.Score > 100 {
		result.Score = 100
	}

	return &result, nil
}

func fallback(msg string) *ReviewResult {
	return &ReviewResult{
		Score:  50,
		Review: msg,
		Pros:   []string{},
		Cons:   []string{},
	}
}

func buildPrompt(listing *models.Listing, constraints []models.Constraint) string {
	var sb strings.Builder

	sb.WriteString("Tu es un expert immobilier français. Évalue cet appartement par rapport aux critères de recherche.\n\n")

	sb.WriteString("=== ANNONCE ===\n")
	sb.WriteString(fmt.Sprintf("Titre: %s\n", listing.Title))
	sb.WriteString(fmt.Sprintf("Source: %s\n", listing.Source))
	sb.WriteString(fmt.Sprintf("Loyer: %.0f€/mois", listing.Price))
	if listing.Charges > 0 {
		sb.WriteString(fmt.Sprintf(" + %.0f€ de charges", listing.Charges))
		sb.WriteString(fmt.Sprintf(" = %.0f€ total", listing.Price+listing.Charges))
	}
	sb.WriteString("\n")
	if listing.Surface > 0 {
		sb.WriteString(fmt.Sprintf("Surface: %.0fm²\n", listing.Surface))
	}
	if listing.Rooms > 0 {
		sb.WriteString(fmt.Sprintf("Pièces: %d", listing.Rooms))
		if listing.Bedrooms > 0 {
			sb.WriteString(fmt.Sprintf(" (%d chambre(s))", listing.Bedrooms))
		}
		sb.WriteString("\n")
	}
	if listing.Floor > 0 {
		sb.WriteString(fmt.Sprintf("Étage: %d", listing.Floor))
		if listing.TotalFloors > 0 {
			sb.WriteString(fmt.Sprintf("/%d", listing.TotalFloors))
		}
		sb.WriteString("\n")
	} else if listing.Floor == 0 {
		sb.WriteString("Étage: Rez-de-chaussée\n")
	}
	sb.WriteString(fmt.Sprintf("Meublé: %v\n", listing.Furnished))
	if listing.Address != "" {
		sb.WriteString(fmt.Sprintf("Adresse: %s", listing.Address))
		if listing.District != "" {
			sb.WriteString(fmt.Sprintf(", %s", listing.District))
		}
		if listing.City != "" {
			sb.WriteString(fmt.Sprintf(", %s", listing.City))
		}
		sb.WriteString("\n")
	}
	if listing.Description != "" {
		sb.WriteString(fmt.Sprintf("Description: %s\n", listing.Description))
	}
	sb.WriteString("\n")

	sb.WriteString("=== CRITÈRES DE RECHERCHE ===\n")
	if len(constraints) == 0 {
		sb.WriteString("Aucun critère spécifique.\n")
	}
	for _, c := range constraints {
		switch c.Type {
		case models.ConstraintTypeStructured:
			sb.WriteString(fmt.Sprintf("- [Structuré] %s: %s  (importance: %.0f/5)\n", c.Name, c.Value, c.Weight))
		case models.ConstraintTypeTextual:
			sb.WriteString(fmt.Sprintf("- [Texte] \"%s\"  (importance: %.0f/5)\n", c.Value, c.Weight))
		}
	}
	sb.WriteString("\n")

	sb.WriteString("=== INSTRUCTIONS ===\n")
	sb.WriteString("Attribue un score de 0 à 100 à cet appartement en tenant compte :\n")
	sb.WriteString("  1. Des critères structurés (prix, surface, nombre de pièces, étage, meublé)\n")
	sb.WriteString("  2. Des critères textuels (est-ce que la description suggère qu'ils sont satisfaits ?)\n")
	sb.WriteString("  3. Du poids/importance de chaque critère\n")
	sb.WriteString("  4. De l'adéquation générale de l'appartement\n\n")
	sb.WriteString("Réponds UNIQUEMENT avec ce JSON (aucun texte en dehors) :\n")
	sb.WriteString(`{"score": <entier 0-100>, "review": "<évaluation en 2-3 phrases en français>", "pros": ["<avantage1>", "<avantage2>"], "cons": ["<inconvénient1>", "<inconvénient2>"]}`)
	sb.WriteString("\n")

	return sb.String()
}
