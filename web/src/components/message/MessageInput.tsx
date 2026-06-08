import { useEffect, useRef, useState } from 'react'
import { clsx } from 'clsx'
import { Send, Paperclip, SmilePlus, X } from 'lucide-react'
import { useTyping } from '@/hooks/useTyping'
import { messages as messagesApi } from '@/api/client'
import type { ClientMessage } from '@/types'

const EMOJI_GROUPS = [
  { label: 'Frecuentes', emojis: ['😀','😂','😍','🤔','😊','😎','😢','😡','👍','👎','❤️','🔥','🎉','💯','🙏','👀'] },
  { label: 'Caras', emojis: ['😃','😄','😁','😆','😅','🤣','😇','🙂','🙃','😉','😌','🥰','😘','😋','😛','😜','😝','🤑','🤗','🤐','🤨','😐','😑','😶','😏','😒','🙄','😬','😔','😪','😴','🥺','😷','🤒','🤕','🥳','😤','😠','🤬','💀','👻'] },
  { label: 'Gestos', emojis: ['👋','🤚','✋','🖐️','👌','🤌','✌️','🤞','🤟','🤘','🤙','💪','🫶','🤝','✍️','👏','🙌','🫂'] },
  { label: 'Naturaleza', emojis: ['🐶','🐱','🐭','🐹','🐰','🦊','🐻','🐼','🐨','🐯','🦁','🐮','🐷','🐸','🐵','🐔','🐧','🐦','🦆','🦅','🦉','🦋','🐝','🐛','🐌','🐞','🐜'] },
  { label: 'Objetos', emojis: ['⚽','🏀','🏈','⚾','🎾','🏐','🎱','🏓','🎮','🎲','🎯','🎭','🎨','🎬','🎤','🎧','🎸','🎹','🥁','🎷'] },
  { label: 'Símbolos', emojis: ['💥','✨','⭐','🌟','💫','🌈','☀️','🌙','⛅','🌊','🌸','🌺','🍀','🌻','🌹','❄️','⚡','🌈','💧','🔥'] },
]

interface PendingFile {
  file: File
  url: string
  uploading: boolean
  error?: string
}

interface MessageInputProps {
  channelId: string
  channelName: string
  send: (msg: ClientMessage) => void
  editingContent?: string
  onCancelEdit?: () => void
  onSubmitEdit?: (content: string) => void
}

