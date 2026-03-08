import { useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Play, Loader2, Bot, Download, RefreshCw } from 'lucide-react'
import { getPlugins, scrapeListings, reviewAllListings, downloadReport } from '../api/client'
import type { Flow } from '../types'

interface Props {
  flow: Flow
}

export default function PluginRunner({ flow }: Props) {
  const qc = useQueryClient()
  const [selectedPlugins, setSelectedPlugins] = useState<string[]>([])
  const [lastResult, setLastResult] = useState<{ scraped?: number; reviewed?: number } | null>(null)

  const { data: plugins = [] } = useQuery({ queryKey: ['plugins'], queryFn: getPlugins })

  const invalidate = () => qc.invalidateQueries({ queryKey: ['flow', flow.id] })

  const scrapeMut = useMutation({
    mutationFn: () => scrapeListings(flow.id, selectedPlugins.length ? selectedPlugins : undefined),
    onSuccess: (data) => { setLastResult({ scraped: data.scraped }); invalidate() },
  })

  const reviewMut = useMutation({
    mutationFn: () => reviewAllListings(flow.id),
    onSuccess: (data) => { setLastResult({ reviewed: data.reviewed }); invalidate() },
  })

  const togglePlugin = (name: string) => {
    setSelectedPlugins(prev =>
      prev.includes(name) ? prev.filter(p => p !== name) : [...prev, name]
    )
  }

  const activePlugins = selectedPlugins.length === 0 ? plugins.map(p => p.name) : selectedPlugins

  return (
    <div className="space-y-5">
      {/* Plugin selection */}
      <div>
        <h3 className="text-sm font-semibold text-slate-700 mb-3 uppercase tracking-wide">
          Sources à scraper
        </h3>
        <div className="flex flex-wrap gap-2">
          {plugins.map(p => (
            <button
              key={p.name}
              onClick={() => togglePlugin(p.name)}
              className={`px-3 py-2 rounded-lg border text-sm font-medium transition-all ${
                selectedPlugins.length === 0 || selectedPlugins.includes(p.name)
                  ? 'bg-blue-600 text-white border-blue-600'
                  : 'bg-white text-slate-600 border-slate-200 hover:border-blue-300'
              }`}
            >
              <span className="capitalize">{p.name}</span>
              <span className="ml-1.5 text-xs opacity-70">{p.description.split('—')[0].trim()}</span>
            </button>
          ))}
        </div>
        <p className="text-xs text-slate-400 mt-2">
          {selectedPlugins.length === 0 ? 'Toutes les sources sélectionnées' : `${selectedPlugins.length} source(s) sélectionnée(s)`}
        </p>
      </div>

      {/* Actions */}
      <div className="flex flex-wrap gap-3">
        <button
          onClick={() => scrapeMut.mutate()}
          disabled={scrapeMut.isPending}
          className="flex items-center gap-2 bg-blue-600 hover:bg-blue-700 disabled:bg-blue-300 text-white px-4 py-2.5 rounded-lg text-sm font-medium transition-colors"
        >
          {scrapeMut.isPending ? (
            <><Loader2 size={16} className="animate-spin" /> Scraping...</>
          ) : (
            <><Play size={16} /> Lancer le scraping</>
          )}
        </button>

        <button
          onClick={() => reviewMut.mutate()}
          disabled={reviewMut.isPending}
          className="flex items-center gap-2 bg-purple-600 hover:bg-purple-700 disabled:bg-purple-300 text-white px-4 py-2.5 rounded-lg text-sm font-medium transition-colors"
        >
          {reviewMut.isPending ? (
            <><Loader2 size={16} className="animate-spin" /> Analyse IA...</>
          ) : (
            <><Bot size={16} /> Analyse IA (toutes les nouvelles)</>
          )}
        </button>

        <button
          onClick={() => downloadReport(flow.id, flow.name)}
          className="flex items-center gap-2 bg-green-600 hover:bg-green-700 text-white px-4 py-2.5 rounded-lg text-sm font-medium transition-colors"
        >
          <Download size={16} /> Télécharger le rapport Excel
        </button>
      </div>

      {/* Status feedback */}
      {(scrapeMut.isPending || reviewMut.isPending) && (
        <div className="flex items-center gap-2 text-sm text-slate-500 animate-pulse">
          <RefreshCw size={14} className="animate-spin" />
          {scrapeMut.isPending
            ? `Scraping ${activePlugins.join(', ')}...`
            : 'L\'IA analyse les annonces (peut prendre quelques minutes)...'}
        </div>
      )}

      {lastResult && !scrapeMut.isPending && !reviewMut.isPending && (
        <div className="bg-green-50 border border-green-200 rounded-lg px-4 py-3 text-sm text-green-800">
          {lastResult.scraped !== undefined && `✓ ${lastResult.scraped} annonce(s) récupérée(s).`}
          {lastResult.reviewed !== undefined && `✓ ${lastResult.reviewed} annonce(s) analysée(s) par l'IA.`}
        </div>
      )}

      {(scrapeMut.isError || reviewMut.isError) && (
        <div className="bg-red-50 border border-red-200 rounded-lg px-4 py-3 text-sm text-red-800">
          Erreur: {String((scrapeMut.error || reviewMut.error) ?? 'Erreur inconnue')}
        </div>
      )}
    </div>
  )
}
