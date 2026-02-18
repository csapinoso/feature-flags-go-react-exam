# Feature Flags — 30-Min Coding Exam (Scaffold)

This repo is a **scaffold** for a 30-minute coding exam. Candidates implement a small feature-flags app: **Go backend API** + **React** frontend + **Docker** for both.

📋 **Full instructions:** [EXAM.md](./EXAM.md)

## What’s in the scaffold
- **Backend:** Go app with a health check only; candidates add the flags API.
- **Frontend:** Vite + React app with placeholder UI; candidates add list, add, and toggle.
- **Docker:** Dockerfiles and `docker-compose.yml` are provided; once the API and frontend are implemented, `docker compose up --build` runs both.

## Running the scaffold (before completion)
- **Backend:** `cd backend && go run .` → http://localhost:8080 (health only).
- **Frontend:** `cd frontend && npm install && npm run dev` → http://localhost:5173.
- **Docker:** Complete the Dockerfiles and compose file, then `docker compose up --build`.

## Solution
A reference implementation is provided in the **`solution/`** directory (same structure: backend, frontend, docker-compose).
