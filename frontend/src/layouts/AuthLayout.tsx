import { Outlet } from 'react-router-dom'

export function AuthLayout() {
  return (
    <div className="min-h-screen flex items-center justify-center bg-gradient-to-br from-blue-50 via-white to-blue-50 dark:from-gray-900 dark:via-gray-950 dark:to-gray-900 p-4">
      <div className="w-full max-w-md">
        <div className="text-center mb-8">
          <h1 className="text-3xl font-bold tracking-tight">
            <span className="text-primary">Doc</span>Reader
          </h1>
          <p className="text-muted-foreground mt-2">
            Intelligent Document Q&A Platform
          </p>
        </div>
        <div className="bg-card border rounded-xl shadow-lg p-6">
          <Outlet />
        </div>
      </div>
    </div>
  )
}
