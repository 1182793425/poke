import { mount, flushPromises, config } from '@vue/test-utils'
import { test, expect, vi, afterEach, beforeEach } from 'vitest'
import AccountHub from '../../AccountHub.vue'
import { useAccountSession } from '../game/useAccountSession.js'
import { roomClient } from '../../shared/http.js'
config.global.stubs = { teleport: true }
let wrapper
beforeEach(() => {
  const store = new Map()
  vi.stubGlobal('localStorage', {
    getItem: (k) => store.get(k) || null,
    setItem: (k, v) => store.set(k, v),
    removeItem: (k) => store.delete(k),
  })
})
afterEach(() => {
  wrapper?.unmount()
  vi.unstubAllGlobals()
})
const me = {
  id: 'self',
  name: '我自己',
  history: [{ id: 'mine', room: 'OWN', time: 0, net: 1 }],
  stats: {},
}
const friend = {
  id: 'friend',
  name: '好友小林',
  history: [{ id: 'theirs', room: 'FRIEND', time: 0, net: 8, opponents: [] }],
  stats: {},
}
const response = (data) => ({ ok: true, json: async () => data })
test('visiting a friend keeps their identity and history across tabs; own editing is separate', async () => {
  vi.stubGlobal(
    'fetch',
    vi.fn(async (url) =>
      response(
        url === '/api/me'
          ? me
          : url === '/api/friends'
            ? { friends: [friend], requests: [] }
            : friend,
      ),
    ),
  )
  wrapper = mount(AccountHub, { props: { token: 'own-token', user: me } })
  wrapper.vm.openPlayer(friend.id)
  await flushPromises()
  expect(wrapper.find('.profile-hero').text()).toContain('好友小林')
  const tabs = wrapper.findAll('.account-tabs button')
  expect(tabs.map((b) => b.text())).toEqual(['玩家主页', '历史战绩'])
  await tabs[1].trigger('click')
  expect(wrapper.find('.history-row').text()).toContain('FRIEND')
  expect(wrapper.text()).not.toContain('房间 OWN')
  await tabs[0].trigger('click')
  expect(wrapper.find('.profile-hero').text()).toContain('好友小林')
  await wrapper.find('[aria-label="关闭玩家中心"]').trigger('click')
  wrapper.vm.open()
  await flushPromises()
  expect(wrapper.findAll('.account-tabs button')).toHaveLength(4)
})
test('late visitor response cannot replace a newer visitor or reopen a closed profile', async () => {
  let finishA, finishB
  vi.stubGlobal(
    'fetch',
    vi.fn(
      (url) =>
        new Promise((resolve) => {
          if (url.endsWith('/A'))
            finishA = () => resolve(response({ ...friend, id: 'A', name: '过期玩家' }))
          else finishB = () => resolve(response({ ...friend, id: 'B', name: '最新玩家' }))
        }),
    ),
  )
  wrapper = mount(AccountHub, { props: { token: 'own-token', user: me } })
  wrapper.vm.openPlayer('A')
  wrapper.vm.openPlayer('B')
  finishB()
  await flushPromises()
  finishA()
  await flushPromises()
  expect(wrapper.find('.profile-hero').text()).toContain('最新玩家')
  expect(wrapper.find('.profile-hero').text()).not.toContain('过期玩家')
  wrapper.vm.openPlayer('A')
  await wrapper.find('[aria-label="关闭玩家中心"]').trigger('click')
  finishA()
  await flushPromises()
  expect(wrapper.find('.account-dialog').exists()).toBe(false)
})
test('an old account refresh cannot restore an account after logout', async () => {
  localStorage.setItem('account-token', 'old')
  let finish
  vi.stubGlobal('fetch', () => new Promise((resolve) => (finish = () => resolve(response(me)))))
  const session = useAccountSession(() => {})
  const pending = session.refreshAccount()
  session.accountLogout()
  finish()
  await pending
  expect(session.account.value).toBe(null)
  expect(session.authToken.value).toBe('')
})
test('room requests reject responses after account or seat ownership changes', async () => {
  let token = 'one',
    seat = { id: 'old' },
    finish
  vi.stubGlobal(
    'fetch',
    () => new Promise((resolve) => (finish = () => resolve(response({ id: 'old' })))),
  )
  const client = roomClient(
    () => token,
    () => seat,
  )
  const pending = client('/old')
  seat = { id: 'new' }
  finish()
  await expect(pending).rejects.toMatchObject({ name: 'StaleResponse' })
  const next = client('/new')
  token = 'two'
  finish()
  await expect(next).rejects.toMatchObject({ name: 'StaleResponse' })
})
test('independent profile replies cannot overwrite newer wallet snapshots or another account', () => {
  const session = useAccountSession(() => {})
  session.accountAuth({ token: 'one', user: { ...me, snapshotAt: 200, balance: 900 } })
  session.accountUpdate({ ...me, snapshotAt: 100, balance: 1000 })
  expect(session.account.value.balance).toBe(900)
  session.accountUpdate({ ...friend, snapshotAt: 300, balance: 888 })
  expect(session.account.value.id).toBe('self')
  session.accountAuth({ token: 'two', user: { ...friend, snapshotAt: 301, balance: 888 } })
  expect(session.account.value.id).toBe('friend')
})
test('switching accounts in another tab clears the old room and old profile immediately', async () => {
  const clearRoom = vi.fn(),
    session = useAccountSession(clearRoom)
  session.accountAuth({ token: 'old', user: me })
  vi.stubGlobal('fetch', async () => response(friend))
  localStorage.setItem('account-token', 'next')
  session.syncAccountStorage({ key: 'account-token' })
  expect(session.account.value).toBe(null)
  expect(clearRoom).toHaveBeenCalledOnce()
  await flushPromises()
  expect(session.account.value.id).toBe('friend')
})

