import { mount, flushPromises, config } from '@vue/test-utils'
import { afterEach, beforeEach, expect, test, vi } from 'vitest'
import App from './App.vue'
const liveListeners = vi.hoisted(() => new Set())
vi.mock('./shared/live.js', () => ({
  subscribeLive: (token, scope, options, fn) => {
    if (scope === 'room') liveListeners.add(fn)
    return () => liveListeners.delete(fn)
  },
}))
config.global.stubs = { teleport: true, transition: true, 'transition-group': true }
beforeEach(() => {
  const values = new Map()
  vi.stubGlobal('localStorage', {
    getItem: (key) => values.get(key) ?? null,
    setItem: (key, value) => values.set(key, String(value)),
    removeItem: (key) => values.delete(key),
    clear: () => values.clear(),
  })
})
let wrapper
afterEach(() => {
  wrapper?.unmount()
  sessionStorage.clear()
  vi.useRealTimers()
  vi.unstubAllGlobals()
  vi.restoreAllMocks()
})
function fixture(n = 5) {
  const accountData = {
    id: 'u1',
    name: '玩家',
    username: 'tester',
    avatar: 0,
    balance: 100000,
    stats: {},
    history: [],
    level: '博弈新星',
  }
  localStorage.setItem('account-token', 'test-account')
  localStorage.setItem('account-profile', JSON.stringify(accountData))
  const actual = [
    { rank: 14, suit: 0 },
    { rank: 9, suit: 1 },
  ]
  const players = [0, 1, 2, 3, 4].map((n) => ({
    id: 'p' + (n + 1),
    name: n ? '人机' + n : '玩家',
    bot: !!n,
    chips: 200,
    points: 5,
    hole: [],
    seen: false,
    mode: '',
    skillCards: [],
    skillCount: 0,
    intel: [],
    bet: 0,
    total: 0,
    folded: false,
    allIn: false,
    message: '',
    choiceReady: false,
  }))
  const g = {
    id: 'abc123',
    host: 'p1',
    phase: 'lobby',
    hand: 0,
    street: '',
    dealer: -1,
    turn: '',
    players: [players[0]],
    board: [],
    pot: 0,
    currentBet: 10,
    events: [],
    history: [],
    turnSeq: 0,
    deadline: 0,
    serverNow: Date.now(),
    paused: false,
    contest: [],
    candidates: [],
  }
  const calls = []
  vi.stubGlobal(
    'fetch',
    vi.fn(async (url, opts) => {
      const body = opts.body ? JSON.parse(opts.body) : {}
      calls.push({ url, body })
      g.serverNow = Date.now()
      if (url === '/api/auth/register' || url === '/api/auth/login')
        return {
          ok: true,
          json: async () => ({ token: 'new-account-token', user: structuredClone(accountData) }),
        }
      if (url === '/api/me') return { ok: true, json: async () => structuredClone(accountData) }
      if (url.startsWith('/api/rooms?') || url === '/api/invitations')
        return { ok: true, json: async () => [] }
      if (url === '/api/friends')
        return { ok: true, json: async () => ({ friends: [], requests: [] }) }
      if (url === '/api/rooms')
        return {
          ok: true,
          json: async () => ({ room: structuredClone(g), playerId: 'p1', token: 'token' }),
        }
      if (url.endsWith('/fill')) g.players = players
      if (url.endsWith('/start')) {
        g.phase = 'dealer'
        g.hand = 1
        g.street = 'opening'
        g.turn = 'p1'
        g.candidates = (n === 2 ? players.slice(0, 2) : players).map((p) => p.id)
        g.deadline = Date.now() + 10000
        g.turnSeq++
      }
      if (url.endsWith('/action')) {
        const a = body.action,
          p = players[0]
        if (a.kind === 'choose') {
          g.phase = 'playing'
          g.dealer = 0
          g.turnSeq++
          g.deadline = Date.now() + 25000
        }
        if (a.kind === 'bet') {
          p.chips -= g.street === 'opening' || p.seen ? a.amount : a.amount / 2
          g.currentBet = a.amount
          if (g.street === 'opening') {
            g.street = 'flop'
            g.phase = 'playing'
            g.board = [
              { rank: 2, suit: 0 },
              { rank: 4, suit: 1 },
              { rank: 6, suit: 2 },
            ]
            p.skillCards = [
              { id: 101, kind: 'suit' },
              { id: 102, kind: 'peek' },
            ]
            g.turnSeq++
          } else {
            g.phase = 'showdown'
            g.turn = ''
            g.deadline = 0
            p.won = 50
          }
        }
        if (a.kind === 'speak') {
          p.message = a.text
          g.phase = 'playing'
          g.turnSeq++
          g.deadline = Date.now() + 25000
        }
        if (a.kind === 'look') {
          p.seen = true
          p.mode = 'seen'
          p.hole = structuredClone(actual)
        }
        if (a.kind === 'blind') p.mode = 'blind'
        if (a.kind === 'skill') {
          const c = p.skillCards.find((c) => c.id === a.cardId)
          if (c.kind === 'suit') {
            actual[a.index].suit = a.suit
            if (p.seen) p.hole = structuredClone(actual)
          }
          if (c.kind === 'peek')
            p.intel = [
              { target: a.target, card: { rank: 13, suit: 0 }, note: '窥探所得，可能是伪装' },
            ]
          p.skillCards = p.skillCards.filter((c) => c.id !== a.cardId)
          p.points -= 2
        }
        if (a.kind === 'predict')
          p.prediction = {
            target: a.target,
            kind: a.predictKind,
            status: 'pending',
            stake: a.stake,
          }
      }
      return { ok: true, json: async () => structuredClone(g) }
    }),
  )
  return { g, calls }
}
async function click(text) {
  if (text === '快速开始') text = '人机场'
  const buttons = wrapper.findAll('button')
  const b = buttons.find((x) => x.text() === text) || buttons.find((x) => x.text().includes(text))
  expect(b, `missing ${text}`).toBeTruthy()
  await b.trigger('click')
  await flushPromises()
}
async function openFlop() {
  await click('快速开始')
  await click('选黑')
  await click('投入')
  if (wrapper.find('.receive-dialog').exists()) {
    await click('全部收下')
  }
}
test('opening is sealed and has only three primary decisions', async () => {
  fixture()
  wrapper = mount(App)
  await click('快速开始')
  await click('选黑')
  expect(wrapper.findAll('.hole-cards .back')).toHaveLength(2)
  expect(wrapper.findAll('.inline-bet-controls button')).toHaveLength(2)
  expect(wrapper.find('input[aria-label="声明投入量"]').exists()).toBe(false)
  expect(wrapper.find('.reveal-own').exists()).toBe(false)
})
test('default continue automatically chooses blind and charges half', async () => {
  const { calls } = fixture()
  wrapper = mount(App)
  await openFlop()
  expect(wrapper.find('.inline-bet-controls').text()).toContain('投入 5')
  await click('投入')
  expect(calls.at(-2).body.action.kind).toBe('blind')
  expect(calls.at(-1).body.action).toEqual({ kind: 'bet', amount: 10 })
  expect(wrapper.find('.result-banner').exists()).toBe(false)
})
test('looking and precision are optional; actual price follows information state', async () => {
  const { calls } = fixture()
  wrapper = mount(App)
  await openFlop()
  await click('查看符文')
  expect(wrapper.findAll('.hole-cards .back')).toHaveLength(0)
  expect(wrapper.find('.inline-bet-controls').text()).toContain('投入 10')
  await wrapper.find('input[aria-label="投入量滑杆"]').setValue('16')
  await click('投入 16')
  expect(calls.at(-1).body.action).toEqual({ kind: 'bet', amount: 16 })
})
if (!document.elementsFromPoint) document.elementsFromPoint = () => []
function skillPointer(type, x = 200, y = 200) {
  const e = new Event(type, { cancelable: true })
  Object.defineProperties(e, { clientX: { value: x }, clientY: { value: y } })
  window.dispatchEvent(e)
}
async function dragSkill(kind, player, index) {
  const el = wrapper.get(`[data-skill-player="${player}"][data-skill-slot="${index}"]`).element
  vi.spyOn(document, 'elementsFromPoint').mockReturnValue([el])
  await wrapper.get('.skill-card.' + kind).trigger('pointerdown', { clientX: 10, clientY: 20 })
  await flushPromises()
  skillPointer('pointermove')
  skillPointer('pointerup')
  await flushPromises()
}
test('new skills arrive together and skill use auto-selects blind without leaking own cards', async () => {
  const { calls } = fixture()
  wrapper = mount(App)
  await click('快速开始')
  await click('选黑')
  await click('投入')
  expect(wrapper.find('.receive-dialog').exists()).toBe(false)
  expect(wrapper.find('.skill-arrival').exists()).toBe(false)
  expect(wrapper.findAll('.skill-card')).toHaveLength(2)
  await dragSkill('suit', 'p1', 1)
  expect(wrapper.find('[aria-label="选择花色"]').exists()).toBe(true)
  await wrapper.findAll('.suit-choice-options button')[0].trigger('click')
  await flushPromises()
  expect(calls.at(-2).body.action.kind).toBe('blind')
  expect(calls.at(-1).body.action).toMatchObject({ kind: 'skill', index: 1, suit: 0 })
  expect(wrapper.findAll('.hole-cards .back')).toHaveLength(2)
  expect(wrapper.findAll('.skill-card')).toHaveLength(1)
})
test('boost uses double declared amount and contributions remain within seats', async () => {
  const { calls } = fixture()
  wrapper = mount(App)
  await openFlop()
  await wrapper.find('[aria-label="投入量滑杆"]').setValue('20')
  await click('投入 10')
  expect(calls.at(-1).body.action).toEqual({ kind: 'bet', amount: 20 })
  expect(wrapper.findAll('.player-seat .contribution')).toHaveLength(4)
  expect(wrapper.find('.reward-core').text()).toContain('本局积分池')
})

