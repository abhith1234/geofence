import { Route, Routes } from 'react-router-dom'
import Layout from './components/Layout'
import AlertsPage from './pages/AlertsPage'
import Dashboard from './pages/Dashboard'
import GeofencesPage from './pages/GeofencesPage'
import HistoryPage from './pages/HistoryPage'
import VehiclesPage from './pages/VehiclesPage'

export default function App() {
  return (
    <Routes>
      <Route element={<Layout />}>
        <Route index element={<Dashboard />} />
        <Route path="geofences" element={<GeofencesPage />} />
        <Route path="vehicles" element={<VehiclesPage />} />
        <Route path="alerts" element={<AlertsPage />} />
        <Route path="history" element={<HistoryPage />} />
        <Route path="*" element={<p className="py-20 text-center text-slate-500">Page not found.</p>} />
      </Route>
    </Routes>
  )
}
