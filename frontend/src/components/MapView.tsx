import { useEffect, useRef } from 'react'
import { CircleMarker, MapContainer, Polygon, Polyline, TileLayer, Tooltip, useMap, useMapEvents } from 'react-leaflet'
import type { LatLngBoundsExpression } from 'leaflet'
import { categoryInfo } from '../lib/categories'
import type { Geofence, LatLng } from '../types'

export interface VehicleMarker {
  id: string
  label: string
  position: LatLng
  inside: boolean
  selected?: boolean
}

interface Props {
  geofences?: Geofence[]
  vehicles?: VehicleMarker[]
  /** Polygon being drawn (open ring). */
  draft?: LatLng[]
  /** Candidate vehicle position chosen by clicking. */
  picked?: LatLng | null
  /** Highlighted geofence id. */
  highlightId?: string | null
  onMapClick?: (p: LatLng) => void
  onVehicleClick?: (id: string) => void
  cursor?: 'crosshair'
  className?: string
}

const DEFAULT_CENTER: LatLng = [37.7799, -122.4144]

function ClickHandler({ onClick }: { onClick?: (p: LatLng) => void }) {
  useMapEvents({ click: (e) => onClick?.([e.latlng.lat, e.latlng.lng]) })
  return null
}

/** Fits the view to the data the first time any appears, and to the highlighted geofence on change. */
function AutoFit({ geofences, vehicles, highlightId }: Pick<Props, 'geofences' | 'vehicles' | 'highlightId'>) {
  const map = useMap()
  const fitted = useRef(false)

  useEffect(() => {
    if (fitted.current) return
    const pts: LatLng[] = [
      ...(geofences ?? []).flatMap((g) => g.coordinates),
      ...(vehicles ?? []).map((v) => v.position),
    ]
    if (pts.length === 0) return
    fitted.current = true
    map.fitBounds(pts as LatLngBoundsExpression, { padding: [30, 30], maxZoom: 16 })
  }, [geofences, vehicles, map])

  useEffect(() => {
    const g = geofences?.find((x) => x.id === highlightId)
    if (g) map.fitBounds(g.coordinates as LatLngBoundsExpression, { padding: [40, 40], maxZoom: 17 })
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [highlightId, map])

  return null
}

export default function MapView({
  geofences = [], vehicles = [], draft = [], picked, highlightId, onMapClick, onVehicleClick, cursor, className = 'h-[420px]',
}: Props) {
  return (
    <MapContainer
      center={DEFAULT_CENTER}
      zoom={13}
      className={`z-0 w-full overflow-hidden rounded-xl border border-slate-200 ${className}`}
      style={cursor ? { cursor } : undefined}
    >
      <TileLayer
        attribution='&copy; <a href="https://www.openstreetmap.org/copyright">OpenStreetMap</a> contributors'
        url="https://{s}.tile.openstreetmap.org/{z}/{x}/{y}.png"
      />
      <ClickHandler onClick={onMapClick} />
      <AutoFit geofences={geofences} vehicles={vehicles} highlightId={highlightId} />

      {geofences.map((g) => {
        const color = categoryInfo(g.category).color
        const active = g.id === highlightId
        return (
          <Polygon
            key={g.id}
            positions={g.coordinates}
            pathOptions={{ color, weight: active ? 4 : 2, fillColor: color, fillOpacity: active ? 0.35 : 0.18 }}
          >
            <Tooltip sticky>
              <strong>{g.name}</strong>
              <br />
              {categoryInfo(g.category).label}
            </Tooltip>
          </Polygon>
        )
      })}

      {draft.length >= 3 && <Polygon positions={draft} pathOptions={{ color: '#4f46e5', dashArray: '6', fillOpacity: 0.12 }} />}
      {draft.length >= 2 && draft.length < 3 && <Polyline positions={draft} pathOptions={{ color: '#4f46e5', dashArray: '6' }} />}
      {draft.map((p, i) => (
        <CircleMarker key={i} center={p} radius={5} pathOptions={{ color: '#4f46e5', fillColor: '#fff', fillOpacity: 1, weight: 2 }} />
      ))}

      {vehicles.map((v) => (
        <CircleMarker
          key={v.id}
          center={v.position}
          radius={v.selected ? 11 : 8}
          pathOptions={{
            color: v.selected ? '#111827' : '#fff',
            weight: v.selected ? 3 : 2,
            fillColor: v.inside ? '#dc2626' : '#16a34a',
            fillOpacity: 0.95,
          }}
          eventHandlers={{ click: () => onVehicleClick?.(v.id) }}
        >
          <Tooltip>{v.label}{v.inside ? ' (inside a geofence)' : ''}</Tooltip>
        </CircleMarker>
      ))}

      {picked && (
        <CircleMarker center={picked} radius={9} pathOptions={{ color: '#4f46e5', fillColor: '#818cf8', fillOpacity: 0.9, weight: 3 }}>
          <Tooltip permanent direction="top">New location</Tooltip>
        </CircleMarker>
      )}
    </MapContainer>
  )
}
