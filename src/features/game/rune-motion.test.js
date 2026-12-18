import { mount, flushPromises } from '@vue/test-utils'
import { afterEach, expect, test, vi } from 'vitest'
import Card from '../../Card.vue'
import { animateRuneInteraction } from './rune-motion.js'
let wrappers = [],
  clean
const rect = (left, top) => ({ left, top, width: 70, height: 98 })
afterEach(() => {
  clean?.()
  wrappers.forEach((w) => w.unmount())
  wrappers = []
  vi.useRealTimers()
})
function card(id, left, face) {
  const w = mount(Card, {
    attachTo: document.body,
    props: { card: face, back: false },
    attrs: { 'data-skill-player': id, 'data-skill-slot': '0' },
  })
  w.element.getBoundingClientRect = () => rect(left, 40)
  const animation = { cancel: vi.fn(), onfinish: null }
  w.element.animate = vi.fn(() => animation)
  wrappers.push(w)
  return { w, animation }
}
test('exchange moves the two original elements with no duplicate cards and restores slots on finish', async () => {
  const a = card('a', 100, { rank: 8, suit: 1 }),
    b = card('b', 500, { rank: 4, suit: 2 })
  const before = document.querySelectorAll('.playing-card').length
  const find = (id) => (id === 'a' ? a.w.element : b.w.element)
  clean = animateRuneInteraction(
    {
      effect: 'exchange',
      changes: [
        { player: 'a', index: 0, before: { rank: 4, suit: 2 } },
        { player: 'b', index: 0, before: { rank: 8, suit: 1 } },
      ],
    },
    find,
  )
  await flushPromises()
  expect(document.querySelectorAll('.playing-card').length).toBe(before)
  expect(a.w.element.animate.mock.calls[0][0][0].transform).toContain('400px')
  expect(b.w.element.animate.mock.calls[0][0][0].transform).toContain('-400px')
  a.animation.onfinish()
  b.animation.onfinish()
  await flushPromises()
  expect(a.w.element.style.position).toBe('')
  expect(a.w.text()).toContain('8')
  expect(b.w.text()).toContain('4')
})
test('refresh changes the existing face only at the hidden midpoint and cleans up when interrupted', async () => {
  vi.useFakeTimers()
  const a = card('a', 100, { rank: 12, suit: 1 })
  clean = animateRuneInteraction(
    { effect: 'random', changes: [{ player: 'a', index: 0, before: { rank: 3, suit: 2 } }] },
    () => a.w.element,
  )
  await flushPromises()
  expect(a.w.text()).toContain('3')
  vi.advanceTimersByTime(500)
  await flushPromises()
  expect(a.w.text()).toContain('12')
  window.dispatchEvent(new Event('resize'))
  await flushPromises()
  expect(a.animation.cancel).toHaveBeenCalled()
  expect(a.w.element.style.position).toBe('')
  expect(vi.getTimerCount()).toBe(0)
})
