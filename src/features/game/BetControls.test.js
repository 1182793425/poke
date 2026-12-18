import { mount } from '@vue/test-utils'
import { expect, test } from 'vitest'
import BetControls from './BetControls.vue'

test('slider fill tracks the selected amount and resets with the minimum', async () => {
  const wrapper = mount(BetControls, { props: { minimum: 10, chips: 100 } })
  const slider = wrapper.get('input[type="range"]')
  expect(slider.element.style.getPropertyValue('--range-progress')).toBe('0%')
  await slider.setValue('15')
  expect(slider.element.style.getPropertyValue('--range-progress')).toBe('50%')
  await slider.setValue('20')
  expect(slider.element.style.getPropertyValue('--range-progress')).toBe('100%')
  await wrapper.setProps({ minimum: 20 })
  expect(slider.element.style.getPropertyValue('--range-progress')).toBe('0%')
  wrapper.unmount()
})
