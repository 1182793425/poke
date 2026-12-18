import { ref, onUnmounted } from 'vue'
// Presentation is interruptible and never changes authoritative balances or rules.
export function useShowdown() {
  const stage = ref('idle'),
    progress = ref(0)
  let frame = 0,
    generation = 0,
    hand = ''
  function cancel() {
    generation++
    cancelAnimationFrame(frame)
    stage.value = 'idle'
    progress.value = 0
    hand = ''
  }
  function receive(room, silent = false) {
    const settled = ['showdown', 'finished'].includes(room.phase),
      key = room.id + ':' + room.hand
    if (!settled) {
      if (stage.value !== 'idle') cancel()
      return
    }
    if (hand === key) return
    cancel()
    hand = key
    if (silent) {
      stage.value = 'ranking'
      progress.value = 1
      return
    }
    stage.value = 'reveal'
    const current = generation,
      start = performance.now()
    function tick(now) {
      if (current !== generation) return
      const elapsed = now - start
      if (elapsed < 1800) stage.value = 'reveal'
      else if (elapsed < 3400) {
        stage.value = 'collect'
        progress.value = Math.min(1, (elapsed - 1800) / 1600)
      } else {
        stage.value = 'ranking'
        progress.value = 1
        return
      }
      frame = requestAnimationFrame(tick)
    }
    frame = requestAnimationFrame(tick)
  }
  const contribution = (p) =>
    stage.value === 'collect' || stage.value === 'ranking'
      ? Math.round(((p.total || 0) * (1 - progress.value) + (p.won || 0) * progress.value) * 2) / 2
      : p.total || 0
  onUnmounted(cancel)
  const pool = (room) => Math.round((room.pot || 0) * (1 - progress.value) * 2) / 2
  return { stage, progress, receive, cancel, contribution, pool }
}
