import { mount, flushPromises } from '@vue/test-utils'
import { test, expect, vi, afterEach } from 'vitest'
import BoardGames from './BoardGames.vue'
const { listeners } = vi.hoisted(() => ({ listeners: [] }))
vi.mock('../../shared/live.js', () => ({
  subscribeLive: (token, scope, options, fn) => {
    listeners.push({ scope, fn })
    return vi.fn()
  },
}))
let w
const game = () => ({
  id: 'abc',
  name: '棋局',
  version: 2,
  players: [
    { id: 'me', name: '我' },
    { id: 'other', name: '对手' },
  ],
  game: {
    kind: 'gomoku',
    size: 15,
    rows: 15,
    cells: Array(225).fill(0),
    turn: 1,
    moves: 0,
    last: -1,
  },
})
afterEach(() => {
  w?.unmount()
  listeners.length = 0
  vi.unstubAllGlobals()
})
function setup(listed = true) {
  const r = game(),
    requests = []
  vi.stubGlobal(
    'fetch',
    vi.fn(async (path, options) => {
      const body = options?.body ? JSON.parse(options.body) : null
      if (body) requests.push(body)
      return {
        ok: true,
        json: async () =>
          path === '/api/boards' && !body ? (listed ? [r] : []) : path === '/api/spectate' ? [] : r,
      }
    }),
  )
  w = mount(BoardGames, { props: { token: 'token', user: { id: 'me' } } })
  return { r, requests }
}
test('spectator receives live stones but has no move or resign controls', async () => {
  const { r, requests } = setup()
  await flushPromises()
  await w
    .findAll('button')
    .find((b) => b.text() === '观战')
    .trigger('click')
  await flushPromises()
  expect(w.findAll('.board-grid button').every((b) => b.attributes('disabled') !== undefined)).toBe(
    true,
  )
  expect(w.findAll('button').some((b) => b.text() === '认输')).toBe(false)
  const updated = structuredClone(r)
  updated.version = 3
  updated.game.cells[0] = 1
  listeners.find((v) => v.scope === 'board').fn(updated)
  await flushPromises()
  expect(w.findAll('.board-piece.black')).toHaveLength(1)
  expect(requests.some((v) => v.action === 'move')).toBe(false)
})
test('player move includes authoritative version and selected intersection', async () => {
  const { requests } = setup(false)
  await flushPromises()
  await w
    .findAll('button')
    .find((b) => b.text() === '创建五子棋')
    .trigger('click')
  await flushPromises()
  await w.findAll('.board-grid button')[0].trigger('click')
  await flushPromises()
  expect(requests.at(-1)).toMatchObject({ action: 'move', from: -1, to: 0, version: 2 })
})

test('gomoku creation sends the selected board size', async () => {
  const { requests } = setup(false)
  await flushPromises()
  await w.get('#gomoku-size').setValue(22)
  await w
    .findAll('button')
    .find((b) => b.text() === '创建五子棋')
    .trigger('click')
  await flushPromises()
  expect(requests[0]).toMatchObject({ kind: 'gomoku', size: 22 })
})
test('undo request freezes the board and only opponent can approve it', async () => {
  const { r, requests } = setup()
  r.game.moves = 2
  r.game.cells[0] = 1
  r.game.cells[1] = 2
  await flushPromises()
  await w
    .findAll('button')
    .find((b) => b.text() === '返回棋局')
    .trigger('click')
  await flushPromises()
  const updated = structuredClone(r)
  updated.version = 4
  updated.undoOffer = 'other'
  updated.undoCount = 2
  listeners.find((v) => v.scope === 'board').fn(updated)
  await flushPromises()
  expect(w.findAll('.board-grid button').every((b) => b.attributes('disabled') !== undefined)).toBe(
    true,
  )
  await w
    .findAll('button')
    .find((b) => b.text() === '同意')
    .trigger('click')
  await flushPromises()
  expect(requests.at(-1)).toMatchObject({ action: 'undo_accept', version: 4 })
  // The HTTP response is older than the pushed version; it must not overwrite it.
  expect(w.text()).toContain('对手申请悔棋')
  updated.version = 5
  updated.undoOffer = 'me'
  listeners.find((v) => v.scope === 'board').fn(structuredClone(updated))
  await flushPromises()
  expect(w.findAll('button').some((b) => b.text() === '同意')).toBe(false)
  await w
    .findAll('button')
    .find((b) => b.text() === '取消申请')
    .trigger('click')
  await flushPromises()
  expect(requests.at(-1)).toMatchObject({ action: 'undo_cancel', version: 5 })
})
test('leaving an active game requires explicit confirmation', async () => {
  const { r, requests } = setup()
  r.game.moves = 1
  await flushPromises()
  await w
    .findAll('button')
    .find((b) => b.text() === '返回棋局')
    .trigger('click')
  await flushPromises()
  await w
    .findAll('button')
    .find((b) => b.text() === '返回列表')
    .trigger('click')
  expect(w.text()).toContain('离开将视为认输')
  expect(requests.some((r) => r.action === 'leave')).toBe(false)
  await w
    .findAll('button')
    .find((b) => b.text() === '取消')
    .trigger('click')
  expect(w.find('.board-grid').exists()).toBe(true)
})

