import { useCallback, useRef } from 'react'
import type { ClientMessage } from '@/types'

const STOP_DELAY_MS = 3000

export function useTyping(
  channelId: string,
  send: (msg: ClientMessage) => void,
) {
  const isTyping = useRef(false)
  const stopTimer = useRef<ReturnType<typeof setTimeout> | null>(null)

  const onKeyDown = useCallback(() => {
    if (!isTyping.current) {
      isTyping.current = true
      send({ typing_start: { channel_id: channelId } })
    }

    if (stopTimer.current) clearTimeout(stopTimer.current)
    stopTimer.current = setTimeout(() => {
      isTyping.current = false
      send({ typing_stop: { channel_id: channelId } })
    }, STOP_DELAY_MS)
  }, [channelId, send])

  const onBlur = useCallback(() => {
    if (isTyping.current) {
      isTyping.current = false
      if (stopTimer.current) clearTimeout(stopTimer.current)
      send({ typing_stop: { channel_id: channelId } })
    }
  }, [channelId, send])

  return { onKeyDown, onBlur }
}
