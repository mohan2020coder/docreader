import { useQuery } from '@tanstack/react-query'
import { adminService } from '@/services/admin.service'
import { StatsCard } from '@/components/dashboard/StatsCard'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { Skeleton } from '@/components/ui/skeleton'
import {
  FileText,
  BookOpen,
  Users,
  Building2,
  Database,
  MessageSquare,
} from 'lucide-react'
import {
  BarChart,
  Bar,
  XAxis,
  YAxis,
  CartesianGrid,
  Tooltip,
  ResponsiveContainer,
} from 'recharts'

export function AdminPage() {
  const { data: stats, isLoading } = useQuery({
    queryKey: ['admin-stats'],
    queryFn: () => adminService.getSystemStats(),
  })

  if (isLoading) {
    return (
      <div className="space-y-6">
        <div className="grid gap-4 md:grid-cols-2 lg:grid-cols-3">
          {Array.from({ length: 6 }).map((_, i) => (
            <Skeleton key={i} className="h-28" />
          ))}
        </div>
        <Skeleton className="h-80" />
      </div>
    )
  }

  if (!stats) {
    return <p className="text-muted-foreground">Failed to load stats</p>
  }

  return (
    <div className="space-y-6">
      <h1 className="text-3xl font-bold tracking-tight">
        Admin Dashboard
      </h1>

      <div className="grid gap-4 md:grid-cols-2 lg:grid-cols-3">
        <StatsCard
          icon={FileText}
          label="Total Documents"
          value={stats.total_documents}
        />
        <StatsCard
          icon={BookOpen}
          label="Knowledge Bases"
          value={stats.total_knowledge_bases}
        />
        <StatsCard
          icon={Users}
          label="Users"
          value={stats.total_users}
        />
        <StatsCard
          icon={Building2}
          label="Organizations"
          value={stats.total_organizations}
        />
        <StatsCard
          icon={Database}
          label="Storage Used"
          value={`${(stats.total_storage_used / (1024 * 1024 * 1024)).toFixed(2)} GB`}
        />
        <StatsCard
          icon={MessageSquare}
          label="Total Queries"
          value={stats.total_queries}
        />
      </div>

      {/* Documents by status */}
      {stats.documents_by_status && (
        <div className="grid gap-6 md:grid-cols-2">
          <Card>
            <CardHeader>
              <CardTitle className="text-lg">
                Documents by Status
              </CardTitle>
            </CardHeader>
            <CardContent>
              <div className="space-y-3">
                {Object.entries(stats.documents_by_status).map(
                  ([status, count]) => (
                    <div
                      key={status}
                      className="flex items-center justify-between"
                    >
                      <span className="text-sm capitalize">{status}</span>
                      <span className="font-medium">{count}</span>
                    </div>
                  )
                )}
              </div>
            </CardContent>
          </Card>

          {/* Queries over time */}
          {stats.queries_over_time?.length > 0 && (
            <Card>
              <CardHeader>
                <CardTitle className="text-lg">
                  Queries Over Time
                </CardTitle>
              </CardHeader>
              <CardContent>
                <div className="h-64">
                  <ResponsiveContainer width="100%" height="100%">
                    <BarChart data={stats.queries_over_time}>
                      <CartesianGrid strokeDasharray="3 3" />
                      <XAxis
                        dataKey="date"
                        tick={{ fontSize: 12 }}
                      />
                      <YAxis tick={{ fontSize: 12 }} />
                      <Tooltip />
                      <Bar
                        dataKey="count"
                        fill="hsl(var(--primary))"
                        radius={[4, 4, 0, 0]}
                      />
                    </BarChart>
                  </ResponsiveContainer>
                </div>
              </CardContent>
            </Card>
          )}
        </div>
      )}
    </div>
  )
}
