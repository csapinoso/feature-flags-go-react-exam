/**
 * Feature Flags — Exam scaffold
 * TODO: Consume the backend API (VITE_API_BASE or http://localhost:8080)
 * - GET /api/flags → list flags in a table (key, enabled)
 * - POST /api/flags → form to add a new flag (key + enabled checkbox)
 * - PATCH /api/flags/:key → button to toggle "enabled" for each flag
 * Show loading state and basic error messages.
 */
const API_BASE = import.meta.env.VITE_API_BASE || 'http://localhost:8080'

export default function App() {
  return (
    <div style={{ fontFamily: 'system-ui, sans-serif', padding: 16 }}>
      <h2>Feature Flags</h2>
      <p><small>API base: {API_BASE}</small></p>
      <p>TODO: List flags, add new flag, toggle enabled.</p>
    </div>
  )
}
