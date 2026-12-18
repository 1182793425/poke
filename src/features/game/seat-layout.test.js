import { expect, test } from 'vitest'
import { opponentSlot } from './seat-layout.js'
test.each([
  [1, [1]],
  [2, [1, 2]],
  [3, [0, 1, 3]],
  [4, [0, 1, 2, 3]],
])('selects fixed five-seat positions for %i opponents', (count, expected) => {
  const actual = Array.from({ length: count }, (_, index) => opponentSlot(index, count))
  expect(actual).toEqual(expected)
  expect(new Set(actual).size).toBe(count)
  expect(actual.every((slot) => slot >= 0 && slot <= 3)).toBe(true)
})
