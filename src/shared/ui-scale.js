import { ref } from 'vue'
export const uiScalePercent = ref(100)
export const scaleLimits = { min: 80, max: 120 }
export function setUiScale(value) {
  const numeric = Number(value)
  const percent = Number.isFinite(numeric)
    ? Math.round(Math.max(scaleLimits.min, Math.min(scaleLimits.max, numeric)))
    : 100
  uiScalePercent.value = percent
  document.documentElement.style.setProperty('--ui-scale', String(percent / 100))
  localStorage.setItem('ui-scale-percent', String(percent))
  window.dispatchEvent(new Event('ui-scale-change'))
}
export function initializeUiScale() {
  setUiScale(localStorage.getItem('ui-scale-percent') ?? 100)
}
// Pointer and DOMRect coordinates are physical CSS screen pixels; positioned
// descendants of the zoomed root require unzoomed layout coordinates.
export function toUiPoint(x, y) {
  const scale = uiScalePercent.value / 100
  return { x: x / scale, y: y / scale }
}