test('black-white reveal publicly shows each choice and the winning seat', async () => {
  const { g } = fixture()
  wrapper = mount(App)
  await click('快速开始')
  g.events.push({
    id: 1,
    hand: 1,
    street: 'opening',
    effect: 'dealer_reveal',
    text: '黑白配结果',
    contest: {
      number: 1,
      choices: { p1: 'white', p2: 'black' },
      qualified: ['p1'],
      note: '两人异色，白方胜',
    },
  })
  await click('选黑')
  expect(wrapper.find('.public-event.dealer_reveal').exists()).toBe(false)
  expect(wrapper.find('.self-player .player-bubble').text()).toContain('白')
  expect(wrapper.find('.self-player .player-bubble').attributes('data-tone')).toBe('qualified')
  expect(wrapper.find('.player-seat .player-bubble').attributes('data-tone')).toBe('eliminated')
})
test('a changed own slot animates and remains discoverable after the event', async () => {
  const { g } = fixture()
  wrapper = mount(App)
  await openFlop()
  g.events.push({
    id: 1,
    hand: 1,
    street: 'flop',
    effect: 'exchange',
    actor: 'p2',
    target: 'p1',
    text: '人机1 交换了你的第2张符文',
    changes: [
      { player: 'p1', index: 1, kind: 'exchange' },
      { player: 'p2', index: 0, kind: 'exchange' },
    ],
  })
  await click('查看符文')
  expect(wrapper.findAll('.direct-skill-flight')).toHaveLength(0)
  expect(wrapper.find('.skill-paths').exists()).toBe(false)
  await click('私有符文变动')
  expect(wrapper.find('.personal-change').text()).toContain('你的第 2 张符文')
  expect(wrapper.find('.personal-change').text()).toContain('当时未查看符文')
})

