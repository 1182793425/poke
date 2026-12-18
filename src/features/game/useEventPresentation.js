import { ref, onUnmounted } from 'vue'
import catalog from '../../skills/index.js'
import { isIncomingRuneSkill, incomingRuneDuration } from './incoming-skill.js'
// Independent bounded queues: visual effects never hold action requests or game state.
export function useEventPresentation(onEffect, getSelfId = () => null) {
  const effect = ref(null)
  const effects = []
  let effectTimer
  function nextEffect() {
    if (effect.value || !effects.length) return
    const event = effects.shift()
    const nominal = catalog[event.effect]?.animation?.duration || 1800
    const duration =
      event.effect === 'dealer_reveal'
        ? 6000
        : isIncomingRuneSkill(event, getSelfId())
          ? incomingRuneDuration
          : Math.max(400, Math.round(nominal / (1 + effects.length * 0.3)))
    effect.value = { ...event, presentationDuration: duration }
    onEffect?.(event)
    effectTimer = setTimeout(() => {
      effect.value = null
      nextEffect()
    }, duration)
  }
  function enqueue(events) {
    effects.push(...events.filter((e) => catalog[e.effect] || e.effect === 'dealer_reveal'))
    if (effects.length > 32) effects.splice(0, effects.length - 32)
    nextEffect()
  }
  function reset() {
    clearTimeout(effectTimer)
    effects.length = 0
    effect.value = null
  }
  onUnmounted(reset)
  return { effect, enqueue, reset }
}
