import type { LatLng } from '../types'

export const formatDateTime = (iso: string) =>
  new Date(iso).toLocaleString(undefined, { dateStyle: 'medium', timeStyle: 'medium' })

export const formatCoord = (n: number) => n.toFixed(5)

/** Value for <input type="datetime-local"> in the user's timezone. */
export function toLocalInputValue(d: Date = new Date()): string {
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}T${pad(d.getHours())}:${pad(d.getMinutes())}`
}

/** Converts a datetime-local value to an ISO 8601 UTC string ('' if empty/invalid). */
export function localInputToISO(value: string): string {
  if (!value) return ''
  const d = new Date(value)
  return Number.isNaN(d.getTime()) ? '' : d.toISOString()
}

const PAIR = /^\s*\[?\s*(-?\d+(?:\.\d+)?)\s*[,;\s]\s*(-?\d+(?:\.\d+)?)\s*\]?\s*,?\s*$/

/** Parses "lat, lng" lines (or a pasted JSON array of pairs). Invalid lines are reported. */
export function parseCoordinates(text: string): { points: LatLng[]; invalidLines: number[] } {
  const trimmed = text.trim()
  if (trimmed.startsWith('[[')) {
    try {
      const arr = JSON.parse(trimmed) as unknown
      if (Array.isArray(arr) && arr.every((p) => Array.isArray(p) && p.length === 2 && p.every((n) => typeof n === 'number'))) {
        return { points: arr as LatLng[], invalidLines: [] }
      }
    } catch {
      /* fall through to line parsing */
    }
  }
  const points: LatLng[] = []
  const invalidLines: number[] = []
  text.split('\n').forEach((line, i) => {
    if (!line.trim()) return
    const m = PAIR.exec(line)
    if (m) points.push([Number(m[1]), Number(m[2])])
    else invalidLines.push(i + 1)
  })
  return { points, invalidLines }
}

export const pointsToText = (points: LatLng[]) => points.map(([a, b]) => `${a}, ${b}`).join('\n')

export const round6 = (n: number) => Math.round(n * 1e6) / 1e6
