export enum UserRole {
  ADMIN = 'admin',
  MEMBER = 'member',
  VIEWER = 'viewer',
}

export enum DocumentStatus {
  PENDING = 'pending',
  PROCESSING = 'processing',
  INDEXED = 'indexed',
  FAILED = 'failed',
}

export interface User {
  id: string
  email: string
  first_name: string
  last_name: string
  name: string
  role: UserRole
  organization_id: string
  is_active: boolean
  email_verified?: boolean
  avatar_url?: string
  created_at: string
  updated_at: string
}

export interface Organization {
  id: string
  name: string
  slug: string
  plan: string
  is_active: boolean
  storage_limit: number
  storage_used: number
  created_at: string
  updated_at: string
}

export interface Project {
  id: string
  name: string
  description: string
  organization_id: string
  created_at: string
  updated_at: string
}

export interface KnowledgeBase {
  id: string
  name: string
  description: string
  organization_id: string
  project_id: string
  document_count: number
  vector_count: number
  status: string
  created_at: string
  updated_at: string
}

export interface Document {
  id: string
  name: string
  original_filename: string
  file_type: string
  file_size: number
  status: DocumentStatus
  project_id: string
  knowledge_base_id: string | null
  page_count: number
  chunk_count: number
  error_message: string | null
  uploaded_by: string
  created_at: string
  updated_at: string
}

export interface DocumentVersion {
  id: string
  document_id: string
  version_number: number
  file_path: string
  file_size: number
  page_count: number
  chunk_count: number
  created_at: string
}

export interface Conversation {
  id: string
  title: string
  knowledge_base_id: string | null
  user_id: string
  message_count: number
  created_at: string
  updated_at: string
}

export interface Message {
  id: string
  conversation_id: string
  role: 'user' | 'assistant'
  content: string
  citations: Citation[]
  follow_up_questions: string[]
  metadata: Record<string, unknown>
  created_at: string
}

export interface Citation {
  id: string
  document_id: string
  document_name: string
  page_number: number | null
  excerpt: string
  score: number
  source?: string
  page?: string
}

export interface ApiKey {
  id: string
  name: string
  key_prefix: string
  organization_id: string
  created_by: string
  is_active: boolean
  last_used_at: string | null
  created_at: string
}

export interface AuditLog {
  id: string
  user_id: string
  organization_id: string
  action: string
  resource_type: string
  resource_id: string
  details: Record<string, unknown>
  ip_address: string
  created_at: string
}

export interface SystemStats {
  total_documents: number
  total_knowledge_bases: number
  total_users: number
  total_organizations: number
  total_storage_used: number
  total_queries: number
  documents_by_status: Record<string, number>
  queries_over_time: { date: string; count: number }[]
}

export interface PaginatedResponse<T> {
  data: T[]
  total: number
  page: number
  per_page: number
  total_pages: number
}

export interface ApiResponse<T> {
  data: T
  message?: string
  success: boolean
}

export interface AuthResponse {
  access_token: string
  refresh_token: string
  user: User
}

export interface LoginRequest {
  email: string
  password: string
}

export interface RegisterRequest {
  email: string
  password: string
  first_name: string
  last_name: string
  org_name: string
  org_slug: string
}

export interface ChatRequest {
  message: string
  knowledge_base_id?: string
  stream?: boolean
}

export interface ChatResponse {
  message: string
  citations: Citation[]
  follow_up_questions: string[]
  conversation_id?: string
}

export interface SearchQuery {
  query: string
  knowledge_base_id: string
  top_k?: number
  similarity_threshold?: number
}
