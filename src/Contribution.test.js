import { mount } from '@vue/test-utils'
import { expect, test } from 'vitest'
import Contribution from './Contribution.vue'
test('round contribution clears independently of total and blind shows double plus', async () => {
  const w = mount(Contribution, { props: { total: 45, current: 15, blind: true } })
  expect(w.find('.total-contribution').text()).toBe('45')
  expect(w.find('strong').text()).toBe('++15')
  await w.setProps({ current: 0 })
  expect(w.find('.total-contribution').text()).toBe('45')
  await w.setProps({ total: 0, blind: false })
  expect(w.find('strong').text()).toBe('+0')
  w.unmount()
})
