import { test, expect } from 'vitest'
import { boardClock, formatBoardTime } from './board-clock.js'
test('server clock extrapolates one active player and freezes pauses/results', () => {
  const r = {
    game: { turn: 2, finished: false },
    startedAt: 1000,
    turnStartedAt: 10000,
    turnMillis: 2000,
    thinkMillis: [5000, 3000],
  }
  expect(boardClock(r, 14000)).toEqual({ total: 13000, turn: 6000, players: [5000, 7000] })
  expect(r.thinkMillis).toEqual([5000, 3000])
  expect(boardClock({ ...r, undoOffer: 'a', turnStartedAt: 0 }, 20000)).toEqual({
    total: 19000,
    turn: 2000,
    players: [5000, 3000],
  })
  expect(boardClock({ ...r, game: { turn: 2, finished: true }, endedAt: 15000 }, 30000).total).toBe(
    14000,
  )
  expect(formatBoardTime(3661000)).toBe('1:01:01')
  expect(formatBoardTime(-10)).toBe('00:00')
})