export function MessageInput({
  channelId,
  channelName,
  send,
  editingContent,
  onCancelEdit,
  onSubmitEdit,
}: MessageInputProps) {
  const [value, setValue] = useState(editingContent ?? '')
  const [showEmoji, setShowEmoji] = useState(false)
  const [pendingFile, setPendingFile] = useState<PendingFile | null>(null)
  const { onKeyDown: onTypingKeyDown, onBlur } = useTyping(channelId, send)
  const textareaRef = useRef<HTMLTextAreaElement>(null)
  const fileInputRef = useRef<HTMLInputElement>(null)
  const emojiPickerRef = useRef<HTMLDivElement>(null)
  const isEditing = editingContent !== undefined

  // Close emoji picker when clicking outside
  useEffect(() => {
    const handler = (e: MouseEvent) => {
      if (emojiPickerRef.current && !emojiPickerRef.current.contains(e.target as Node)) {
        setShowEmoji(false)
      }
    }
    if (showEmoji) document.addEventListener('mousedown', handler)
    return () => document.removeEventListener('mousedown', handler)
  }, [showEmoji])

  const handleKeyDown = (e: React.KeyboardEvent<HTMLTextAreaElement>) => {
    onTypingKeyDown()
    if (e.key === 'Enter' && !e.shiftKey) {
      e.preventDefault()
      handleSend()
    }
    if (e.key === 'Escape' && isEditing) {
      onCancelEdit?.()
    }
  }

  const handleSend = () => {
    const content = value.trim()
    if (!content && !pendingFile) return

    let finalContent = content
    if (pendingFile?.url) {
      const fileLink = `\n📎 [${pendingFile.file.name}](${pendingFile.url})`
      finalContent = content + fileLink
    }

    if (isEditing) {
      onSubmitEdit?.(finalContent)
    } else {
      send({ send_message: { channel_id: channelId, content: finalContent } })
    }
    setValue('')
    setPendingFile(null)
    if (textareaRef.current) {
      textareaRef.current.style.height = 'auto'
    }
  }

  const handleInput = (e: React.ChangeEvent<HTMLTextAreaElement>) => {
    setValue(e.target.value)
    const el = e.target
    el.style.height = 'auto'
    el.style.height = Math.min(el.scrollHeight, 200) + 'px'
  }

  const insertEmoji = (emoji: string) => {
    const el = textareaRef.current
    if (!el) {
      setValue((v) => v + emoji)
      return
    }
    const start = el.selectionStart ?? value.length
    const end = el.selectionEnd ?? value.length
    const next = value.slice(0, start) + emoji + value.slice(end)
    setValue(next)
    // Restore cursor after emoji
    requestAnimationFrame(() => {
      el.selectionStart = start + emoji.length
      el.selectionEnd = start + emoji.length
      el.focus()
    })
    setShowEmoji(false)
  }

  const handleFileChange = async (e: React.ChangeEvent<HTMLInputElement>) => {
    const file = e.target.files?.[0]
    if (!file) return
    e.target.value = ''

    setPendingFile({ file, url: '', uploading: true })
    try {
      const result = await messagesApi.upload(channelId, file)
      setPendingFile({ file, url: result.url, uploading: false })
    } catch {
      setPendingFile({ file, url: '', uploading: false, error: 'Error al subir el archivo' })
    }
  }

  const canSend = (value.trim() || pendingFile?.url) && !pendingFile?.uploading

  return (
    <div className="px-4 pb-4 flex-shrink-0">
      {isEditing && (
        <div className="flex items-center gap-2 mb-1 text-xs text-gray-500">
          <span>Editando mensaje</span>
          <button onClick={onCancelEdit} className="text-blue-500 hover:underline">
            cancelar
          </button>
        </div>
      )}

      {/* Pending file chip */}
      {pendingFile && (
        <div className="flex items-center gap-2 mb-2 px-3 py-1.5 bg-gray-100 rounded-lg text-xs text-gray-700 w-fit max-w-full">
          {pendingFile.uploading ? (
            <svg className="animate-spin w-3 h-3 text-gray-400 flex-shrink-0" viewBox="0 0 24 24" fill="none">
              <circle className="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" strokeWidth="4" />
              <path className="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4z" />
            </svg>
          ) : pendingFile.error ? (
            <span className="text-red-500">{pendingFile.error}</span>
          ) : (
            <span className="text-green-600">✓</span>
          )}
          <span className="truncate max-w-[200px]">{pendingFile.file.name}</span>
          <button
            onClick={() => setPendingFile(null)}
            className="text-gray-400 hover:text-gray-600 flex-shrink-0"
          >
            <X size={12} />
          </button>
        </div>
      )}

      <div
        className={clsx(
          'flex items-end gap-2 rounded-xl border bg-white px-3 py-2 shadow-sm transition-shadow',
          'focus-within:shadow-md focus-within:border-gray-400',
          isEditing ? 'border-yellow-400' : 'border-gray-300',
        )}
      >
        {/* Attachment */}
        <button
          type="button"
          onClick={() => fileInputRef.current?.click()}
          className="w-7 h-7 mb-0.5 flex items-center justify-center rounded text-gray-400 hover:text-gray-600 hover:bg-gray-100 transition-colors flex-shrink-0"
          title="Adjuntar archivo"
        >
          <Paperclip size={16} />
        </button>
        <input
          ref={fileInputRef}
          type="file"
          className="hidden"
          onChange={handleFileChange}
        />

        {/* Textarea */}
        <textarea
          ref={textareaRef}
          value={value}
          onChange={handleInput}
          onKeyDown={handleKeyDown}
          onBlur={onBlur}
          placeholder={`Mensaje en #${channelName}`}
          rows={1}
          className="flex-1 resize-none bg-transparent text-sm text-gray-900 placeholder-gray-400 outline-none leading-relaxed"
          style={{ maxHeight: '200px' }}
        />

        {/* Emoji picker trigger */}
        <div className="relative flex-shrink-0" ref={emojiPickerRef}>
          <button
            type="button"
            onClick={() => setShowEmoji((v) => !v)}
            className={clsx(
              'w-7 h-7 mb-0.5 flex items-center justify-center rounded transition-colors',
              showEmoji
                ? 'bg-gray-100 text-gray-600'
                : 'text-gray-400 hover:text-gray-600 hover:bg-gray-100',
            )}
            title="Añadir emoji"
          >
            <SmilePlus size={16} />
          </button>

          {showEmoji && (
            <div className="absolute bottom-10 right-0 w-72 bg-white rounded-xl shadow-xl border border-gray-200 z-50 overflow-hidden">
              <div className="max-h-60 overflow-y-auto p-2">
                {EMOJI_GROUPS.map((group) => (
                  <div key={group.label} className="mb-2">
                    <p className="text-[10px] font-semibold text-gray-400 uppercase px-1 mb-1">
                      {group.label}
                    </p>
                    <div className="flex flex-wrap gap-0.5">
                      {group.emojis.map((emoji) => (
                        <button
                          key={emoji}
                          onClick={() => insertEmoji(emoji)}
                          className="w-8 h-8 flex items-center justify-center rounded hover:bg-gray-100 text-lg transition-colors"
                        >
                          {emoji}
                        </button>
                      ))}
                    </div>
                  </div>
                ))}
              </div>
            </div>
          )}
        </div>

        {/* Send */}
        <button
          type="button"
          onClick={handleSend}
          disabled={!canSend}
          className={clsx(
            'w-7 h-7 mb-0.5 flex items-center justify-center rounded transition-colors flex-shrink-0',
            canSend
              ? 'bg-[#007a5a] text-white hover:bg-[#006649]'
              : 'text-gray-300 cursor-not-allowed',
          )}
          title="Enviar (Enter)"
        >
          <Send size={14} />
        </button>
      </div>

      <p className="mt-1 text-[10px] text-gray-400 text-right">
        <kbd className="bg-gray-100 rounded px-1">Enter</kbd> para enviar ·{' '}
        <kbd className="bg-gray-100 rounded px-1">Shift + Enter</kbd> nueva línea
      </p>
    </div>
  )
}
