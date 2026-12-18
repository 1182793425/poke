import { mount } from '@vue/test-utils'
import { test, expect, vi, afterEach } from 'vitest'
import { nextTick } from 'vue'
import MessageNotice from './MessageNotice.vue'
const wrappers = []
afterEach(() => {
  wrappers.splice(0).forEach((w) => w.unmount())
  vi.useRealTimers()
})
test('teleports notifications outside layout and removes them automatically', async () => {
  vi.useFakeTimers()
  const w = mount(MessageNotice, { props: { text: '保存完成', type: 'success', duration: 2000 } })
  wrappers.push(w)
  await nextTick()
  expect(w.find('.app-message').exists()).toBe(false)
  expect(document.body.querySelector('.app-message').textContent).toContain('保存完成')
  await vi.advanceTimersByTimeAsync(2100)
  expect(document.body.querySelector('.app-message')).toBeNull()
  expect(vi.getTimerCount()).toBe(0)
})
test('caps stacking, supports dismissal and cleans timers on unmount', async () => {
  vi.useFakeTimers()
  for (let i = 0; i < 4; i++) wrappers.push(mount(MessageNotice, { props: { text: '消息' + i } }))
  await nextTick()
  expect(document.body.querySelectorAll('.app-message')).toHaveLength(3)
  document.body.querySelector('.app-message-close').click()
  await nextTick()
  expect(document.body.querySelectorAll('.app-message')).toHaveLength(2)
  wrappers.splice(0).forEach((w) => w.unmount())
  expect(vi.getTimerCount()).toBe(0)
})
