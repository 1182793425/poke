// Clockwise opponent slots in the five-seat table. The local player owns
// the bottom seat; missing opponents leave holes rather than moving coordinates.
const slots = [[], [1], [1, 2], [0, 1, 3], [0, 1, 2, 3]]
export function opponentSlot(index, count) {
  return slots[Math.max(0, Math.min(4, count))]?.[index] ?? index
}
