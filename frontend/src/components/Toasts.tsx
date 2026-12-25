import { useAlerts } from '../context/AlertsContext'
import { categoryInfo } from '../lib/categories'
import { formatCoord, formatDateTime } from '../lib/format'

export default function Toasts() {
  const { toasts, dismissToast } = useAlerts()
  return (
    <div className="pointer-events-none fixed right-4 top-16 z-[1000] flex w-[22rem] max-w-[calc(100vw-2rem)] flex-col gap-2">
      {toasts.map((a) => {
        const restricted = a.geofence.category === 'restricted_zone'
        return (
          <div
            key={a.event_id}
            role="alert"
            className={`pointer-events-auto rounded-xl border-l-4 bg-white p-3 shadow-lg ring-1 ring-slate-200 ${
              restricted ? 'border-red-600' : a.event_type === 'entry' ? 'border-amber-500' : 'border-sky-500'
            }`}
          >
            <div className="flex items-start justify-between gap-2">
              <p className="text-sm font-semibold text-slate-900">
                {restricted && a.event_type === 'entry' ? '🚨 ' : ''}
                {a.vehicle.vehicle_number}{' '}
                <span className={a.event_type === 'entry' ? 'text-rose-600' : 'text-sky-600'}>
                  {a.event_type === 'entry' ? 'entered' : 'exited'}
                </span>{' '}
                {a.geofence.geofence_name}
              </p>
              <button onClick={() => dismissToast(a.event_id)} aria-label="Dismiss" className="text-slate-400 hover:text-slate-700">✕</button>
            </div>
            <p className="mt-1 text-xs text-slate-600">
              {categoryInfo(a.geofence.category).label} · Driver {a.vehicle.driver_name}
            </p>
            <p className="text-xs text-slate-500">
              {formatDateTime(a.timestamp)} · {formatCoord(a.location.latitude)}, {formatCoord(a.location.longitude)}
            </p>
          </div>
        )
      })}
    </div>
  )
}
