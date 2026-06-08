import type { AuthTokens, Channel, Message, User, Workspace } from '@/types'

const BASE = '/api/v1'

class ApiError extends Error {
  constructor(
    public status: number,
    public code: string,
    message: string,
  ) {
    super(message)
    this.name = 'ApiError'
  }
}

async function request<T>(
  path: string,
  options: RequestInit = {},
): Promise<T> {
  const token = localStorage.getItem('access_token')
  const headers: Record<string, string> = {
    'Content-Type': 'application/json',
    ...(options.headers as Record<string, string>),
  }
  if (token) headers['Authorization'] = `Bearer ${token}`

  const res = await fetch(`${BASE}${path}`, { ...options, headers })
  const body = await res.json()

  if (!res.ok) {
    if (res.status === 401) {
      localStorage.removeItem('access_token')
      localStorage.removeItem('nexus-auth')
      window.location.replace('/auth')
    }
    const err = body?.error
    throw new ApiError(res.status, err?.code ?? 'UNKNOWN', err?.message ?? 'request failed')
  }

  return body.data as T
}

// ── Auth ──────────────────────────────────────────────────────────────────────

export const auth = {
  register: (payload: {
    email: string
    username: string
    display_name: string
    password: string
  }) =>
    request<AuthTokens>('/auth/register', {
      method: 'POST',
      body: JSON.stringify(payload),
    }),

  login: (email: string, password: string) =>
    request<AuthTokens>('/auth/login', {
      method: 'POST',
      body: JSON.stringify({ email, password }),
    }),

  refresh: (refresh_token: string) =>
    request<{ access_token: string }>('/auth/refresh', {
      method: 'POST',
      body: JSON.stringify({ refresh_token }),
    }),

  logout: () =>
    request<void>('/auth/logout', { method: 'POST' }),

  me: () => request<User>('/users/me'),
}

// ── Workspaces ────────────────────────────────────────────────────────────────

export const workspaces = {
  list: () => request<Workspace[]>('/workspaces'),

  create: (name: string) =>
    request<Workspace>('/workspaces', {
      method: 'POST',
      body: JSON.stringify({ name }),
    }),

  get: (id: string) => request<Workspace>(`/workspaces/${id}`),

  listMembers: (id: string) =>
    request<{ workspace_id: string; user_id: string; role: string }[]>(
      `/workspaces/${id}/members`,
    ),

  inviteMember: (workspaceId: string, userId: string) =>
    request<void>(`/workspaces/${workspaceId}/members`, {
      method: 'POST',
      body: JSON.stringify({ user_id: userId }),
    }),
}

// ── Channels ──────────────────────────────────────────────────────────────────

export const channels = {
  list: (workspaceId: string) =>
    request<Channel[]>(`/workspaces/${workspaceId}/channels`),

  create: (workspaceId: string, name: string, type: 'public' | 'private' = 'public') =>
    request<Channel>(`/workspaces/${workspaceId}/channels`, {
      method: 'POST',
      body: JSON.stringify({ name, type }),
    }),

  get: (id: string) => request<Channel>(`/channels/${id}`),

  join: (id: string) =>
    request<void>(`/channels/${id}/join`, { method: 'POST' }),

  leave: (id: string) =>
    request<void>(`/channels/${id}/leave`, { method: 'POST' }),
}

// ── Messages ──────────────────────────────────────────────────────────────────

export const messages = {
  list: (channelId: string, cursorId?: string, cursorTs?: string) => {
    const params = new URLSearchParams()
    if (cursorId) params.set('cursor_id', cursorId)
    if (cursorTs) params.set('cursor_ts', cursorTs)
    const qs = params.toString()
    return request<{ messages: Message[]; next_cursor: { id: string; created_at: string } | null }>(
      `/channels/${channelId}/messages${qs ? '?' + qs : ''}`,
    )
  },

  thread: (messageId: string) =>
    request<Message[]>(`/messages/${messageId}/thread`),

  addReaction: (messageId: string, emoji: string) =>
    request<void>(`/messages/${messageId}/reactions`, {
      method: 'POST',
      body: JSON.stringify({ emoji }),
    }),

  removeReaction: (messageId: string, emoji: string) =>
    request<void>(`/messages/${messageId}/reactions/${encodeURIComponent(emoji)}`, {
      method: 'DELETE',
    }),

  upload: async (channelId: string, file: File): Promise<{ url: string; filename: string; content_type: string; size_bytes: number }> => {
    const token = localStorage.getItem('access_token')
    const form = new FormData()
    form.append('file', file)
    const res = await fetch(`${BASE}/channels/${channelId}/upload`, {
      method: 'POST',
      headers: token ? { Authorization: `Bearer ${token}` } : {},
      body: form,
    })
    const body = await res.json()
    if (!res.ok) {
      const err = body?.error
      throw new ApiError(res.status, err?.code ?? 'UNKNOWN', err?.message ?? 'upload failed')
    }
    return body.data
  },

  search: (workspaceId: string, q: string, channelId?: string) => {
    const params = new URLSearchParams({ q })
    if (channelId) params.set('channel', channelId)
    return request<Message[]>(`/workspaces/${workspaceId}/search?${params}`)
  },
}

export { ApiError }
