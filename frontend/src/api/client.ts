import axios from 'axios'
import type { Constraint, Flow, Listing, PluginInfo } from '../types'

const http = axios.create({ baseURL: '/api' })

// ---- Flows ----
export const getFlows = () => http.get<Flow[]>('/flows').then(r => r.data)
export const getFlow = (id: number) => http.get<Flow>(`/flows/${id}`).then(r => r.data)
export const createFlow = (data: Pick<Flow, 'name' | 'description'>) =>
  http.post<Flow>('/flows', data).then(r => r.data)
export const updateFlow = (id: number, data: Partial<Flow>) =>
  http.put<Flow>(`/flows/${id}`, data).then(r => r.data)
export const deleteFlow = (id: number) => http.delete(`/flows/${id}`)

// ---- Constraints ----
export const getConstraints = (flowId: number) =>
  http.get<Constraint[]>(`/flows/${flowId}/constraints`).then(r => r.data)
export const createConstraint = (flowId: number, data: Omit<Constraint, 'id' | 'flow_id' | 'created_at' | 'updated_at'>) =>
  http.post<Constraint>(`/flows/${flowId}/constraints`, data).then(r => r.data)
export const updateConstraint = (flowId: number, id: number, data: Partial<Constraint>) =>
  http.put<Constraint>(`/flows/${flowId}/constraints/${id}`, data).then(r => r.data)
export const deleteConstraint = (flowId: number, id: number) =>
  http.delete(`/flows/${flowId}/constraints/${id}`)

// ---- Listings ----
export const getListings = (flowId: number) =>
  http.get<Listing[]>(`/flows/${flowId}/listings`).then(r => r.data)
export const createListing = (flowId: number, data: Partial<Listing>) =>
  http.post<Listing>(`/flows/${flowId}/listings`, data).then(r => r.data)
export const updateListing = (flowId: number, id: number, data: Partial<Listing>) =>
  http.put<Listing>(`/flows/${flowId}/listings/${id}`, data).then(r => r.data)
export const deleteListing = (flowId: number, id: number) =>
  http.delete(`/flows/${flowId}/listings/${id}`)

// ---- Actions ----
export const scrapeListings = (flowId: number, plugins?: string[]) =>
  http.post<{ scraped: number; listings: Listing[] }>(`/flows/${flowId}/scrape`, { plugins }).then(r => r.data)

export const reviewAllListings = (flowId: number) =>
  http.post<{ reviewed: number; listings: Listing[] }>(`/flows/${flowId}/review`).then(r => r.data)

export const reviewOneListing = (flowId: number, listingId: number) =>
  http.post<Listing>(`/flows/${flowId}/review/${listingId}`).then(r => r.data)

export const downloadReport = async (flowId: number, flowName: string) => {
  const resp = await http.get(`/flows/${flowId}/report`, { responseType: 'blob' })
  const url = URL.createObjectURL(resp.data)
  const a = document.createElement('a')
  a.href = url
  a.download = `rentflow_${flowName.replace(/\s+/g, '_')}.xlsx`
  a.click()
  URL.revokeObjectURL(url)
}

// ---- Plugins ----
export const getPlugins = () => http.get<PluginInfo[]>('/plugins').then(r => r.data)
