import { clsx } from 'clsx'

interface AvatarProps {
  name: string
  src?: string
  size?: 'sm' | 'md' | 'lg'
  status?: 'online' | 'offline' | 'away'
}

const sizeMap = {
  sm: 'w-6 h-6 text-xs',
  md: 'w-8 h-8 text-sm',
  lg: 'w-10 h-10 text-base',
}

const statusMap = {
  online: 'bg-green-500',
  away: 'bg-yellow-400',
  offline: 'bg-gray-400',
}

// Hash the name to a fixed colour so the same user always looks the same.
const COLOURS = [
  'bg-blue-500', 'bg-purple-500', 'bg-green-600', 'bg-orange-500',
  'bg-pink-500', 'bg-teal-500', 'bg-red-500', 'bg-indigo-500',
]
function colourFor(name: string) {
  let hash = 0
  for (let i = 0; i < name.length; i++) hash = name.charCodeAt(i) + ((hash << 5) - hash)
  return COLOURS[Math.abs(hash) % COLOURS.length]
}

export function Avatar({ name, src, size = 'md', status }: AvatarProps) {
  const initials = name
    .split(' ')
    .map((p) => p[0])
    .join('')
    .toUpperCase()
    .slice(0, 2)

  return (
    <div className="relative inline-flex flex-shrink-0">
      <div
        className={clsx(
          'rounded-lg flex items-center justify-center font-bold text-white select-none',
          sizeMap[size],
          !src && colourFor(name),
        )}
      >
        {src ? (
          <img src={src} alt={name} className="w-full h-full rounded-lg object-cover" />
        ) : (
          initials
        )}
      </div>
      {status && (
        <span
          className={clsx(
            'absolute -bottom-0.5 -right-0.5 w-2.5 h-2.5 rounded-full border-2 border-sidebar-bg',
            statusMap[status],
          )}
        />
      )}
    </div>
  )
}
