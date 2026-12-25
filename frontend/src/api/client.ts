import type {
  AlertRule, Category, Geofence, HistoryFilters, LatLng, LocationUpdateResult,
  RuleEventType, Vehicle, VehicleStatus, Violation,
} from '../types'

const BASE = ((import.meta.env.VITE_API_URL as string | undefined) ?? 'http://localhost:8080').replace(/\/$/, '')

export const WS_URL =
  (import.meta.env.VITE_WS_URL as string | undefined) ?? `${BASE.replace(/^http/, 'ws')}/ws/alerts`

export class ApiError extends Error {
  readonly status: number
  constructor(message: string, status: number) {
    super(message)
    this.name = 'ApiError'
    this.status = status
  }
}

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  let res: Response
  try {
    res = await fetch(`${BASE}${path}`, {
      ...init,
      headers: { 'Content-Type': 'application/json', ...init?.headers },
    })
  } catch {
    throw new ApiError('Cannot reach the server. Check that the backend is running and try again.', 0)
  }
  let body: unknown = null
  try {
    body = await res.json()
  } catch {
    /* non-JSON body */
  }
  if (!res.ok) {
    const message = (body as { error?: string } | null)?.error ?? `Request failed (${res.status})`
    throw new ApiError(message, res.status)
  }
  return body as T
}

function query(params: Record<string, string | number | undefined>): string {
  const sp = new URLSearchParams()
  for (const [k, v] of Object.entries(params)) {
    if (v !== undefined && v !== '') sp.set(k, String(v))
  }
  const s = sp.toString()
  return s ? `?${s}` : ''
}

const json = (body: unknown): RequestInit => ({ method: 'POST', body: JSON.stringify(body) })

export const api = {
  listGeofences: (category?: Category | '') =>
    request<{ geofences: Geofence[]; total_count: number }>(`/geofences${query({ category, limit: 500 })}`),

  createGeofence: (b: { name: string; description: string; coordinates: LatLng[]; category: Category }) =>
    request<{ id: string; name: string; status: string }>('/geofences', json(b)),

  listVehicles: () => request<{ vehicles: Vehicle[]; total_count: number }>(`/vehicles${query({ limit: 500 })}`),

  createVehicle: (b: { vehicle_number: string; driver_name: string; vehicle_type: string; phone: string }) =>
    request<{ id: string; vehicle_number: string; status: string }>('/vehicles', json(b)),

  updateLocation: (b: { vehicle_id: string; latitude: number; longitude: number; timestamp: string }) =>
    request<LocationUpdateResult>('/vehicles/location', json(b)),

  getVehicleStatus: (vehicleId: string) =>
    request<VehicleStatus>(`/vehicles/location/${encodeURIComponent(vehicleId)}`),

  configureAlert: (b: { geofence_id: string; vehicle_id?: string; event_type: RuleEventType }) =>
    request<AlertRule>('/alerts/configure', json(b)),

  listAlerts: () => request<{ alerts: AlertRule[]; total_count: number }>(`/alerts${query({ limit: 500 })}`),

  history: (f: HistoryFilters) =>
    request<{ violations: Violation[]; total_count: number }>(`/violations/history${query({ ...f })}`),
}
