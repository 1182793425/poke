// Work in physical screen coordinates, then convert once for the zoomed root.
export function placeBubble(anchor, bubble, viewport, own = false, scale = 1, occupied = []) {
  const gap = 10 * scale,
    edge = 8 * scale
  const right = anchor.left + anchor.width / 2 < viewport.width / 2
  const direction = own ? 'above' : right ? 'right' : 'left'
  let x = own
    ? anchor.left + anchor.width / 2 - bubble.width / 2
    : right
      ? anchor.left + anchor.width + gap
      : anchor.left - bubble.width - gap
  let y = own
    ? anchor.top - bubble.height - gap
    : anchor.top + anchor.height / 2 - bubble.height / 2
  const clamp = (n, min, max) => Math.max(min, Math.min(Math.max(min, max), n))
  x = clamp(x, edge, viewport.width - bubble.width - edge)
  y = clamp(y, viewport.top ?? edge, viewport.height - bubble.height - edge)
  const minY = viewport.top ?? edge
  const maxY = Math.min(
    viewport.height - bubble.height - edge,
    own ? anchor.top - bubble.height - gap : Infinity,
  )
  const overlaps = (candidate) =>
    occupied.some(
      (r) =>
        x < r.x + r.width + gap &&
        x + bubble.width + gap > r.x &&
        candidate < r.y + r.height + gap &&
        candidate + bubble.height + gap > r.y,
    )
  if (overlaps(y)) {
    const step = bubble.height + gap
    for (let offset = 1; offset <= 6; offset++) {
      const candidate = [y - offset * step, y + offset * step].find(
        (v) => v >= minY && v <= maxY && !overlaps(v),
      )
      if (candidate !== undefined) {
        y = candidate
        break
      }
    }
  }
  return {
    x: x / scale,
    y: y / scale,
    direction,
    tail: clamp(
      (own ? anchor.left + anchor.width / 2 - x : anchor.top + anchor.height / 2 - y) / scale,
      10,
      (own ? bubble.width : bubble.height) / scale - 10,
    ),
  }
}
