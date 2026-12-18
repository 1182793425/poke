import { mount } from '@vue/test-utils'
import Card from '../Card.vue'
import { beforeEach, afterEach, expect, test, vi } from 'vitest'
import {
  cardTheme,
  interfaceTheme,
  initializeThemes,
  setCardTheme,
  setInterfaceTheme,
} from './themes.js'
beforeEach(() => {
  const storage = new Map()
  vi.stubGlobal('localStorage', {
    getItem: (key) => storage.get(key) ?? null,
    setItem: (key, value) => storage.set(key, String(value)),
    clear: () => storage.clear(),
  })
})
afterEach(() => {
  localStorage.clear()
  initializeThemes()
  vi.unstubAllGlobals()
})
test('only the retained themes are restored and persisted', () => {
  setInterfaceTheme('mist')
  setCardTheme('classic')
  initializeThemes()
  expect(document.documentElement.dataset.uiTheme).toBe('mist')
  expect(document.documentElement.dataset.cardTheme).toBe('classic')
  expect(localStorage.getItem('interface-theme')).toBe('mist')
  expect(localStorage.getItem('card-theme')).toBe('classic')
})
test('removed saved themes migrate to the retained defaults', () => {
  localStorage.setItem('interface-theme', 'midnight')
  for (const removed of ['ink', 'astral']) {
    localStorage.setItem('card-theme', removed)
    initializeThemes()
    expect(interfaceTheme.value).toBe('mist')
    expect(cardTheme.value).toBe('classic')
    expect(localStorage.getItem('interface-theme')).toBe('mist')
    expect(localStorage.getItem('card-theme')).toBe('classic')
  }
})
test('invalid saved theme IDs fall back to defaults', () => {
  localStorage.setItem('interface-theme', 'missing')
  localStorage.setItem('card-theme', 'missing')
  initializeThemes()
  expect(interfaceTheme.value).toBe('mist')
  expect(cardTheme.value).toBe('classic')
  setCardTheme('unknown')
  expect(cardTheme.value).toBe('classic')
})

test('all four elements have distinct identity and hidden cards disclose no suit artwork', () => {
  const names = ['金', '火', '木', '水']
  for (let suit = 0; suit < 4; suit++) {
    const face = mount(Card, { props: { card: { rank: 9, suit } } })
    const back = mount(Card, { props: { card: { rank: 9, suit }, back: true } })
    expect(face.classes()).toContain(`element-${suit}`)
    expect(face.get('.rune-name').text()).toBe(names[suit])
    expect(face.find('.element-frame').exists()).toBe(true)
    expect(face.find('svg.suit-mark').exists()).toBe(true)
    expect(back.classes()).not.toContain(`element-${suit}`)
    expect(back.find('.element-frame').exists()).toBe(false)
    expect(back.find('svg.suit-mark').exists()).toBe(false)
    face.unmount()
    back.unmount()
  }
})
