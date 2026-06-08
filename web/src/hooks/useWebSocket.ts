import { useCallback, useEffect, useRef } from 'react'
import { useAuthStore } from '@/stores/authStore'
import { useChatStore } from '@/stores/chatStore'
import type { ClientMessage, Message, ServerMessage } from '@/types'

const WS_URL =
  import.meta.env.VITE_WS_URL ??
  `${location.protocol === 'https:' ? 'wss' : 'ws'}://${location.host}/ws`

const RECONNECT_DELAY_MS = 2000
const MAX_RECONNECT_ATTEMPTS = 8
const HEARTBEAT_INTERVAL_MS = 30_000

export function useWebSocket() {
  const ws = useRef<WebSocket | null>(null)
  const reconnectAttempts = useRef(0)
  const heartbeatTimer = useRef<ReturnType<typeof setInterval> | null>(null)
  // trace_id → temp optimistic id; swapped for the real id when message_created arrives
  const pending = useRef<Map<string, string>>(new Map())

  const { accessToken } = useAuthStore()
  const { addMessage, updateMessage, replaceOptimistic, deleteMessage, setTyping, setPresence, activeChannel } =
    useChatStore()

  const handleServerMessage = useCallback(
    (msg: ServerMessage) => {
      if (msg.message_created) {
        const p = msg.message_created
        const confirmed: Message = {
          id: p.id,
          channel_id: p.channel_id,
          user_id: p.user_id,
          content: p.content,
          thread_parent_id: p.thread_parent_id,
          is_edited: false,
          created_at: new Date(p.created_at * 1000).toISOString(),
          reactions: p.reactions,
        }

        const traceId = msg.trace_id ?? ''
        const tempId = pending.current.get(traceId)
        if (tempId) {
          pending.current.delete(traceId)
          replaceOptimistic(tempId, confirmed)
        } else {
          addMessage(confirmed)
        }
      }

      if (msg.message_edited) {
        const p = msg.message_edited
        updateMessage({
          id: p.id,
          channel_id: p.channel_id,
          user_id: p.user_id,
          content: p.content,
          is_edited: true,
          edited_at: p.edited_at,
          created_at: new Date(p.created_at * 1000).toISOString(),
        } satisfies Message)
      }

      if (msg.message_deleted) {
        deleteMessage(msg.message_deleted.channel_id, msg.message_deleted.message_id)
      }

      if (msg.typing_indicator) {
        const { user_id, channel_id, is_typing } = msg.typing_indicator
        setTyping(user_id, channel_id, is_typing)
      }

      if (msg.presence_update) {
        const { user_id, status } = msg.presence_update
        const map: Record<number, 'online' | 'offline' | 'away'> = {
          1: 'online',
          2: 'offline',
          3: 'away',
        }
        setPresence(user_id, map[status] ?? 'offline')
      }
    },
    [addMessage, updateMessage, replaceOptimistic, deleteMessage, setTyping, setPresence],
  )

  const send = useCallback(
    (msg: ClientMessage) => {
      if (ws.current?.readyState !== WebSocket.OPEN) return

      const traceId = crypto.randomUUID()
      ws.current.send(JSON.stringify({ ...msg, trace_id: traceId }))

      if (msg.send_message) {
        const { user } = useAuthStore.getState()
        const tempId = `opt-${traceId}`
        pending.current.set(traceId, tempId)
        addMessage({
          id: tempId,
          channel_id: msg.send_message.channel_id,
          user_id: user?.id ?? '',
          content: msg.send_message.content,
          thread_parent_id: msg.send_message.thread_parent_id,
          is_edited: false,
          created_at: new Date().toISOString(),
          author: user ?? undefined,
        })
      }
    },
    [addMessage],
  )

  const connect = useCallback(() => {
    if (!accessToken) return
    if (ws.current?.readyState === WebSocket.OPEN) return

    const url = `${WS_URL}?token=${encodeURIComponent(accessToken)}`
    const socket = new WebSocket(url)
    ws.current = socket

    socket.onopen = () => {
      reconnectAttempts.current = 0

      if (activeChannel) {
        send({ join_channel: { channel_id: activeChannel.id } })
      }

      // mark_read with empty IDs is a no-op that keeps the Redis presence score alive
      heartbeatTimer.current = setInterval(() => {
        if (socket.readyState === WebSocket.OPEN) {
          socket.send(JSON.stringify({ mark_read: { channel_id: '', message_id: '' } }))
        }
      }, HEARTBEAT_INTERVAL_MS)
    }

    socket.onmessage = (event: MessageEvent<string>) => {
      let msg: ServerMessage
      try {
        msg = JSON.parse(event.data) as ServerMessage
      } catch {
        return
      }
      handleServerMessage(msg)
    }

    socket.onclose = () => {
      if (heartbeatTimer.current) clearInterval(heartbeatTimer.current)
      if (reconnectAttempts.current < MAX_RECONNECT_ATTEMPTS) {
        const delay = RECONNECT_DELAY_MS * Math.pow(1.5, reconnectAttempts.current)
        reconnectAttempts.current++
        setTimeout(connect, delay)
      }
    }

    socket.onerror = () => socket.close()
  }, [accessToken, activeChannel, send])

  useEffect(() => {
    if (accessToken) connect()
    return () => {
      if (heartbeatTimer.current) clearInterval(heartbeatTimer.current)
      ws.current?.close()
    }
  }, [accessToken, connect])

  return { send }
}
