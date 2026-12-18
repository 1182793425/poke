import { mount } from '@vue/test-utils'
import { expect, test } from 'vitest'
import MatchResults from './MatchResults.vue'
test('closing and reopening results keeps a dedicated clickable anchor', async () => {
  const wrapper = mount(MatchResults, {
    props: {
      room: { id: 'room', phase: 'showdown', players: [], showdown: [], board: [] },
      displayText: (value) => value,
    },
    global: { stubs: { teleport: true } },
  })
  expect(wrapper.find('[aria-label="对局结算排行"]').exists()).toBe(true)
  await wrapper.find('[aria-label="返回桌面"]').trigger('click')
  expect(wrapper.find('[aria-label="对局结算排行"]').exists()).toBe(false)
  const reopen = wrapper.find('.results-reopen-anchor > .reopen-results')
  expect(reopen.exists()).toBe(true)
  await reopen.trigger('mouseenter')
  await reopen.trigger('focus')
  await reopen.trigger('click')
  expect(wrapper.find('[aria-label="对局结算排行"]').exists()).toBe(true)
  expect(wrapper.find('.results-reopen-anchor').exists()).toBe(false)
  wrapper.unmount()
})
