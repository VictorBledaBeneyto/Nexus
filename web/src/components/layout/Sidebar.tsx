import { useState } from 'react'
import { clsx } from 'clsx'
import {
  Hash,
  Lock,
  Plus,
  ChevronDown,
  ChevronRight,
  LogOut,
  Search,
} from 'lucide-react'
import { useAuthStore } from '@/stores/authStore'
import { useChatStore } from '@/stores/chatStore'
import { channels as channelsApi } from '@/api/client'
import { Avatar } from '@/components/ui/Avatar'
import type { Channel } from '@/types'

interface SidebarProps {
  onSearch: () => void
}

export function Sidebar({ onSearch }: SidebarProps) {
  const { user, clearAuth } = useAuthStore()
  const { channels, activeChannel, setActiveChannel, activeWorkspace, presence } = useChatStore()
  const [channelsOpen, setChannelsOpen] = useState(true)
  const [showCreateChannel, setShowCreateChannel] = useState(false)
  const [newChannelName, setNewChannelName] = useState('')
  const [createError, setCreateError] = useState('')
  const setChannels = useChatStore((s) => s.setChannels)

  const publicChannels = channels.filter((c) => c.type === 'public')
  const privateChannels = channels.filter((c) => c.type === 'private')
  const dmChannels = channels.filter((c) => c.type === 'dm')

  const handleCreateChannel = async (e: React.FormEvent) => {
    e.preventDefault()
    setCreateError('')
    if (!activeWorkspace || !newChannelName.trim()) return
    try {
      const ch = await channelsApi.create(activeWorkspace.id, newChannelName.trim())
      setChannels([...channels, ch])
      setActiveChannel(ch)
      setNewChannelName('')
      setShowCreateChannel(false)
    } catch (err) {
      setCreateError(err instanceof Error ? err.message : 'No se pudo crear el canal')
    }
  }

  return (
    <aside className="w-64 min-w-[240px] bg-sidebar-bg flex flex-col h-full select-none">
      <div className="flex items-center justify-between px-4 h-14 border-b border-white/10 flex-shrink-0">
        <button className="flex items-center gap-1.5 text-white font-black text-lg hover:opacity-80 transition-opacity truncate">
          <span className="truncate">{activeWorkspace?.name ?? 'Nexus'}</span>
          <ChevronDown size={16} className="flex-shrink-0" />
        </button>
        <button
          onClick={onSearch}
          className="w-7 h-7 rounded-md flex items-center justify-center text-sidebar-muted hover:bg-sidebar-hover hover:text-white transition-colors"
        >
          <Search size={16} />
        </button>
      </div>

      <nav className="flex-1 overflow-y-auto py-3 scrollbar-thin">
        <SectionHeader
          label="Canales"
          isOpen={channelsOpen}
          onToggle={() => setChannelsOpen((v) => !v)}
          onAdd={() => setShowCreateChannel((v) => !v)}
        />

        {channelsOpen && (
          <>
            {publicChannels.map((ch) => (
              <ChannelItem
                key={ch.id}
                channel={ch}
                active={activeChannel?.id === ch.id}
                onClick={() => setActiveChannel(ch)}
              />
            ))}
            {privateChannels.map((ch) => (
              <ChannelItem
                key={ch.id}
                channel={ch}
                active={activeChannel?.id === ch.id}
                onClick={() => setActiveChannel(ch)}
              />
            ))}

            {showCreateChannel && (
              <form onSubmit={handleCreateChannel} className="mx-2 mt-1 mb-2">
                <input
                  autoFocus
                  value={newChannelName}
                  onChange={(e) => { setNewChannelName(e.target.value); setCreateError('') }}
                  placeholder="nombre-canal"
                  className="w-full px-3 py-1.5 rounded-md bg-white/10 text-white placeholder-white/40 text-sm outline-none focus:ring-1 focus:ring-white/30"
                  onKeyDown={(e) => e.key === 'Escape' && setShowCreateChannel(false)}
                />
                {createError && (
                  <p className="text-red-400 text-[10px] mt-0.5 px-1">{createError}</p>
                )}
                <div className="flex gap-1 mt-1">
                  <button
                    type="submit"
                    className="flex-1 py-1 rounded-md bg-[#007a5a] text-white text-xs font-semibold hover:bg-[#006649]"
                  >
                    Añadir
                  </button>
                  <button
                    type="button"
                    onClick={() => { setShowCreateChannel(false); setCreateError('') }}
                    className="flex-1 py-1 rounded-md bg-white/10 text-white text-xs hover:bg-white/20"
                  >
                    Cancelar
                  </button>
                </div>
              </form>
            )}
          </>
        )}

        {dmChannels.length > 0 && (
          <>
            <SectionHeader label="Mensajes directos" isOpen={true} onToggle={() => {}} />
            {dmChannels.map((ch) => (
              <ChannelItem
                key={ch.id}
                channel={ch}
                active={activeChannel?.id === ch.id}
                onClick={() => setActiveChannel(ch)}
              />
            ))}
          </>
        )}
      </nav>

      <div className="flex items-center gap-2 px-3 py-3 border-t border-white/10 flex-shrink-0">
        <Avatar
          name={user?.display_name ?? user?.username ?? '?'}
          src={user?.avatar_url}
          size="sm"
          status={presence[user?.id ?? ''] ?? 'online'}
        />
        <div className="flex-1 min-w-0">
          <p className="text-white text-sm font-semibold truncate">
            {user?.display_name ?? user?.username}
          </p>
          <p className="text-sidebar-muted text-xs truncate">{user?.email}</p>
        </div>
        <button
          onClick={clearAuth}
          className="w-7 h-7 rounded-md flex items-center justify-center text-sidebar-muted hover:bg-sidebar-hover hover:text-white transition-colors"
          title="Cerrar sesión"
        >
          <LogOut size={15} />
        </button>
      </div>
    </aside>
  )
}

// ── Sub-components ────────────────────────────────────────────────────────────

function SectionHeader({
  label,
  isOpen,
  onToggle,
  onAdd,
}: {
  label: string
  isOpen: boolean
  onToggle: () => void
  onAdd?: () => void
}) {
  return (
    <div className="flex items-center justify-between px-3 py-1 group">
      <button
        onClick={onToggle}
        className="flex items-center gap-1 text-sidebar-muted hover:text-white text-xs font-semibold uppercase tracking-wider transition-colors"
      >
        {isOpen ? <ChevronDown size={12} /> : <ChevronRight size={12} />}
        {label}
      </button>
      {onAdd && (
        <button
          onClick={onAdd}
          className="opacity-0 group-hover:opacity-100 w-5 h-5 rounded flex items-center justify-center text-sidebar-muted hover:text-white transition-all"
        >
          <Plus size={14} />
        </button>
      )}
    </div>
  )
}

function ChannelItem({
  channel,
  active,
  onClick,
}: {
  channel: Channel
  active: boolean
  onClick: () => void
}) {
  const Icon = channel.type === 'private' ? Lock : Hash

  return (
    <button
      onClick={onClick}
      className={clsx(
        'w-full flex items-center gap-2 px-3 py-1 rounded-md mx-1 text-sm transition-colors',
        active
          ? 'bg-sidebar-active text-white font-semibold'
          : 'text-sidebar-text hover:bg-sidebar-hover hover:text-white',
      )}
      style={{ width: 'calc(100% - 8px)' }}
    >
      <Icon size={15} className="flex-shrink-0 opacity-70" />
      <span className="truncate">{channel.name}</span>
    </button>
  )
}
