import { useEffect, useState } from 'react'
import { Hash, Lock, Info, MessageSquare } from 'lucide-react'
import { messages as messagesApi } from '@/api/client'
import { useChatStore } from '@/stores/chatStore'
import { MessageList } from '@/components/message/MessageList'
import { MessageInput } from '@/components/message/MessageInput'
import { ThreadPanel } from '@/components/message/ThreadPanel'
import type { ClientMessage, Message } from '@/types'

interface ChannelViewProps {
  send: (msg: ClientMessage) => void
}

export function ChannelView({ send }: ChannelViewProps) {
  const { activeChannel, setMessages } = useChatStore()
  const [editingMessage, setEditingMessage] = useState<Message | null>(null)
  const [threadMessage, setThreadMessage] = useState<Message | null>(null)
  const [loading, setLoading] = useState(false)

  useEffect(() => {
    if (!activeChannel) return

    send({ join_channel: { channel_id: activeChannel.id } })
    setThreadMessage(null)

    setLoading(true)
    messagesApi
      .list(activeChannel.id)
      .then((res) => setMessages(activeChannel.id, (res.messages ?? []).reverse()))
      .catch(() => setMessages(activeChannel.id, []))
      .finally(() => setLoading(false))
  }, [activeChannel?.id])

  const handleSubmitEdit = (content: string) => {
    if (!editingMessage) return
    send({ edit_message: { message_id: editingMessage.id, content } })
    setEditingMessage(null)
  }

  if (!activeChannel) {
    return (
      <div className="flex-1 flex items-center justify-center bg-white text-gray-400">
        <div className="text-center">
          <div className="text-5xl mb-3">💬</div>
          <p className="font-semibold text-gray-600">Elige un canal para empezar</p>
          <p className="text-sm mt-1">Selecciona un canal en la barra lateral</p>
        </div>
      </div>
    )
  }

  const ChannelIcon = activeChannel.type === 'private' ? Lock : Hash

  return (
    <div className="flex-1 flex min-w-0 h-full overflow-hidden">
      {/* Main channel column */}
      <div className="flex-1 flex flex-col bg-white min-w-0">
        {/* Header */}
        <header className="flex items-center justify-between px-4 h-14 border-b border-gray-200 flex-shrink-0 shadow-sm">
          <div className="flex items-center gap-2 min-w-0">
            <ChannelIcon size={18} className="text-gray-500 flex-shrink-0" />
            <h2 className="font-black text-gray-900 text-base truncate">{activeChannel.name}</h2>
            {activeChannel.topic && (
              <>
                <span className="text-gray-300 flex-shrink-0">|</span>
                <span className="text-sm text-gray-500 truncate">{activeChannel.topic}</span>
              </>
            )}
          </div>
          <div className="flex items-center gap-1 flex-shrink-0">
            <button
              onClick={() => setThreadMessage(null)}
              className="w-8 h-8 flex items-center justify-center rounded-lg text-gray-400 hover:bg-gray-100 hover:text-gray-600 transition-colors"
              title="Threads"
            >
              <MessageSquare size={18} />
            </button>
            <button className="w-8 h-8 flex items-center justify-center rounded-lg text-gray-400 hover:bg-gray-100 hover:text-gray-600 transition-colors">
              <Info size={18} />
            </button>
          </div>
        </header>

        {/* Messages */}
        {loading ? (
          <div className="flex-1 flex items-center justify-center">
            <div className="flex flex-col items-center gap-3 text-gray-400">
              <svg className="animate-spin w-6 h-6" viewBox="0 0 24 24" fill="none">
                <circle className="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" strokeWidth="4" />
                <path className="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4z" />
              </svg>
              <span className="text-sm">Cargando mensajes…</span>
            </div>
          </div>
        ) : (
          <MessageList
            channelId={activeChannel.id}
            onEdit={setEditingMessage}
            onOpenThread={setThreadMessage}
          />
        )}

        {/* Input */}
        <MessageInput
          channelId={activeChannel.id}
          channelName={activeChannel.name}
          send={send}
          editingContent={editingMessage?.content}
          onCancelEdit={() => setEditingMessage(null)}
          onSubmitEdit={handleSubmitEdit}
        />
      </div>

      {/* Thread panel */}
      {threadMessage && (
        <ThreadPanel
          parentMessage={threadMessage}
          channelName={activeChannel.name}
          send={send}
          onClose={() => setThreadMessage(null)}
        />
      )}
    </div>
  )
}
