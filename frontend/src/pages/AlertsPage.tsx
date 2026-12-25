import { useState, type FormEvent } from 'react'
import { api } from '../api/client'
import LiveFeed from '../components/LiveFeed'
import { Button, Card, Empty, ErrorBanner, EventBadge, Field, Loading, PageHeader, Select, SuccessBanner } from '../components/ui'
import { useFetch } from '../hooks/useFetch'
import { formatDateTime } from '../lib/format'
import type { RuleEventType } from '../types'

export default function AlertsPage() {
  const geofences = useFetch(() => api.listGeofences(''), [])
  const vehicles = useFetch(() => api.listVehicles(), [])
  const rules = useFetch(() => api.listAlerts(), [])

  const [geofenceId, setGeofenceId] = useState('')
  const [vehicleId, setVehicleId] = useState('')
  const [eventType, setEventType] = useState<RuleEventType>('entry')
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const [success, setSuccess] = useState<string | null>(null)

  async function submit(e: FormEvent) {
    e.preventDefault()
    setError(null)
    setSuccess(null)
    if (!geofenceId) return setError('Select the geofence to monitor.')
    setBusy(true)
    try {
      await api.configureAlert({ geofence_id: geofenceId, vehicle_id: vehicleId || undefined, event_type: eventType })
      setSuccess('Alert rule created. It is active immediately.')
      rules.reload()
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to create alert rule')
    } finally {
      setBusy(false)
    }
  }

  const noData = geofences.data?.geofences.length === 0

  return (
    <>
      <PageHeader title="Alerts" subtitle="Choose which vehicle events should trigger a real-time notification." />
      <div className="grid gap-4 lg:grid-cols-5">
        <div className="space-y-4 lg:col-span-2">
          <Card title="Configure alert rule">
            <ErrorBanner message={geofences.error ?? vehicles.error} onRetry={() => { geofences.reload(); vehicles.reload() }} />
            {noData && <Empty>Create a geofence first, then come back to set up alerts.</Empty>}
            <form onSubmit={submit} className="space-y-3">
              <Field label="Geofence *">
                <Select value={geofenceId} onChange={(e) => setGeofenceId(e.target.value)} disabled={geofences.loading}>
                  <option value="">Select a geofence…</option>
                  {geofences.data?.geofences.map((g) => <option key={g.id} value={g.id}>{g.name}</option>)}
                </Select>
              </Field>
              <Field label="Vehicle" hint="Leave as “All vehicles” to apply the rule to every vehicle.">
                <Select value={vehicleId} onChange={(e) => setVehicleId(e.target.value)} disabled={vehicles.loading}>
                  <option value="">All vehicles</option>
                  {vehicles.data?.vehicles.map((v) => <option key={v.id} value={v.id}>{v.vehicle_number} — {v.driver_name}</option>)}
                </Select>
              </Field>
              <Field label="Alert when a vehicle… *">
                <Select value={eventType} onChange={(e) => setEventType(e.target.value as RuleEventType)}>
                  <option value="entry">enters the geofence</option>
                  <option value="exit">exits the geofence</option>
                  <option value="both">enters or exits</option>
                </Select>
              </Field>
              <ErrorBanner message={error} />
              <SuccessBanner message={success} />
              <Button type="submit" loading={busy} disabled={noData} className="w-full">Create alert rule</Button>
            </form>
          </Card>
        </div>
        <div className="lg:col-span-3">
          <LiveFeed maxHeight="max-h-[22rem]" />
        </div>
      </div>

      <Card className="mt-4" title={`Configured alert rules${rules.data ? ` (${rules.data.total_count})` : ''}`}>
        <ErrorBanner message={rules.error} onRetry={rules.reload} />
        {rules.loading && !rules.data ? (
          <Loading />
        ) : rules.data && rules.data.alerts.length === 0 ? (
          <Empty>No alert rules yet. Without a rule, vehicle movements are recorded in History but won't send live alerts.</Empty>
        ) : (
          <div className="overflow-x-auto">
            <table className="w-full text-left text-sm">
              <thead className="text-xs uppercase text-slate-500">
                <tr><th className="py-2 pr-4">Geofence</th><th className="pr-4">Vehicle</th><th className="pr-4">Event</th><th className="pr-4">Status</th><th>Created</th></tr>
              </thead>
              <tbody className="divide-y divide-slate-100">
                {rules.data?.alerts.map((r) => (
                  <tr key={r.alert_id}>
                    <td className="py-2 pr-4 font-medium text-slate-900">{r.geofence_name}<div className="font-mono text-xs font-normal text-slate-400">{r.alert_id}</div></td>
                    <td className="pr-4">{r.vehicle_number ?? <span className="text-slate-500">All vehicles</span>}</td>
                    <td className="pr-4"><EventBadge type={r.event_type} /></td>
                    <td className="pr-4"><span className="rounded-full bg-emerald-100 px-2 py-0.5 text-xs font-medium capitalize text-emerald-800">{r.status}</span></td>
                    <td className="whitespace-nowrap text-slate-500">{formatDateTime(r.created_at)}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </Card>
    </>
  )
}
