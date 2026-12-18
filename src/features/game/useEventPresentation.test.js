import { mount } from '@vue/test-utils'
import { afterEach, expect, test, vi } from 'vitest'
import { useEventPresentation } from './useEventPresentation.js'
let wrapper
let presentation
afterEach(() => {
  wrapper?.unmount()
  vi.useRealTimers()
})
test('incoming rune warnings retain their full reading time even with a queued backlog', () => {
  vi.useFakeTimers()
  wrapper = mount({
    setup() {
      presentation = useEventPresentation(null, () => 'me')
      return () => null
    },
  })
  presentation.enqueue([
    { id: 1, effect: 'peek', actor: 'enemy', target: 'me', slot: 1 },
    {
      id: 2,
      effect: 'exchange',
      actor: 'enemy',
      target: 'me',
      changes: [{ player: 'me', index: 0 }],
    },
    { id: 3, effect: 'peek', actor: 'enemy', target: 'another' },
  ])
  expect(presentation.effect.value.presentationDuration).toBe(4500)
  vi.advanceTimersByTime(4499)
  expect(presentation.effect.value.id).toBe(1)
  vi.advanceTimersByTime(1)
  expect(presentation.effect.value.id).toBe(2)
  expect(presentation.effect.value.presentationDuration).toBe(4500)
  presentation.reset()
  expect(presentation.effect.value).toBeNull()
  expect(vi.getTimerCount()).toBe(0)
})
