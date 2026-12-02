# Dr. Bear

A local medical appointment demo based on the Dr. Bear Figma design. The responsive interface is in English and uses Almaty time.

## Start with Docker

Install Docker Desktop and start it. Extract the project ZIP and open a terminal in the `dr-bear` directory, then run:

```sh
docker compose up --build
```

Open [Dr. Bear on localhost](http://localhost:8080). Compose starts PostgreSQL and Redis, applies the migrations with golang-migrate, builds React, and serves the frontend and REST API at the same origin. Stop with `docker compose down`. The PostgreSQL volume is retained.

## Included workflows

- Search and filter four sample doctors, open profiles, and save favorites in the current browser.
- Pick a date and time, review the booking, and confirm it. PostgreSQL prevents two active bookings from using the same doctor's slot.
- View upcoming and past visits, reschedule a future appointment, or cancel it and release the slot.
- Sync visit changes across tabs of the same browser session through Redis Pub/Sub and WebSocket.
- An anonymous browser session isolates appointments. Doctor records are fictional. This demo does not implement SMS authentication, video consultations, payments, or the remaining Figma-only screens. Use sample data.

## Stack

The backend uses Go 1.26, `net/http`, `log/slog`, PostgreSQL, generated sqlc queries over pgx v5, golang-migrate, Redis, and WebSocket. The frontend uses React, TypeScript, and Vite. Redis caches the doctor directory and broadcasts visit-change events. PostgreSQL is the source of truth for bookings.

| Method | Endpoint | Purpose |
| --- | --- | --- |
| GET | `/api/health` | PostgreSQL and Redis status |
| GET | `/api/doctors` | Doctor directory |
| GET | `/api/doctors/{id}/slots` | Available start times for the next 14 days |
| GET | `/api/visits` | Establish session and list its appointments |
| POST | `/api/visits` | Book using `doctor_id` and `starts_at` |
| PATCH | `/api/visits/{id}` | Reschedule using `starts_at` |
| DELETE | `/api/visits/{id}` | Cancel |
| GET | `/api/events` | Same-origin WebSocket for session updates |

Start times are ISO 8601 offsets or UTC timestamps returned by the slots endpoint. Browser mutations send a same-origin `Origin` header and use an HTTP-only session cookie.

## Development and verification

```sh
cd backend
sqlc generate
go test ./...
go vet ./...

cd ../frontend
npm ci
npm run build
```

For hot reload, run the Go API on port 8080 with `DATABASE_URL` and `REDIS_URL` pointed at your local services after running the migrations. Then run `npm run dev` in `frontend`. Vite proxies REST and WebSocket requests.

Once the Docker app is running, check the API with `node scripts/smoke.mjs` from the project directory. It checks duplicate booking protection, session isolation, rescheduling, cancellation, and slot release. For a WebSocket check, open My visits in two tabs in the same browser and make a booking in one tab. The other tab should update automatically.

## Architecture and monitoring

See [Architecture and technology decisions](docs/architecture.md) for package boundaries.

Start the optional Prometheus profile with `docker compose --profile monitoring up --build`. Open Prometheus at [localhost:9090](http://localhost:9090) and query `drbear_http_requests_total`. The app's scrape endpoint is [localhost:8080/metrics](http://localhost:8080/metrics).

The API requires `DATABASE_URL`. Set `REDIS_URL` to enable caching and live events. Optional settings are `ADDR`, `STATIC_DIR`, and `SECURE_COOKIES`. Use `SECURE_COOKIES=true` when serving over HTTPS.