test('last two candidates receive three gesture buttons, not black-white buttons', async () => {
  const { calls } = fixture(2)
  wrapper = mount(App)
  await click('快速开始')
  expect(wrapper.find('.dealer-center').text()).toContain('石头 · 剪刀 · 布')
  expect(wrapper.findAll('.duel-choice')).toHaveLength(3)
  expect(wrapper.find('.choose-black').exists()).toBe(false)
  await click('剪刀')
  expect(calls.at(-1).body.action).toEqual({ kind: 'choose', color: 'scissors' })
})

test('peek shows the obtained card immediately and keeps it in intel', async () => {
  fixture()
  wrapper = mount(App)
  await openFlop()
  await wrapper.find('.skill-card.peek').trigger('click')
  expect(wrapper.find('.card-popover').text()).toContain('伪装')
  await dragSkill('peek', 'p2', 0)
  expect(wrapper.find('.private-result-dialog').text()).toContain('13 · 金 ◇')
  expect(wrapper.find('.private-result-dialog').text()).toContain('可能是伪装')
  expect(wrapper.find('.private-result-dialog').attributes('role')).toBe('dialog')
  expect(wrapper.find('.private-result-dialog').attributes('aria-modal')).toBe('true')
  expect(wrapper.find('.nonblocking-intel').exists()).toBe(false)
  await click('已看清')
  expect(wrapper.find('.private-result-shade').exists()).toBe(false)
})
test('raise picker accepts an intermediate 1.5x amount', async () => {
  const { calls } = fixture()
  wrapper = mount(App)
  await openFlop()
  await wrapper.find('[aria-label="投入量滑杆"]').setValue('15')
  await click('投入 7.5')
  expect(calls.at(-1).body.action).toEqual({ kind: 'bet', amount: 15 })
})
test('room creation submits starting funds and action time', async () => {
  const { calls } = fixture()
  wrapper = mount(App)
  await click('自定义开房')
  await wrapper.find('input[aria-label="初始积分"]').setValue('1000')
  await wrapper.find('input[aria-label="回合倒计时"]').setValue('90')
  await wrapper.find('form.room-create-dialog').trigger('submit')
  await flushPromises()
  expect(calls.find((c) => c.url === '/api/rooms').body).toMatchObject({
    startingChips: 1000,
    actionSeconds: 90,
    minimumBet: 10,
  })
})

