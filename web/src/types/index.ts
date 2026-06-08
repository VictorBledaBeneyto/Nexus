export interface User {
  id: string
  email: string
  username: string
  display_name: string
  avatar_url?: string
}

export interface Workspace {
  id: string
  name: string
  slug: string
  owner_id: string
  plan: 'free' | 'pro' | 'enterprise'
  created_at: string
}

export interface Channel {
  id: string
  workspace_id: string
  name: string
  slug: string
  type: 'public' | 'private' | 'dm'
  topic?: string
  description?: string
  created_by: string
  is_archived: boolean
  created_at: string
}

export interface Message {
  id: string
  channel_id: string
  user_id: string
  content: string
  thread_parent_id?: string
  is_edited: boolean
  edited_at?: string
  created_at: string
  reactions?: ReactionGroup[]
  author?: User
}

export interface ReactionGroup {
  emoji: string
  count: number
  user_ids: string[]
}

export interface TypingUser {
  user_id: string
  channel_id: string
}

export interface PresenceMap {
  [userId: string]: 'online' | 'offline' | 'away'
}

// ── WebSocket wire types ──────────────────────────────────────────────────────

export interface ClientMessage {
  trace_id?: string
  send_message?: { channel_id: string; content: string; thread_parent_id?: string }
  edit_message?: { message_id: string; content: string }
  delete_message?: { message_id: string }
  add_reaction?: { message_id: string; emoji: string }
  remove_reaction?: { message_id: string; emoji: string }
  typing_start?: { channel_id: string }
  typing_stop?: { channel_id: string }
  mark_read?: { channel_id: string; message_id: string }
  join_channel?: { channel_id: string }
  leave_channel?: { channel_id: string }
}

export interface ServerMessage {
  trace_id?: string
  message_created?: MessagePayload
  message_edited?: MessagePayload
  message_deleted?: { message_id: string; channel_id: string; deleted_by: string }
  reaction_added?: ReactionEvent
  reaction_removed?: ReactionEvent
  typing_indicator?: { user_id: string; channel_id: string; is_typing: boolean }
  presence_update?: { user_id: string; workspace_id: string; status: number }
  channel_joined?: { channel_id: string; channel_name: string }
  error?: { code: string; message: string }
  ack?: { message_id: string; timestamp: number }
}

export interface MessagePayload {
  id: string
  channel_id: string
  user_id: string
  content: string
  attachments?: Attachment[]
  reactions?: ReactionGroup[]
  thread_parent_id?: string
  edited_at?: string
  created_at: number
}

export interface ReactionEvent {
  message_id: string
  channel_id: string
  user_id: string
  emoji: string
}

export interface Attachment {
  id: string
  filename: string
  content_type: string
  size_bytes: number
  url: string
}

export interface AuthTokens {
  access_token: string
  refresh_token: string
  user: User
}
