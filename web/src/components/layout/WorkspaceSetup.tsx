import { useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { workspaces as workspacesApi, channels as channelsApi } from '@/api/client'
import { useChatStore } from '@/stores/chatStore'
import { Button } from '@/components/ui/Button'
import { Input } from '@/components/ui/Input'

const STARTER_CHANNELS = ['general', 'random']

export function WorkspaceSetup() {
  const [step, setStep] = useState<'workspace' | 'channels'>('workspace')
  const [wsName, setWsName] = useState('')
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState('')
  const navigate = useNavigate()
  const { setActiveWorkspace, setWorkspaces, setChannels } = useChatStore()

  const handleCreateWorkspace = async (e: React.FormEvent) => {
    e.preventDefault()
    if (!wsName.trim()) return
    setLoading(true)
    setError('')
    try {
      const ws = await workspacesApi.create(wsName.trim())
      setActiveWorkspace(ws)
      setWorkspaces([ws])
      setStep('channels')
    } catch (err: unknown) {
      setError(err instanceof Error ? err.message : 'No se pudo crear el espacio de trabajo')
    } finally {
      setLoading(false)
    }
  }

  const handleCreateChannels = async () => {
    setLoading(true)
    const { activeWorkspace } = useChatStore.getState()
    if (!activeWorkspace) return

    try {
      const created = await Promise.all(
        STARTER_CHANNELS.map((name) => channelsApi.create(activeWorkspace.id, name)),
      )
      setChannels(created)
      navigate('/app', { replace: true })
    } catch {
      navigate('/app', { replace: true })
    } finally {
      setLoading(false)
    }
  }

  return (
    <div className="min-h-screen bg-[#4a154b] flex items-center justify-center p-4">
      <div className="bg-white rounded-2xl shadow-2xl w-full max-w-lg p-8">

        <div className="flex items-center gap-2 mb-8">
          {(['workspace', 'channels'] as const).map((s, i) => (
            <div
              key={s}
              className={`h-2 rounded-full transition-all ${
                step === s ? 'w-8 bg-[#4a154b]' : i < ['workspace','channels'].indexOf(step) ? 'w-2 bg-[#4a154b]' : 'w-2 bg-gray-200'
              }`}
            />
          ))}
          <span className="ml-auto text-xs text-gray-400">
            {step === 'workspace' ? '1 de 2' : '2 de 2'}
          </span>
        </div>

        {step === 'workspace' && (
          <>
            <div className="mb-6">
              <h1 className="text-2xl font-black text-gray-900 mb-1">
                ¿Cómo se llama tu equipo?
              </h1>
              <p className="text-sm text-gray-500">
                Este será el nombre de tu espacio de trabajo. Puedes cambiarlo después.
              </p>
            </div>

            {error && (
              <div className="mb-4 px-4 py-3 bg-red-50 border border-red-200 rounded-lg text-sm text-red-700">
                {error}
              </div>
            )}

            <form onSubmit={handleCreateWorkspace} className="flex flex-col gap-4">
              <Input
                label="Nombre del espacio"
                placeholder="Acme Corp"
                value={wsName}
                onChange={(e) => setWsName(e.target.value)}
                autoFocus
                required
              />

              <div className="flex items-center gap-3 p-3 bg-gray-50 rounded-xl border border-gray-200">
                <div className="w-10 h-10 rounded-xl bg-[#4a154b] flex items-center justify-center text-white font-black text-lg flex-shrink-0">
                  {wsName ? wsName[0].toUpperCase() : '?'}
                </div>
                <div>
                  <p className="text-sm font-semibold text-gray-700">
                    {wsName || 'Tu espacio'}
                  </p>
                  <p className="text-xs text-gray-400">en Nexus</p>
                </div>
              </div>

              <Button type="submit" loading={loading} className="w-full mt-2">
                Crear espacio →
              </Button>
            </form>
          </>
        )}

        {step === 'channels' && (
          <>
            <div className="mb-6">
              <h1 className="text-2xl font-black text-gray-900 mb-1">
                Configura tus primeros canales
              </h1>
              <p className="text-sm text-gray-500">
                Crearemos estos canales iniciales para tu equipo.
              </p>
            </div>

            <div className="flex flex-col gap-2 mb-8">
              {STARTER_CHANNELS.map((name) => (
                <div
                  key={name}
                  className="flex items-center gap-3 px-4 py-3 bg-gray-50 rounded-xl border border-gray-200"
                >
                  <span className="text-gray-400 font-mono">#</span>
                  <span className="text-sm font-semibold text-gray-700">{name}</span>
                  <span className="ml-auto text-xs text-gray-400 bg-gray-200 px-2 py-0.5 rounded-full">
                    público
                  </span>
                </div>
              ))}
            </div>

            <div className="flex gap-3">
              <Button
                variant="ghost"
                onClick={() => navigate('/app', { replace: true })}
                className="flex-1 border border-gray-200 text-gray-600 hover:bg-gray-50"
              >
                Saltar por ahora
              </Button>
              <Button onClick={handleCreateChannels} loading={loading} className="flex-1">
                Crear canales →
              </Button>
            </div>
          </>
        )}
      </div>
    </div>
  )
}
