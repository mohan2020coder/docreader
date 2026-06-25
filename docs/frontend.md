# Frontend Documentation

## Overview

The frontend is a **React 18** single-page application built with **TypeScript** and **Vite**. It uses **Tailwind CSS** with **ShadCN UI** components for styling, **React Query (TanStack Query v5)** for server state management, and **Zustand** for client-side auth state.

**Total files**: 52 `.ts`/`.tsx` files
**Entry point**: `src/main.tsx`

---

## Project Structure

```
frontend/src/
  main.tsx                  -- Entry point, provider wrappers
  App.tsx                   -- Route definitions
  index.css                 -- Tailwind + CSS variables (light/dark)
  types/
    index.ts                -- All TypeScript interfaces and enums
  stores/
    authStore.ts            -- Zustand auth store
  lib/
    api.ts                  -- Axios instance with interceptors
    utils.ts                -- Utility functions
  services/                 -- API service layer (8 files)
  hooks/                    -- React Query hooks (7 files)
  layouts/                  -- Layout components (3 files)
  pages/                    -- Route pages (13 files)
  components/
    ui/                     -- ShadCN UI primitives (18 files)
    dashboard/              -- Dashboard widgets (3 files)
    documents/              -- Document management (3 files)
    chat/                   -- Chat interface (4 files)
    knowledgebase/          -- Knowledge base management (3 files)
```

---

## Entry Point

### `main.tsx`

```tsx
<QueryClientProvider client={queryClient}>
  <BrowserRouter>
    <TooltipProvider>
      <App />
      <Toaster />
    </TooltipProvider>
  </BrowserRouter>
</QueryClientProvider>
```

- **QueryClient**: Configured with `retry: 1`, `staleTime: 5 min`, `refetchOnWindowFocus: false`
- **Provider order**: React Query providers wrap the entire app
- **Toaster**: Sonner toast notifications (renders outside component tree)

---

## Routing

### `App.tsx` — Route Map

| Route | Component | Layout | Access |
|-------|-----------|--------|--------|
| `/login` | LoginPage | AuthLayout | Public |
| `/register` | RegisterPage | AuthLayout | Public |
| `/` | DashboardPage | DashboardLayout | Authenticated |
| `/documents` | DocumentsPage | DashboardLayout | Authenticated |
| `/documents/:id` | DocumentDetailPage | DashboardLayout | Authenticated |
| `/knowledge-bases` | KnowledgeBasesPage | DashboardLayout | Authenticated |
| `/knowledge-bases/:id` | KnowledgeBaseDetailPage | DashboardLayout | Authenticated |
| `/chat` | ChatPage | DashboardLayout | Authenticated |
| `/chat/:id` | ConversationPage | DashboardLayout | Authenticated |
| `/settings` | SettingsPage | DashboardLayout | Authenticated |
| `/admin` | AdminPage | AdminLayout | Admin only |
| `/admin/users` | AdminUsersPage | AdminLayout | Admin only |
| `/admin/organizations` | AdminOrganizationsPage | AdminLayout | Admin only |

### Route Guards

```tsx
// Wraps routes that require authentication
<Route element={<ProtectedRoute />}>
  <Route element={<DashboardLayout />}>
    <Route path="/" element={<DashboardPage />} />
    ...
  </Route>
</Route>

// Wraps routes that require admin role
<Route element={<AdminRoute />}>
  <Route element={<AdminLayout />}>
    <Route path="/admin" element={<AdminPage />} />
    ...
  </Route>
</Route>
```

- **ProtectedRoute**: Checks `isAuthenticated` from Zustand store; shows spinner while checking; redirects to `/login` if not authenticated
- **AdminRoute**: Same as ProtectedRoute + checks `user.role === 'admin'`

---

## State Management

### Client State — Zustand (`stores/authStore.ts`)

```tsx
interface AuthState {
  user: User | null
  isAuthenticated: boolean
  isLoading: boolean
  login: (email: string, password: string) => Promise<void>
  register: (data: RegisterRequest) => Promise<void>
  logout: () => void
  checkAuth: () => Promise<void>
  setUser: (user: User) => void
}
```

- Tokens stored in `localStorage` as `access_token` and `refresh_token`
- `checkAuth()` called on app mount — reads token, calls `GET /auth/me` to validate
- `setUser()` used by settings page to sync updated profile

### Server State — React Query

All data fetching uses `@tanstack/react-query` with these query keys:

