export type Category = 'delivery_zone' | 'restricted_zone' | 'toll_zone' | 'customer_area'
export type EventType = 'entry' | 'exit'
export type RuleEventType = 'entry' | 'exit' | 'both'

/** [latitude, longitude] */
export type LatLng = [number, number]

export interface Geofence {
  id: string
  name: string
  description: string
  coordinates: LatLng[]
  category: Category
  created_at: string
}

export interface Vehicle {
  id: string
  vehicle_number: string
  driver_name: string
  vehicle_type: string
  phone: string
  status: string
  created_at: string
}

export interface VehicleStatus {
  vehicle_id: string
  vehicle_number: string
  current_location: { latitude: number; longitude: number; timestamp: string } | null
  current_geofences: { geofence_id: string; geofence_name: string; category: Category }[]
}

export interface LocationUpdateResult {
  vehicle_id: string
  location_updated: boolean
  current_geofences: { geofence_id: string; geofence_name: string; status: string }[]
}

export interface AlertRule {
  alert_id: string
  geofence_id: string
  geofence_name: string
  vehicle_id: string | null
  vehicle_number: string | null
  event_type: RuleEventType
  status: string
  created_at: string
}

export interface Violation {
  id: string
  vehicle_id: string
  vehicle_number: string
  geofence_id: string
  geofence_name: string
  event_type: EventType
  latitude: number
  longitude: number
  timestamp: string
}

/** Message pushed over the WebSocket. */
export interface AlertMessage {
  event_id: string
  event_type: EventType
  timestamp: string
  vehicle: { vehicle_id: string; vehicle_number: string; driver_name: string }
  geofence: { geofence_id: string; geofence_name: string; category: Category }
  location: { latitude: number; longitude: number }
}

export interface HistoryFilters {
  vehicle_id?: string
  geofence_id?: string
  start_date?: string
  end_date?: string
  limit?: number
  offset?: number
}
