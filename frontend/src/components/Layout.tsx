import { Link } from 'react-router-dom'
import { Home } from 'lucide-react'

export default function Layout({ children }: { children: React.ReactNode }) {
  return (
    <div className="min-h-screen bg-slate-50">
      <header className="bg-blue-900 text-white shadow-md">
        <div className="max-w-7xl mx-auto px-4 py-3 flex items-center gap-3">
          <Link to="/" className="flex items-center gap-2 font-bold text-xl tracking-tight hover:text-blue-200 transition-colors">
            <Home size={22} />
            RentFlow
          </Link>
          <span className="text-blue-300 text-sm ml-2">AI-powered apartment search</span>
        </div>
      </header>
      <main className="max-w-7xl mx-auto px-4 py-6">{children}</main>
    </div>
  )
}
