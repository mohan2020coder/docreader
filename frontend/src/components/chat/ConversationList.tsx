import { useState } from 'react'
import { useNavigate, useParams } from 'react-router-dom'
import { cn } from '@/lib/utils'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { ScrollArea } from '@/components/ui/scroll-area'
import { Skeleton } from '@/components/ui/skeleton'
import {
  MessageSquare,
  Plus,
  Search,
  Trash2,
  MoreHorizontal,
} from 'lucide-react'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import { formatDate } from '@/lib/utils'
import { useConversations, useDeleteConversation } from '@/hooks/useChat'
import type { Conversation } from '@/types'

export function ConversationList() {
  const [search, setSearch] = useState('')
  const navigate = useNavigate()
  const { id } = useParams()
  const { data, isLoading } = useConversations({ search })
  const deleteMutation = useDeleteConversation()
  const conversations = data?.data || []

  const handleDelete = async (e: React.MouseEvent, convId: string) => {
    e.stopPropagation()
    await deleteMutation.mutateAsync(convId)
    if (id === convId) {
      navigate('/chat')
    }
  }

  return (
    <div className="flex flex-col h-full">
      <div className="p-3 border-b">
        <Button
          className="w-full justify-start gap-2"
          onClick={() => navigate('/chat')}
        >
          <Plus className="h-4 w-4" />
          New Chat
        </Button>
      </div>

      <div className="p-3">
        <div className="relative">
          <Search className="absolute left-3 top-1/2 -translate-y-1/2 h-4 w-4 text-muted-foreground" />
          <Input
            placeholder="Search conversations..."
            value={search}
            onChange={(e) => setSearch(e.target.value)}
            className="pl-9 h-9 text-sm"
          />
        </div>
      </div>

      <ScrollArea className="flex-1">
        {isLoading ? (
          <div className="p-3 space-y-2">
            {Array.from({ length: 5 }).map((_, i) => (
              <Skeleton key={i} className="h-16 w-full" />
            ))}
          </div>
        ) : conversations.length === 0 ? (
          <div className="text-center py-8 px-4">
            <MessageSquare className="h-8 w-8 mx-auto text-muted-foreground/50" />
            <p className="mt-2 text-sm text-muted-foreground">
              {search ? 'No conversations found' : 'Start a new chat'}
            </p>
          </div>
        ) : (
          <div className="p-1 space-y-0.5">
            {conversations.map((conv: Conversation) => (
              <button
                key={conv.id}
                onClick={() => navigate(`/chat/${conv.id}`)}
                className={cn(
                  'w-full text-left px-3 py-2.5 rounded-lg text-sm transition-colors group',
                  id === conv.id
                    ? 'bg-accent text-accent-foreground'
                    : 'hover:bg-accent/50'
                )}
              >
                <div className="flex items-center justify-between">
                  <div className="flex items-center gap-2 min-w-0">
                    <MessageSquare className="h-4 w-4 shrink-0 text-muted-foreground" />
                    <span className="truncate font-medium">
                      {conv.title || 'Untitled'}
                    </span>
                  </div>
                  <DropdownMenu>
                    <DropdownMenuTrigger asChild>
                      <Button
                        variant="ghost"
                        size="icon"
                        className="h-6 w-6 opacity-0 group-hover:opacity-100 shrink-0"
                        onClick={(e) => e.stopPropagation()}
                      >
                        <MoreHorizontal className="h-3 w-3" />
                      </Button>
                    </DropdownMenuTrigger>
                    <DropdownMenuContent align="end">
                      <DropdownMenuItem
                        className="text-destructive"
                        onClick={(e) => handleDelete(e, conv.id)}
                      >
                        <Trash2 className="h-4 w-4 mr-2" />
                        Delete
                      </DropdownMenuItem>
                    </DropdownMenuContent>
                  </DropdownMenu>
                </div>
                <p className="text-xs text-muted-foreground mt-0.5">
                  {conv.message_count} messages ·{' '}
                  {formatDate(conv.created_at)}
                </p>
              </button>
            ))}
          </div>
        )}
      </ScrollArea>
    </div>
  )
}
