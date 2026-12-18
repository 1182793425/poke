import { mount, flushPromises } from '@vue/test-utils'
import { test, expect, vi, afterEach } from 'vitest'
import BalanceEditor from './BalanceEditor.vue'
let w
afterEach(() => {
  w?.unmount()
  vi.unstubAllGlobals()
})
test('saves the entered balance for the signed in account and emits the returned profile', async () => {
  const profile = { id: 'me', balance: 76543 }
  const request = vi.fn(async () => ({ ok: true, json: async () => profile }))
  vi.stubGlobal('fetch', request)
  w = mount(BalanceEditor, {
    props: { user: { id: 'me', balance: 10 }, token: 'session' },
    global: { stubs: { teleport: true } },
  })
  await w.get('button').trigger('click')
  await w.get('[aria-label="新的可用积分"]').setValue('76543')
  await w.get('form').trigger('submit')
  await flushPromises()
  expect(request.mock.calls[0][0]).toBe('/api/me/balance')
  expect(JSON.parse(request.mock.calls[0][1].body)).toEqual({ balance: 76543 })
  expect(w.emitted('update')[0][0]).toEqual(profile)
  expect(w.find('form').exists()).toBe(false)
})
test('logged out players are directed to sign in', async () => {
  w = mount(BalanceEditor, { props: { token: '' } })
  await w.get('button').trigger('click')
  expect(w.emitted('login')).toHaveLength(1)
  expect(w.find('form').exists()).toBe(false)
})
