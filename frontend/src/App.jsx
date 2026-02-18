import { useState } from 'react'
import FlagList from './FlagList'
import AddFlagForm from './AddFlagForm'

export const API_BASE = import.meta.env.VITE_API_BASE || 'http://localhost:8080'

export default function App() {
  const [refreshKey, setRefreshKey] = useState(0)

  return (
    <div className="app">
      <h1>Feature Flags</h1>
      <p className="subtitle">API: {API_BASE}</p>
      <AddFlagForm onFlagCreated={() => setRefreshKey((k) => k + 1)} />
      <FlagList refreshKey={refreshKey} />
    </div>
  )
}
