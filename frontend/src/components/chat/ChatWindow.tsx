import { useState, useRef, useEffect, useCallback } from 'react'
import { Send, Loader2, Bot, ArrowDown } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { Textarea } from '@/components/ui/textarea'
import { ScrollArea } from '@/components/ui/scroll-area'
import { Avatar, AvatarFallback } from '@/components/ui/avatar'
import { MessageBubble } from './MessageBubble'
import { useAuthStore } from '@/stores/authStore'
import { useMessages } from '@/hooks/useChat'
import { chatService } from '@/services/chat.service'
import type { Message, Citation } from '@/types'

interface ChatWindowProps {
  conversationId: string
  knowledgeBaseId?: string
}

export function ChatWindow({
  conversationId,
  knowledgeBaseId,
}: ChatWindowProps) {
  const [input, setInput] = useState('')
  const [localMessages, setLocalMessages] = useState<Message[]>([])
  const [isStreaming, setIsStreaming] = useState(false)
  const [streamingContent, setStreamingContent] = useState('')
  const [streamingCitations, setStreamingCitations] = useState<Citation[]>([])
  const [showScrollButton, setShowScrollButton] = useState(false)
  const scrollRef = useRef<HTMLDivElement>(null)
  const inputRef = useRef<HTMLTextAreaElement>(null)
  const { user } = useAuthStore()

  const { data: messagesData, isLoading } = useMessages(conversationId)

  useEffect(() => {
    if (messagesData?.data) {
      setLocalMessages(messagesData.data)
    }
  }, [messagesData])

  const scrollToBottom = useCallback(() => {
    if (scrollRef.current) {
      const viewport = scrollRef.current.querySelector(
        '[data-radix-scroll-area-viewport]'
      )
      if (viewport) {
        viewport.scrollTop = viewport.scrollHeight
      }
    }
  }, [])

  useEffect(() => {
    scrollToBottom()
  }, [localMessages, streamingContent, scrollToBottom])

  const handleScroll = useCallback(() => {
    if (scrollRef.current) {
      const viewport = scrollRef.current.querySelector(
        '[data-radix-scroll-area-viewport]'
      )
      if (viewport) {
        const { scrollTop, scrollHeight, clientHeight } = viewport
        setShowScrollButton(scrollHeight - scrollTop - clientHeight > 200)
      }
    }
  }, [])

  const handleSend = async () => {
    const content = input.trim()
    if (!content || isStreaming) return

    setInput('')
    setStreamingContent('')
    setStreamingCitations([])

    const userMessage: Message = {
      id: `temp-${Date.now()}`,
      conversation_id: conversationId,
      role: 'user',
      content,
      citations: [],
      follow_up_questions: [],
      metadata: {},
      created_at: new Date().toISOString(),
    }

    setLocalMessages((prev) => [...prev, userMessage])
    setIsStreaming(true)

    let fullContent = ''
    let citationsAccum: Citation[] = []

    await chatService.streamMessage(
      conversationId,
      content,
      knowledgeBaseId,
      (chunk) => {
        fullContent += chunk
        setStreamingContent(fullContent)
      },
      () => {
        const assistantMessage: Message = {
          id: `temp-assistant-${Date.now()}`,
          conversation_id: conversationId,
          role: 'assistant',
          content: fullContent,
          citations: citationsAccum.length > 0 ? citationsAccum : streamingCitations,
          follow_up_questions: [],
          metadata: {},
          created_at: new Date().toISOString(),
        }
        setLocalMessages((prev) => [...prev, assistantMessage])
        setStreamingContent('')
        setStreamingCitations([])
        setIsStreaming(false)
      },
      (error) => {
        console.error('Stream error:', error)
        setIsStreaming(false)
        const errorMessage: Message = {
          id: `temp-error-${Date.now()}`,
          conversation_id: conversationId,
          role: 'assistant',
          content: fullContent || 'Sorry, I encountered an error. Please try again.',
          citations: citationsAccum.length > 0 ? citationsAccum : [],
          follow_up_questions: [],
          metadata: {},
          created_at: new Date().toISOString(),
        }
        setLocalMessages((prev) => [...prev, errorMessage])
      },
      (citations) => {
        citationsAccum = citations
        setStreamingCitations(citations)
      },
      (suggestions) => {
        // Suggestions will be available on page refresh from DB
      }
    )
  }

  const handleKeyDown = (e: React.KeyboardEvent) => {
    if (e.key === 'Enter' && !e.shiftKey) {
      e.preventDefault()
      handleSend()
    }
  }

  const handleCitationClick = (citationId: string) => {
    // Could open a citation panel
    console.log('Citation clicked:', citationId)
  }

  return (
    <div className="flex flex-col h-full">
      {/* Messages area */}
      <ScrollArea
        ref={scrollRef}
        className="flex-1 p-4"
        onScrollCapture={handleScroll}
      >
        {isLoading ? (
          <div className="flex items-center justify-center h-full">
            <Loader2 className="h-6 w-6 animate-spin text-muted-foreground" />
          </div>
        ) : localMessages.length === 0 && !isStreaming ? (
          <div className="flex flex-col items-center justify-center h-full text-center">
            <Bot className="h-16 w-16 text-muted-foreground/30 mb-4" />
            <h3 className="text-lg font-medium">Start a conversation</h3>
            <p className="text-sm text-muted-foreground mt-1 max-w-md">
              Ask questions about your documents and get answers with citations.
            </p>
          </div>
        ) : (
          <div className="space-y-6 max-w-3xl mx-auto">
            {localMessages.map((msg) => (
              <MessageBubble
                key={msg.id}
                message={msg}
                onCitationClick={handleCitationClick}
              />
            ))}

            {/* Streaming message */}
            {isStreaming && streamingContent && (
              <div className="flex gap-3">
                <div className="flex-shrink-0 mt-1">
                  <div className="h-8 w-8 rounded-full bg-primary/10 flex items-center justify-center">
                    <Bot className="h-4 w-4 text-primary" />
                  </div>
                </div>
                <div className="bg-muted rounded-2xl rounded-bl-sm px-4 py-3 max-w-[80%]">
                  <p className="text-sm whitespace-pre-wrap">
                    {streamingContent}
                    <span className="inline-block w-2 h-4 bg-primary ml-0.5 animate-pulse" />
                  </p>
                </div>
              </div>
            )}

            {/* Typing indicator */}
            {isStreaming && !streamingContent && (
              <div className="flex gap-3">
                <div className="flex-shrink-0 mt-1">
                  <div className="h-8 w-8 rounded-full bg-primary/10 flex items-center justify-center">
                    <Bot className="h-4 w-4 text-primary" />
                  </div>
                </div>
                <div className="bg-muted rounded-2xl rounded-bl-sm px-4 py-3">
                  <div className="flex gap-1">
                    <span className="w-2 h-2 rounded-full bg-foreground/40 animate-bounce [animation-delay:-0.3s]" />
                    <span className="w-2 h-2 rounded-full bg-foreground/40 animate-bounce [animation-delay:-0.15s]" />
                    <span className="w-2 h-2 rounded-full bg-foreground/40 animate-bounce" />
                  </div>
                </div>
              </div>
            )}
          </div>
        )}

        {/* Scroll to bottom button */}
        {showScrollButton && (
          <Button
            variant="secondary"
            size="icon"
            className="absolute bottom-4 right-4 rounded-full shadow-lg"
            onClick={scrollToBottom}
          >
            <ArrowDown className="h-4 w-4" />
          </Button>
        )}
      </ScrollArea>

      {/* Input area */}
      <div className="border-t p-4">
        <div className="max-w-3xl mx-auto">
          <div className="flex gap-3 items-end">
            <div className="flex-1 relative">
              <Textarea
                ref={inputRef}
                value={input}
                onChange={(e) => setInput(e.target.value)}
                onKeyDown={handleKeyDown}
                placeholder="Ask a question about your documents..."
                className="min-h-[44px] max-h-32 pr-12 resize-none"
                rows={1}
                disabled={isStreaming}
              />
            </div>
            <Button
              size="icon"
              className="h-11 w-11 shrink-0"
              onClick={handleSend}
              disabled={!input.trim() || isStreaming}
            >
              {isStreaming ? (
                <Loader2 className="h-4 w-4 animate-spin" />
              ) : (
                <Send className="h-4 w-4" />
              )}
            </Button>
          </div>
          <p className="text-xs text-muted-foreground mt-2 text-center">
            Press Enter to send, Shift+Enter for new line
          </p>
        </div>
      </div>
    </div>
  )
}
