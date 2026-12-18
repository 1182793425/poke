import { mount } from '@vue/test-utils'
import { afterEach, expect, test, vi } from 'vitest'
import TableChat from './TableChat.vue'
let wrappers = []
afterEach(() => {
  wrappers.forEach((w) => w.unmount())
  wrappers = []
  vi.useRealTimers()
})
test('black and white have distinct tokens and full six-second result visibility', async () => {
  vi.useFakeTimers()
  const make = (id) =>
    mount(TableChat, {
      props: { events: [], playerId: id },
      global: { stubs: { PlayerBubble: { template: '<div><slot /></div>' } } },
    })
  const black = make('p1'),
    white = make('p2')
  wrappers = [black, white]
  const events = [
    {
      id: 1,
      effect: 'dealer_reveal',
      contest: { choices: { p1: 'black', p2: 'white', p3: 'black' }, qualified: ['p2'] },
    },
  ]
  for (const w of wrappers) await w.setProps({ events })
  expect(black.get('.contest-choice-disc').attributes('data-choice')).toBe('black')
  expect(white.get('.contest-choice-disc').attributes('data-choice')).toBe('white')
  expect(black.text()).toContain('淘汰')
  expect(white.text()).toContain('先手')
  vi.advanceTimersByTime(5999)
  await black.vm.$nextTick()
  expect(black.find('.contest-choice-result').exists()).toBe(true)
  vi.advanceTimersByTime(1)
  await black.vm.$nextTick()
  expect(black.find('.contest-choice-result').exists()).toBe(false)
})