test('skill arrival is a nonblocking message and avatar opens match stats', async () => {
  const { g } = fixture()
  wrapper = mount(App)
  await click('快速开始')
  await click('选黑')
  await click('投入')
  expect(wrapper.find('.skill-receive-shade').exists()).toBe(false)
  expect(wrapper.find('.skill-arrival').exists()).toBe(false)
  expect(wrapper.findAll('.skill-card')).toHaveLength(2)
  await wrapper.find('.player-seat .seat-person').trigger('click')
  expect(wrapper.find('.stats-grid').text()).toContain('平均思考时间')
  expect(wrapper.find('.stat-note').text()).toContain('仅统计当前房间')
})
test('public game explanation declares virtual-only chips and skill-modified rules', async () => {
  fixture()
  wrapper = mount(App)
  await click('设置')
  await click('纯游戏')
  expect(wrapper.find('.dialog').text()).toContain('无充值、提现')
  expect(wrapper.find('.dialog').text()).toContain('符文属性可能重复')
})
test('showdown reveals seats before ranked rows and keeps winner combination', async () => {
  vi.useFakeTimers()
  const { g } = fixture()
  wrapper = mount(App)
  await openFlop()
  g.showdown = [
    {
      playerId: 'p2',
      name: '人机1',
      rank: 1,
      winner: true,
      cards: [
        { rank: 14, suit: 0 },
        { rank: 14, suit: 1 },
        { rank: 10, suit: 0 },
        { rank: 8, suit: 3 },
        { rank: 6, suit: 2 },
      ],
      handName: '一对',
      folded: false,
      won: 40,
      net: 20,
    },
    {
      playerId: 'p1',
      name: '玩家',
      rank: 2,
      winner: false,
      cards: [],
      handName: '退出本轮 · 私有符文隐藏',
      folded: true,
      won: 0,
      net: -10,
    },
  ]
  await click('投入')
  expect(wrapper.find('.result-banner').exists()).toBe(false)
  await vi.advanceTimersByTimeAsync(3500)
  expect(wrapper.findAll('.showdown-row')).toHaveLength(2)
  expect(wrapper.findAll('.showdown-row.folded .back')).toHaveLength(2)
  expect(wrapper.find('.standing-cards').exists()).toBe(true)
})

