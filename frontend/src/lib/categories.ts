import type { Category } from '../types'

export const CATEGORIES: { value: Category; label: string; color: string; badge: string }[] = [
  { value: 'delivery_zone', label: 'Delivery zone', color: '#2563eb', badge: 'bg-blue-100 text-blue-800' },
  { value: 'restricted_zone', label: 'Restricted zone', color: '#dc2626', badge: 'bg-red-100 text-red-800' },
  { value: 'toll_zone', label: 'Toll zone', color: '#d97706', badge: 'bg-amber-100 text-amber-800' },
  { value: 'customer_area', label: 'Customer area', color: '#059669', badge: 'bg-emerald-100 text-emerald-800' },
]

export const categoryInfo = (c: Category) => CATEGORIES.find((x) => x.value === c) ?? CATEGORIES[0]
