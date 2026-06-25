import api from '@/lib/api'
import type { Organization } from '@/types'

export interface OrgStats {
  total_users: number
  total_documents: number
  total_projects: number
  total_knowledge_bases: number
  storage_used: number
  storage_limit: number
  storage_percent: number
}

export const organizationsService = {
  async getOrganization(id: string): Promise<Organization> {
    const response = await api.get<Organization>(`/organizations/${id}`)
    return response.data
  },

  async getOrganizationStats(id: string): Promise<OrgStats> {
    const response = await api.get<OrgStats>(`/organizations/${id}/stats`)
    return response.data
  },
}
