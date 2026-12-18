import { mount, config, flushPromises } from '@vue/test-utils'
import { afterEach, expect, test, vi } from 'vitest'
import SkillCaster from './SkillCaster.vue'
import SkillFlight from './SkillFlight.vue'
config.global.stubs = { teleport: true, transition: true, 'transition-group': true }
let w, area
const players = [
  { id: 'p1', name: '我' },
  { id: 'p2', name: '对手' },
]
function caster(kind = 'suit', extra = {}) {
  w = mount(SkillCaster, {
    props: {
      card: { id: 1, kind },
      info: {
        name: '测试技能',
        text: '测试',
        icon: '◇',
        cost: 1,
        targetMode: kind === 'suit' ? 'own-card' : 'enemy-card',
      },
      players,
      selfId: 'p1',
      hole: [],
      allowed: true,
      index: null,
      suit: 2,
      target: 'p2',
      peekIndex: 0,
      ...extra,
    },
  })
  return w
}
function target(player, index) {
  area?.remove()
  area = document.createElement('div')
  area.dataset.skillPlayer = player
  if (index !== undefined) area.dataset.skillSlot = index
  document.body.append(area)
  vi.spyOn(document, 'elementsFromPoint').mockReturnValue([area])
}
function release(x = 200, y = 300) {
  const e = new Event('pointerup')
  Object.defineProperties(e, { clientX: { value: x }, clientY: { value: y } })
  window.dispatchEvent(e)
}
afterEach(() => {
  w?.unmount()
  area?.remove()
  vi.restoreAllMocks()
})
// jsdom does not implement hit testing; simulate only that browser boundary.
if (!document.elementsFromPoint) document.elementsFromPoint = () => []
function pointer(type, x = 200, y = 300) {
  const e = new Event(type, { cancelable: true })
  Object.defineProperties(e, { clientX: { value: x }, clientY: { value: y } })
  window.dispatchEvent(e)
}
async function drag() {
  await w.setProps({ gesture: { x: 10, y: 20 } })
  pointer('pointermove')
  await flushPromises()
}
test('suit opens a four-choice dialog after dragging onto a specific own slot', async () => {
  caster()
  target('p1', 1)
  await drag()
  release()
  await flushPromises()
  expect(w.emitted('use')).toBeUndefined()
  expect(w.find('[aria-label="选择花色"]').exists()).toBe(true)
  expect(w.find('[aria-label="选择花色"]').text()).toContain('第 2 张符文')
  await w.findAll('.suit-choice-options button')[2].trigger('click')
  expect(w.emitted('use')[0][0]).toEqual({ target: 'p1', index: 1, suit: 2 })
})
test('invalid opposing target cancels suit skill without consuming it', async () => {
  caster()
  target('p2', 0)
  await drag()
  release()
  expect(w.emitted('use')).toBeUndefined()
})
test('exchange combines with an own card before dragging to an exact opposing slot', async () => {
  caster('exchange')
  target('p1', 0)
  await drag()
  release()
  await flushPromises()
  expect(w.emitted('use')).toBeUndefined()
  pointer('pointerdown', 10, 20)
  target('p2', 1)
  pointer('pointermove')
  release()
  await flushPromises()
  expect(w.emitted('use')[0][0]).toMatchObject({ target: 'p2', index: 0, targetIndex: 1 })
})
test('clicking a skill only explains it and offers no click-to-cast action', async () => {
  caster('peek')
  expect(w.find('.skill-details').exists()).toBe(true)
  expect(w.find('.manual-cast').exists()).toBe(false)
  expect(w.find('.modal-card-targets').exists()).toBe(false)
  expect(w.emitted('use')).toBeUndefined()
})

test('flight starts at actor panel and lands at the exact affected slot', async () => {
  area = document.createElement('div')
  area.innerHTML =
    '<article class="player-seat" data-skill-player="p2"><button class="portrait-ring"></button></article><div data-skill-player="p1" data-skill-slot="1"></div>'
  document.body.append(area)
  area.children[0].getBoundingClientRect = () => ({ left: 900, top: 40, width: 100, height: 200 })
  area.children[0].children[0].getBoundingClientRect = () => ({
    left: 920,
    top: 50,
    width: 44,
    height: 44,
  })
  area.children[1].getBoundingClientRect = () => ({ left: 300, top: 600, width: 76, height: 108 })
  w = mount(SkillFlight, {
    props: {
      event: { id: 1, actor: 'p2', target: 'p1', slot: 1, effect: 'peek' },
      players,
      selfId: 'p1',
    },
  })
  await flushPromises()
  expect(w.find('.app-message').text()).toContain('对手 查看了你的第 2 张符文')
  expect(area.children[1].classList.contains('skill-incoming-hit')).toBe(true)
  expect(w.find('.skill-source-ring').exists()).toBe(false)
  expect(w.find('.skill-target-ring').exists()).toBe(false)
  expect(w.find('.direct-skill-flight').attributes('style')).toContain('left: 942px')
  expect(w.find('.direct-skill-flight').attributes('style')).toContain('--flight-x: -604px')
  expect(w.find('.direct-skill-flight').attributes('style')).toContain('--flight-y: 582px')
})

test('suit selection can be cancelled without consuming a card', async () => {
  caster()
  target('p1', 0)
  await drag()
  release()
  await flushPromises()
  expect(w.findAll('.suit-choice-options button')).toHaveLength(4)
  await w.get('[aria-label="取消更换花色"]').trigger('click')
  expect(w.emitted('close')).toHaveLength(1)
  expect(w.emitted('use')).toBeUndefined()
})
test('suit selection rejects a lost turn and prevents duplicate submissions', async () => {
  caster()
  target('p1', 1)
  await drag()
  release()
  await flushPromises()
  await w.setProps({ allowed: false })
  expect(w.findAll('.suit-choice-options button')[1].attributes('disabled')).toBeDefined()
  await w.setProps({ allowed: true })
  await w.findAll('.suit-choice-options button')[1].trigger('click')
  await w.findAll('.suit-choice-options button')[1].trigger('click')
  expect(w.emitted('use')).toHaveLength(1)
  expect(w.emitted('use')[0][0]).toMatchObject({ index: 1, suit: 1, target: 'p1' })
})

test('rank card targets an own slot then submits a validated custom number', async () => {
  caster('rank', { info: { name: '改数', targetMode: 'own-card' } })
  target('p1', 1)
  await drag()
  release()
  await flushPromises()
  expect(w.get('[aria-label="选择数字"]').exists()).toBe(true)
  await w.get('[aria-label="手牌新数字"]').setValue('15')
  await w.findAll('.rank-choice-controls button')[0].trigger('click')
  expect(w.emitted('use')).toBeUndefined()
  await w.get('[aria-label="手牌新数字"]').setValue('14')
  await w.findAll('.rank-choice-controls button')[0].trigger('click')
  expect(w.emitted('use')[0][0]).toEqual({ index: 1, rank: 14, target: 'p1' })
})
test('board refresh only accepts the public board as its drag target', async () => {
  caster('board_refresh', { info: { name: '重铸', targetMode: 'scene' } })
  target('p2', 0)
  await drag()
  release()
  await flushPromises()
  expect(w.emitted('use')).toBeUndefined()
  target('board', 2)
  await drag()
  release()
  await flushPromises()
  expect(w.emitted('use')[0][0].target).toBe('board')
})
