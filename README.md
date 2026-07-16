# Memory Management Service

FastAPI-based memory management API service for document upload, search, and metrics endpoints.

## Project Status

> This repository is currently in an early scaffold/prototype stage.
> Several modules are placeholders and some route models/fields are not fully aligned yet.

## Tech Stack

- **Python**: FastAPI, Uvicorn, Pydantic, pydantic-settings
- **Go**: Practice/experimental implementations (rate limiter, URL shortener)

## Repository Structure

```text
.
├── api/
│   ├── middleware/
│   │   ├── logging.py
│   │   └── rate_limiter.py
│   ├── routes/
│   │   ├── metrics.py
│   │   ├── search.py
│   │   └── upload.py
│   ├── __init__.py
│   └── router.py
├── core/
│   ├── config.py
│   ├── cors.py
│   ├── db.py
│   ├── kv_store.py
│   ├── lru_cache.py
│   ├── rate_limiter.py
│   ├── timeout.py
│   └── worker_pool.py
├── models/
│   └── search.py
├── practice/
│   └── golang/
│       ├── main.go
│       ├── rateLimiter/
│       └── urlshortner/
├── services/
│   ├── chunking.py
│   ├── ingestion.py
│   └── similarity.py
├── main.py
├── main.go
├── go.mod
└── todo.md
```

## What the Service Currently Exposes

The FastAPI app is initialized in `main.py` and mounts versioned routes from `api/router.py` under `/api/v1`.

### Health Check

- `GET /`
- Response:

```json
{"status":"ok"}
```

### API v1 Routes

#### Upload

- `GET /api/v1/upload/`
  - Returns a basic stub response.
- `GET /api/v1/upload/{doc_id}`
  - Returns back the provided document id.

#### Search

- `GET /api/v1/search/`
  - Intended to return a typed `SearchResponse`.
  - Current implementation is placeholder and needs request/response model alignment.

#### Metrics

- `GET /api/v1/metrics/`
  - Returns a static top-k list placeholder.

### Interactive API Docs

Configured in `main.py`:

- Swagger UI: `http://localhost:8000/api/docs`
- ReDoc: `http://localhost:8000/api/redoc`
- OpenAPI JSON: `http://localhost:8000/api/openapi.json`

## Configuration

Configuration is managed via `core/config.py` using `pydantic-settings`.

Default settings:

- `rate_limit=5`
- `capacity=100`
- `debug=True`

You can override via `.env` file:

```env
RATE_LIMIT=10
CAPACITY=200
DEBUG=true
```

## Run Locally (Python API)

### 1) Prerequisites

- Python 3.10+
- pip

### 2) Install dependencies

> The repository currently does not include a `requirements.txt` or `pyproject.toml`.
> Install minimal required packages manually:

```bash
pip install fastapi uvicorn pydantic pydantic-settings
```

### 3) Start the server

```bash
python main.py
```

or with uvicorn directly:

```bash
uvicorn main:app --host 0.0.0.0 --port 8000 --reload
```

### 4) Verify

```bash
curl http://localhost:8000/
```

Expected:

```json
{"status":"ok"}
```

## Go Code in This Repository

There are Go files that appear to be practice/experimental code:

- Root `main.go`: token-bucket style rate limiter simulation.
- `practice/golang/urlshortner/main.go`: in-memory URL shortener prototype with TTL and cleanup loop.

These are currently separate from the FastAPI runtime path.

## Known Gaps / Notes

- Several files are empty placeholders (`services/*`, parts of `core/*`, middleware logging, etc.).
- `models/search.py` defines `SearchResponse.result`, while `api/routes/search.py` currently returns `response` field.
- Search endpoint uses `GET` with a request model payload pattern that may need to be refactored to query params or POST.
- `core/db.py` contains commented-out Qdrant setup with sensitive-looking values that should **not** be committed in plaintext.

## Recommended Next Steps

1. Add dependency management (`requirements.txt` or `pyproject.toml`).
2. Align `SearchResponse` schema and route return payload.
3. Finalize search/upload service layer implementations in `services/`.
4. Add unit/integration tests.
5. Move secrets to environment variables and rotate any exposed credentials.
6. Add Dockerfile and CI workflow.

## License

No license file is currently present in this repository.
Consider adding one (for example, MIT) if you intend to make usage terms explicit.
