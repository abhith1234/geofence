import { NavLink, Outlet } from 'react-router-dom'
import { ConnectionBadge } from './LiveFeed'
import Toasts from './Toasts'

const links = [
  { to: '/', label: 'Dashboard', end: true },
  { to: '/geofences', label: 'Geofences' },
  { to: '/vehicles', label: 'Vehicles' },
  { to: '/alerts', label: 'Alerts' },
  { to: '/history', label: 'History' },
]

export default function Layout() {
  return (
    <div className="min-h-screen">
      <header className="sticky top-0 z-[900] border-b border-slate-200 bg-white/90 backdrop-blur">
        <div className="mx-auto flex max-w-7xl flex-wrap items-center gap-x-6 gap-y-2 px-4 py-2.5">
          <span className="text-base font-semibold text-slate-900">📍 Geofence Control</span>
          <nav className="flex flex-1 flex-wrap gap-1" aria-label="Main">
            {links.map((l) => (
              <NavLink
                key={l.to}
                to={l.to}
                end={l.end}
                className={({ isActive }) =>
                  `rounded-lg px-3 py-1.5 text-sm font-medium ${
                    isActive ? 'bg-indigo-50 text-indigo-700' : 'text-slate-600 hover:bg-slate-100'
                  }`
                }
              >
                {l.label}
              </NavLink>
            ))}
          </nav>
          <ConnectionBadge />
        </div>
      </header>
      <main className="mx-auto max-w-7xl px-4 py-6">
        <Outlet />
      </main>
      <Toasts />
    </div>
  )
}
