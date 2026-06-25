import api from '@/lib/api'
import type { KnowledgeBase, PaginatedResponse } from '@/types'

export interface CreateKnowledgeBaseData {
  name: string
  description?: string
  project_id?: string
}

export interface UpdateKnowledgeBaseData {
  name?: string
  description?: string
}

export const knowledgeBaseService = {
  async getKnowledgeBases(
    projectId?: string
  ): Promise<PaginatedResponse<KnowledgeBase>> {
    const response = await api.get<PaginatedResponse<KnowledgeBase>>('/knowledge-bases', {
      params: { project_id: projectId },
    })
    return response.data
  },

  async createKnowledgeBase(
    data: CreateKnowledgeBaseData
  ): Promise<KnowledgeBase> {
    const response = await api.post<KnowledgeBase>(
      '/knowledge-bases',
      data
    )
    return response.data
  },

  async getKnowledgeBase(id: string): Promise<KnowledgeBase> {
    const response = await api.get<KnowledgeBase>(
      `/knowledge-bases/${id}`
    )
    return response.data
  },

  async updateKnowledgeBase(
    id: string,
    data: UpdateKnowledgeBaseData
  ): Promise<KnowledgeBase> {
    const response = await api.put<KnowledgeBase>(
      `/knowledge-bases/${id}`,
      data
    )
    return response.data
  },

  async deleteKnowledgeBase(id: string): Promise<void> {
    await api.delete(`/knowledge-bases/${id}`)
  },

  async assignDocuments(
    id: string,
    documentIds: string[]
  ): Promise<KnowledgeBase> {
    const response = await api.post<KnowledgeBase>(
      `/knowledge-bases/${id}/documents`,
      { document_ids: documentIds }
    )
    return response.data
  },

  async removeDocument(
    id: string,
    docId: string
  ): Promise<void> {
    await api.delete(`/knowledge-bases/${id}/documents/${docId}`)
  },

  async rebuildEmbeddings(id: string): Promise<void> {
    await api.post(`/knowledge-bases/${id}/rebuild`)
  },

  async getIndexingStatus(
    id: string
  ): Promise<{
    status: string
    embedding_model: string
    document_count: number
    vector_count: number
    is_indexed: boolean
    index_progress: string
  }> {
    const response = await api.get<{
      status: string
      embedding_model: string
      document_count: number
      vector_count: number
      is_indexed: boolean
      index_progress: string
    }>(`/knowledge-bases/${id}/status`)
    return response.data
  },
}