test('all candidates can choose without waiting for turn marker', async () => {
  vi.useFakeTimers()
  const { g } = fixture()
  wrapper = mount(App)
  await click('快速开始')
  g.turn = 'p2'
  g.candidates = ['p1', 'p2']
  g.players[0].choiceReady = false
  for (const fn of liveListeners) fn(structuredClone(g))
  await flushPromises()
  expect(wrapper.findAll('.duel-choice')).toHaveLength(3)
  expect(wrapper.find('.game-status-bar').text()).toContain('剩余积分')
  expect(wrapper.find('.self-player .contribution').attributes('aria-label')).toContain('总投入')
  vi.useRealTimers()
})

test('clicking a skill explains it without selecting a rune or casting', async () => {
  const { calls } = fixture()
  wrapper = mount(App)
  await openFlop()
  const before = calls.length
  wrapper
    .find('.skill-card.suit')
    .element.dispatchEvent(new MouseEvent('click', { bubbles: true, detail: 1 }))
  await flushPromises()
  expect(wrapper.find('.skill-details').text()).toContain('使用方式')
  expect(wrapper.find('.modal-card-targets').exists()).toBe(false)
  expect(wrapper.find('.manual-cast').exists()).toBe(false)
  expect(wrapper.findAll('.hole-cards .selected')).toHaveLength(0)
  expect(calls.length).toBe(before)
  await click('返回牌局')
  expect(wrapper.find('.skill-details').exists()).toBe(false)
})

test('empty skill inventory does not render an empty card strip', async () => {
  fixture()
  wrapper = mount(App)
  await click('快速开始')
  expect(wrapper.find('.skill-cards').exists()).toBe(false)
  expect(wrapper.find('.empty-hand').exists()).toBe(true)
})

test('slider is inline and no secondary raise dialog blocks cards', async () => {
  fixture()
  wrapper = mount(App)
  await openFlop()
  expect(wrapper.find('[aria-label="投入量滑杆"]').exists()).toBe(true)
  expect(wrapper.find('.raise-dialog').exists()).toBe(false)
  expect(wrapper.findAll('.hole-cards .selected')).toHaveLength(0)
})

test('prediction sends no resource wager and states a fixed free reward', async () => {
  const { calls } = fixture()
  wrapper = mount(App)
  await openFlop()
  await click('读心预测')
  expect(wrapper.find('.dialog').text()).toContain('免费预测')
  expect(wrapper.find('select[v-model="stake"]').exists()).toBe(false)
  await click('锁定预测')
  expect(calls.at(-1).body.action).toEqual({ kind: 'predict', target: 'p2', predictKind: 'bet' })
})

test('uses one default palette and removes saved themes', async () => {
  localStorage.setItem('game-theme', 'dark')
  fixture()
  wrapper = mount(App)
  await click('设置')
  expect(wrapper.find('[aria-label="界面主题"]').exists()).toBe(false)
  expect(localStorage.getItem('game-theme')).toBe(null)
  expect(document.documentElement.dataset.gameTheme).toBeUndefined()
})

