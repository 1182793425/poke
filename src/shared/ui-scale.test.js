import { mount } from '@vue/test-utils'
import { beforeEach, afterEach, expect, test, vi } from 'vitest'
import GameAudio from '../features/game/GameAudio.vue'
import { setUiScale, initializeUiScale, uiScalePercent, toUiPoint } from './ui-scale.js'
beforeEach(() => {
  const storage = new Map()
  vi.stubGlobal('localStorage', {
    getItem: (key) => storage.get(key) ?? null,
    setItem: (key, value) => storage.set(key, String(value)),
  })
  setUiScale(100)
})
afterEach(() => {
  setUiScale(100)
  vi.unstubAllGlobals()
})
test('scale is bounded, persists and restores before rendering', () => {
  setUiScale(115)
  expect(document.documentElement.style.getPropertyValue('--ui-scale')).toBe('1.15')
  expect(localStorage.getItem('ui-scale-percent')).toBe('115')
  uiScalePercent.value = 100
  initializeUiScale()
  expect(uiScalePercent.value).toBe(115)
  setUiScale(500)
  expect(uiScalePercent.value).toBe(120)
  setUiScale(1)
  expect(uiScalePercent.value).toBe(80)
  setUiScale('invalid')
  expect(uiScalePercent.value).toBe(100)
})
test('drag and effect coordinates map to the zoomed layout space', () => {
  setUiScale(120)
  expect(toUiPoint(240, 120)).toEqual({ x: 200, y: 100 })
  setUiScale(80)
  expect(toUiPoint(240, 120)).toEqual({ x: 300, y: 150 })
})
test('settings slider updates the percentage and reset returns to 100%', async () => {
  const wrapper = mount(GameAudio, {
    props: { settingsOpen: true },
    global: { stubs: { teleport: true } },
  })
  await wrapper.get('[aria-label="界面缩放百分比"]').setValue('115')
  expect(uiScalePercent.value).toBe(115)
  expect(wrapper.get('.ui-scale-setting output').text()).toBe('115%')
  await wrapper.get('[data-reset-scale]').trigger('click')
  expect(uiScalePercent.value).toBe(100)
  wrapper.unmount()
})
