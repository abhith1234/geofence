# Geofence Control

A full-stack geofencing and vehicle-monitoring application. It provides a React dashboard for managing geofences, vehicles, alert rules, and violation history, backed by a Go API with PostgreSQL/PostGIS and live WebSocket notifications.

## Features

- Interactive Leaflet map for creating and viewing polygon geofences
- Vehicle registration and live status tracking
- Delivery, restricted, toll, and customer-area geofence categories
- Entry, exit, and entry/exit alert rules
- Automatic entry/exit violation detection
- Real-time alert notifications over WebSocket
- Paginated violation history with vehicle and geofence filters
- REST API health check and CORS support
- Dockerized PostgreSQL/PostGIS database and backend

## Technology Stack

**Frontend**

- React 18
- TypeScript
- Vite
- React Router
- Leaflet / React Leaflet
- Tailwind CSS

**Backend**

- Go 1.22
- PostgreSQL with PostGIS
- pgx
- Gorilla WebSocket
- golang.org/x/time

**Infrastructure**

- Docker and Docker Compose

## Project Structure

```text
.
├── backend/
│   ├── cmd/server/          # API server entry point
│   ├── internal/            # Handlers, services, stores, and configuration
│   └── migrations/          # PostgreSQL/PostGIS schema migrations
├── frontend/
│   ├── src/api/             # Frontend API and WebSocket client
│   ├── src/components/      # Shared UI and live-feed components
│   ├── src/context/         # Application state
│   └── src/pages/           # Dashboard and management pages
├── docker-compose.yml       # PostgreSQL/PostGIS and backend services
└── README.md
```

## Prerequisites

- Docker with Docker Compose
- Go 1.22 or newer (for local backend development)
- Node.js 18 or newer (for frontend development)
- npm

## Quick Start with Docker

From the repository root:

```powershell
docker compose up --build
```

This starts:

- PostgreSQL/PostGIS on port `5432`
- The Go API on port `8080`

Verify the API:

```powershell
curl http://localhost:8080/healthz
```

Start the frontend in a separate terminal:

```powershell
cd frontend
npm install
npm run dev
```

Open `http://localhost:5173`.

To stop the containers:

```powershell
docker compose down
```

To remove the persisted database volume too:

```powershell
docker compose down -v
```

## Local Development

### 1. Start PostgreSQL/PostGIS

```powershell
docker compose up db
```

### 2. Run the backend

From the repository root:

```powershell
$env:DATABASE_URL = "postgres://geofence:geofence@localhost:5432/geofence?sslmode=disable"
$env:ALLOWED_ORIGINS = "http://localhost:5173"
$env:PORT = "8080"
cd backend
go run ./cmd/server
```

The API applies migrations automatically on startup.

### 3. Run the frontend

In another terminal:

```powershell
cd frontend
npm install
npm run dev
```

The frontend is served at `http://localhost:5173`. The API is expected at `http://localhost:8080` unless overridden.

## Configuration

### Backend environment variables

| Variable | Default | Description |
|---|---|---|
| `PORT` | `8080` | HTTP server port |
| `DATABASE_URL` | `postgres://geofence:geofence@localhost:5432/geofence?sslmode=disable` | PostgreSQL connection URL |
| `ALLOWED_ORIGINS` | `http://localhost:5173` | Comma-separated CORS origins |
| `RATE_LIMIT_RPS` | `10` | Per-vehicle location-update rate limit |
| `RATE_LIMIT_BURST` | `20` | Per-vehicle location-update burst allowance |

Set `RATE_LIMIT_RPS` to `0` or a negative value to disable location-update rate limiting.

### Docker Compose environment variables

| Variable | Default | Description |
|---|---|---|
| `POSTGRES_USER` | `geofence` | PostgreSQL user |
| `POSTGRES_PASSWORD` | `geofence` | PostgreSQL password |
| `POSTGRES_DB` | `geofence` | PostgreSQL database |
| `API_PORT` | `8080` | Host port for the API |
| `ALLOWED_ORIGINS` | `http://localhost:5173` | Allowed frontend origins |

Example:

```powershell
$env:API_PORT = "8081"
$env:ALLOWED_ORIGINS = "http://localhost:5173,http://127.0.0.1:5173"
docker compose up --build
```

### Frontend environment variables

Create `frontend/.env.local` as needed:

```dotenv
VITE_API_URL=http://localhost:8080
VITE_WS_URL=ws://localhost:8080/ws/alerts
```

If `VITE_API_URL` is set, it is reused to derive the WebSocket URL unless `VITE_WS_URL` is also set.

## API

Base URL: `http://localhost:8080`

| Method | Endpoint | Purpose |
|---|---|---|
| `GET` | `/healthz` | API and database health |
| `POST` | `/geofences` | Create a geofence |
| `GET` | `/geofences` | List geofences |
| `POST` | `/vehicles` | Register a vehicle |
| `GET` | `/vehicles` | List vehicles |
| `POST` | `/vehicles/location` | Submit a vehicle location |
| `GET` | `/vehicles/location/{vehicle_id}` | Get current vehicle status |
| `POST` | `/alerts/configure` | Configure an alert rule |
| `GET` | `/alerts` | List alert rules |
| `GET` | `/violations/history` | List entry/exit history |
| `GET` | `/ws/alerts` | Live alert WebSocket |

### Example requests

Create a geofence:

```powershell
$body = @{
  name = "Central Delivery Zone"
  description = "Downtown delivery area"
  category = "delivery_zone"
  coordinates = @(
    @(12.9716, 77.5946),
    @(12.9726, 77.5946),
    @(12.9726, 77.5956),
    @(12.9716, 77.5946)
  )
} | ConvertTo-Json -Depth 5

curl.exe -X POST http://localhost:8080/geofences `
  -H "Content-Type: application/json" `
  -d $body
```

Register a vehicle:

```powershell
curl.exe -X POST http://localhost:8080/vehicles `
  -H "Content-Type: application/json" `
  -d '{\"vehicle_number\":\"KA-01-1234\",\"driver_name\":\"Alex\",\"vehicle_type\":\"van\",\"phone\":\"555-0100\"}'
```

Configure an alert rule:

```powershell
curl.exe -X POST http://localhost:8080/alerts/configure `
  -H "Content-Type: application/json" `
  -d '{\"geofence_id\":\"GEOFENCE_ID\",\"vehicle_id\":\"VEHICLE_ID\",\"event_type\":\"both\"}'
```

## Testing

Run backend tests:

```powershell
cd backend
go test ./...
```

Run frontend type checking and a production build:

```powershell
cd frontend
npm run typecheck
npm run build
```

Preview the frontend production build:

```powershell
cd frontend
npm run preview
```

Google drive link for video reference - https://drive.google.com/file/d/1CYD67Sf89b64ctzMJ4LXEwL9d3Pw1o9i/view?usp=sharing