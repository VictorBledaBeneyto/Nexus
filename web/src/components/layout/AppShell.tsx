import { useEffect, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { useAuthStore } from '@/stores/authStore'
import { useChatStore } from '@/stores/chatStore'
import { useWebSocket } from '@/hooks/useWebSocket'
import { channels as channelsApi, workspaces as workspacesApi } from '@/api/client'
import { Sidebar } from './Sidebar'
import { ChannelView } from '@/components/channel/ChannelView'
import { SearchModal } from './SearchModal'

export function AppShell() {
  const { isAuthenticated, user } = useAuthStore()
  const navigate = useNavigate()
  const { send } = useWebSocket()
  const {
    setChannels,
    setActiveWorkspace,
    setWorkspaces,
    activeWorkspace,
  } = useChatStore()
  const [showSearch, setShowSearch] = useState(false)

  useEffect(() => {
    if (!isAuthenticated) navigate('/auth', { replace: true })
  }, [isAuthenticated, navigate])

  useEffect(() => {
    if (!user) return
    bootstrapApp()
  }, [user?.id])

  useEffect(() => {
    const handler = (e: KeyboardEvent) => {
      if ((e.metaKey || e.ctrlKey) && e.key === 'k') {
        e.preventDefault()
        setShowSearch((v) => !v)
      }
    }
    window.addEventListener('keydown', handler)
    return () => window.removeEventListener('keydown', handler)
  }, [])

  const bootstrapApp = async () => {
    try {
      let existing = await workspacesApi.list()
      let ws = existing?.[0]
      if (!ws) {
        ws = await workspacesApi.create('Mi espacio')
        existing = [ws]
      }
      setActiveWorkspace(ws)
      setWorkspaces(existing)
      const chList = await channelsApi.list(ws.id)
      setChannels(chList ?? [])
    } catch (err) {
      console.error('[Nexus] bootstrapApp failed:', err)
    }
  }

  if (!isAuthenticated) return null

  return (
    <div className="flex h-screen overflow-hidden bg-sidebar-bg font-sans">
      <Sidebar onSearch={() => setShowSearch(true)} />

      <main className="flex-1 flex flex-col min-w-0 overflow-hidden">
        <ChannelView send={send} />
      </main>

      {showSearch && <SearchModal onClose={() => setShowSearch(false)} />}
    </div>
  )
}
