import { useState, useEffect } from 'react'
import { useNavigate } from 'react-router-dom'
import { MessageSquare, Plus, Loader2 } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { Card } from '@/components/ui/card'
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
  DialogDescription,
  DialogFooter,
} from '@/components/ui/dialog'
import { Label } from '@/components/ui/label'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { ConversationList } from '@/components/chat/ConversationList'
import { useCreateConversation } from '@/hooks/useChat'
import { useProjects } from '@/hooks/useProjects'
import { useKnowledgeBases } from '@/hooks/useKnowledgeBases'
import { toast } from 'sonner'

export function ChatPage() {
  const navigate = useNavigate()
  const createConversation = useCreateConversation()
  const [newChatOpen, setNewChatOpen] = useState(false)
  const [selectedKbId, setSelectedKbId] = useState<string>('')

  const { data: projects, isLoading: projectsLoading } = useProjects()
  const [projectId, setProjectId] = useState<string | undefined>(undefined)

  useEffect(() => {
    if (!projectsLoading && projects?.data) {
      if (projects.data.length > 0) {
        setProjectId(projects.data[0].id)
      }
    }
  }, [projects, projectsLoading])

  const { data: knowledgeBases, isLoading: kbsLoading } =
    useKnowledgeBases(projectId)

  const handleNewChat = async () => {
    if (!projectId) {
      toast.error('No project available. Create a project first.')
      return
    }
    setSelectedKbId('')
    setNewChatOpen(true)
  }

  const handleCreateConversation = async () => {
    if (!selectedKbId) {
      toast.error('Please select a knowledge base')
      return
    }
    const conv = await createConversation.mutateAsync({
      title: 'New Chat',
      knowledge_base_id: selectedKbId,
    })
    setNewChatOpen(false)
    navigate(`/chat/${conv.id}`)
  }

  return (
    <div className="flex h-[calc(100vh-8rem)] -m-6">
      {/* Conversation sidebar */}
      <div className="w-72 border-r bg-card hidden md:flex flex-col">
        <ConversationList />
      </div>

      {/* Main area */}
      <div className="flex-1 flex items-center justify-center">
        <div className="text-center max-w-md">
          <div className="mx-auto w-16 h-16 rounded-full bg-primary/10 flex items-center justify-center mb-4">
            <MessageSquare className="h-8 w-8 text-primary" />
          </div>
          <h2 className="text-2xl font-bold mb-2">DocReader Chat</h2>
          <p className="text-muted-foreground mb-6">
            Ask questions about your documents. Select a conversation or start a
            new one.
          </p>
          <Button size="lg" onClick={handleNewChat}>
            <Plus className="h-4 w-4 mr-2" />
            New Conversation
          </Button>
        </div>
      </div>

      <Dialog open={newChatOpen} onOpenChange={setNewChatOpen}>
        <DialogContent className="sm:max-w-md">
          <DialogHeader>
            <DialogTitle>New Conversation</DialogTitle>
            <DialogDescription>
              Select a knowledge base to chat with.
            </DialogDescription>
          </DialogHeader>

          <div className="space-y-4 py-2">
            <div className="space-y-2">
              <Label htmlFor="kb">Knowledge Base</Label>
              {kbsLoading ? (
                <div className="flex items-center gap-2 text-sm text-muted-foreground">
                  <Loader2 className="h-4 w-4 animate-spin" />
                  Loading knowledge bases...
                </div>
              ) : (
                <Select
                  value={selectedKbId}
                  onValueChange={setSelectedKbId}
                >
                  <SelectTrigger>
                    <SelectValue placeholder="Select a knowledge base" />
                  </SelectTrigger>
                  <SelectContent>
                    {knowledgeBases?.data?.map((kb) => (
                      <SelectItem key={kb.id} value={kb.id}>
                        {kb.name}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
              )}
            </div>
          </div>

          <DialogFooter>
            <Button variant="outline" onClick={() => setNewChatOpen(false)}>
              Cancel
            </Button>
            <Button
              onClick={handleCreateConversation}
              disabled={!selectedKbId || createConversation.isPending}
            >
              {createConversation.isPending && (
                <Loader2 className="h-4 w-4 mr-2 animate-spin" />
              )}
              Start Chat
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </div>
  )
}
