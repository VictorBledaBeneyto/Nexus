import { useState } from 'react'
import { clsx } from 'clsx'
import { format, isToday, isYesterday } from 'date-fns'
import { Pencil, Trash2, SmilePlus, MessageSquare } from 'lucide-react'
import { useAuthStore } from '@/stores/authStore'
import { useChatStore } from '@/stores/chatStore'
import { messages as messagesApi } from '@/api/client'
import { Avatar } from '@/components/ui/Avatar'
import type { Message } from '@/types'

const QUICK_REACTIONS = ['👍', '❤️', '😂', '🎉', '🔥', '👀']

interface MessageItemProps {
  message: Message
  showHeader: boolean
  onEdit?: (msg: Message) => void
  onOpenThread?: (msg: Message) => void
}

export function MessageItem({ message, showHeader, onEdit, onOpenThread }: MessageItemProps) {
  const { user } = useAuthStore()
  const highlightMessageId = useChatStore((s) => s.highlightMessageId)
  const [showActions, setShowActions] = useState(false)
  const [showEmojiPicker, setShowEmojiPicker] = useState(false)
  const isOwn = message.user_id === user?.id
  const isHighlighted = highlightMessageId === message.id

  const handleReaction = async (emoji: string) => {
    const alreadyReacted = message.reactions?.some(
      (r) => r.emoji === emoji && r.user_ids.includes(user?.id ?? ''),
    )
    try {
      if (alreadyReacted) {
        await messagesApi.removeReaction(message.id, emoji)
      } else {
        await messagesApi.addReaction(message.id, emoji)
      }
    } catch {
      // optimistic UI would go here
    }
    setShowEmojiPicker(false)
  }

  return (
    <div
      id={`msg-${message.id}`}
      className={clsx(
        'group relative flex gap-3 px-4 py-0.5 rounded-lg transition-colors',
        showHeader && 'mt-4',
        isHighlighted
          ? 'bg-yellow-50 ring-1 ring-yellow-200'
          : 'hover:bg-gray-50',
      )}
      onMouseEnter={() => setShowActions(true)}
      onMouseLeave={() => { setShowActions(false); setShowEmojiPicker(false) }}
    >
      {/* Avatar column */}
      <div className="w-9 flex-shrink-0 mt-0.5">
        {showHeader ? (
          <Avatar
            name={message.author?.display_name ?? message.user_id}
            src={message.author?.avatar_url}
            size="md"
          />
        ) : (
          // Timestamp placeholder on hover
          <span className="text-[10px] text-gray-400 invisible group-hover:visible leading-relaxed">
            {format(new Date(message.created_at), 'HH:mm')}
          </span>
        )}
      </div>

      {/* Content column */}
      <div className="flex-1 min-w-0">
        {showHeader && (
          <div className="flex items-baseline gap-2 mb-0.5">
            <span className="font-bold text-gray-900 text-sm leading-tight">
              {message.author?.display_name ?? message.user_id}
            </span>
            <span className="text-[11px] text-gray-400">{formatTime(message.created_at)}</span>
          </div>
        )}

        <p className="text-sm text-gray-800 leading-relaxed break-words whitespace-pre-wrap">
          {message.content}
          {message.is_edited && (
            <span className="ml-1 text-[10px] text-gray-400">(editado)</span>
          )}
        </p>

        {/* Reactions */}
        {message.reactions && message.reactions.length > 0 && (
          <div className="flex flex-wrap gap-1 mt-1.5">
            {message.reactions.map((r) => {
              const reacted = r.user_ids.includes(user?.id ?? '')
              return (
                <button
                  key={r.emoji}
                  onClick={() => handleReaction(r.emoji)}
                  className={clsx(
                    'inline-flex items-center gap-1 px-2 py-0.5 rounded-full text-xs border transition-colors',
                    reacted
                      ? 'bg-blue-50 border-blue-300 text-blue-700'
                      : 'bg-gray-100 border-gray-200 hover:bg-gray-200 text-gray-700',
                  )}
                >
                  <span>{r.emoji}</span>
                  <span className="font-semibold">{r.count}</span>
                </button>
              )
            })}
          </div>
        )}
      </div>

      {/* Hover action toolbar */}
      {showActions && (
        <div className="absolute right-4 top-0 -translate-y-1/2 flex items-center gap-0.5 bg-white border border-gray-200 rounded-lg shadow-sm px-1 py-0.5 z-10">
          {/* Quick reactions */}
          {QUICK_REACTIONS.map((emoji) => (
            <button
              key={emoji}
              onClick={() => handleReaction(emoji)}
              className="w-7 h-7 flex items-center justify-center rounded hover:bg-gray-100 text-base transition-colors"
            >
              {emoji}
            </button>
          ))}
          <div className="w-px h-4 bg-gray-200 mx-0.5" />
          <button
            onClick={() => setShowEmojiPicker((v) => !v)}
            className="w-7 h-7 flex items-center justify-center rounded hover:bg-gray-100 text-gray-400 hover:text-gray-600 transition-colors"
            title="Añadir reacción"
          >
            <SmilePlus size={14} />
          </button>
          {!message.thread_parent_id && (
            <button
              onClick={() => onOpenThread?.(message)}
              className="w-7 h-7 flex items-center justify-center rounded hover:bg-gray-100 text-gray-400 hover:text-gray-600 transition-colors"
              title="Responder en hilo"
            >
              <MessageSquare size={14} />
            </button>
          )}
          {isOwn && (
            <>
              <button
                onClick={() => onEdit?.(message)}
                className="w-7 h-7 flex items-center justify-center rounded hover:bg-gray-100 text-gray-400 hover:text-gray-600 transition-colors"
                title="Editar"
              >
                <Pencil size={14} />
              </button>
              <button
                className="w-7 h-7 flex items-center justify-center rounded hover:bg-red-50 text-gray-400 hover:text-red-500 transition-colors"
                title="Eliminar"
              >
                <Trash2 size={14} />
              </button>
            </>
          )}
        </div>
      )}
    </div>
  )
}

function formatTime(isoString: string): string {
  const date = new Date(isoString)
  if (isToday(date)) return format(date, 'HH:mm')
  if (isYesterday(date)) return `Ayer a las ${format(date, 'HH:mm')}`
  return format(date, 'MMM d, yyyy')
}
