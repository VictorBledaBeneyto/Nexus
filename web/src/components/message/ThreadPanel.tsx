import { useEffect, useRef, useState } from 'react'
import { X, Hash } from 'lucide-react'
import { messages as messagesApi } from '@/api/client'
import { useAuthStore } from '@/stores/authStore'
import { MessageItem } from './MessageItem'
import { MessageInput } from './MessageInput'
import type { ClientMessage, Message } from '@/types'

interface ThreadPanelProps {
  parentMessage: Message
  channelName: string
  send: (msg: ClientMessage) => void
  onClose: () => void
}

export function ThreadPanel({ parentMessage, channelName, send, onClose }: ThreadPanelProps) {
  const [replies, setReplies] = useState<Message[]>([])
  const [loading, setLoading] = useState(true)
  const bottomRef = useRef<HTMLDivElement>(null)
  const { user } = useAuthStore()

  useEffect(() => {
    messagesApi
      .thread(parentMessage.id)
      .then((data) => setReplies(data ?? []))
      .catch(() => setReplies([]))
      .finally(() => setLoading(false))
  }, [parentMessage.id])

  useEffect(() => {
    bottomRef.current?.scrollIntoView({ behavior: 'smooth' })
  }, [replies.length])

  const handleSendReply = (msg: ClientMessage) => {
    if (msg.send_message) {
      send({
        send_message: {
          channel_id: parentMessage.channel_id,
          content: msg.send_message.content,
          thread_parent_id: parentMessage.id,
        },
      })
      // Optimistic update
      const optimistic: Message = {
        id: `temp-${Date.now()}`,
        channel_id: parentMessage.channel_id,
        user_id: user?.id ?? '',
        content: msg.send_message.content,
        thread_parent_id: parentMessage.id,
        is_edited: false,
        created_at: new Date().toISOString(),
        author: user ?? undefined,
      }
      setReplies((prev) => [...prev, optimistic])
    }
  }

  return (
    <aside className="w-80 min-w-[320px] border-l border-gray-200 bg-white flex flex-col h-full">
      <div className="flex items-center justify-between px-4 h-14 border-b border-gray-200 flex-shrink-0">
        <div className="flex items-center gap-2">
          <span className="font-black text-gray-900 text-base">Hilo</span>
          <span className="flex items-center gap-1 text-xs text-gray-400">
            <Hash size={12} />
            {channelName}
          </span>
        </div>
        <button
          onClick={onClose}
          className="w-8 h-8 flex items-center justify-center rounded-lg text-gray-400 hover:bg-gray-100 hover:text-gray-600 transition-colors"
        >
          <X size={18} />
        </button>
      </div>

      <div className="border-b border-gray-100 py-2">
        <MessageItem message={parentMessage} showHeader={true} />
        <p className="px-4 pt-1 pb-2 text-xs text-gray-400">
          {replies.length} {replies.length === 1 ? 'respuesta' : 'respuestas'}
        </p>
      </div>

      <div className="flex-1 overflow-y-auto py-2">
        {loading ? (
          <div className="flex items-center justify-center h-20 text-gray-400 text-sm">
            Cargando respuestas…
          </div>
        ) : replies.length === 0 ? (
          <div className="flex flex-col items-center justify-center h-20 text-gray-400 text-sm gap-1">
            <span>Sin respuestas aún</span>
            <span className="text-xs">Inicia la conversación</span>
          </div>
        ) : (
          replies.map((msg, i) => (
            <MessageItem
              key={msg.id}
              message={msg}
              showHeader={i === 0 || replies[i - 1].user_id !== msg.user_id}
            />
          ))
        )}
        <div ref={bottomRef} />
      </div>

      <MessageInput
        channelId={parentMessage.channel_id}
        channelName={`hilo en #${channelName}`}
        send={handleSendReply}
      />
    </aside>
  )
}
