// One authenticated SSE stream per subscription key, shared by mounted consumers.
// Reconnect resynchronizes state; there is deliberately no polling fallback.
const streams = new Map()
export function subscribeLive(token, scope, options, listener) {
  if (!token) return () => {}
  const key = JSON.stringify([token, scope, options?.room || '', options?.seat || ''])
  let stream = streams.get(key)
  if (!stream) {
    stream = { listeners: new Set(), controller: null, timer: null, closed: false, retries: 0 }
    streams.set(key, stream)
    async function connect() {
      if (stream.closed) return
      const controller = new AbortController()
      stream.controller = controller
      try {
        const query = new URLSearchParams({
          scope,
          ...(options?.room ? { room: options.room } : {}),
        })
        const response = await fetch('/api/live?' + query, {
          headers: { Authorization: 'Bearer ' + token, 'X-Player-Token': options?.seat || '' },
          signal: controller.signal,
        })
        if ([401, 403, 404].includes(response.status)) {
          for (const fn of stream.listeners) fn({ type: 'expired', status: response.status })
          return
        }
        if (!response.ok) throw Error('实时连接失败')
        if (!response.body?.getReader) return
        stream.retries = 0
        const reader = response.body.getReader(),
          decoder = new TextDecoder()
        let buffer = ''
        try {
          while (!stream.closed) {
            const { value, done } = await reader.read()
            if (done) break
            buffer += decoder.decode(value, { stream: true }).replace(/\r\n/g, '\n')
            let boundary
            while ((boundary = buffer.indexOf('\n\n')) >= 0) {
              const frame = buffer.slice(0, boundary)
              buffer = buffer.slice(boundary + 2)
              const data = frame
                .split('\n')
                .filter((line) => line.startsWith('data:'))
                .map((line) => line.slice(5).trimStart())
                .join('\n')
              if (!data) continue
              const event = JSON.parse(data)
              for (const fn of stream.listeners) {
                try {
                  fn(event)
                } catch {}
              }
            }
          }
        } finally {
          reader.releaseLock()
        }
      } catch (error) {
        if (controller.signal.aborted) return
      }
      if (!stream.closed)
        stream.timer = setTimeout(
          connect,
          Math.min(30000, 1000 * 2 ** Math.min(stream.retries++, 5)) + Math.random() * 300,
        )
    }
    // Start after the first listener has been attached.
    queueMicrotask(connect)
  }
  stream.listeners.add(listener)
  return () => {
    stream.listeners.delete(listener)
    if (!stream.listeners.size) {
      stream.closed = true
      stream.controller?.abort()
      clearTimeout(stream.timer)
      streams.delete(key)
    }
  }
}
