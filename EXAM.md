# Feature Flags — 30-Minute Coding Exam

**Goal:** Build a minimal full-stack application for managing feature flags: a **Go backend API** and a **React** frontend that consumes it, both **containerized** with Docker.

---

## Requirements

### Backend (Go)
- Use the standard library (`net/http`). No frameworks required.
- **Endpoints:**
  - `GET /healthz` → JSON `{ "status": "ok" }` (already stubbed)
  - `GET /api/flags` → list all flags (array of `{ "key": string, "enabled": boolean }`)
  - `GET /api/flags/:key` → get one flag or 404
  - `POST /api/flags` → create flag; body: `{ "key": string, "enabled": boolean }`; return 201 and the created flag; 409 if key exists
  - `PATCH /api/flags/:key` → update `enabled`; body: `{ "enabled": boolean }`; return 200 and updated flag or 404
- Store flags **in memory** (e.g. a slice). No database needed.
- Use appropriate HTTP status codes: 200, 201, 400, 404, 409, 405.
- Enable **CORS** so the React app (e.g. `http://localhost:5173`) can call the API.

### Frontend (React)
- Use **Vite + React** (project is already scaffolded).
- **UI:**
  - Show a list of feature flags (key + enabled state).
  - Form to add a new flag (key + enabled checkbox).
  - Button to **toggle** a flag’s `enabled` state (PATCH).
- Call the backend API (use `VITE_API_BASE` or default `http://localhost:8080`).
- Handle loading and basic error display.

### Containers
- **Backend:** Dockerfile that builds the Go app and runs it (e.g. Alpine + binary, or `golang` image). Listen on `PORT` (default 8080).
- **Frontend:** Dockerfile that builds the React app (e.g. `npm run build`) and serves it (e.g. **nginx** or a simple static server). Pass `VITE_API_BASE` at build time so the app talks to the backend (e.g. `http://backend:8080` in Docker).
- **docker-compose.yml:** Define `backend` and `frontend` services, wire ports (e.g. 8080, 4173), and set `frontend` to depend on `backend`. Frontend build arg for API URL.

### Bonus 
- Make the ports on both frontend and backend, configurable instead of hardcoded

---

## Acceptance Criteria (for grading)
- [ ] `GET /healthz` returns 200 and `{ "status": "ok" }`.
- [ ] `GET /api/flags` returns JSON array of flags.
- [ ] `POST /api/flags` creates a flag and returns 201; duplicate key returns 409.
- [ ] `PATCH /api/flags/:key` updates `enabled` and returns 200; missing key returns 404.
- [ ] React app lists flags, adds new ones, and toggles enabled via the API.
- [ ] `docker compose up --build` runs both services; frontend in browser shows the app and can reach the backend.

---

## Time
**30 minutes.** Prioritize: backend API → frontend consumption → Docker. Skip extras (validation, tests, polish) if needed.

---

## Quick reference
- **Local backend:** `cd backend && go run .` (default port 8080).
- **Local frontend:** `cd frontend && npm i && npm run dev` (Vite default 5173). Set `VITE_API_BASE=http://localhost:8080` if needed.
- **With Docker:** `docker compose up --build`; open frontend at the port you mapped (e.g. 4173).
