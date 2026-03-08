import { Routes, Route } from 'react-router-dom'
import Layout from './components/Layout'
import FlowsPage from './pages/FlowsPage'
import FlowDetailPage from './pages/FlowDetailPage'

export default function App() {
  return (
    <Layout>
      <Routes>
        <Route path="/" element={<FlowsPage />} />
        <Route path="/flows/:id" element={<FlowDetailPage />} />
      </Routes>
    </Layout>
  )
}