test('tabs do not add navigation and close dismisses the account card', async () => {
  vi.stubGlobal(
    'fetch',
    vi.fn(async (url) => response(url === '/api/me' ? me : { friends: [], requests: [] })),
  )
  wrapper = mount(AccountHub, { props: { token: 'own-token', user: me } })
  wrapper.vm.open('edit')
  await flushPromises()
  await wrapper
    .findAll('.account-tabs button')
    .find((b) => b.text() === '好友')
    .trigger('click')
  await flushPromises()
  expect(wrapper.find('.friends-workspace').exists()).toBe(true)
  expect(wrapper.find('.visitor-back').exists()).toBe(false)
  await wrapper.find('[aria-label="关闭玩家中心"]').trigger('click')
  expect(wrapper.find('.account-dialog').exists()).toBe(false)
  wrapper.vm.open()
  await flushPromises()
  expect(wrapper.find('.profile-hero').exists()).toBe(true)
  expect(wrapper.find('.visitor-back').exists()).toBe(false)
})

test('friend name opens a separate profile and preserves the conversation and draft', async () => {
  vi.stubGlobal(
    'fetch',
    vi.fn(async (url) =>
      response(
        url === '/api/me'
          ? me
          : url === '/api/friends'
            ? { friends: [friend], requests: [] }
            : url.startsWith('/api/chats')
              ? { messages: [{ id: 'msg', from: friend.id, text: '你好', time: 0 }] }
              : friend,
      ),
    ),
  )
  wrapper = mount(AccountHub, { props: { token: 'own-token', user: me } })
  wrapper.vm.open('friends')
  await flushPromises()
  await wrapper.find('.friends-sidebar .friend-person').trigger('click')
  await flushPromises()
  const chatElement = wrapper.find('.friend-chat').element
  await wrapper.find('[aria-label="好友消息"]').setValue('还没发送的草稿')
  await wrapper.find('.message-name').trigger('click')
  await flushPromises()
  expect(wrapper.find('.friend-profile-overlay .profile-hero').text()).toContain(friend.name)
  expect(wrapper.find('.friend-profile-overlay').text()).toContain('删除好友')
  expect(wrapper.find('.friend-profile-overlay').text()).not.toContain('添加好友')
  expect(wrapper.find('.friends-workspace').exists()).toBe(true)
  await wrapper.find('.friend-profile-overlay [aria-label="关闭玩家中心"]').trigger('click')
  await flushPromises()
  expect(wrapper.find('.friend-profile-overlay').exists()).toBe(false)
  expect(wrapper.find('.friend-chat').element === chatElement).toBe(true)
  expect(wrapper.find('[aria-label="好友消息"]').element.value).toBe('还没发送的草稿')
  expect(wrapper.find('.chat-messages').text()).toContain('你好')
})
