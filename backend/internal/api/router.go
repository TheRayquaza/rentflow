package api

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"gorm.io/gorm"

	"rentflow/backend/internal/ai"
	"rentflow/backend/internal/api/handlers"
	"rentflow/backend/internal/plugins/registry"
	"rentflow/backend/internal/storage"
)

func NewRouter(db *gorm.DB, reg *registry.Registry, ollamaURL string) http.Handler {
	repo := storage.NewRepository(db)
	agent := ai.NewAgent(ollamaURL)
	h := handlers.New(repo, reg, agent)

	r := chi.NewRouter()

	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.RequestID)
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins: []string{"*"},
		AllowedMethods: []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders: []string{"Accept", "Content-Type", "X-Request-ID"},
	}))

	r.Route("/api", func(r chi.Router) {
		// Plugins
		r.Get("/plugins", h.ListPlugins)

		// Flows
		r.Route("/flows", func(r chi.Router) {
			r.Get("/", h.ListFlows)
			r.Post("/", h.CreateFlow)

			r.Route("/{flowID}", func(r chi.Router) {
				r.Get("/", h.GetFlow)
				r.Put("/", h.UpdateFlow)
				r.Delete("/", h.DeleteFlow)

				// Constraints
				r.Route("/constraints", func(r chi.Router) {
					r.Get("/", h.ListConstraints)
					r.Post("/", h.CreateConstraint)
					r.Put("/{constraintID}", h.UpdateConstraint)
					r.Delete("/{constraintID}", h.DeleteConstraint)
				})

				// Listings
				r.Route("/listings", func(r chi.Router) {
					r.Get("/", h.ListListings)
					r.Post("/", h.CreateListing)
					r.Put("/{listingID}", h.UpdateListing)
					r.Delete("/{listingID}", h.DeleteListing)
				})

				// Actions
				r.Post("/scrape", h.ScrapeListings)
				r.Post("/review", h.ReviewListings)
				r.Post("/review/{listingID}", h.ReviewListing)
				r.Get("/report", h.DownloadReport)
			})
		})
	})

	return r
}
