import api from '@/lib/api'
import type {
  Document,
  DocumentVersion,
  PaginatedResponse,
} from '@/types'

export interface DocumentQueryParams {
  page?: number
  per_page?: number
  search?: string
  status?: string
  project_id?: string
  knowledge_base_id?: string
  sort_by?: string
  sort_order?: 'asc' | 'desc'
}

export const documentsService = {
  async getDocuments(
    params?: DocumentQueryParams
  ): Promise<PaginatedResponse<Document>> {
    const response = await api.get<PaginatedResponse<Document>>('/documents', {
      params,
    })
    return response.data
  },

  async getDocument(id: string): Promise<Document> {
    const response = await api.get<Document>(`/documents/${id}`)
    return response.data
  },

  async uploadDocument(
    file: File,
    projectId?: string,
    knowledgeBaseId?: string
  ): Promise<Document> {
    const formData = new FormData()
    formData.append('file', file)

    const params: Record<string, string> = {}
    if (projectId) params.project_id = projectId
    if (knowledgeBaseId) params.knowledge_base_id = knowledgeBaseId

    const response = await api.post<Document>('/documents/upload', formData, {
      headers: { 'Content-Type': 'multipart/form-data' },
      params,
      onUploadProgress: (progressEvent) => {
        const percentCompleted = Math.round(
          (progressEvent.loaded * 100) / (progressEvent.total || 100)
        )
        console.log(`Upload progress: ${percentCompleted}%`)
      },
    })
    return response.data
  },

  async deleteDocument(id: string): Promise<void> {
    await api.delete(`/documents/${id}`)
  },

  async downloadDocument(id: string): Promise<Blob> {
    const response = await api.get<Blob>(`/documents/${id}/download`, {
      responseType: 'blob',
    })
    return response.data
  },

  async getDocumentVersions(
    id: string
  ): Promise<DocumentVersion[]> {
    const response = await api.get<DocumentVersion[]>(
      `/documents/${id}/versions`
    )
    return response.data
  },

  async reprocessDocument(id: string): Promise<Document> {
    const response = await api.post<Document>(`/documents/${id}/reprocess`)
    return response.data
  },
}
