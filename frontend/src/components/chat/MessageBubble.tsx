import ReactMarkdown from 'react-markdown'
import rehypeHighlight from 'rehype-highlight'
import { Bot, User } from 'lucide-react'
import { cn } from '@/lib/utils'
import { Button } from '@/components/ui/button'
import { formatDateTime } from '@/lib/utils'
import type { Message } from '@/types'

interface MessageBubbleProps {
  message: Message
  onCitationClick?: (citationId: string) => void
}

export function MessageBubble({
  message,
  onCitationClick,
}: MessageBubbleProps) {
  const isUser = message.role === 'user'

  return (
    <div
      className={cn(
        'flex gap-3 w-full',
        isUser ? 'justify-end' : 'justify-start'
      )}
    >
      {!isUser && (
        <div className="flex-shrink-0 mt-1">
          <div className="h-8 w-8 rounded-full bg-primary/10 flex items-center justify-center">
            <Bot className="h-4 w-4 text-primary" />
          </div>
        </div>
      )}

      <div
        className={cn(
          'max-w-[80%] space-y-2',
          isUser && 'items-end flex flex-col'
        )}
      >
        <div
          className={cn(
            'rounded-2xl px-4 py-3',
            isUser
              ? 'bg-primary text-primary-foreground rounded-br-sm'
              : 'bg-muted rounded-bl-sm'
          )}
        >
          {isUser ? (
            <p className="text-sm whitespace-pre-wrap">{message.content}</p>
          ) : (
            <div className="prose prose-sm dark:prose-invert max-w-none">
              <ReactMarkdown rehypePlugins={[rehypeHighlight]}>
                {message.content}
              </ReactMarkdown>
            </div>
          )}
        </div>

        {/* Citations */}
        {message.citations && message.citations.length > 0 && (
          <div className="flex flex-wrap gap-2">
            {message.citations.map((citation, idx) => (
              <Button
                key={citation.id || `citation-${idx}`}
                variant="outline"
                size="sm"
                className="text-xs h-7 gap-1"
                onClick={() => onCitationClick?.(citation.id || String(idx))}
              >
                <span className="font-medium">
                  {citation.document_name || citation.source || 'Source'}
                </span>
                {(citation.page_number || citation.page) && (
                  <span className="text-muted-foreground">
                    p.{citation.page_number || citation.page}
                  </span>
                )}
              </Button>
            ))}
          </div>
        )}

        {/* Follow-up questions */}
        {message.follow_up_questions &&
          message.follow_up_questions.length > 0 && (
            <div className="flex flex-wrap gap-2">
              {message.follow_up_questions.map((q, i) => (
                <Button
                  key={i}
                  variant="secondary"
                  size="sm"
                  className="text-xs h-7 rounded-full"
                >
                  {q}
                </Button>
              ))}
            </div>
          )}

        <span className="text-[10px] text-muted-foreground px-1">
          {formatDateTime(message.created_at)}
        </span>
      </div>

      {isUser && (
        <div className="flex-shrink-0 mt-1">
          <div className="h-8 w-8 rounded-full bg-primary flex items-center justify-center">
            <User className="h-4 w-4 text-primary-foreground" />
          </div>
        </div>
      )}
    </div>
  )
}
