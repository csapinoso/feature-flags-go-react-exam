import { useState, useEffect } from 'react'
import { API_BASE } from './App'

export default function FlagList({ refreshKey }) {
  const [flags, setFlags] = useState([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState(null)
  const [togglingKey, setTogglingKey] = useState(null)

  useEffect(() => {
    setLoading(true)
    setError(null)
    fetch(`${API_BASE}/api/flags`)
      .then((res) => {
        if (!res.ok) throw new Error(`Failed to load flags (${res.status})`)
        return res.json()
      })
      .then((data) => setFlags(data))
      .catch((err) => setError(err.message))
      .finally(() => setLoading(false))
  }, [refreshKey])

  async function handleToggle(flag) {
    setTogglingKey(flag.key)
    try {
      const res = await fetch(`${API_BASE}/api/flags/${flag.key}`, {
        method: 'PATCH',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ enabled: !flag.enabled }),
      })
      if (!res.ok) {
        const body = await res.json().catch(() => null)
        throw new Error(body?.error || `Toggle failed (${res.status})`)
      }
      const updated = await res.json()
      setFlags((prev) =>
        prev.map((f) => (f.key === updated.key ? updated : f))
      )
    } catch (err) {
      setError(err.message)
    } finally {
      setTogglingKey(null)
    }
  }

  if (loading) return <p className="loading">Loading flags…</p>
  if (error) return <p className="error">{error}</p>

  if (flags.length === 0) {
    return <p className="empty-state">No flags yet. Add one above.</p>
  }

  return (
    <table className="flag-table">
      <thead>
        <tr>
          <th>Key</th>
          <th>Status</th>
          <th>Action</th>
        </tr>
      </thead>
      <tbody>
        {flags.map((flag) => (
          <tr key={flag.key}>
            <td className="flag-key">{flag.key}</td>
            <td>
              <span className={`badge ${flag.enabled ? 'badge-on' : 'badge-off'}`}>
                {flag.enabled ? 'ON' : 'OFF'}
              </span>
            </td>
            <td>
              <button
                className="btn-toggle"
                disabled={togglingKey === flag.key}
                onClick={() => handleToggle(flag)}
              >
                {togglingKey === flag.key
                  ? 'Toggling…'
                  : flag.enabled
                    ? 'Disable'
                    : 'Enable'}
              </button>
            </td>
          </tr>
        ))}
      </tbody>
    </table>
  )
}
