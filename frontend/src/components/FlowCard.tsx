import { useNavigate } from 'react-router-dom'
import { Trash2, ChevronRight, Calendar } from 'lucide-react'
import type { Flow } from '../types'

interface Props {
  flow: Flow
  onDelete: (id: number) => void
}

export default function FlowCard({ flow, onDelete }: Props) {
  const navigate = useNavigate()
  const constraintCount = flow.constraints?.length ?? 0

  return (
    <div
      className="bg-white border border-slate-200 rounded-xl p-5 shadow-sm hover:shadow-md transition-shadow cursor-pointer group"
      onClick={() => navigate(`/flows/${flow.id}`)}
    >
      <div className="flex items-start justify-between">
        <div className="flex-1 min-w-0">
          <h3 className="font-semibold text-slate-800 truncate pr-2">{flow.name}</h3>
          {flow.description && (
            <p className="text-sm text-slate-500 mt-1 line-clamp-2">{flow.description}</p>
          )}
        </div>
        <button
          className="ml-2 p-1.5 text-slate-300 hover:text-red-500 hover:bg-red-50 rounded-lg transition-colors opacity-0 group-hover:opacity-100"
          onClick={e => {
            e.stopPropagation()
            if (confirm(`Supprimer la recherche "${flow.name}" ?`)) onDelete(flow.id)
          }}
        >
          <Trash2 size={15} />
        </button>
      </div>

      <div className="mt-4 flex items-center gap-3 text-xs text-slate-500">
        <span
          className={`px-2 py-0.5 rounded-full font-medium ${
            flow.status === 'active'
              ? 'bg-green-100 text-green-700'
              : 'bg-slate-100 text-slate-500'
          }`}
        >
          {flow.status === 'active' ? 'Actif' : 'Archivé'}
        </span>
        <span>{constraintCount} critère{constraintCount !== 1 ? 's' : ''}</span>
        <span className="flex items-center gap-1 ml-auto">
          <Calendar size={12} />
          {new Date(flow.created_at).toLocaleDateString('fr-FR')}
        </span>
        <ChevronRight size={14} className="text-slate-300 group-hover:text-blue-500 transition-colors" />
      </div>
    </div>
  )
}
