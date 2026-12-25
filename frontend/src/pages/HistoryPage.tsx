import { useState } from 'react'
import { api } from '../api/client'
import { Button, Card, Empty, ErrorBanner, EventBadge, Field, Input, Loading, PageHeader, Select } from '../components/ui'
import { useFetch } from '../hooks/useFetch'
import { formatCoord, formatDateTime, localInputToISO } from '../lib/format'

const PAGE_SIZE = 20

export default function HistoryPage() {
  const geofences = useFetch(() => api.listGeofences(''), [])
  const vehicles = useFetch(() => api.listVehicles(), [])

  // Draft filters (edited in the form) vs applied filters (used for the query).
  const [draft, setDraft] = useState({ vehicle: '', geofence: '', start: '', end: '' })
  const [applied, setApplied] = useState(draft)
  const [page, setPage] = useState(0)
  const [filterError, setFilterError] = useState<string | null>(null)

  const history = useFetch(
    () =>
      api.history({
        vehicle_id: applied.vehicle,
        geofence_id: applied.geofence,
        start_date: localInputToISO(applied.start) || undefined,
        end_date: localInputToISO(applied.end) || undefined,
        limit: PAGE_SIZE,
        offset: page * PAGE_SIZE,
      }),
    [applied, page],
  )

  const total = history.data?.total_count ?? 0
  const pageCount = Math.max(1, Math.ceil(total / PAGE_SIZE))

  function apply() {
    if (draft.start && draft.end && new Date(draft.start) > new Date(draft.end)) {
      return setFilterError('The start date must be before the end date.')
    }
    setFilterError(null)
    setPage(0)
    setApplied(draft)
  }

  function reset() {
    const empty = { vehicle: '', geofence: '', start: '', end: '' }
    setDraft(empty)
    setApplied(empty)
    setFilterError(null)
    setPage(0)
  }

  return (
    <>
      <PageHeader title="Violation history" subtitle="Every geofence entry and exit event, newest first." />
      <Card className="mb-4">
        <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-4">
          <Field label="Vehicle">
            <Select value={draft.vehicle} onChange={(e) => setDraft({ ...draft, vehicle: e.target.value })}>
              <option value="">All vehicles</option>
              {vehicles.data?.vehicles.map((v) => <option key={v.id} value={v.id}>{v.vehicle_number}</option>)}
            </Select>
          </Field>
          <Field label="Geofence">
            <Select value={draft.geofence} onChange={(e) => setDraft({ ...draft, geofence: e.target.value })}>
              <option value="">All geofences</option>
              {geofences.data?.geofences.map((g) => <option key={g.id} value={g.id}>{g.name}</option>)}
            </Select>
          </Field>
          <Field label="From"><Input type="datetime-local" value={draft.start} onChange={(e) => setDraft({ ...draft, start: e.target.value })} /></Field>
          <Field label="To"><Input type="datetime-local" value={draft.end} onChange={(e) => setDraft({ ...draft, end: e.target.value })} /></Field>
        </div>
        <div className="mt-3 space-y-2">
          <ErrorBanner message={filterError} />
          <div className="flex gap-2">
            <Button onClick={apply}>Apply filters</Button>
            <Button variant="secondary" onClick={reset}>Reset</Button>
          </div>
        </div>
      </Card>

      <Card title={`Events${history.data ? ` (${total})` : ''}`} actions={history.loading && history.data ? <span className="text-xs text-slate-400">Updating…</span> : undefined}>
        <ErrorBanner message={history.error} onRetry={history.reload} />
        {history.loading && !history.data ? (
          <Loading />
        ) : history.data && history.data.violations.length === 0 ? (
          <Empty>No events match these filters.</Empty>
        ) : (
          <div className="overflow-x-auto">
            <table className="w-full text-left text-sm">
              <thead className="text-xs uppercase text-slate-500">
                <tr><th className="py-2 pr-4">Time</th><th className="pr-4">Vehicle</th><th className="pr-4">Geofence</th><th className="pr-4">Event</th><th>Location</th></tr>
              </thead>
              <tbody className="divide-y divide-slate-100">
                {history.data?.violations.map((v) => (
                  <tr key={v.id}>
                    <td className="whitespace-nowrap py-2 pr-4 text-slate-600">{formatDateTime(v.timestamp)}</td>
                    <td className="pr-4 font-medium text-slate-900">{v.vehicle_number}</td>
                    <td className="pr-4">{v.geofence_name}</td>
                    <td className="pr-4"><EventBadge type={v.event_type} /></td>
                    <td className="whitespace-nowrap text-slate-500">{formatCoord(v.latitude)}, {formatCoord(v.longitude)}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}

        {total > PAGE_SIZE && (
          <div className="mt-4 flex items-center justify-between">
            <Button variant="secondary" disabled={page === 0 || history.loading} onClick={() => setPage((p) => p - 1)}>← Previous</Button>
            <span className="text-sm text-slate-600">Page {page + 1} of {pageCount}</span>
            <Button variant="secondary" disabled={page + 1 >= pageCount || history.loading} onClick={() => setPage((p) => p + 1)}>Next →</Button>
          </div>
        )}
      </Card>
    </>
  )
}
