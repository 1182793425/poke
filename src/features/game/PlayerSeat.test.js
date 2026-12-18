import { mount } from '@vue/test-utils'
import { test, expect } from 'vitest'
import PlayerSeat from './PlayerSeat.vue'
test('countdown replaces avatar content and restores it after the turn', async () => {
  const wrapper = mount(PlayerSeat, {
    props: {
      player: { id: 'p2', name: '对手', userId: 'u2', avatar: 1, bet: 4, total: 10 },
      events: [],
      active: false,
      dealer: true,
      seconds: 12,
      stage: 'idle',
    },
  })
  expect(wrapper.find('.portrait-ring .preset-avatar').exists()).toBe(true)
  expect(wrapper.find('.portrait-ring .dealer-badge').text()).toBe('先')
  await wrapper.setProps({ active: true })
  expect(wrapper.find('.portrait-ring .avatar-countdown').text()).toBe('12')
  expect(wrapper.find('.preset-avatar').exists()).toBe(false)
  await wrapper.setProps({ paused: true })
  expect(wrapper.find('.avatar-countdown').text()).toBe('Ⅱ')
  await wrapper.setProps({ active: false })
  expect(wrapper.find('.avatar-countdown').exists()).toBe(false)
  expect(wrapper.find('.portrait-ring .preset-avatar').exists()).toBe(true)
  wrapper.unmount()
})

test('waiting seats hide undealt cards and wagers and show confirmation inside the seat', async () => {
  const wrapper = mount(PlayerSeat, {
    props: {
      player: { id: 'p2', name: '对手', bet: 0, total: 0, ready: false },
      events: [],
      phase: 'lobby',
      stage: 'idle',
    },
  })
  expect(wrapper.find('.opponent-cards').exists()).toBe(false)
  expect(wrapper.find('.opponent-wager').exists()).toBe(false)
  expect(wrapper.find('.seat-ready').text()).toBe('已入座')
  await wrapper.setProps({ phase: 'confirming', player: { id: 'p2', name: '对手', ready: true } })
  expect(wrapper.find('.seat-ready').text()).toBe('已确认')
  await wrapper.setProps({ phase: 'playing' })
  expect(wrapper.findAll('.opponent-cards .playing-card')).toHaveLength(2)
  expect(wrapper.find('.opponent-wager').exists()).toBe(true)
  wrapper.unmount()
})
