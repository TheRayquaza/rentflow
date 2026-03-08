import { useState } from 'react'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { Plus, Loader2 } from 'lucide-react'
import { getFlows, createFlow, deleteFlow } from '../api/client'
import FlowCard from '../components/FlowCard'

export default function FlowsPage() {
  const qc = useQueryClient()
  const [showCreate, setShowCreate] = useState(false)
  const [name, setName] = useState('')
  const [desc, setDesc] = useState('')

  const { data: flows = [], isLoading } = useQuery({ queryKey: ['flows'], queryFn: getFlows })

  const createMut = useMutation({
    mutationFn: () => createFlow({ name, description: desc }),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ['flows'] })
      setShowCreate(false)
      setName('')
      setDesc('')
    },
  })

  const deleteMut = useMutation({
    mutationFn: (id: number) => deleteFlow(id),
    onSuccess: () => qc.invalidateQueries({ queryKey: ['flows'] }),
  })

  return (
    <div>
      <div className="flex items-center justify-between mb-6">
        <h1 className="text-2xl font-bold text-slate-800">Mes recherches</h1>
        <button
          onClick={() => setShowCreate(true)}
          className="flex items-center gap-2 bg-blue-600 hover:bg-blue-700 text-white px-4 py-2 rounded-lg text-sm font-medium transition-colors"
        >
          <Plus size={16} /> Nouvelle recherche
        </button>
      </div>

      {/* Create flow modal */}
      {showCreate && (
        <div className="fixed inset-0 bg-black/40 flex items-center justify-center z-50">
          <div className="bg-white rounded-xl shadow-2xl p-6 w-full max-w-md mx-4">
            <h2 className="text-lg font-bold mb-4">Nouvelle recherche</h2>
            <div className="space-y-3">
              <div>
                <label className="block text-sm font-medium text-slate-700 mb-1">Nom *</label>
                <input
                  className="w-full border rounded-lg px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-blue-500"
                  placeholder="Ex: Appart Paris 10-11ème max 1400€"
                  value={name}
                  onChange={e => setName(e.target.value)}
                  autoFocus
                />
              </div>
              <div>
                <label className="block text-sm font-medium text-slate-700 mb-1">Description</label>
                <textarea
                  className="w-full border rounded-lg px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-blue-500 resize-none"
                  rows={3}
                  placeholder="Notes sur cette recherche..."
                  value={desc}
                  onChange={e => setDesc(e.target.value)}
                />
              </div>
            </div>
            <div className="flex gap-3 mt-5 justify-end">
              <button
                onClick={() => setShowCreate(false)}
                className="px-4 py-2 text-sm text-slate-600 hover:text-slate-800"
              >
                Annuler
              </button>
              <button
                disabled={!name.trim() || createMut.isPending}
                onClick={() => createMut.mutate()}
                className="flex items-center gap-2 bg-blue-600 hover:bg-blue-700 disabled:bg-blue-300 text-white px-4 py-2 rounded-lg text-sm font-medium transition-colors"
              >
                {createMut.isPending && <Loader2 size={14} className="animate-spin" />}
                Créer
              </button>
            </div>
          </div>
        </div>
      )}

      {isLoading ? (
        <div className="flex items-center justify-center py-20 text-slate-400">
          <Loader2 size={32} className="animate-spin" />
        </div>
      ) : flows.length === 0 ? (
        <div className="text-center py-20 text-slate-400">
          <p className="text-lg">Aucune recherche pour l'instant.</p>
          <p className="text-sm mt-1">Créez votre première recherche pour commencer.</p>
        </div>
      ) : (
        <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
          {flows.map(flow => (
            <FlowCard
              key={flow.id}
              flow={flow}
              onDelete={id => deleteMut.mutate(id)}
            />
          ))}
        </div>
      )}
    </div>
  )
}