| Query Key | Hook | Stale Time |
|-----------|------|------------|
| `['documents', params]` | `useDocuments(params)` | 5 min |
| `['document', id]` | `useDocument(id)` | 5 min |
| `['document-versions', id]` | `useDocumentVersions(id)` | 5 min |
| `['conversations', params]` | `useConversations(params)` | 5 min |
| `['conversation', id]` | `useConversation(id)` | 5 min |
| `['conversation-messages', id, params]` | `useMessages(id, params)` | 5 min |
| `['knowledge-bases', projectId]` | `useKnowledgeBases(projectId)` | 5 min |
| `['knowledge-base', id]` | `useKnowledgeBase(id)` | 5 min (polls 3s if indexing) |
| `['indexing-status', id]` | `useIndexingStatus(id)` | 0 (polls 3s) |
| `['projects']` | `useProjects()` | 5 min |
| `['project', id]` | `useProject(id)` | 5 min |
| `['organization', id]` | `useOrganization(id)` | 5 min |
| `['organization-stats', id]` | `useOrganizationStats(id)` | 5 min |
| `['admin-stats']` | `adminService.getSystemStats()` | 5 min |
| `['admin-users']` | `adminService.getUsers()` | 5 min |
| `['admin-organizations']` | `adminService.getOrganizations()` | 5 min |

---

## API Layer

### Axios Instance (`lib/api.ts`)

```tsx
const api = axios.create({
  baseURL: import.meta.env.VITE_API_URL || '/api/v1',
})
```

**Request interceptor**: Attaches `Bearer <token>` to all requests.

**Response interceptor**:
1. Normalizes `{ success: true, data: ..., meta: ... }` responses to extract `data` and `meta`
2. On 401: attempts token refresh using stored `refresh_token`
3. Queues concurrent requests during refresh to avoid race conditions
4. On refresh failure: clears localStorage, redirects to `/login`

### Service Files

#### `auth.service.ts`
| Method | Endpoint |
|--------|----------|
| `login(data)` | `POST /auth/login` |
| `register(data)` | `POST /auth/register` |
| `logout()` | `POST /auth/logout` |
| `refreshToken(refreshToken)` | `POST /auth/refresh` |
| `getMe()` | `GET /auth/me` |
| `forgotPassword(email)` | `POST /auth/forgot-password` |
| `resetPassword(data)` | `POST /auth/reset-password` |

#### `documents.service.ts`
| Method | Endpoint |
|--------|----------|
| `getDocuments(params)` | `GET /documents` |
| `getDocument(id)` | `GET /documents/:id` |
| `uploadDocument(formData, projectId)` | `POST /documents/upload?project_id=xxx` |
| `deleteDocument(id)` | `DELETE /documents/:id` |
| `downloadDocument(id)` | `GET /documents/:id/download` |
| `getDocumentVersions(id)` | `GET /documents/:id/versions` |
| `reprocessDocument(id)` | `POST /documents/:id/reprocess` |

#### `chat.service.ts`
| Method | Endpoint |
|--------|----------|
| `getConversations(params)` | `GET /conversations` |
| `createConversation(data)` | `POST /conversations` |
| `getConversation(id)` | `GET /conversations/:id` |
| `updateConversation(id, data)` | `PUT /conversations/:id` |
| `deleteConversation(id)` | `DELETE /conversations/:id` |
| `sendMessage(convId, data)` | `POST /conversations/:id/messages` |
| `streamMessage(convId, msg, kbId, callbacks)` | `POST /conversations/:id/messages/stream` |
| `getMessages(convId, params)` | `GET /conversations/:id/messages` |

**Streaming Implementation** (key method):

```typescript
await chatService.streamMessage(
  conversationId,
  message,
  knowledgeBaseId,
  (chunk) => setStreamingContent(prev + chunk),  // onChunk
  () => finalizeMessage(),                         // onDone
  (error) => showErrorMessage(),                   // onError
  (citations) => setCitations(citations),         // onCitations (optional)
  (suggestions) => setSuggestions(suggestions),   // onSuggestions (optional)
  abortSignal                                     // abortSignal (optional)
)
```

Uses native `fetch()` with `ReadableStream` reader to parse SSE `data:` lines:
- `{"content": "..."}` → answer chunk
- `{"type": "citations", "citations": [...]}` → citation data
- `{"type": "suggestions", "suggestions": [...]}` → suggestion data
- `data: [DONE]` → stream complete

