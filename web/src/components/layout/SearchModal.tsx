import { useEffect, useRef, useState } from 'react'
import { Search, X } from 'lucide-react'
import { messages as messagesApi } from '@/api/client'
import { useChatStore } from '@/stores/chatStore'
import { format } from 'date-fns'
import { es } from 'date-fns/locale'
import type { Message } from '@/types'

interface SearchModalProps {
  onClose: () => void
}

export function SearchModal({ onClose }: SearchModalProps) {
  const [query, setQuery] = useState('')
  const [results, setResults] = useState<Message[]>([])
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState('')
  const { activeWorkspace, channels, setActiveChannel, setHighlightMessageId } = useChatStore()
  const inputRef = useRef<HTMLInputElement>(null)

  useEffect(() => {
    inputRef.current?.focus()
  }, [])

  useEffect(() => {
    if (!query.trim() || !activeWorkspace) {
      setResults([])
      setError('')
      return
    }
    const tid = setTimeout(async () => {
      setLoading(true)
      setError('')
      try {
        const data = await messagesApi.search(activeWorkspace.id, query)
        setResults(data ?? [])
      } catch (err) {
        setResults([])
        setError(err instanceof Error ? err.message : 'Error al buscar')
      } finally {
        setLoading(false)
      }
    }, 300)
    return () => clearTimeout(tid)
  }, [query, activeWorkspace])

  return (
    <div
      className="fixed inset-0 bg-black/50 z-50 flex items-start justify-center pt-[15vh]"
      onClick={(e) => e.target === e.currentTarget && onClose()}
    >
      <div className="bg-white rounded-2xl shadow-2xl w-full max-w-2xl overflow-hidden animate-fade-in">
        {/* Search input */}
        <div className="flex items-center gap-3 px-4 py-3 border-b border-gray-200">
          <Search size={18} className="text-gray-400 flex-shrink-0" />
          <input
            ref={inputRef}
            value={query}
            onChange={(e) => setQuery(e.target.value)}
            placeholder="Buscar mensajes…"
            className="flex-1 text-base outline-none text-gray-900 placeholder-gray-400"
            onKeyDown={(e) => e.key === 'Escape' && onClose()}
          />
          {loading && (
            <svg className="animate-spin w-4 h-4 text-gray-400" viewBox="0 0 24 24" fill="none">
              <circle className="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" strokeWidth="4" />
              <path className="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4z" />
            </svg>
          )}
          <button onClick={onClose} className="text-gray-400 hover:text-gray-600">
            <X size={18} />
          </button>
        </div>

        {/* Results */}
        <div className="max-h-[60vh] overflow-y-auto">
          {error && (
            <div className="py-6 text-center text-red-500 text-sm">{error}</div>
          )}
          {!error && results.length === 0 && query.trim() && !loading && (
            <div className="py-12 text-center text-gray-400 text-sm">
              Sin resultados para <strong>"{query}"</strong>
            </div>
          )}
          {!error && results.length === 0 && !query.trim() && (
            <div className="py-12 text-center text-gray-400 text-sm">
              Escribe para buscar en todos los canales
            </div>
          )}
          {results.map((msg) => {
            const ch = channels.find((c) => c.id === msg.channel_id)
            const handleJump = () => {
              if (ch) setActiveChannel(ch)
              setHighlightMessageId(msg.id)
              onClose()
            }
            return (
              <button
                key={msg.id}
                onClick={handleJump}
                className="w-full text-left px-4 py-3 hover:bg-gray-50 transition-colors border-b border-gray-100 last:border-0"
              >
                <div className="flex items-center gap-2 mb-1">
                  <span className="text-xs font-semibold text-[#007a5a]">
                    #{ch?.name ?? msg.channel_id.slice(0, 8)}
                  </span>
                  <span className="text-xs text-gray-400">
                    {format(new Date(msg.created_at), "d MMM yyyy, HH:mm", { locale: es })}
                  </span>
                </div>
                <p className="text-sm text-gray-800 line-clamp-2">{msg.content}</p>
              </button>
            )
          })}
        </div>

        <div className="px-4 py-2 border-t border-gray-100 text-xs text-gray-400 flex items-center justify-between">
          <span>Búsqueda de texto completo con PostgreSQL</span>
          <span>
            <kbd className="bg-gray-100 rounded px-1">Esc</kbd> para cerrar
          </span>
        </div>
      </div>
    </div>
  )
}
