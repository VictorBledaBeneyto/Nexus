import { useEffect, useRef } from 'react'
import { useChatStore } from '@/stores/chatStore'
import { useAuthStore } from '@/stores/authStore'
import { MessageItem } from './MessageItem'
import { TypingIndicator } from './TypingIndicator'
import type { Message } from '@/types'

interface MessageListProps {
  channelId: string
  onEdit?: (msg: Message) => void
  onOpenThread?: (msg: Message) => void
}

export function MessageList({ channelId, onEdit, onOpenThread }: MessageListProps) {
  const { messages, typingUsers, highlightMessageId, setHighlightMessageId } = useChatStore()
  const { user } = useAuthStore()
  const bottomRef = useRef<HTMLDivElement>(null)
  const channelMessages = messages[channelId] ?? []

  const activeTypers = typingUsers.filter(
    (t) => t.channel_id === channelId && t.user_id !== user?.id,
  )

  useEffect(() => {
    if (highlightMessageId) return // a jump-to-message scroll takes priority
    bottomRef.current?.scrollIntoView({ behavior: 'smooth' })
  }, [channelMessages.length, highlightMessageId])

  useEffect(() => {
    if (!highlightMessageId) return
    const el = document.getElementById(`msg-${highlightMessageId}`)
    if (!el) return // not rendered yet; re-runs when channelMessages updates
    el.scrollIntoView({ behavior: 'smooth', block: 'center' })
    const timer = setTimeout(() => setHighlightMessageId(null), 2500)
    return () => clearTimeout(timer)
  }, [highlightMessageId, channelMessages])

  if (channelMessages.length === 0) {
    return (
      <div className="flex-1 flex flex-col items-center justify-center text-gray-400 gap-2">
        <div className="w-16 h-16 rounded-full bg-gray-100 flex items-center justify-center text-3xl">
          💬
        </div>
        <p className="text-sm font-medium">Sin mensajes aún</p>
        <p className="text-xs">¡Sé el primero en escribir!</p>
      </div>
    )
  }

  return (
    <div className="flex-1 overflow-y-auto flex flex-col">
      <div className="flex-1" />
      <div className="pb-2">
        {channelMessages.map((msg, i) => {
          const prev = channelMessages[i - 1]
          const showHeader =
            !prev ||
            prev.user_id !== msg.user_id ||
            new Date(msg.created_at).getTime() - new Date(prev.created_at).getTime() > 5 * 60_000

          return (
            <MessageItem
              key={msg.id}
              message={msg}
              showHeader={showHeader}
              onEdit={onEdit}
              onOpenThread={onOpenThread}
            />
          )
        })}

        {activeTypers.length > 0 && (
          <TypingIndicator userIds={activeTypers.map((t) => t.user_id)} />
        )}

        <div ref={bottomRef} />
      </div>
    </div>
  )
}
