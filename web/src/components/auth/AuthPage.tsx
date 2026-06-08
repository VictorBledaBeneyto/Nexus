import { useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { auth } from '@/api/client'
import { useAuthStore } from '@/stores/authStore'
import { Button } from '@/components/ui/Button'
import { Input } from '@/components/ui/Input'

type Mode = 'login' | 'register'

export function AuthPage() {
  const [mode, setMode] = useState<Mode>('login')
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState('')
  const navigate = useNavigate()
  const setAuth = useAuthStore((s) => s.setAuth)

  const [form, setForm] = useState({
    email: '',
    username: '',
    display_name: '',
    password: '',
  })

  const set = (k: keyof typeof form) => (e: React.ChangeEvent<HTMLInputElement>) =>
    setForm((f) => ({ ...f, [k]: e.target.value }))

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault()
    setError('')
    setLoading(true)
    try {
      let result
      if (mode === 'login') {
        result = await auth.login(form.email, form.password)
      } else {
        result = await auth.register(form)
      }
      setAuth(result.user, result.access_token, result.refresh_token)
      navigate(mode === 'register' ? '/setup' : '/app')
    } catch (err: unknown) {
      setError(err instanceof Error ? err.message : 'Algo salió mal')
    } finally {
      setLoading(false)
    }
  }

  return (
    <div className="min-h-screen bg-[#4a154b] flex flex-col items-center justify-center p-4">
      <div className="mb-8 text-center">
        <div className="inline-flex items-center gap-3">
          <div className="w-10 h-10 rounded-xl bg-white flex items-center justify-center">
            <svg viewBox="0 0 24 24" className="w-6 h-6 fill-[#4a154b]">
              <circle cx="12" cy="12" r="3" />
              <circle cx="12" cy="12" r="7" fill="none" stroke="currentColor" strokeWidth="2" />
              <circle cx="12" cy="12" r="11" fill="none" stroke="currentColor" strokeWidth="1.5" opacity=".4" />
            </svg>
          </div>
          <span className="text-white text-3xl font-black tracking-tight">nexus</span>
        </div>
        <p className="text-white/60 mt-2 text-sm">Mensajería en tiempo real para equipos</p>
      </div>

      <div className="bg-white rounded-2xl shadow-2xl w-full max-w-md p-8">
        <h1 className="text-2xl font-bold text-gray-900 mb-1">
          {mode === 'login' ? 'Iniciar sesión en Nexus' : 'Crea tu cuenta'}
        </h1>
        <p className="text-sm text-gray-500 mb-6">
          {mode === 'login' ? 'Te llevaremos directo a tu espacio de trabajo.' : 'Empieza a colaborar en segundos.'}
        </p>

        {error && (
          <div className="mb-4 px-4 py-3 bg-red-50 border border-red-200 rounded-lg text-sm text-red-700">
            {error}
          </div>
        )}

        <form onSubmit={handleSubmit} className="flex flex-col gap-4">
          <Input
            label="Correo electrónico"
            type="email"
            placeholder="tu@empresa.com"
            value={form.email}
            onChange={set('email')}
            required
          />

          {mode === 'register' && (
            <>
              <Input
                label="Nombre de usuario"
                placeholder="john_doe"
                value={form.username}
                onChange={set('username')}
                required
              />
              <Input
                label="Nombre visible"
                placeholder="Juan García"
                value={form.display_name}
                onChange={set('display_name')}
                required
              />
            </>
          )}

          <Input
            label="Contraseña"
            type="password"
            placeholder="••••••••"
            value={form.password}
            onChange={set('password')}
            required
          />

          <Button type="submit" loading={loading} className="mt-2 w-full">
            {mode === 'login' ? 'Iniciar sesión' : 'Crear cuenta'}
          </Button>
        </form>

        <p className="mt-5 text-center text-sm text-gray-500">
          {mode === 'login' ? (
            <>
              ¿Eres nuevo en Nexus?{' '}
              <button
                onClick={() => { setMode('register'); setError('') }}
                className="text-[#1264a3] font-semibold hover:underline"
              >
                Crear una cuenta
              </button>
            </>
          ) : (
            <>
              ¿Ya tienes una cuenta?{' '}
              <button
                onClick={() => { setMode('login'); setError('') }}
                className="text-[#1264a3] font-semibold hover:underline"
              >
                Iniciar sesión
              </button>
            </>
          )}
        </p>
      </div>
    </div>
  )
}
