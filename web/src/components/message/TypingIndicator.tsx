interface TypingIndicatorProps {
  userIds: string[]
}

export function TypingIndicator({ userIds }: TypingIndicatorProps) {
  if (userIds.length === 0) return null

  const label =
    userIds.length === 1
      ? `${userIds[0]} is typing`
      : userIds.length === 2
        ? `${userIds[0]} and ${userIds[1]} are typing`
        : 'Several people are typing'

  return (
    <div className="flex items-center gap-2 px-4 py-1">
      <div className="flex items-end gap-0.5 h-4">
        <span className="w-1.5 h-1.5 rounded-full bg-gray-400 animate-typing-1" />
        <span className="w-1.5 h-1.5 rounded-full bg-gray-400 animate-typing-2" />
        <span className="w-1.5 h-1.5 rounded-full bg-gray-400 animate-typing-3" />
      </div>
      <span className="text-xs text-gray-400 italic">{label}</span>
    </div>
  )
}
