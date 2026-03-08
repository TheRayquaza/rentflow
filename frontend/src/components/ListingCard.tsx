import { Euro, Maximize2, BedDouble, Building2, Star } from 'lucide-react'
import type { Listing, ListingStatus } from '../types'

interface Props {
  listing: Listing
  onClick: () => void
}

const statusConfig: Record<ListingStatus, { label: string; className: string }> = {
  new:       { label: 'Nouveau',    className: 'bg-slate-100 text-slate-600' },
  reviewed:  { label: 'Examiné',   className: 'bg-blue-100 text-blue-700' },
  selected:  { label: 'Sélectionné', className: 'bg-green-100 text-green-700' },
  rejected:  { label: 'Rejeté',    className: 'bg-red-100 text-red-700' },
  contacted: { label: 'Contacté',  className: 'bg-purple-100 text-purple-700' },
}

export function ScoreBadge({ score }: { score: number }) {
  const color =
    score >= 70 ? 'bg-green-500' :
    score >= 40 ? 'bg-yellow-500' :
    'bg-red-500'
  return (
    <div className={`${color} text-white text-sm font-bold w-10 h-10 rounded-xl flex items-center justify-center flex-shrink-0`}>
      {Math.round(score)}
    </div>
  )
}

export default function ListingCard({ listing, onClick }: Props) {
  const status = statusConfig[listing.status] ?? statusConfig.new
  const totalPrice = listing.price + (listing.charges || 0)

  return (
    <div
      onClick={onClick}
      className="bg-white border border-slate-200 rounded-xl p-4 hover:shadow-md hover:border-blue-200 transition-all cursor-pointer group"
    >
      <div className="flex gap-3 items-start">
        <ScoreBadge score={listing.ai_score} />
        <div className="flex-1 min-w-0">
          <div className="flex items-start gap-2 justify-between">
            <h4 className="text-sm font-semibold text-slate-800 line-clamp-2 group-hover:text-blue-700 transition-colors">
              {listing.title}
            </h4>
            <span className={`text-xs px-2 py-0.5 rounded-full font-medium whitespace-nowrap ${status.className}`}>
              {status.label}
            </span>
          </div>

          <div className="flex flex-wrap gap-3 mt-2 text-xs text-slate-500">
            <span className="flex items-center gap-1 font-semibold text-slate-700">
              <Euro size={12} />
              {totalPrice.toLocaleString('fr-FR')}€/mois
              {listing.charges > 0 && (
                <span className="font-normal text-slate-400">(+{listing.charges}€ cc)</span>
              )}
            </span>
            {listing.surface > 0 && (
              <span className="flex items-center gap-1">
                <Maximize2 size={12} />
                {listing.surface}m²
              </span>
            )}
            {listing.rooms > 0 && (
              <span className="flex items-center gap-1">
                <BedDouble size={12} />
                {listing.rooms}P
              </span>
            )}
            {listing.floor > 0 && (
              <span className="flex items-center gap-1">
                <Building2 size={12} />
                {listing.floor}e
              </span>
            )}
          </div>

          <div className="flex items-center gap-2 mt-2">
            <span className="text-xs bg-slate-100 px-2 py-0.5 rounded font-medium text-slate-600">
              {listing.source}
            </span>
            {listing.district && (
              <span className="text-xs text-slate-500">{listing.district}, {listing.city}</span>
            )}
            {listing.furnished && (
              <span className="text-xs bg-amber-50 text-amber-700 px-2 py-0.5 rounded">Meublé</span>
            )}
          </div>
        </div>
      </div>

      {listing.ai_review && listing.status !== 'new' && (
        <p className="mt-3 text-xs text-slate-500 line-clamp-2 border-t pt-2">{listing.ai_review}</p>
      )}
    </div>
  )
}
