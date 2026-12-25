import { api } from '../api/client'
import LiveFeed from '../components/LiveFeed'
import MapView from '../components/MapView'
import { Card, ErrorBanner, PageHeader } from '../components/ui'
import { useAlerts } from '../context/AlertsContext'
import { useFetch } from '../hooks/useFetch'
import { useVehicleStatuses } from '../hooks/useVehicleStatuses'
import { CATEGORIES } from '../lib/categories'
import { toMarkers } from '../lib/markers'

export default function Dashboard() {
  const { revision } = useAlerts()
  const geofences = useFetch(() => api.listGeofences(''), [])
  const vehicles = useFetch(() => api.listVehicles(), [])
  const { statuses } = useVehicleStatuses(vehicles.data?.vehicles, revision)

  const markers = toMarkers(vehicles.data?.vehicles, statuses)
  const insideCount = markers.filter((m) => m.inside).length

  return (
    <>
      <PageHeader title="Dashboard" subtitle="Live view of geofences and vehicles. Markers turn red when a vehicle is inside a geofence." />
      <div className="mb-4 space-y-2">
        <ErrorBanner message={geofences.error} onRetry={geofences.reload} />
        <ErrorBanner message={vehicles.error} onRetry={vehicles.reload} />
      </div>

      <div className="mb-4 grid grid-cols-2 gap-3 sm:grid-cols-4">
        <Stat label="Geofences" value={geofences.data?.total_count} />
        <Stat label="Vehicles" value={vehicles.data?.total_count} />
        <Stat label="Tracked on map" value={vehicles.data ? markers.length : undefined} />
        <Stat label="Inside a geofence" value={vehicles.data ? insideCount : undefined} />
      </div>

      <div className="grid gap-4 lg:grid-cols-3">
        <div className="space-y-3 lg:col-span-2">
          <MapView geofences={geofences.data?.geofences} vehicles={markers} className="h-[460px] lg:h-[560px]" />
          <Legend />
        </div>
        <LiveFeed maxHeight="max-h-[34rem]" />
      </div>
    </>
  )
}

function Stat({ label, value }: { label: string; value: number | undefined }) {
  return (
    <Card>
      <p className="text-xs font-medium text-slate-500">{label}</p>
      <p className="mt-1 text-2xl font-semibold text-slate-900">{value ?? '–'}</p>
    </Card>
  )
}

export function Legend() {
  return (
    <div className="flex flex-wrap gap-x-4 gap-y-1 text-xs text-slate-600">
      {CATEGORIES.map((c) => (
        <span key={c.value} className="inline-flex items-center gap-1.5">
          <span className="h-3 w-3 rounded-sm opacity-70" style={{ background: c.color }} /> {c.label}
        </span>
      ))}
      <span className="inline-flex items-center gap-1.5"><span className="h-3 w-3 rounded-full bg-green-600" /> Vehicle (outside)</span>
      <span className="inline-flex items-center gap-1.5"><span className="h-3 w-3 rounded-full bg-red-600" /> Vehicle (inside)</span>
    </div>
  )
}
