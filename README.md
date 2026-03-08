# RentFlow

An intelligent rental property aggregator for the French market. RentFlow scrapes listings from multiple platforms, scores them with a local AI model, and helps you find your ideal apartment faster.

## Features

- **Multi-source scraping** — pulls listings from SeLoger, LeBonCoin, PAP, and StudApart
- **AI-powered scoring** — uses a local Ollama LLM to evaluate each listing against your criteria (score 0–100, pros/cons in French)
- **Search flows** — organize multiple apartment searches with named projects and constraints
- **Flexible constraints** — structured (price, surface, rooms) and freeform textual criteria with configurable weights
- **Status tracking** — mark listings as reviewed, selected, rejected, or contacted
- **Excel export** — generate reports with all listings or selected ones only

## Tech Stack

| Layer | Tech |
|---|---|
| Backend | Go, Chi, GORM, SQLite |
| Frontend | React 18, TypeScript, Vite, Tailwind CSS, TanStack Query |
| AI | Ollama (llama3.2, self-hosted) |
| Infrastructure | Docker, Docker Compose, Nginx |

## Prerequisites

- [Docker](https://docs.docker.com/get-docker/) and Docker Compose

That's it for the default setup. For local development, you also need Go 1.25+, Node.js 20+, and [Ollama](https://ollama.com) installed.

## Getting Started

```bash
# Clone the repository
git clone <repo-url>
cd rentflo

# Build and start all services (backend, frontend, Ollama)
make up
```

On first startup, Ollama will automatically pull the `llama3.2` model (~2 GB). This may take a few minutes.

Once running:
- **Frontend**: http://localhost:3000
- **Backend API**: http://localhost:8080/api
- **Ollama**: http://localhost:11434

## Usage

1. **Create a flow** — give your search a name and description
2. **Add constraints** — set your criteria (max price, minimum surface, city, specific requirements)
3. **Scrape** — fetch listings from all supported platforms
4. **Review** — trigger AI scoring to evaluate listings against your constraints
5. **Filter** — browse results sorted by AI score, update statuses
6. **Export** — download an Excel report of your selected listings

## Development

```bash
# Start backend locally (requires Go + Ollama at localhost:11434)
make dev-backend

# Start frontend locally (Vite dev server on :5173)
make dev-frontend
```

The Vite dev server proxies `/api` requests to `localhost:8080`.

## Available Make Commands

| Command | Description |
|---|---|
| `make up` | Build images and start all services |
| `make down` | Stop all services |
| `make build` | Build Docker images |
| `make logs` | Stream logs from all containers |
| `make pull-model` | Pull the Ollama model into a running container |
| `make dev-backend` | Run backend locally |
| `make dev-frontend` | Run frontend locally |

## Architecture

```
rentflo/
├── backend/                  # Go REST API
│   ├── cmd/server/           # Entry point
│   └── internal/
│       ├── api/              # Router and HTTP handlers
│       ├── models/           # Domain models (Flow, Listing, Constraint)
│       ├── storage/          # SQLite repository
│       ├── ai/               # Ollama client and listing review agent
│       └── plugins/          # Scraper implementations
│           ├── seloger/
│           ├── leboncoin/
│           ├── studapart/
│           └── pap/
├── frontend/                 # React SPA
│   └── src/
│       ├── api/              # HTTP client
│       ├── components/       # Reusable UI components
│       ├── pages/            # Route-level views
│       └── types/            # TypeScript interfaces
├── scripts/                  # Ollama initialization script
├── docker-compose.yml
└── Makefile
```

## Adding a New Scraper

Implement the `Plugin` interface defined in `backend/internal/plugins/interface.go`:

```go
type Plugin interface {
    Name() string
    Description() string
    Scrape(ctx context.Context, constraints []models.Constraint) ([]models.Listing, error)
    BuildSearchURL(constraints []models.Constraint) string
}
```

Then register it in `backend/internal/plugins/registry/`.

## Environment Variables

| Variable | Default | Description |
|---|---|---|
| `PORT` | `8080` | Backend HTTP port |
| `DATABASE_PATH` | `/data/rentflow.db` | SQLite file path |
| `OLLAMA_URL` | `http://ollama:11434` | Ollama server URL |
| `OLLAMA_MODEL` | `llama3.2` | Model used for listing reviews |

## License

MIT
