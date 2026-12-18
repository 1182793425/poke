import { test, expect, vi } from 'vitest'
import { registerBubble } from './bubble-layout.js'
test('visible bubbles share one frame and clear pending work after the last unmount', () => {
  let frame
  const request = vi.fn((fn) => {
    frame = fn
    return 1
  })
  const cancel = vi.fn()
  vi.stubGlobal('requestAnimationFrame', request)
  vi.stubGlobal('cancelAnimationFrame', cancel)
  const rect = { x: 10, y: 20, width: 100, height: 40 }
  const first = vi.fn(() => rect)
  const second = vi.fn((occupied) => {
    expect(occupied).toEqual([rect])
  })
  const removeFirst = registerBubble(first),
    removeSecond = registerBubble(second)
  expect(request).toHaveBeenCalledOnce()
  frame()
  expect(first).toHaveBeenCalledOnce()
  expect(second).toHaveBeenCalledOnce()
  removeFirst()
  removeSecond()
  expect(cancel).toHaveBeenCalledOnce()
  vi.unstubAllGlobals()
})
