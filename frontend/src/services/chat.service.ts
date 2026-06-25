import api from '@/lib/api'
import type {
  Conversation,
  Message,
  ChatResponse,
  Citation,
  PaginatedResponse,
} from '@/types'

export interface ConversationsParams {
  page?: number
  per_page?: number
  search?: string
}

export const chatService = {
  async getConversations(
    params?: ConversationsParams
  ): Promise<PaginatedResponse<Conversation>> {
    const response = await api.get<PaginatedResponse<Conversation>>(
      '/conversations',
      { params }
    )
    return response.data
  },

  async createConversation(data: {
    title?: string
    knowledge_base_id?: string
  }): Promise<Conversation> {
    const response = await api.post<Conversation>('/conversations', data)
    return response.data
  },

  async getConversation(id: string): Promise<Conversation> {
    const response = await api.get<Conversation>(`/conversations/${id}`)
    return response.data
  },

  async updateConversation(
    id: string,
    data: { title?: string; knowledge_base_id?: string }
  ): Promise<Conversation> {
    const response = await api.put<Conversation>(`/conversations/${id}`, data)
    return response.data
  },

  async deleteConversation(id: string): Promise<void> {
    await api.delete(`/conversations/${id}`)
  },

  async sendMessage(
    conversationId: string,
    content: string,
    knowledgeBaseId?: string
  ): Promise<ChatResponse> {
    const response = await api.post<ChatResponse>(
      `/conversations/${conversationId}/messages`,
      { content, knowledge_base_id: knowledgeBaseId }
    )
    return response.data
  },

  async streamMessage(
    conversationId: string,
    message: string,
    knowledgeBaseId: string | undefined,
    onChunk: (chunk: string) => void,
    onDone: () => void,
    onError: (error: Error) => void,
    onCitations?: (citations: Citation[]) => void,
    onSuggestions?: (suggestions: string[]) => void,
    signal?: AbortSignal
  ): Promise<void> {
    const token = localStorage.getItem('access_token')
    const baseUrl = import.meta.env.VITE_API_URL || '/api/v1'

    try {
      const response = await fetch(
        `${baseUrl}/conversations/${conversationId}/messages/stream`,
        {
          method: 'POST',
          headers: {
            'Content-Type': 'application/json',
            Authorization: `Bearer ${token}`,
          },
          body: JSON.stringify({
            content: message,
            knowledge_base_id: knowledgeBaseId,
          }),
          signal,
        }
      )

      if (!response.ok) {
        throw new Error(`HTTP error! status: ${response.status}`)
      }

      const reader = response.body?.getReader()
      if (!reader) {
        throw new Error('No reader available')
      }

      const decoder = new TextDecoder()
      let buffer = ''

      while (true) {
        const { done, value } = await reader.read()
        if (done) {
          onDone()
          break
        }

        buffer += decoder.decode(value, { stream: true })
        const lines = buffer.split('\n')
        buffer = lines.pop() || ''

        for (const line of lines) {
          if (line.startsWith('data: ')) {
            const data = line.slice(6)
            if (data === '[DONE]') {
              onDone()
              return
            }
            try {
              const parsed = JSON.parse(data)
              if (parsed.type === 'citations' && parsed.citations && onCitations) {
                onCitations(parsed.citations)
              } else if (parsed.type === 'suggestions' && parsed.suggestions && onSuggestions) {
                onSuggestions(parsed.suggestions)
              } else if (parsed.content) {
                onChunk(parsed.content)
              }
            } catch {
              onChunk(data)
            }
          }
        }
      }
    } catch (error) {
      if (error instanceof Error && error.name !== 'AbortError') {
        onError(error)
      }
    }
  },

  async getMessages(
    conversationId: string,
    params?: { page?: number; per_page?: number }
  ): Promise<PaginatedResponse<Message>> {
    const response = await api.get<PaginatedResponse<Message>>(
      `/conversations/${conversationId}/messages`,
      { params }
    )
    return response.data
  },
}
