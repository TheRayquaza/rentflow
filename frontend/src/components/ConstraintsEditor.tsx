import { useState } from 'react'
import { useMutation, useQueryClient } from '@tanstack/react-query'
import { Plus, Trash2, Pencil, Check, X } from 'lucide-react'
import { createConstraint, updateConstraint, deleteConstraint } from '../api/client'
import type { Constraint, ConstraintType } from '../types'
import { STRUCTURED_CONSTRAINT_NAMES } from '../types'

interface Props {
  flowId: number
  constraints: Constraint[]
}

const DEFAULT_TEXTUAL_SUGGESTIONS = [
  'Proche d\'une station de métro (max 5 min à pied)',
  'Rue calme, pas de bruit de circulation',
  'Bonne luminosité, exposition sud ou ouest',
  'Pas de rez-de-chaussée',
  'Cuisine équipée avec lave-vaisselle',
  'Immeuble avec digicode / gardien',
  'Pas de vis-à-vis direct',
  'Cave ou rangement inclus',
  'Accepte les animaux',
  'Balcon ou terrasse',
  'Double vitrage',
  'Parquet (pas de moquette)',
]

export default function ConstraintsEditor({ flowId, constraints }: Props) {
  const qc = useQueryClient()
  const [showAdd, setShowAdd] = useState(false)
  const [editId, setEditId] = useState<number | null>(null)
  const [form, setForm] = useState<{
    type: ConstraintType
    name: string
    value: string
    weight: number
  }>({ type: 'structured', name: 'price_max', value: '', weight: 3 })

  const invalidate = () => qc.invalidateQueries({ queryKey: ['flow', flowId] })

  const addMut = useMutation({
    mutationFn: () => createConstraint(flowId, form),
    onSuccess: () => { invalidate(); setShowAdd(false); resetForm() },
  })
  const editMut = useMutation({
    mutationFn: () => updateConstraint(flowId, editId!, form),
    onSuccess: () => { invalidate(); setEditId(null) },
  })
  const deleteMut = useMutation({
    mutationFn: (id: number) => deleteConstraint(flowId, id),
    onSuccess: invalidate,
  })

  const resetForm = () => setForm({ type: 'structured', name: 'price_max', value: '', weight: 3 })

  const startEdit = (c: Constraint) => {
    setEditId(c.id)
    setForm({ type: c.type, name: c.name, value: c.value, weight: c.weight })
  }

  const structured = constraints.filter(c => c.type === 'structured')
  const textual = constraints.filter(c => c.type === 'textual')

  return (
    <div className="space-y-6">
      {/* Structured constraints */}
      <div>
        <h3 className="text-sm font-semibold text-slate-700 mb-2 uppercase tracking-wide">
          Critères structurés
        </h3>
        {structured.length === 0 && (
          <p className="text-sm text-slate-400 italic">Aucun critère structuré.</p>
        )}
        <div className="space-y-2">
          {structured.map(c => (
            <ConstraintRow
              key={c.id}
              c={c}
              isEditing={editId === c.id}
              form={form}
              setForm={setForm}
              onEdit={() => startEdit(c)}
              onSave={() => editMut.mutate()}
              onCancel={() => setEditId(null)}
              onDelete={() => deleteMut.mutate(c.id)}
            />
          ))}
        </div>
      </div>

      {/* Textual constraints */}
      <div>
        <h3 className="text-sm font-semibold text-slate-700 mb-2 uppercase tracking-wide">
          Critères textuels (évalués par l'IA)
        </h3>
        {textual.length === 0 && (
          <p className="text-sm text-slate-400 italic">Aucun critère textuel.</p>
        )}
        <div className="space-y-2">
          {textual.map(c => (
            <ConstraintRow
              key={c.id}
              c={c}
              isEditing={editId === c.id}
              form={form}
              setForm={setForm}
              onEdit={() => startEdit(c)}
              onSave={() => editMut.mutate()}
              onCancel={() => setEditId(null)}
              onDelete={() => deleteMut.mutate(c.id)}
            />
          ))}
        </div>
      </div>

      {/* Add form */}
      {showAdd ? (
        <div className="border border-blue-200 rounded-xl bg-blue-50 p-4">
          <h4 className="font-semibold text-sm mb-3">Ajouter un critère</h4>

          {/* Type toggle */}
          <div className="flex gap-2 mb-3">
            {(['structured', 'textual'] as ConstraintType[]).map(t => (
              <button
                key={t}
                onClick={() => {
                  setForm(f => ({ ...f, type: t, name: t === 'structured' ? 'price_max' : 'Critère', value: '' }))
                }}
                className={`px-3 py-1.5 rounded-lg text-xs font-medium transition-colors ${
                  form.type === t
                    ? 'bg-blue-600 text-white'
                    : 'bg-white text-slate-600 border hover:bg-slate-50'
                }`}
              >
                {t === 'structured' ? 'Structuré' : 'Textuel (IA)'}
              </button>
            ))}
          </div>

          {form.type === 'structured' ? (
            <div className="grid grid-cols-2 gap-3">
              <div>
                <label className="text-xs text-slate-600 mb-1 block">Critère</label>
                <select
                  className="w-full border rounded-lg px-2 py-1.5 text-sm focus:outline-none focus:ring-2 focus:ring-blue-500"
                  value={form.name}
                  onChange={e => setForm(f => ({ ...f, name: e.target.value }))}
                >
                  {STRUCTURED_CONSTRAINT_NAMES.map(n => (
                    <option key={n.value} value={n.value}>{n.label}</option>
                  ))}
                </select>
              </div>
              <div>
                <label className="text-xs text-slate-600 mb-1 block">Valeur</label>
                <input
                  className="w-full border rounded-lg px-2 py-1.5 text-sm focus:outline-none focus:ring-2 focus:ring-blue-500"
                  placeholder="Ex: 1500"
                  value={form.value}
                  onChange={e => setForm(f => ({ ...f, value: e.target.value }))}
                />
              </div>
            </div>
          ) : (
            <div className="space-y-2">
              <div>
                <label className="text-xs text-slate-600 mb-1 block">Libellé (pour vous)</label>
                <input
                  className="w-full border rounded-lg px-2 py-1.5 text-sm focus:outline-none focus:ring-2 focus:ring-blue-500"
                  placeholder="Ex: Proximité métro"
                  value={form.name}
                  onChange={e => setForm(f => ({ ...f, name: e.target.value }))}
                />
              </div>
              <div>
                <label className="text-xs text-slate-600 mb-1 block">Exigence (envoyée à l'IA)</label>
                <textarea
                  className="w-full border rounded-lg px-2 py-1.5 text-sm focus:outline-none focus:ring-2 focus:ring-blue-500 resize-none"
                  rows={2}
                  placeholder="Ex: Doit être proche d'une station de métro, max 5 min à pied"
                  value={form.value}
                  onChange={e => setForm(f => ({ ...f, value: e.target.value }))}
                />
              </div>
              {/* Quick suggestions */}
              <div className="flex flex-wrap gap-1 mt-1">
                {DEFAULT_TEXTUAL_SUGGESTIONS.map(s => (
                  <button
                    key={s}
                    onClick={() => setForm(f => ({ ...f, value: s, name: s.slice(0, 30) }))}
                    className="text-xs bg-white border rounded-full px-2 py-0.5 text-slate-600 hover:bg-blue-50 hover:border-blue-300 transition-colors"
                  >
                    {s}
                  </button>
                ))}
              </div>
            </div>
          )}

          <div className="mt-3">
            <label className="text-xs text-slate-600 mb-1 block">
              Importance: {form.weight}/5
            </label>
            <input
              type="range"
              min={1}
              max={5}
              step={1}
              value={form.weight}
              onChange={e => setForm(f => ({ ...f, weight: Number(e.target.value) }))}
              className="w-full"
            />
          </div>

          <div className="flex gap-2 mt-4">
            <button
              onClick={() => addMut.mutate()}
              disabled={!form.value.trim() || addMut.isPending}
              className="flex items-center gap-1.5 bg-blue-600 hover:bg-blue-700 disabled:bg-blue-300 text-white px-3 py-1.5 rounded-lg text-sm font-medium"
            >
              <Plus size={14} /> Ajouter
            </button>
            <button
              onClick={() => { setShowAdd(false); resetForm() }}
              className="px-3 py-1.5 text-sm text-slate-600 hover:text-slate-800"
            >
              Annuler
            </button>
          </div>
        </div>
      ) : (
        <button
          onClick={() => setShowAdd(true)}
          className="flex items-center gap-2 text-sm text-blue-600 hover:text-blue-800 font-medium"
        >
          <Plus size={16} /> Ajouter un critère
        </button>
      )}
    </div>
  )
}

// ---- Row component ----

function ConstraintRow({
  c, isEditing, form, setForm, onEdit, onSave, onCancel, onDelete,
}: {
  c: Constraint
  isEditing: boolean
  form: { type: ConstraintType; name: string; value: string; weight: number }
  setForm: React.Dispatch<React.SetStateAction<typeof form>>
  onEdit: () => void
  onSave: () => void
  onCancel: () => void
  onDelete: () => void
}) {
  const label = STRUCTURED_CONSTRAINT_NAMES.find(n => n.value === c.name)?.label ?? c.name

  if (isEditing) {
    return (
      <div className="border border-blue-200 rounded-lg bg-blue-50 p-3 flex gap-3 items-start">
        <div className="flex-1">
          <input
            className="w-full border rounded px-2 py-1 text-sm mb-2 focus:outline-none focus:ring-1 focus:ring-blue-500"
            value={form.value}
            onChange={e => setForm(f => ({ ...f, value: e.target.value }))}
          />
          <div className="flex items-center gap-2 text-xs text-slate-600">
            <span>Importance:</span>
            <input
              type="range" min={1} max={5} step={1}
              value={form.weight}
              onChange={e => setForm(f => ({ ...f, weight: Number(e.target.value) }))}
              className="w-24"
            />
            <span>{form.weight}/5</span>
          </div>
        </div>
        <div className="flex gap-1">
          <button onClick={onSave} className="p-1.5 text-green-600 hover:bg-green-50 rounded">
            <Check size={14} />
          </button>
          <button onClick={onCancel} className="p-1.5 text-slate-400 hover:bg-slate-100 rounded">
            <X size={14} />
          </button>
        </div>
      </div>
    )
  }

  return (
    <div className="flex items-start gap-3 bg-white border rounded-lg px-3 py-2.5 group">
      <div className="flex-1 min-w-0">
        <div className="flex items-center gap-2">
          <span
            className={`text-xs px-1.5 py-0.5 rounded font-medium ${
              c.type === 'structured'
                ? 'bg-slate-100 text-slate-600'
                : 'bg-purple-100 text-purple-700'
            }`}
          >
            {c.type === 'structured' ? 'S' : 'IA'}
          </span>
          <span className="text-xs font-medium text-slate-500 truncate">
            {c.type === 'structured' ? label : c.name}
          </span>
          <WeightDots weight={c.weight} />
        </div>
        <p className="text-sm text-slate-800 mt-0.5 break-words">{c.value}</p>
      </div>
      <div className="flex gap-1 opacity-0 group-hover:opacity-100 transition-opacity">
        <button onClick={onEdit} className="p-1 text-slate-400 hover:text-blue-500 rounded">
          <Pencil size={13} />
        </button>
        <button
          onClick={() => { if (confirm('Supprimer ce critère ?')) onDelete() }}
          className="p-1 text-slate-400 hover:text-red-500 rounded"
        >
          <Trash2 size={13} />
        </button>
      </div>
    </div>
  )
}

function WeightDots({ weight }: { weight: number }) {
  return (
    <div className="flex gap-0.5 ml-auto">
      {Array.from({ length: 5 }).map((_, i) => (
        <div
          key={i}
          className={`w-2 h-2 rounded-full ${i < weight ? 'bg-blue-500' : 'bg-slate-200'}`}
        />
      ))}
    </div>
  )
}
