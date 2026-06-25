import api from '@/lib/api'
import type { User, Organization, SystemStats } from '@/types'

export const adminService = {
  async getUsers(): Promise<User[]> {
    const response = await api.get<User[]>('/users')
    return response.data
  },

  async getUser(id: string): Promise<User> {
    const response = await api.get<User>(`/users/${id}`)
    return response.data
  },

  async updateUser(
    id: string,
    data: Partial<User>
  ): Promise<User> {
    const response = await api.put<User>(`/users/${id}`, data)
    return response.data
  },

  async deleteUser(id: string): Promise<void> {
    await api.delete(`/users/${id}`)
  },

  async getOrganizations(): Promise<Organization[]> {
    const response = await api.get<Organization[]>('/organizations')
    return response.data
  },

  async getOrganization(id: string): Promise<Organization> {
    const response = await api.get<Organization>(
      `/organizations/${id}`
    )
    return response.data
  },

  async updateOrganization(
    id: string,
    data: Partial<Organization>
  ): Promise<Organization> {
    const response = await api.put<Organization>(
      `/organizations/${id}`,
      data
    )
    return response.data
  },

  async getSystemStats(): Promise<SystemStats> {
    const response = await api.get<SystemStats>('/admin/stats')
    return response.data
  },
}
