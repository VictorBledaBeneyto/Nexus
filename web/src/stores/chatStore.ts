import { create } from 'zustand'
import type { Channel, Message, PresenceMap, TypingUser, Workspace } from '@/types'

interface ChatState {
  workspaces: Workspace[]
  activeWorkspace: Workspace | null

  channels: Channel[]
  activeChannel: Channel | null

  messages: Record<string, Message[]> // keyed by channelId

  typingUsers: TypingUser[]
  presence: PresenceMap

  isSidebarOpen: boolean
  highlightMessageId: string | null

  setWorkspaces: (ws: Workspace[]) => void
  setActiveWorkspace: (ws: Workspace) => void
  setChannels: (channels: Channel[]) => void
  setActiveChannel: (channel: Channel | null) => void
  setMessages: (channelId: string, msgs: Message[]) => void
  prependMessages: (channelId: string, msgs: Message[]) => void
  addMessage: (msg: Message) => void
  updateMessage: (msg: Message) => void
  replaceOptimistic: (tempId: string, confirmed: Message) => void
  deleteMessage: (channelId: string, messageId: string) => void
  setTyping: (userId: string, channelId: string, isTyping: boolean) => void
  setPresence: (userId: string, status: 'online' | 'offline' | 'away') => void
  toggleSidebar: () => void
  setHighlightMessageId: (id: string | null) => void
}

export const useChatStore = create<ChatState>((set, get) => ({
  workspaces: [],
  activeWorkspace: null,
  channels: [],
  activeChannel: null,
  messages: {},
  typingUsers: [],
  presence: {},
  isSidebarOpen: true,
  highlightMessageId: null,

  setWorkspaces: (workspaces) => set({ workspaces }),

  setActiveWorkspace: (activeWorkspace) => set({ activeWorkspace }),

  setChannels: (channels) => set({ channels }),

  setActiveChannel: (activeChannel) => set({ activeChannel }),

  setMessages: (channelId, msgs) =>
    set((s) => ({ messages: { ...s.messages, [channelId]: msgs } })),

  prependMessages: (channelId, msgs) =>
    set((s) => ({
      messages: {
        ...s.messages,
        [channelId]: [...msgs, ...(s.messages[channelId] ?? [])],
      },
    })),

  addMessage: (msg) =>
    set((s) => {
      const existing = s.messages[msg.channel_id] ?? []
      if (existing.some((m) => m.id === msg.id)) return s // skip if already added optimistically
      return { messages: { ...s.messages, [msg.channel_id]: [...existing, msg] } }
    }),

  updateMessage: (updated) =>
    set((s) => {
      const msgs = s.messages[updated.channel_id] ?? []
      return {
        messages: {
          ...s.messages,
          [updated.channel_id]: msgs.map((m) => (m.id === updated.id ? updated : m)),
        },
      }
    }),

  replaceOptimistic: (tempId, confirmed) =>
    set((s) => {
      const msgs = s.messages[confirmed.channel_id] ?? []
      const idx = msgs.findIndex((m) => m.id === tempId)
      if (idx === -1) {
        if (msgs.some((m) => m.id === confirmed.id)) return s
        return { messages: { ...s.messages, [confirmed.channel_id]: [...msgs, confirmed] } }
      }
      const updated = [...msgs]
      updated[idx] = confirmed
      return { messages: { ...s.messages, [confirmed.channel_id]: updated } }
    }),

  deleteMessage: (channelId, messageId) =>
    set((s) => ({
      messages: {
        ...s.messages,
        [channelId]: (s.messages[channelId] ?? []).filter((m) => m.id !== messageId),
      },
    })),

  setTyping: (userId, channelId, isTyping) =>
    set((s) => {
      const without = s.typingUsers.filter(
        (t) => !(t.user_id === userId && t.channel_id === channelId),
      )
      return {
        typingUsers: isTyping ? [...without, { user_id: userId, channel_id: channelId }] : without,
      }
    }),

  setPresence: (userId, status) =>
    set((s) => ({ presence: { ...s.presence, [userId]: status } })),

  toggleSidebar: () => set((s) => ({ isSidebarOpen: !s.isSidebarOpen })),

  setHighlightMessageId: (id) => set({ highlightMessageId: id }),
}))