test('restores account room entry after remount and blocks duplicate creation', async () => {
  const { requests } = setup()
  await flushPromises()
  expect(w.find('.board-resume').text()).toContain('你已在五子棋房间')
  for (const b of w.findAll('button').filter((b) => b.text().startsWith('创建'))) {
    expect(b.attributes('disabled')).toBeDefined()
    await b.trigger('click')
  }
  expect(requests).toHaveLength(0)
  await w
    .findAll('button')
    .find((b) => b.text() === '返回已有棋局')
    .trigger('click')
  await flushPromises()
  expect(requests).toEqual([{ action: 'join' }])
  expect(w.find('.board-grid').exists()).toBe(true)
})

test('rejects invalid custom board dimensions before creating a room', async () => {
  const { requests } = setup(false)
  await flushPromises()
  const input = w.get('#gomoku-size')
  for (const size of ['', '8', '26', '15.5']) {
    await input.setValue(size)
    const button = w.findAll('button').find((b) => b.text() === '创建五子棋')
    expect(button.attributes('disabled')).toBeDefined()
    await button.trigger('click')
  }
  expect(requests).toHaveLength(0)
  await input.setValue(25)
  expect(
    w
      .findAll('button')
      .find((b) => b.text() === '创建五子棋')
      .attributes('disabled'),
  ).toBeUndefined()
})

test('own turn alerts once per turn, not on duplicate SSE snapshots', async () => {
  const notify = vi.fn()
  window.addEventListener('board-turn', notify)
  try {
    const { r } = setup()
    await flushPromises()
    await w
      .findAll('button')
      .find((b) => b.text() === '返回棋局')
      .trigger('click')
    await flushPromises()
    expect(!!document.body.querySelector('.app-message-info')).toBe(true)
    expect(notify).toHaveBeenCalledTimes(1)
    const push = listeners.find((v) => v.scope === 'board').fn
    const update = structuredClone(r)
    update.version = 3
    update.game.turn = 2
    update.turnSerial = 2
    push(structuredClone(update))
    await flushPromises()
    expect(!!document.body.querySelector('.app-message-info')).toBe(false)
    update.version = 4
    update.game.turn = 1
    update.turnSerial = 3
    push(structuredClone(update))
    await flushPromises()
    push(structuredClone(update))
    await flushPromises()
    expect(notify).toHaveBeenCalledTimes(2)
    expect(w.find('.board-status.your-turn').exists()).toBe(true)
  } finally {
    window.removeEventListener('board-turn', notify)
  }
})
test('finished room exposes rematch and responds to its expiry', async () => {
  const { r, requests } = setup()
  r.game.finished = true
  r.game.winner = 1
  await flushPromises()
  await w
    .findAll('button')
    .find((b) => b.text() === '返回棋局')
    .trigger('click')
  await flushPromises()
  await w
    .findAll('button')
    .find((b) => b.text() === '再来一把')
    .trigger('click')
  await flushPromises()
  expect(requests.at(-1)).toMatchObject({ action: 'rematch', version: 2 })
  const push = listeners.find((v) => v.scope === 'board').fn
  const pending = structuredClone(r)
  pending.version = 3
  pending.rematch = { me: true }
  push(pending)
  await flushPromises()
  await w
    .findAll('button')
    .find((b) => b.text() === '取消等待')
    .trigger('click')
  await flushPromises()
  expect(requests.at(-1)).toMatchObject({ action: 'rematch_cancel', version: 3 })
  push({ type: 'expired', status: 404 })
  await flushPromises()
  expect(w.find('.board-grid').exists()).toBe(false)
  expect(document.body.textContent).toContain('棋局已关闭，已返回列表')
})

test('seated player can add a bot to an empty seat', async () => {
  const { r, requests } = setup()
  r.players.splice(1)
  await flushPromises()
  await w
    .findAll('button')
    .find((b) => b.text() === '返回棋局')
    .trigger('click')
  await flushPromises()
  await w
    .findAll('button')
    .find((b) => b.text() === '加入人机')
    .trigger('click')
  await flushPromises()
  expect(requests.at(-1)).toMatchObject({ action: 'bot', version: 2 })
})
