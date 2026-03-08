import { useState } from 'react'
import { useParams, useNavigate } from 'react-router-dom'
import { useQuery } from '@tanstack/react-query'
import { ArrowLeft, Loader2, Settings, List, Zap } from 'lucide-react'
import { getFlow } from '../api/client'
import ConstraintsEditor from '../components/ConstraintsEditor'
import ListingCard from '../components/ListingCard'
import ListingDetail from '../components/ListingDetail'
import PluginRunner from '../components/PluginRunner'
import type { Listing, ListingStatus } from '../types'

type Tab = 'constraints' | 'listings' | 'actions'

const STATUS_FILTERS: { value: ListingStatus | 'all'; label: string }[] = [
  { value: 'all', label: 'Toutes' },
  { value: 'new', label: 'Nouvelles' },
  { value: 'reviewed', label: 'Examinées' },
  { value: 'selected', label: 'Sélectionnées' },
  { value: 'rejected', label: 'Rejetées' },
  { value: 'contacted', label: 'Contactées' },
]

export default function FlowDetailPage() {
  const { id } = useParams<{ id: string }>()
  const navigate = useNavigate()
  const flowId = Number(id)

  const [tab, setTab] = useState<Tab>('listings')
  const [statusFilter, setStatusFilter] = useState<ListingStatus | 'all'>('all')
  const [selectedListing, setSelectedListing] = useState<Listing | null>(null)

  const { data: flow, isLoading, error } = useQuery({
    queryKey: ['flow', flowId],
    queryFn: () => getFlow(flowId),
    enabled: !!flowId,
  })

  if (isLoading) {
    return (
      <div className="flex items-center justify-center py-20 text-slate-400">
        <Loader2 size={32} className="animate-spin" />
      </div>
    )
  }

  if (error || !flow) {
    return (
      <div className="text-center py-20 text-red-500">
        <p>Impossible de charger la recherche.</p>
        <button onClick={() => navigate('/')} className="mt-3 text-sm text-blue-600 hover:underline">
          Retour
        </button>
      </div>
    )
  }

  const listings = flow.listings ?? []
  const filteredListings = statusFilter === 'all'
    ? listings
    : listings.filter(l => l.status === statusFilter)

  const countByStatus = (s: ListingStatus | 'all') =>
    s === 'all' ? listings.length : listings.filter(l => l.status === s).length

  return (
    <div>
      {/* Header */}
      <div className="mb-6">
        <button
          onClick={() => navigate('/')}
          className="flex items-center gap-1.5 text-sm text-slate-500 hover:text-slate-700 mb-3"
        >
          <ArrowLeft size={15} /> Retour aux recherches
        </button>
        <h1 className="text-2xl font-bold text-slate-800">{flow.name}</h1>
        {flow.description && (
          <p className="text-slate-500 text-sm mt-1">{flow.description}</p>
        )}
        <div className="flex items-center gap-4 mt-2 text-sm text-slate-400">
          <span>{flow.constraints?.length ?? 0} critère(s)</span>
          <span>{listings.length} annonce(s)</span>
          <span>{listings.filter(l => l.status === 'selected').length} sélectionnée(s)</span>
        </div>
      </div>

      {/* Tabs */}
      <div className="flex gap-1 bg-slate-100 rounded-xl p-1 mb-6 w-fit">
        {([
          { id: 'listings', label: 'Annonces', icon: <List size={14} /> },
          { id: 'constraints', label: 'Critères', icon: <Settings size={14} /> },
          { id: 'actions', label: 'Actions', icon: <Zap size={14} /> },
        ] as { id: Tab; label: string; icon: React.ReactNode }[]).map(t => (
          <button
            key={t.id}
            onClick={() => setTab(t.id)}
            className={`flex items-center gap-1.5 px-4 py-2 rounded-lg text-sm font-medium transition-all ${
              tab === t.id ? 'bg-white shadow text-blue-700' : 'text-slate-600 hover:text-slate-800'
            }`}
          >
            {t.icon}
            {t.label}
            {t.id === 'listings' && listings.length > 0 && (
              <span className="bg-blue-100 text-blue-700 text-xs px-1.5 py-0.5 rounded-full">
                {listings.length}
              </span>
            )}
          </button>
        ))}
      </div>

      {/* Tab content */}
      {tab === 'constraints' && (
        <div className="max-w-2xl">
          <ConstraintsEditor flowId={flowId} constraints={flow.constraints ?? []} />
        </div>
      )}

      {tab === 'actions' && (
        <div className="max-w-2xl">
          <PluginRunner flow={flow} />
        </div>
      )}

      {tab === 'listings' && (
        <div>
          {/* Status filter */}
          <div className="flex flex-wrap gap-2 mb-4">
            {STATUS_FILTERS.map(f => (
              <button
                key={f.value}
                onClick={() => setStatusFilter(f.value)}
                className={`px-3 py-1.5 rounded-lg text-xs font-medium transition-colors ${
                  statusFilter === f.value
                    ? 'bg-blue-600 text-white'
                    : 'bg-white border text-slate-600 hover:border-blue-300'
                }`}
              >
                {f.label}
                <span className="ml-1.5 opacity-70">{countByStatus(f.value)}</span>
              </button>
            ))}
          </div>

          {filteredListings.length === 0 ? (
            <div className="text-center py-16 text-slate-400">
              {listings.length === 0 ? (
                <>
                  <p className="text-lg">Aucune annonce.</p>
                  <p className="text-sm mt-1">
                    Allez dans l'onglet <strong>Actions</strong> pour lancer le scraping.
                  </p>
                </>
              ) : (
                <p>Aucune annonce avec ce statut.</p>
              )}
            </div>
          ) : (
            <div className="grid grid-cols-1 md:grid-cols-2 xl:grid-cols-3 gap-4">
              {filteredListings.map(l => (
                <ListingCard
                  key={l.id}
                  listing={l}
                  onClick={() => setSelectedListing(l)}
                />
              ))}
            </div>
          )}
        </div>
      )}

      {/* Listing detail slide-over */}
      {selectedListing && (
        <ListingDetail
          listing={selectedListing}
          flowId={flowId}
          onClose={() => setSelectedListing(null)}
        />
      )}
    </div>
  )
}
