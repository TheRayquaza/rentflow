.PHONY: help up down build logs pull-model dev-backend dev-frontend

help: ## Show this help message
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-16s\033[0m %s\n", $$1, $$2}'

up: build ## Build images and start all services
	docker compose up -d

down: ## Stop all services
	docker compose down

build: ## Build Docker images
	docker compose build

logs: ## Stream logs from all containers
	docker compose logs -f

pull-model: ## Pull the Ollama model into a running container
	docker compose exec ollama ollama pull llama3.2

# Local development (requires Go + Node.js + Ollama running locally)
dev-backend: ## Run backend locally (requires Go + Ollama at localhost:11434)
	cd backend && OLLAMA_URL=http://localhost:11434 go run ./cmd/server

dev-frontend: ## Run frontend dev server (Vite on :5173)
	cd frontend && npm run dev
