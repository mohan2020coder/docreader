import { useState, useEffect } from 'react'
import { useParams } from 'react-router-dom'
import { ChatWindow } from '@/components/chat/ChatWindow'
import { ConversationList } from '@/components/chat/ConversationList'
import { useConversation, useUpdateConversation } from '@/hooks/useChat'
import { useKnowledgeBases } from '@/hooks/useKnowledgeBases'
import { useProjects } from '@/hooks/useProjects'
import { useAuthStore } from '@/stores/authStore'
import { Loader2, Settings2 } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { Label } from '@/components/ui/label'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { toast } from 'sonner'

export function ConversationPage() {
  const { id } = useParams<{ id: string }>()
  const { data: conversation, isLoading } = useConversation(id!)
  const [showKbSelector, setShowKbSelector] = useState(false)
  const [selectedKbId, setSelectedKbId] = useState<string>('')
  const [activeKbId, setActiveKbId] = useState<string | undefined>(undefined)

  const { data: projects } = useProjects()
  const firstProjectId = projects?.data?.[0]?.id
  const { data: knowledgeBases } = useKnowledgeBases(firstProjectId)
  const updateConversation = useUpdateConversation()

  useEffect(() => {
    if (conversation?.knowledge_base_id) {
      setActiveKbId(conversation.knowledge_base_id)
      setSelectedKbId(conversation.knowledge_base_id)
    }
  }, [conversation])

  if (isLoading) {
    return (
      <div className="flex h-[calc(100vh-8rem)] -m-6">
        <div className="w-72 border-r bg-card hidden md:block" />
        <div className="flex-1 flex items-center justify-center">
          <Loader2 className="h-6 w-6 animate-spin text-muted-foreground" />
        </div>
      </div>
    )
  }

  if (!conversation) {
    return (
      <div className="flex h-[calc(100vh-8rem)] -m-6">
        <div className="w-72 border-r bg-card hidden md:block" />
        <div className="flex-1 flex items-center justify-center">
          <p className="text-muted-foreground">Conversation not found</p>
        </div>
      </div>
    )
  }

  const handleKbChange = (value: string) => {
    setSelectedKbId(value)
    setShowKbSelector(false)
    setActiveKbId(value)
    updateConversation.mutate({
      id: id!,
      data: { knowledge_base_id: value },
    })
    toast.success('Knowledge base updated')
  }

  return (
    <div className="flex h-[calc(100vh-8rem)] -m-6">
      <div className="w-72 border-r bg-card hidden md:flex flex-col">
        <ConversationList />
      </div>
      <div className="flex-1 flex flex-col">
        <div className="border-b px-4 py-2 flex items-center gap-2 bg-card">
          <span className="text-xs text-muted-foreground">
            KB:{' '}
            {knowledgeBases?.data?.find((kb) => kb.id === activeKbId)?.name ||
              'None'}
          </span>
          {showKbSelector ? (
            <div className="flex items-center gap-2 ml-2">
              <Select
                value={selectedKbId}
                onValueChange={setSelectedKbId}
              >
                <SelectTrigger className="h-7 text-xs w-48">
                  <SelectValue placeholder="Select KB" />
                </SelectTrigger>
                <SelectContent>
                  {knowledgeBases?.data?.map((kb) => (
                    <SelectItem key={kb.id} value={kb.id}>
                      {kb.name}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
              <Button
                size="sm"
                variant="outline"
                className="h-7 text-xs"
                onClick={() => handleKbChange(selectedKbId)}
              >
                Apply
              </Button>
              <Button
                size="sm"
                variant="ghost"
                className="h-7 text-xs"
                onClick={() => setShowKbSelector(false)}
              >
                Cancel
              </Button>
            </div>
          ) : (
            <Button
              size="sm"
              variant="ghost"
              className="h-7 text-xs ml-1"
              onClick={() => setShowKbSelector(true)}
            >
              <Settings2 className="h-3 w-3 mr-1" />
              Change
            </Button>
          )}
        </div>
        <ChatWindow
          conversationId={id!}
          knowledgeBaseId={activeKbId}
        />
      </div>
    </div>
  )
}
