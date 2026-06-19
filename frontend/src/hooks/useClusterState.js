import { useState, useEffect, useRef, useCallback } from 'react'

const API = import.meta.env.VITE_CONTROL_API || 'http://localhost:9000'

export function useClusterState(intervalMs = 200) {
  const [state, setState] = useState(null)
  const [error, setError] = useState(null)
  const prevStateRef = useRef(null)

  const fetchState = useCallback(async () => {
    try {
      const res = await fetch(`${API}/cluster-state`)
      if (!res.ok) throw new Error(`HTTP ${res.status}`)
      const data = await res.json()
      setState(data)
      prevStateRef.current = data
      setError(null)
    } catch (e) {
      setError(e.message)
    }
  }, [])

  useEffect(() => {
    fetchState()
    const id = setInterval(fetchState, intervalMs)
    return () => clearInterval(id)
  }, [fetchState, intervalMs])

  return { state, error, prevState: prevStateRef.current }
}

export const API_BASE = API
