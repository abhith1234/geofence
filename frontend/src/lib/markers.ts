import type { VehicleMarker } from '../components/MapView'
import type { Vehicle, VehicleStatus } from '../types'

export function toMarkers(
  vehicles: Vehicle[] | undefined,
  statuses: Record<string, VehicleStatus>,
  selectedId?: string | null,
): VehicleMarker[] {
  const out: VehicleMarker[] = []
  for (const v of vehicles ?? []) {
    const loc = statuses[v.id]?.current_location
    if (!loc) continue
    out.push({
      id: v.id,
      label: `${v.vehicle_number} · ${v.driver_name}`,
      position: [loc.latitude, loc.longitude],
      inside: (statuses[v.id]?.current_geofences.length ?? 0) > 0,
      selected: v.id === selectedId,
    })
  }
  return out
}