#### `knowledgebase.service.ts`
| Method | Endpoint |
|--------|----------|
| `getKnowledgeBases(projectId)` | `GET /knowledge-bases?project_id=xxx` |
| `createKnowledgeBase(data)` | `POST /knowledge-bases` |
| `getKnowledgeBase(id)` | `GET /knowledge-bases/:id` |
| `updateKnowledgeBase(id, data)` | `PUT /knowledge-bases/:id` |
| `deleteKnowledgeBase(id)` | `DELETE /knowledge-bases/:id` |
| `assignDocuments(id, docIds)` | `POST /knowledge-bases/:id/documents` |
| `removeDocument(kbId, docId)` | `DELETE /knowledge-bases/:id/documents/:docId` |
| `rebuildEmbeddings(id)` | `POST /knowledge-bases/:id/rebuild` |
| `getIndexingStatus(id)` | `GET /knowledge-bases/:id/status` |

#### `projects.service.ts`, `organizations.service.ts`, `users.service.ts`, `admin.service.ts`

Follow the same pattern — simple Axios wrappers for CRUD operations.

---

## Hooks Layer

Each React Query hook follows this pattern:

```typescript
// Hook
export function useDocuments(params?: DocumentQueryParams) {
  return useQuery({
    queryKey: ['documents', params],
    queryFn: () => documentsService.getDocuments(params || {}),
  })
}

// Hook with mutation
export function useDeleteDocument() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (id: string) => documentsService.deleteDocument(id),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ['documents'] }),
  })
}
```

**Complete hooks list** (7 files, 25+ hooks):

| Hook | File | Type | Description |
|------|------|------|-------------|
| `useAuth()` | `useAuth.ts` | Store | Auth state + auto-check on mount |
| `useDocuments(params)` | `useDocuments.ts` | Query | Paginated document list |
| `useDocument(id)` | `useDocuments.ts` | Query | Single document |
| `useUploadDocument()` | `useDocuments.ts` | Mutation | Upload file |
| `useDeleteDocument()` | `useDocuments.ts` | Mutation | Delete document |
| `useReprocessDocument()` | `useDocuments.ts` | Mutation | Reprocess document |
| `useDocumentVersions(id)` | `useDocuments.ts` | Query | Version history |
| `useConversations(params)` | `useChat.ts` | Query | Conversation list |
| `useConversation(id)` | `useChat.ts` | Query | Single conversation |
| `useCreateConversation()` | `useChat.ts` | Mutation | Create conversation |
| `useUpdateConversation()` | `useChat.ts` | Mutation | Update conversation |
| `useDeleteConversation()` | `useChat.ts` | Mutation | Delete conversation |
| `useSendMessage()` | `useChat.ts` | Mutation | Send non-streaming message |
| `useMessages(convId, params)` | `useChat.ts` | Query | Message history |
| `useKnowledgeBases(projectId)` | `useKnowledgeBases.ts` | Query | KB list by project |
| `useKnowledgeBase(id)` | `useKnowledgeBases.ts` | Query | Single KB (polls if indexing) |
| `useCreateKnowledgeBase()` | `useKnowledgeBases.ts` | Mutation | Create KB |
| `useUpdateKnowledgeBase()` | `useKnowledgeBases.ts` | Mutation | Update KB |
| `useDeleteKnowledgeBase()` | `useKnowledgeBases.ts` | Mutation | Delete KB |
| `useAssignDocuments()` | `useKnowledgeBases.ts` | Mutation | Assign documents |
| `useRemoveDocument()` | `useKnowledgeBases.ts` | Mutation | Remove from KB |
| `useRebuildEmbeddings()` | `useKnowledgeBases.ts` | Mutation | Rebuild vectors |
| `useIndexingStatus(id)` | `useKnowledgeBases.ts` | Query | Status (polls while active) |
| `useProjects()` | `useProjects.ts` | Query | All projects |
| `useProject(id)` | `useProjects.ts` | Query | Single project |
| `useCreateProject()` | `useProjects.ts` | Mutation | Create project |
| `useOrganization(id)` | `useOrganization.ts` | Query | Org details |
| `useOrganizationStats(id)` | `useOrganization.ts` | Query | Org stats |
| `useUpdateUser()` | `useUsers.ts` | Mutation | Update profile |

---

## Layouts

### AuthLayout (`AuthLayout.tsx`)

Used for login/register pages:
- Centered card on gradient background
- DocReader branding with tagline
- Renders `<Outlet />` for form content

### DashboardLayout (`DashboardLayout.tsx`)

Main application layout:
- **Sidebar**: Collapsible (64px icon mode vs 256px expanded). Nav items: Dashboard, Documents, Knowledge Bases, Chat, Settings. Uses ShadCN sidebar component pattern.
- **Mobile**: Slide-in drawer (Sheet) triggered by hamburger.
- **Header**: User avatar dropdown (profile, settings, logout).
- **CSS variables**: `--sidebar-width`, `--sidebar-background`, etc.

