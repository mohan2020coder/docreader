import { FileText, BookOpen, MessageSquare, Database } from 'lucide-react'
import { StatsCard } from '@/components/dashboard/StatsCard'
import { RecentUploads } from '@/components/dashboard/RecentUploads'
import { StorageBar } from '@/components/dashboard/StorageBar'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { Button } from '@/components/ui/button'
import { useDocuments } from '@/hooks/useDocuments'
import { useConversations } from '@/hooks/useChat'
import { useKnowledgeBases } from '@/hooks/useKnowledgeBases'
import { useProjects } from '@/hooks/useProjects'
import { useOrganizationStats } from '@/hooks/useOrganization'
import { useAuthStore } from '@/stores/authStore'
import { useEffect, useState } from 'react'

export function DashboardPage() {
  const { data: docsData, isLoading: docsLoading } = useDocuments({
    per_page: 5,
    sort_by: 'created_at',
    sort_order: 'desc',
  })
  const { data: convData } = useConversations({ per_page: 5 })
  const user = useAuthStore((state) => state.user)

  const { data: projects } = useProjects()
  const [projectId, setProjectId] = useState<string | undefined>(undefined)
  useEffect(() => {
    if (projects?.data && projects.data.length > 0) {
      setProjectId(projects.data[0].id)
    }
  }, [projects])

  const { data: kbData } = useKnowledgeBases(projectId)
  const { data: orgStats } = useOrganizationStats(user?.organization_id)

  const recentDocs = docsData?.data || []
  const totalDocs = docsData?.total || 0
  const totalKbs = kbData?.total || 0
  const totalConvs = convData?.total || 0

  const indexedDocs =
    docsData?.data?.filter((d) => d.status === 'indexed').length || 0

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-3xl font-bold tracking-tight">
          Welcome back, {user?.name?.split(' ')[0] || 'User'}
        </h1>
        <p className="text-muted-foreground">
          Here&apos;s what&apos;s happening with your documents.
        </p>
      </div>

      {/* Stats */}
      <div className="grid gap-4 md:grid-cols-2 lg:grid-cols-4">
        <StatsCard
          icon={FileText}
          label="Total Documents"
          value={totalDocs}
        />
        <StatsCard
          icon={BookOpen}
          label="Knowledge Bases"
          value={totalKbs}
        />
        <StatsCard
          icon={MessageSquare}
          label="Conversations"
          value={totalConvs}
        />
        <StatsCard
          icon={Database}
          label="Indexed Documents"
          value={indexedDocs}
        />
      </div>

      <div className="grid gap-6 lg:grid-cols-3">
        {/* Recent uploads */}
        <Card className="lg:col-span-2">
          <CardHeader className="flex flex-row items-center justify-between">
            <CardTitle className="text-lg">Recent Uploads</CardTitle>
            <Button variant="outline" size="sm" asChild>
              <a href="/documents">View all</a>
            </Button>
          </CardHeader>
          <CardContent>
            <RecentUploads documents={recentDocs} isLoading={docsLoading} />
          </CardContent>
        </Card>

        {/* Storage & Quick info */}
        <div className="space-y-6">
          <Card>
            <CardHeader>
              <CardTitle className="text-lg">Storage</CardTitle>
            </CardHeader>
            <CardContent>
              <StorageBar
                used={orgStats?.storage_used ?? 0}
                limit={orgStats?.storage_limit ?? 1073741824}
              />
            </CardContent>
          </Card>

          <Card>
            <CardHeader>
              <CardTitle className="text-lg">Quick Actions</CardTitle>
            </CardHeader>
            <CardContent className="space-y-2">
              <Button className="w-full justify-start" asChild>
                <a href="/documents">
                  <FileText className="h-4 w-4 mr-2" />
                  Upload Document
                </a>
              </Button>
              <Button className="w-full justify-start" variant="secondary" asChild>
                <a href="/chat">
                  <MessageSquare className="h-4 w-4 mr-2" />
                  Start Chat
                </a>
              </Button>
            </CardContent>
          </Card>
        </div>
      </div>
    </div>
  )
}
