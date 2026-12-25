import { createContext, useCallback, useContext, useEffect, useMemo, useRef, useState, type ReactNode } from 'react'
import { WS_URL } from '../api/client'
import type { AlertMessage } from '../types'

export type SocketStatus = 'connecting' | 'open' | 'reconnecting'

interface AlertsState {
  status: SocketStatus
  /** Newest first, capped. */
  alerts: AlertMessage[]
  toasts: AlertMessage[]
  /** Increments for every alert received; use it to trigger data refreshes. */
  revision: number
  dismissToast: (eventId: string) => void
  clearAlerts: () => void
}

const AlertsContext = createContext<AlertsState | null>(null)

const MAX_ALERTS = 100
const MAX_TOASTS = 4
const TOAST_MS = 9000

export function AlertsProvider({ children }: { children: ReactNode }) {
  const [status, setStatus] = useState<SocketStatus>('connecting')
  const [alerts, setAlerts] = useState<AlertMessage[]>([])
  const [toasts, setToasts] = useState<AlertMessage[]>([])
  const [revision, setRevision] = useState(0)
  const timers = useRef(new Map<string, number>())

  const dismissToast = useCallback((eventId: string) => {
    setToasts((t) => t.filter((a) => a.event_id !== eventId))
    const handle = timers.current.get(eventId)
    if (handle !== undefined) {
      window.clearTimeout(handle)
      timers.current.delete(eventId)
    }
  }, [])

  useEffect(() => {
    let ws: WebSocket | null = null
    let retryTimer: number | undefined
    let attempt = 0
    let disposed = false

    const onAlert = (msg: AlertMessage) => {
      setAlerts((prev) => [msg, ...prev.filter((a) => a.event_id !== msg.event_id)].slice(0, MAX_ALERTS))
      setToasts((prev) => [msg, ...prev].slice(0, MAX_TOASTS))
      setRevision((r) => r + 1)
      timers.current.set(msg.event_id, window.setTimeout(() => dismissToast(msg.event_id), TOAST_MS))
    }

    const connect = () => {
      if (disposed) return
      setStatus(attempt === 0 ? 'connecting' : 'reconnecting')
      ws = new WebSocket(WS_URL)
      ws.onopen = () => {
        attempt = 0
        setStatus('open')
      }
      ws.onmessage = (e) => {
        try {
          onAlert(JSON.parse(e.data as string) as AlertMessage)
        } catch {
          console.warn('Ignoring malformed alert message', e.data)
        }
      }
      ws.onclose = () => {
        if (disposed) return
        setStatus('reconnecting')
        const delay = Math.min(1000 * 2 ** attempt, 15000)
        attempt += 1
        retryTimer = window.setTimeout(connect, delay)
      }
      ws.onerror = () => ws?.close()
    }

    connect()
    const pending = timers.current
    return () => {
      disposed = true
      window.clearTimeout(retryTimer)
      pending.forEach((h) => window.clearTimeout(h))
      pending.clear()
      ws?.close()
    }
  }, [dismissToast])

  const value = useMemo<AlertsState>(
    () => ({ status, alerts, toasts, revision, dismissToast, clearAlerts: () => setAlerts([]) }),
    [status, alerts, toasts, revision, dismissToast],
  )
  return <AlertsContext.Provider value={value}>{children}</AlertsContext.Provider>
}

export function useAlerts(): AlertsState {
  const ctx = useContext(AlertsContext)
  if (!ctx) throw new Error('useAlerts must be used inside <AlertsProvider>')
  return ctx
}