### AdminLayout (`AdminLayout.tsx`)

Admin panel layout:
- Fixed 256px sidebar with 3 items: Overview, Users, Organizations
- "Back to App" button
- Header shows current section title

---

## Key Components

### Chat Flow

**ChatPage** → **ConversationPage** → **ChatWindow** → **MessageBubble**

**ChatWindow** (core streaming component):
- Loads message history via `useMessages(conversationId)`
- Maintains `localMessages` array for optimistic updates
- Uses `chatService.streamMessage()` for SSE streaming
- Manages `streamingContent`, `streamingCitations` state
- Renders `MessageBubble` for each message

**MessageBubble**:
- User messages: right-aligned, primary color
- Assistant messages: `ReactMarkdown` with `rehypeHighlight` for syntax highlighting
- Citation badges (document name + page number)
- Follow-up question buttons

### Document Management

**DocumentsPage**:
- Auto-selects first project (creates default if none)
- Toggle between table view (`DocumentList`) and grid view (`DocumentCard`)
- `UploadDialog`: Drag-and-drop, file type validation, max 50MB, optional KB assignment

**DocumentDetailPage**:
- Metadata display (type, size, pages, chunks, status, error)
- Version history timeline
- Actions: Download, Reprocess, Delete

### Knowledge Base

**KnowledgeBasesPage**:
- KB card grid with stats
- `CreateKBDialog`

**KnowledgeBaseDetailPage**:
- Stats (documents, vectors, created date)
- Indexing progress bar
- Documents table with pagination
- `AssignDocumentsDialog` with searchable checkbox list

### Dashboard

**DashboardPage**:
- Stats cards (total documents, KBs, chats, storage)
- Recent uploads table
- Storage usage bar
- Quick action buttons

### Admin

**AdminPage**: System stats (docs, KBs, users, orgs, storage, queries), documents-by-status breakdown, queries-over-time chart (Recharts).
**AdminUsersPage**: User management table with delete.
**AdminOrganizationsPage**: Organization management with deactivation.

---

## UI Components (ShadCN/Radix)

18 reusable primitives in `components/ui/`:

```
button.tsx, input.tsx, card.tsx, badge.tsx, dialog.tsx,
dropdown-menu.tsx, select.tsx, tabs.tsx, tooltip.tsx,
avatar.tsx, checkbox.tsx, label.tsx, progress.tsx,
scroll-area.tsx, separator.tsx, slider.tsx, switch.tsx,
table.tsx, popover.tsx
```

Each follows the standard ShadCN pattern:
- Wraps Radix UI primitive
- `cn()` utility for class merging (clsx + tailwind-merge)
- CSS variable theming via `index.css`
- `cva()` (class-variance-authority) for variants

---

## Type System (`types/index.ts`)

### Enums
```typescript
enum UserRole { ADMIN = 'admin', MEMBER = 'member', VIEWER = 'viewer' }
enum DocumentStatus { PENDING = 'pending', PROCESSING = 'processing', INDEXED = 'indexed', FAILED = 'failed' }
```

### Core Interfaces
```typescript
User, Organization, Project, KnowledgeBase
Document, DocumentVersion
Conversation, Message, Citation
ApiKey, AuditLog, SystemStats
```

### API Contracts
```typescript
AuthResponse, LoginRequest, RegisterRequest
ChatRequest, ChatResponse, SearchQuery
PaginatedResponse<T>, ApiResponse<T>
```

---

## Utility Functions (`lib/utils.ts`)

| Function | Description |
|----------|-------------|
| `cn(...inputs)` | Merge Tailwind classes (clsx + tailwind-merge) |
| `formatBytes(bytes)` | Human-readable file sizes (Bytes → TB) |
| `formatDate(date)` | Short date (e.g., "Jan 15, 2026") |
| `formatDateTime(date)` | Date + time |
| `getStatusColor(status)` | Tailwind classes for status badges |

---

## Key Patterns

### Feature-Based Architecture
- Pages orchestrate data fetching + state
- Components are presentational with callbacks
- Services encapsulate API logic
- Hooks provide React Query interfaces

### Auto-Project Creation
- If no project exists, "Default Project" is auto-created on first upload or KB creation
- Prevents blank states during onboarding

### Optimistic Cache Invalidation
- Mutations invalidate related query keys on success
- Example: document delete invalidates `['documents']`, `['document', id]`

### Streaming-First Chat
- SSE parsing with `ReadableStream`
- Callbacks for chunks, citations, suggestions, errors
- AbortSignal support for cancellation
- Fallback: non-streaming endpoint when streaming fails
