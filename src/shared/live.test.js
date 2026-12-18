import { ReadableStream } from 'node:stream/web'
import { test, expect, vi, afterEach } from 'vitest'
import { subscribeLive } from './live.js'
afterEach(() => {
  vi.useRealTimers()
  vi.unstubAllGlobals()
})
test('shares one authenticated stream and delivers split frames without polling', async () => {
  vi.useFakeTimers()
  let source,
    aborted = false
  const fetcher = vi.fn(async (url, options) => {
    options.signal.addEventListener('abort', () => {
      aborted = true
      source.close()
    })
    return {
      ok: true,
      status: 200,
      body: new ReadableStream({
        start(c) {
          source = c
        },
      }),
    }
  })
  vi.stubGlobal('fetch', fetcher)
  const one = vi.fn(),
    two = vi.fn()
  const stopOne = subscribeLive('secret', 'room', { room: 'abc', seat: 'seat' }, one)
  const stopTwo = subscribeLive('secret', 'room', { room: 'abc', seat: 'seat' }, two)
  await vi.advanceTimersByTimeAsync(0)
  const encoder = new TextEncoder()
  source.enqueue(encoder.encode('event: ready\ndata: {"id":'))
  source.enqueue(encoder.encode('"abc"}\n\n'))
  await vi.advanceTimersByTimeAsync(0)
  expect(one).toHaveBeenCalledWith({ id: 'abc' })
  expect(two).toHaveBeenCalledOnce()
  expect(fetcher.mock.calls[0][0]).not.toContain('secret')
  expect(fetcher.mock.calls[0][1].headers.Authorization).toBe('Bearer secret')
  await vi.advanceTimersByTimeAsync(60000)
  expect(fetcher).toHaveBeenCalledOnce()
  stopOne()
  expect(aborted).toBe(false)
  stopTwo()
  expect(aborted).toBe(true)
})
test('reconnects a broken stream and stops retrying after disposal', async () => {
  vi.useFakeTimers()
  const fetcher = vi.fn(async () => {
    throw Error('offline')
  })
  vi.stubGlobal('fetch', fetcher)
  const stop = subscribeLive('token', 'lobby', {}, () => {})
  await vi.advanceTimersByTimeAsync(1400)
  expect(fetcher.mock.calls.length).toBeGreaterThan(1)
  stop()
  const count = fetcher.mock.calls.length
  await vi.advanceTimersByTimeAsync(60000)
  expect(fetcher).toHaveBeenCalledTimes(count)
})
