export type FlowStatus = 'active' | 'archived'
export type ConstraintType = 'structured' | 'textual'
export type ListingStatus = 'new' | 'reviewed' | 'selected' | 'rejected' | 'contacted'

export interface Flow {
  id: number
  name: string
  description: string
  status: FlowStatus
  constraints?: Constraint[]
  listings?: Listing[]
  created_at: string
  updated_at: string
}

export interface Constraint {
  id: number
  flow_id: number
  type: ConstraintType
  name: string
  value: string
  weight: number
  created_at: string
  updated_at: string
}

export interface Listing {
  id: number
  flow_id: number
  source: string
  external_id: string
  title: string
  description: string
  price: number
  charges: number
  surface: number
  rooms: number
  bedrooms: number
  floor: number
  total_floors: number
  furnished: boolean
  address: string
  city: string
  district: string
  latitude: number
  longitude: number
  url: string
  images: string   // JSON array
  contact: string
  available_from?: string
  ai_score: number
  ai_review: string
  ai_pros: string  // JSON array
  ai_cons: string  // JSON array
  status: ListingStatus
  notes: string
  created_at: string
  updated_at: string
}

export interface PluginInfo {
  name: string
  description: string
}

export const STRUCTURED_CONSTRAINT_NAMES = [
  { value: 'price_max', label: 'Loyer maximum (€/mois charges comprises)' },
  { value: 'price_min', label: 'Loyer minimum (€/mois)' },
  { value: 'surface_min', label: 'Surface minimum (m²)' },
  { value: 'surface_max', label: 'Surface maximum (m²)' },
  { value: 'rooms_min', label: 'Nombre de pièces minimum' },
  { value: 'rooms_max', label: 'Nombre de pièces maximum' },
  { value: 'floor_min', label: 'Étage minimum (0 = RDC inclus)' },
  { value: 'furnished', label: 'Meublé (true/false)' },
  { value: 'city', label: 'Ville' },
  { value: 'district', label: 'Arrondissement / quartier' },
]
