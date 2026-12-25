import { useAlerts } from '../context/AlertsContext'
import { categoryInfo } from '../lib/categories'
import { formatCoord, formatDateTime } from '../lib/format'
import { Button, Card, Empty, EventBadge } from './ui'

export default function LiveFeed({ maxHeight = 'max-h-[28rem]' }: { maxHeight?: string }) {
  const { alerts, status, clearAlerts } = useAlerts()
  return (
    <Card
      title={
        <span className="flex items-center gap-2">
          Live alerts <ConnectionBadge />
        </span>
      }
      actions={alerts.length > 0 && <Button variant="secondary" className="!px-2 !py-1 text-xs" onClick={clearAlerts}>Clear</Button>}
    >
      {alerts.length === 0 ? (
        <Empty>
          {status === 'open'
            ? 'Waiting for events. Alerts appear here the moment a vehicle enters or exits a zone that has an alert rule.'
            : 'Connecting to the alert stream…'}
        </Empty>
      ) : (
        <ul className={`${maxHeight} space-y-2 overflow-y-auto pr-1`}>
          {alerts.map((a) => (
            <li key={a.event_id} className="rounded-lg border border-slate-200 p-3 text-sm">
              <div className="flex items-center justify-between gap-2">
                <span className="font-medium text-slate-900">{a.vehicle.vehicle_number}</span>
                <EventBadge type={a.event_type} />
              </div>
              <p className="mt-0.5 text-slate-700">
                {a.geofence.geofence_name}{' '}
                <span className="text-xs text-slate-500">({categoryInfo(a.geofence.category).label})</span>
              </p>
              <p className="text-xs text-slate-500">
                {a.vehicle.driver_name} · {formatDateTime(a.timestamp)} · {formatCoord(a.location.latitude)}, {formatCoord(a.location.longitude)}
              </p>
            </li>
          ))}
        </ul>
      )}
    </Card>
  )
}

export function ConnectionBadge() {
  const { status } = useAlerts()
  const map = {
    open: { dot: 'bg-emerald-500', text: 'Live' },
    connecting: { dot: 'bg-amber-400 animate-pulse', text: 'Connecting' },
    reconnecting: { dot: 'bg-red-500 animate-pulse', text: 'Reconnecting' },
  }[status]
  return (
    <span className="inline-flex items-center gap-1.5 rounded-full bg-slate-100 px-2 py-0.5 text-xs font-medium text-slate-600">
      <span className={`h-2 w-2 rounded-full ${map.dot}`} />
      {map.text}
    </span>
  )
}
