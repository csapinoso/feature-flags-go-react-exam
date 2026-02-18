import { useState } from 'react'
import { API_BASE } from './App'

export default function AddFlagForm({ onFlagCreated }) {
  const [key, setKey] = useState('')
  const [enabled, setEnabled] = useState(false)
  const [error, setError] = useState(null)
  const [submitting, setSubmitting] = useState(false)

  async function handleSubmit(e) {
    e.preventDefault()
    setError(null)
    setSubmitting(true)

    try {
      const res = await fetch(`${API_BASE}/api/flags`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ key, enabled }),
      })

      if (!res.ok) {
        const body = await res.json().catch(() => null)
        throw new Error(body?.error || `Request failed (${res.status})`)
      }

      setKey('')
      setEnabled(false)
      onFlagCreated?.()
    } catch (err) {
      setError(err.message)
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <>
      <form onSubmit={handleSubmit} className="add-form">
        <input
          type="text"
          placeholder="Flag key (e.g. dark-mode)"
          value={key}
          onChange={(e) => setKey(e.target.value)}
          required
        />
        <label>
          <input
            type="checkbox"
            checked={enabled}
            onChange={(e) => setEnabled(e.target.checked)}
          />
          Enabled
        </label>
        <button type="submit" disabled={submitting} className="btn btn-primary">
          {submitting ? 'Adding…' : 'Add Flag'}
        </button>
      </form>
      {error && <p className="error">{error}</p>}
    </>
  )
}
