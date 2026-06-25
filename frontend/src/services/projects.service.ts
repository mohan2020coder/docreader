import api from '@/lib/api'
import type { Project, PaginatedResponse } from '@/types'

export const projectsService = {
  async getProjects(): Promise<PaginatedResponse<Project>> {
    const response = await api.get<PaginatedResponse<Project>>('/projects')
    return response.data
  },

  async getProject(id: string): Promise<Project> {
    const response = await api.get<Project>(`/projects/${id}`)
    return response.data
  },

  async createProject(name: string, description?: string): Promise<Project> {
    const response = await api.post<Project>('/projects', {
      name,
      description: description || '',
    })
    return response.data
  },

  async updateProject(
    id: string,
    data: { name?: string; description?: string }
  ): Promise<Project> {
    const response = await api.put<Project>(`/projects/${id}`, data)
    return response.data
  },

  async deleteProject(id: string): Promise<void> {
    await api.delete(`/projects/${id}`)
  },
}
