// One queued measurement pass for all visible bubbles, in stable mount order.
const measures = new Set()
let frame = null
const request = (callback) =>
  typeof requestAnimationFrame === 'function'
    ? requestAnimationFrame(callback)
    : setTimeout(callback, 0)
const cancel = (id) =>
  typeof cancelAnimationFrame === 'function' ? cancelAnimationFrame(id) : clearTimeout(id)
export function scheduleBubbles() {
  if (frame !== null || !measures.size) return
  frame = request(() => {
    frame = null
    const occupied = []
    for (const measure of measures) {
      const rect = measure(occupied)
      if (rect) occupied.push(rect)
    }
  })
}
export function registerBubble(measure) {
  measures.add(measure)
  scheduleBubbles()
  return () => {
    measures.delete(measure)
    if (!measures.size && frame !== null) {
      cancel(frame)
      frame = null
    } else scheduleBubbles()
  }
}
