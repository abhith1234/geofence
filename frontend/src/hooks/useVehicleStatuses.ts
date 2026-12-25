import { useEffect, useState } from 'react'
import { api } from '../api/client'
import type { Vehicle, VehicleStatus } from '../types'

/**
 * Loads the current location + geofence status for each vehicle.
 * Re-runs when the vehicle list or `refreshKey` changes (e.g. after a live alert).
 */
export function useVehicleStatuses(vehicles: Vehicle[] | undefined, refreshKey: number) {
  const [statuses, setStatuses] = useState<Record<string, VehicleStatus>>({})
  const [loading, setLoading] = useState(false)

  useEffect(() => {
    if (!vehicles || vehicles.length === 0) {
      setStatuses({})
      return
    }
    let cancelled = false
    setLoading(true)
    Promise.all(vehicles.map((v) => api.getVehicleStatus(v.id).catch(() => null)))
      .then((results) => {
        if (cancelled) return
        const next: Record<string, VehicleStatus> = {}
        results.forEach((s) => {
          if (s) next[s.vehicle_id] = s
        })
        setStatuses(next)
      })
      .finally(() => !cancelled && setLoading(false))
    return () => {
      cancelled = true
    }
  }, [vehicles, refreshKey])

  return { statuses, loading }
}
