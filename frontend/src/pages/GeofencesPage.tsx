import { useMemo, useState, type FormEvent } from 'react'
import { api } from '../api/client'
import MapView from '../components/MapView'
import { Button, Card, CategoryBadge, Empty, ErrorBanner, Field, Input, Loading, PageHeader, Select, SuccessBanner, Textarea } from '../components/ui'
import { useFetch } from '../hooks/useFetch'
import { CATEGORIES } from '../lib/categories'
import { parseCoordinates, pointsToText, round6 } from '../lib/format'
import type { Category, LatLng } from '../types'
import { Legend } from './Dashboard'

export default function GeofencesPage() {
  const [filter, setFilter] = useState<Category | ''>('')
  const list = useFetch(() => api.listGeofences(filter), [filter])
  const [highlight, setHighlight] = useState<string | null>(null)

  const [name, setName] = useState('')
  const [description, setDescription] = useState('')
  const [category, setCategory] = useState<Category>('delivery_zone')
  const [coordText, setCoordText] = useState('')
  const [drawing, setDrawing] = useState(true)
  const [submitting, setSubmitting] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const [success, setSuccess] = useState<string | null>(null)

  const parsed = useMemo(() => parseCoordinates(coordText), [coordText])

  const addPoint = ([lat, lng]: LatLng) => {
    if (!drawing) return
    setCoordText((t) => `${t.trim() ? t.replace(/\s+$/, '') + '\n' : ''}${round6(lat)}, ${round6(lng)}`)
  }

  const undo = () => setCoordText(pointsToText(parsed.points.slice(0, -1)))
  const reset = () => {
    setName('')
    setDescription('')
    setCoordText('')
    setCategory('delivery_zone')
  }

  async function submit(e: FormEvent) {
    e.preventDefault()
    setError(null)
    setSuccess(null)
    if (!name.trim()) return setError('Please enter a name for the geofence.')
    if (parsed.invalidLines.length > 0) {
      return setError(`Could not read coordinates on line ${parsed.invalidLines.join(', ')}. Use the format: latitude, longitude`)
    }
    const pts = [...parsed.points]
    if (pts.length < 3) return setError('A geofence needs at least 3 points. Click on the map or type coordinates.')
    const first = pts[0]
    const last = pts[pts.length - 1]
    if (first[0] !== last[0] || first[1] !== last[1]) pts.push(first) // close the ring automatically

    setSubmitting(true)
    try {
      const created = await api.createGeofence({ name: name.trim(), description: description.trim(), coordinates: pts, category })
      setSuccess(`Geofence “${created.name}” created.`)
      reset()
      setHighlight(created.id)
      list.reload()
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to create geofence')
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <>
      <PageHeader title="Geofences" subtitle="Draw a boundary on the map or enter coordinates, then pick a category." />
      <div className="grid gap-4 lg:grid-cols-5">
        <div className="space-y-3 lg:col-span-3">
          <MapView
            geofences={list.data?.geofences}
            draft={parsed.points}
            highlightId={highlight}
            onMapClick={addPoint}
            cursor={drawing ? 'crosshair' : undefined}
            className="h-[420px] lg:h-[520px]"
          />
          <Legend />
        </div>

        <div className="space-y-4 lg:col-span-2">
          <Card title="New geofence">
            <form onSubmit={submit} className="space-y-3">
              <Field label="Name *">
                <Input value={name} onChange={(e) => setName(e.target.value)} placeholder="Downtown Delivery Zone" />
              </Field>
              <Field label="Description">
                <Input value={description} onChange={(e) => setDescription(e.target.value)} placeholder="Main delivery area" />
              </Field>
              <Field label="Category *">
                <Select value={category} onChange={(e) => setCategory(e.target.value as Category)}>
                  {CATEGORIES.map((c) => <option key={c.value} value={c.value}>{c.label}</option>)}
                </Select>
              </Field>
              <Field
                label={`Coordinates (${parsed.points.length} point${parsed.points.length === 1 ? '' : 's'})`}
                hint="One “latitude, longitude” pair per line, or click the map. The polygon is closed automatically."
              >
                <Textarea rows={5} value={coordText} onChange={(e) => setCoordText(e.target.value)} placeholder={'37.7749, -122.4194\n37.7849, -122.4194\n37.7849, -122.4094'} className="font-mono text-xs" />
              </Field>
              <div className="flex flex-wrap items-center gap-2">
                <label className="flex items-center gap-2 text-sm text-slate-600">
                  <input type="checkbox" checked={drawing} onChange={(e) => setDrawing(e.target.checked)} />
                  Click map to add points
                </label>
                <span className="flex-1" />
                <Button type="button" variant="secondary" onClick={undo} disabled={parsed.points.length === 0}>Undo</Button>
                <Button type="button" variant="secondary" onClick={() => setCoordText('')} disabled={!coordText}>Clear</Button>
              </div>
              <ErrorBanner message={error} />
              <SuccessBanner message={success} />
              <Button type="submit" loading={submitting} className="w-full">Create geofence</Button>
            </form>
          </Card>
        </div>
      </div>

      <Card
        className="mt-4"
        title={`All geofences${list.data ? ` (${list.data.total_count})` : ''}`}
        actions={
          <Select value={filter} onChange={(e) => setFilter(e.target.value as Category | '')} className="!w-auto" aria-label="Filter by category">
            <option value="">All categories</option>
            {CATEGORIES.map((c) => <option key={c.value} value={c.value}>{c.label}</option>)}
          </Select>
        }
      >
        <ErrorBanner message={list.error} onRetry={list.reload} />
        {list.loading && !list.data ? (
          <Loading />
        ) : list.data && list.data.geofences.length === 0 ? (
          <Empty>No geofences{filter ? ' in this category' : ' yet'}. Create one above.</Empty>
        ) : (
          <div className="overflow-x-auto">
            <table className="w-full text-left text-sm">
              <thead className="text-xs uppercase text-slate-500">
                <tr><th className="py-2 pr-4">Name</th><th className="pr-4">Category</th><th className="pr-4">Description</th><th className="pr-4">Points</th><th>Created</th></tr>
              </thead>
              <tbody className="divide-y divide-slate-100">
                {list.data?.geofences.map((g) => (
                  <tr
                    key={g.id}
                    onClick={() => setHighlight(g.id)}
                    className={`cursor-pointer hover:bg-slate-50 ${g.id === highlight ? 'bg-indigo-50' : ''}`}
                  >
                    <td className="py-2 pr-4 font-medium text-slate-900">{g.name}<div className="font-mono text-xs font-normal text-slate-400">{g.id}</div></td>
                    <td className="pr-4"><CategoryBadge category={g.category} /></td>
                    <td className="pr-4 text-slate-600">{g.description || '—'}</td>
                    <td className="pr-4">{g.coordinates.length - 1}</td>
                    <td className="whitespace-nowrap text-slate-500">{new Date(g.created_at).toLocaleDateString()}</td>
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
