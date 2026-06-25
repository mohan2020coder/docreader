import { useState, useEffect } from 'react'
import { Plus } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { KBList } from '@/components/knowledgebase/KBList'
import { CreateKBDialog } from '@/components/knowledgebase/CreateKBDialog'
import {
  useKnowledgeBases,
  useDeleteKnowledgeBase,
} from '@/hooks/useKnowledgeBases'
import { useProjects, useCreateProject } from '@/hooks/useProjects'

export function KnowledgeBasesPage() {
  const [createOpen, setCreateOpen] = useState(false)
  const [projectId, setProjectId] = useState<string | undefined>(undefined)
  const { data: projects, isLoading: projectsLoading } = useProjects()
  const createProject = useCreateProject()

  useEffect(() => {
    if (!projectsLoading && projects?.data) {
      if (projects.data.length > 0) {
        setProjectId(projects.data[0].id)
      }
    }
  }, [projects, projectsLoading])

  const { data: knowledgeBases, isLoading } = useKnowledgeBases(projectId)
  const deleteMutation = useDeleteKnowledgeBase()

  const handleCreate = () => {
    if (projectsLoading) return
    if (!projectId) {
      createProject.mutate(
        { name: 'Default Project', description: 'Auto-created default project' },
        {
          onSuccess: (project) => {
            setProjectId(project.id)
            setCreateOpen(true)
          },
        }
      )
      return
    }
    setCreateOpen(true)
  }

  const handleDelete = async (id: string) => {
    if (window.confirm('Delete this knowledge base permanently?')) {
      await deleteMutation.mutateAsync(id)
    }
  }

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-3xl font-bold tracking-tight">
            Knowledge Bases
          </h1>
          <p className="text-muted-foreground">
            Organize your documents into searchable knowledge bases
          </p>
        </div>
        <Button onClick={handleCreate}>
          <Plus className="h-4 w-4 mr-2" />
          Create
        </Button>
      </div>

      <KBList
        knowledgeBases={knowledgeBases?.data}
        isLoading={isLoading}
        onDelete={handleDelete}
        onCreateClick={handleCreate}
      />

      <CreateKBDialog
        open={createOpen}
        onOpenChange={setCreateOpen}
        projectId={projectId}
      />
    </div>
  )
}