test('registration is required before creating a room and initial grant comes from server', async () => {
  const { calls } = fixture()
  localStorage.removeItem('account-token')
  localStorage.removeItem('account-profile')
  wrapper = mount(App)
  await click('快速开始')
  expect(calls.some((c) => c.url === '/api/rooms')).toBe(false)
  expect(wrapper.find('[aria-label="账号登录"]').exists()).toBe(true)
  await click('没有账号')
  await wrapper.find('input[autocomplete="username"]').setValue('newplayer')
  await wrapper.find('input[type="password"]').setValue('test-password-123')
  await wrapper.find('.account-dialog form').trigger('submit')
  await flushPromises()
  expect(localStorage.getItem('account-token')).toBe('new-account-token')
  expect(JSON.parse(localStorage.getItem('account-profile')).balance).toBe(100000)
  expect(localStorage.getItem('account-profile')).not.toContain('test-password-123')
})
test('match setup sends the selected finish condition', async () => {
  const { calls } = fixture()
  wrapper = mount(App)
  await click('自定义开房')
  await wrapper.find('[aria-label="比赛胜法"]').setValue('target')
  await wrapper.find('[aria-label="目标积分"]').setValue('5000')
  await wrapper.find('form.room-create-dialog').trigger('submit')
  await flushPromises()
  expect(calls.find((c) => c.url === '/api/rooms').body.rules).toMatchObject({
    mode: 'target',
    target: 5000,
  })
})

test('leaving an active match requires confirmation before any forfeiture request', async () => {
  const { calls } = fixture()
  wrapper = mount(App)
  await openFlop()
  await click('退出')
  expect(wrapper.find('[aria-label="退出比赛"]').exists()).toBe(true)
  expect(calls.some((c) => c.url.endsWith('/leave'))).toBe(false)
  await click('继续比赛')
  expect(wrapper.find('[aria-label="退出比赛"]').exists()).toBe(false)
  expect(calls.some((c) => c.url.endsWith('/leave'))).toBe(false)
})

test('private peek result and actions are available during spatial animation', async () => {
  vi.useFakeTimers()
  const { g } = fixture()
  wrapper = mount(App)
  await openFlop()
  await wrapper.find('.skill-card.peek').trigger('click')
  g.events.push({
    id: 1,
    hand: 1,
    street: 'flop',
    actor: 'p1',
    target: 'p2',
    effect: 'peek',
    slot: 0,
  })
  await dragSkill('peek', 'p2', 0)
  expect(wrapper.find('.skill-flight-layer').exists()).toBe(true)
  expect(wrapper.find('.private-result-dialog').exists()).toBe(true)
  expect(wrapper.find('.inline-bet-controls button.gold').attributes('disabled')).toBeUndefined()
  await vi.advanceTimersByTimeAsync(1600)
  expect(wrapper.find('.private-result-dialog').text()).toContain('13 · 金 ◇')
})

test('own turn shows a footer countdown and the header identifies the next actor', async () => {
  const { g } = fixture()
  wrapper = mount(App)
  await openFlop()
  expect(wrapper.find('.footer-self-avatar .avatar-countdown').exists()).toBe(true)
  expect(wrapper.find('.current-turn-banner').text()).toContain('轮到你')
  g.turn = 'p2'
  g.turnSeq = (g.turnSeq || 0) + 1
  for (const fn of liveListeners) fn(structuredClone(g))
  await flushPromises()
  expect(wrapper.find('.footer-self-avatar .avatar-countdown').exists()).toBe(false)
  expect(wrapper.find('.current-turn-banner').text()).toContain(
    g.players.find((p) => p.id === 'p2').name,
  )
  expect(wrapper.find('.player-seat.active .avatar-countdown').exists()).toBe(true)
})
