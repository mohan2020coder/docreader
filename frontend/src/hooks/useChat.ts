import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { chatService } from '@/services/chat.service'
import type { ConversationsParams } from '@/services/chat.service'
import { toast } from 'sonner'

export function useConversations(params?: ConversationsParams) {
  return useQuery({
    queryKey: ['conversations', params],
    queryFn: () => chatService.getConversations(params),
  })
}

export function useCreateConversation() {
  const queryClient = useQueryClient()

  return useMutation({
    mutationFn: (data: { title?: string; knowledge_base_id?: string }) =>
      chatService.createConversation(data),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['conversations'] })
    },
    onError: (error: Error) => {
      toast.error(error.message || 'Failed to create conversation')
    },
  })
}

export function useConversation(id: string) {
  return useQuery({
    queryKey: ['conversation', id],
    queryFn: () => chatService.getConversation(id),
    enabled: !!id,
  })
}

export function useUpdateConversation() {
  const queryClient = useQueryClient()

  return useMutation({
    mutationFn: ({
      id,
      data,
    }: {
      id: string
      data: { title?: string; knowledge_base_id?: string }
    }) => chatService.updateConversation(id, data),
    onSuccess: (_, { id }) => {
      queryClient.invalidateQueries({ queryKey: ['conversation', id] })
      queryClient.invalidateQueries({ queryKey: ['conversations'] })
    },
    onError: (error: Error) => {
      toast.error(error.message || 'Failed to update conversation')
    },
  })
}

export function useDeleteConversation() {
  const queryClient = useQueryClient()

  return useMutation({
    mutationFn: (id: string) => chatService.deleteConversation(id),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['conversations'] })
      toast.success('Conversation deleted')
    },
    onError: (error: Error) => {
      toast.error(error.message || 'Failed to delete conversation')
    },
  })
}

export function useSendMessage() {
  const queryClient = useQueryClient()

  return useMutation({
    mutationFn: ({
      conversationId,
      content,
      knowledgeBaseId,
    }: {
      conversationId: string
      content: string
      knowledgeBaseId?: string
    }) =>
      chatService.sendMessage(conversationId, content, knowledgeBaseId),
    onSuccess: (_, { conversationId }) => {
      queryClient.invalidateQueries({
        queryKey: ['conversation-messages', conversationId],
      })
      queryClient.invalidateQueries({
        queryKey: ['conversation', conversationId],
      })
    },
    onError: (error: Error) => {
      toast.error(error.message || 'Failed to send message')
    },
  })
}

export function useMessages(
  conversationId: string,
  params?: { page?: number; per_page?: number }
) {
  return useQuery({
    queryKey: ['conversation-messages', conversationId, params],
    queryFn: () => chatService.getMessages(conversationId, params),
    enabled: !!conversationId,
  })
}
