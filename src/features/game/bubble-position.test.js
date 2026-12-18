import { expect, test, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import { nextTick } from 'vue'
import { placeBubble } from './bubble-position.js'
import PlayerBubble from './PlayerBubble.vue'

test('opponent bubbles point inward and remain inside the viewport', () => {
  const viewport = { width: 667, height: 375, top: 40 }
  const bubble = { width: 180, height: 64 }
  const left = placeBubble({ left: 8, top: 50, width: 80, height: 100 }, bubble, viewport)
  expect(left.direction).toBe('right')
  expect(left.x).toBe(98)
  expect(left.y).toBeGreaterThanOrEqual(40)
  const right = placeBubble({ left: 580, top: 50, width: 80, height: 100 }, bubble, viewport)
  expect(right.direction).toBe('left')
  expect(right.x + bubble.width).toBeLessThan(580)
})
test('footer bubbles stay above their avatar and scale coordinates once', () => {
  const p = placeBubble(
    { left: 4, top: 335, width: 40, height: 40 },
    { width: 200, height: 50 },
    { width: 667, height: 375 },
    true,
  )
  expect(p.direction).toBe('above')
  expect(p.y + 50).toBeLessThan(335)
  expect(p.x).toBeGreaterThanOrEqual(8)
  const zoom = placeBubble(
    { left: 120, top: 120, width: 96, height: 120 },
    { width: 120, height: 48 },
    { width: 844, height: 390 },
    false,
    1.2,
  )
  expect(zoom.x).toBe(190)
  expect(zoom.y).toBe(130)
})
test('bubble is portaled outside clipped seats and releases observers on removal', async () => {
  const disconnect = vi.fn()
  vi.stubGlobal(
    'ResizeObserver',
    class {
      observe() {}
      disconnect() {
        disconnect()
      }
    },
  )
  const source = document.createElement('article')
  source.className = 'player-seat'
  source.style.overflow = 'hidden'
  document.body.append(source)
  const wrapper = mount(PlayerBubble, {
    attachTo: source,
    slots: { default: '准备行动' },
    global: { stubs: { teleport: false } },
  })
  await nextTick()
  await nextTick()
  expect(document.body.querySelector('.portal-player-bubble')?.textContent).toBe('准备行动')
  expect(source.querySelector('.portal-player-bubble')).toBeNull()
  wrapper.unmount()
  expect(disconnect).toHaveBeenCalledOnce()
  expect(document.body.querySelector('.portal-player-bubble')).toBeNull()
  source.remove()
  vi.unstubAllGlobals()
})

test('simultaneous bubbles use separate vertical lanes when space is available', () => {
  const anchor = { left: 20, top: 140, width: 80, height: 80 }
  const bubble = { width: 160, height: 40 }
  const viewport = { width: 844, height: 390, top: 40 }
  const first = placeBubble(anchor, bubble, viewport)
  const second = placeBubble(anchor, bubble, viewport, false, 1, [
    { x: first.x, y: first.y, ...bubble },
  ])
  expect(Math.abs(second.y - first.y)).toBeGreaterThanOrEqual(50)
})
