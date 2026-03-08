import { useState } from 'react'
import { useMutation, useQueryClient } from '@tanstack/react-query'
import { X, ExternalLink, ThumbsUp, ThumbsDown, Phone, Loader2, Bot } from 'lucide-react'
import { updateListing, reviewOneListing } from '../api/client'
import type { Listing, ListingStatus } from '../types'
import { ScoreBadge } from './ListingCard'

interface Props {
  listing: Listing
  flowId: number
  onClose: () => void
}

const STATUS_ACTIONS: { status: ListingStatus; label: string; color: string }[] = [
  { status: 'selected',  label: 'Sélectionner',  color: 'bg-green-600 hover:bg-green-700' },
  { status: 'contacted', label: 'Contacté',      color: 'bg-purple-600 hover:bg-purple-700' },
  { status: 'rejected',  label: 'Rejeter',       color: 'bg-red-600 hover:bg-red-700' },
  { status: 'new',       label: 'Remettre en nouveau', color: 'bg-slate-500 hover:bg-slate-600' },
]

export default function ListingDetail({ listing, flowId, onClose }: Props) {
  const qc = useQueryClient()
  const [notes, setNotes] = useState(listing.notes || '')
  const [current, setCurrent] = useState<Listing>(listing)

  const invalidate = () => qc.invalidateQueries({ queryKey: ['flow', flowId] })

  const updateMut = useMutation({
    mutationFn: (data: Partial<Listing>) => updateListing(flowId, current.id, data),
    onSuccess: (updated) => { setCurrent(updated); invalidate() },
  })

  const reviewMut = useMutation({
    mutationFn: () => reviewOneListing(flowId, current.id),
    onSuccess: (updated) => { setCurrent(updated); invalidate() },
  })

  const saveNotes = () => updateMut.mutate({ ...current, notes })

  const pros = tryParseArray(current.ai_pros)
  const cons = tryParseArray(current.ai_cons)
  const totalPrice = current.price + (current.charges || 0)

  return (
    <div className="fixed inset-0 bg-black/50 flex items-start justify-end z-50" onClick={onClose}>
      <div
        className="bg-white w-full max-w-xl h-full overflow-y-auto shadow-2xl"
        onClick={e => e.stopPropagation()}
      >
        {/* Header */}
        <div className="sticky top-0 bg-white border-b px-5 py-4 flex items-center gap-3 z-10">
          <ScoreBadge score={current.ai_score} />
          <div className="flex-1 min-w-0">
            <h2 className="font-semibold text-slate-800 line-clamp-1">{current.title}</h2>
            <p className="text-xs text-slate-500">{current.source} · {current.district}, {current.city}</p>
          </div>
          <button onClick={onClose} className="p-2 hover:bg-slate-100 rounded-lg">
            <X size={18} />
          </button>
        </div>

        <div className="px-5 py-4 space-y-5">
          {/* Key info */}
          <div className="grid grid-cols-2 gap-3">
            <InfoBox label="Loyer total" value={`${totalPrice.toLocaleString('fr-FR')}€/mois`} />
            <InfoBox label="Loyer hors charges" value={`${current.price.toLocaleString('fr-FR')}€ + ${current.charges}€ cc`} />
            <InfoBox label="Surface" value={current.surface > 0 ? `${current.surface}m²` : '—'} />
            <InfoBox label="Pièces" value={current.rooms > 0 ? `${current.rooms}P (${current.bedrooms} ch.)` : '—'} />
            <InfoBox label="Étage" value={current.floor > 0 ? `${current.floor}/${current.total_floors}` : current.floor === 0 ? 'RDC' : '—'} />
            <InfoBox label="Meublé" value={current.furnished ? 'Oui' : 'Non'} />
            <InfoBox label="Adresse" value={current.address || '—'} className="col-span-2" />
          </div>

          {/* Link */}
          {current.url && (
            <a
              href={current.url}
              target="_blank"
              rel="noopener noreferrer"
              className="flex items-center gap-2 text-blue-600 hover:text-blue-800 text-sm font-medium"
            >
              <ExternalLink size={14} /> Voir l'annonce originale
            </a>
          )}

          {/* Contact */}
          {current.contact && (
            <div className="flex items-center gap-2 text-sm text-slate-600">
              <Phone size={14} className="text-slate-400" />
              {current.contact}
            </div>
          )}

          {/* Description */}
          {current.description && (
            <div>
              <h3 className="text-xs font-semibold text-slate-500 uppercase tracking-wide mb-1">Description</h3>
              <p className="text-sm text-slate-700 leading-relaxed whitespace-pre-line">{current.description}</p>
            </div>
          )}

          {/* AI Review */}
          <div>
            <div className="flex items-center justify-between mb-2">
              <h3 className="text-xs font-semibold text-slate-500 uppercase tracking-wide flex items-center gap-1">
                <Bot size={12} /> Avis IA
              </h3>
              <button
                onClick={() => reviewMut.mutate()}
                disabled={reviewMut.isPending}
                className="flex items-center gap-1 text-xs text-blue-600 hover:text-blue-800 font-medium disabled:opacity-50"
              >
                {reviewMut.isPending ? <Loader2 size={11} className="animate-spin" /> : null}
                {reviewMut.isPending ? 'Analyse...' : 'Relancer l\'IA'}
              </button>
            </div>

            {current.ai_review ? (
              <>
                <p className="text-sm text-slate-700 mb-3">{current.ai_review}</p>
                {pros.length > 0 && (
                  <div className="space-y-1">
                    {pros.map((p, i) => (
                      <div key={i} className="flex items-start gap-2 text-sm text-green-700">
                        <ThumbsUp size={13} className="mt-0.5 flex-shrink-0" />
                        {p}
                      </div>
                    ))}
                  </div>
                )}
                {cons.length > 0 && (
                  <div className="space-y-1 mt-2">
                    {cons.map((c, i) => (
                      <div key={i} className="flex items-start gap-2 text-sm text-red-700">
                        <ThumbsDown size={13} className="mt-0.5 flex-shrink-0" />
                        {c}
                      </div>
                    ))}
                  </div>
                )}
              </>
            ) : (
              <p className="text-sm text-slate-400 italic">Pas encore analysé.</p>
            )}
          </div>

          {/* Notes */}
          <div>
            <h3 className="text-xs font-semibold text-slate-500 uppercase tracking-wide mb-1">Mes notes</h3>
            <textarea
              className="w-full border rounded-lg px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-blue-500 resize-none"
              rows={3}
              value={notes}
              onChange={e => setNotes(e.target.value)}
              placeholder="Ajouter des notes personnelles..."
            />
            <button
              onClick={saveNotes}
              disabled={updateMut.isPending || notes === current.notes}
              className="mt-1 text-xs text-blue-600 hover:text-blue-800 font-medium disabled:opacity-40"
            >
              Sauvegarder les notes
            </button>
          </div>

          {/* Status actions */}
          <div>
            <h3 className="text-xs font-semibold text-slate-500 uppercase tracking-wide mb-2">Statut</h3>
            <div className="flex flex-wrap gap-2">
              {STATUS_ACTIONS.filter(a => a.status !== current.status).map(({ status, label, color }) => (
                <button
                  key={status}
                  onClick={() => updateMut.mutate({ ...current, notes, status })}
                  disabled={updateMut.isPending}
                  className={`${color} text-white text-xs px-3 py-1.5 rounded-lg font-medium transition-colors disabled:opacity-50`}
                >
                  {label}
                </button>
              ))}
            </div>
          </div>
        </div>
      </div>
    </div>
  )
}

function InfoBox({ label, value, className = '' }: { label: string; value: string; className?: string }) {
  return (
    <div className={`bg-slate-50 rounded-lg p-3 ${className}`}>
      <p className="text-xs text-slate-500">{label}</p>
      <p className="text-sm font-semibold text-slate-800 mt-0.5">{value}</p>
    </div>
  )
}

function tryParseArray(s: string): string[] {
  if (!s) return []
  try { return JSON.parse(s) } catch { return [s] }
}
