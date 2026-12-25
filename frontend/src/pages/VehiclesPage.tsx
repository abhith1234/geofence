import { useMemo, useState, type FormEvent } from 'react'
import { api } from '../api/client'
import MapView from '../components/MapView'
import { Button, Card, CategoryBadge, Empty, ErrorBanner, Field, Input, Loading, PageHeader, Select, SuccessBanner } from '../components/ui'
import { useAlerts } from '../context/AlertsContext'
import { useFetch } from '../hooks/useFetch'
import { useVehicleStatuses } from '../hooks/useVehicleStatuses'
import { formatCoord, formatDateTime, localInputToISO, round6, toLocalInputValue } from '../lib/format'
import { toMarkers } from '../lib/markers'
import type { LatLng, LocationUpdateResult } from '../types'
import { Legend } from './Dashboard'

const VEHICLE_TYPES = ['truck', 'car', 'van', 'motorcycle', 'bus']

export default function VehiclesPage() {
  const { revision } = useAlerts()
  const geofences = useFetch(() => api.listGeofences(''), [])
  const vehicles = useFetch(() => api.listVehicles(), [])
  const [statusKey, setStatusKey] = useState(0)
  const { statuses, loading: statusLoading } = useVehicleStatuses(vehicles.data?.vehicles, revision + statusKey)

  // register form
  const [number, setNumber] = useState('')
  const [driver, setDriver] = useState('')
  const [type, setType] = useState('truck')
  const [phone, setPhone] = useState('')
  const [regBusy, setRegBusy] = useState(false)
  const [regError, setRegError] = useState<string | null>(null)
  const [regOk, setRegOk] = useState<string | null>(null)

  // location form
  const [vehicleId, setVehicleId] = useState('')
  const [lat, setLat] = useState('')
  const [lng, setLng] = useState('')
  const [when, setWhen] = useState(toLocalInputValue())
  const [locBusy, setLocBusy] = useState(false)
  const [locError, setLocError] = useState<string | null>(null)
  const [locResult, setLocResult] = useState<LocationUpdateResult | null>(null)

  const picked: LatLng | null = useMemo(() => {
    const a = Number(lat), b = Number(lng)
    return lat !== '' && lng !== '' && Number.isFinite(a) && Number.isFinite(b) ? [a, b] : null
  }, [lat, lng])

  const markers = toMarkers(vehicles.data?.vehicles, statuses, vehicleId)

  async function register(e: FormEvent) {
    e.preventDefault()
    setRegError(null)
    setRegOk(null)
    if (!number.trim() || !driver.trim() || !phone.trim()) return setRegError('Vehicle number, driver name and phone are all required.')
    setRegBusy(true)
    try {
      const v = await api.createVehicle({ vehicle_number: number.trim(), driver_name: driver.trim(), vehicle_type: type, phone: phone.trim() })
      setRegOk(`Vehicle ${v.vehicle_number} registered.`)
      setNumber(''); setDriver(''); setPhone('')
      setVehicleId(v.id)
      vehicles.reload()
    } catch (err) {
      setRegError(err instanceof Error ? err.message : 'Failed to register vehicle')
    } finally {
      setRegBusy(false)
    }
  }

  async function sendLocation(e: FormEvent) {
    e.preventDefault()
    setLocError(null)
    setLocResult(null)
    if (!vehicleId) return setLocError('Select a vehicle first.')
    if (!picked) return setLocError('Click the map or enter a valid latitude and longitude.')
    if (picked[0] < -90 || picked[0] > 90) return setLocError('Latitude must be between -90 and 90.')
    if (picked[1] < -180 || picked[1] > 180) return setLocError('Longitude must be between -180 and 180.')
    const timestamp = localInputToISO(when)
    if (!timestamp) return setLocError('Please choose a valid date and time.')
    setLocBusy(true)
    try {
      setLocResult(await api.updateLocation({ vehicle_id: vehicleId, latitude: picked[0], longitude: picked[1], timestamp }))
      setStatusKey((k) => k + 1)
    } catch (err) {
      setLocError(err instanceof Error ? err.message : 'Failed to update location')
    } finally {
      setLocBusy(false)
    }
  }

  return (
    <>
      <PageHeader title="Vehicles" subtitle="Register vehicles, then click the map to move them and watch geofence status update." />
      <div className="grid gap-4 lg:grid-cols-5">
        <div className="space-y-3 lg:col-span-3">
          <MapView
            geofences={geofences.data?.geofences}
            vehicles={markers}
            picked={picked}
            onMapClick={([a, b]) => { setLat(String(round6(a))); setLng(String(round6(b))); setLocResult(null) }}
            onVehicleClick={setVehicleId}
            cursor="crosshair"
            className="h-[420px] lg:h-[520px]"
          />
          <Legend />
          <ErrorBanner message={geofences.error} onRetry={geofences.reload} />
        </div>

        <div className="space-y-4 lg:col-span-2">
          <Card title="Update location">
            <form onSubmit={sendLocation} className="space-y-3">
              <Field label="Vehicle *">
                <Select value={vehicleId} onChange={(e) => { setVehicleId(e.target.value); setLocResult(null) }}>
                  <option value="">Select a vehicle…</option>
                  {vehicles.data?.vehicles.map((v) => <option key={v.id} value={v.id}>{v.vehicle_number} — {v.driver_name}</option>)}
                </Select>
              </Field>
              <div className="grid grid-cols-2 gap-3">
                <Field label="Latitude *"><Input inputMode="decimal" value={lat} onChange={(e) => setLat(e.target.value)} placeholder="37.7799" /></Field>
                <Field label="Longitude *"><Input inputMode="decimal" value={lng} onChange={(e) => setLng(e.target.value)} placeholder="-122.4144" /></Field>
              </div>
              <Field label="Timestamp *">
                <div className="flex gap-2">
                  <Input type="datetime-local" value={when} onChange={(e) => setWhen(e.target.value)} />
                  <Button type="button" variant="secondary" onClick={() => setWhen(toLocalInputValue())}>Now</Button>
                </div>
              </Field>
              <p className="text-xs text-slate-500">Tip: click anywhere on the map to fill in the coordinates.</p>
              <ErrorBanner message={locError} />
              <Button type="submit" loading={locBusy} className="w-full">Send location</Button>
            </form>
            {locResult && (
              <div className="mt-3 rounded-lg border border-slate-200 bg-slate-50 p-3 text-sm">
                <p className="font-medium text-slate-900">Location updated</p>
                {locResult.current_geofences.length === 0 ? (
                  <p className="text-slate-600">Not inside any geofence.</p>
                ) : (
                  <>
                    <p className="text-slate-600">Currently inside:</p>
                    <ul className="mt-1 list-inside list-disc text-slate-800">
                      {locResult.current_geofences.map((g) => <li key={g.geofence_id}>{g.geofence_name}</li>)}
                    </ul>
                  </>
                )}
              </div>
            )}
          </Card>

          <Card title="Register vehicle">
            <form onSubmit={register} className="space-y-3">
              <Field label="Vehicle number *"><Input value={number} onChange={(e) => setNumber(e.target.value)} placeholder="KA-01-AB-1234" /></Field>
              <Field label="Driver name *"><Input value={driver} onChange={(e) => setDriver(e.target.value)} placeholder="John Doe" /></Field>
              <div className="grid grid-cols-2 gap-3">
                <Field label="Type *">
                  <Select value={type} onChange={(e) => setType(e.target.value)}>
                    {VEHICLE_TYPES.map((t) => <option key={t} value={t} className="capitalize">{t}</option>)}
                  </Select>
                </Field>
                <Field label="Phone *"><Input type="tel" value={phone} onChange={(e) => setPhone(e.target.value)} placeholder="+1234567890" /></Field>
              </div>
              <ErrorBanner message={regError} />
              <SuccessBanner message={regOk} />
              <Button type="submit" loading={regBusy} className="w-full">Register vehicle</Button>
            </form>
          </Card>
        </div>
      </div>

      <Card className="mt-4" title={`Registered vehicles${vehicles.data ? ` (${vehicles.data.total_count})` : ''}`}
        actions={statusLoading ? <span className="text-xs text-slate-400">Refreshing locations…</span> : undefined}>
        <ErrorBanner message={vehicles.error} onRetry={vehicles.reload} />
        {vehicles.loading && !vehicles.data ? (
          <Loading />
        ) : vehicles.data && vehicles.data.vehicles.length === 0 ? (
          <Empty>No vehicles registered yet.</Empty>
        ) : (
          <div className="overflow-x-auto">
            <table className="w-full text-left text-sm">
              <thead className="text-xs uppercase text-slate-500">
                <tr><th className="py-2 pr-4">Vehicle</th><th className="pr-4">Driver</th><th className="pr-4">Type</th><th className="pr-4">Last location</th><th>Inside geofences</th></tr>
              </thead>
              <tbody className="divide-y divide-slate-100">
                {vehicles.data?.vehicles.map((v) => {
                  const s = statuses[v.id]
                  return (
                    <tr key={v.id} onClick={() => setVehicleId(v.id)} className={`cursor-pointer hover:bg-slate-50 ${v.id === vehicleId ? 'bg-indigo-50' : ''}`}>
                      <td className="py-2 pr-4 font-medium text-slate-900">{v.vehicle_number}<div className="font-mono text-xs font-normal text-slate-400">{v.id}</div></td>
                      <td className="pr-4">{v.driver_name}<div className="text-xs text-slate-500">{v.phone}</div></td>
                      <td className="pr-4 capitalize">{v.vehicle_type}</td>
                      <td className="pr-4 text-slate-600">
                        {s?.current_location
                          ? <>{formatCoord(s.current_location.latitude)}, {formatCoord(s.current_location.longitude)}<div className="text-xs text-slate-500">{formatDateTime(s.current_location.timestamp)}</div></>
                          : <span className="text-slate-400">{s ? 'No location yet' : '…'}</span>}
                      </td>
                      <td>
                        {s?.current_geofences.length
                          ? <div className="flex flex-wrap gap-1">{s.current_geofences.map((g) => (
                              <span key={g.geofence_id} className="inline-flex items-center gap-1 text-xs">{g.geofence_name} <CategoryBadge category={g.category} /></span>
                            ))}</div>
                          : <span className="text-slate-400">—</span>}
                      </td>
                    </tr>
                  )
                })}
              </tbody>
            </table>
          </div>
        )}
      </Card>
    </>
  )
}
