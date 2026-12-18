export function formatBoardTime(milliseconds) {
  const total = Math.max(0, Math.floor((milliseconds || 0) / 1000))
  const seconds = String(total % 60).padStart(2, '0')
  const minutes = Math.floor(total / 60)
  return minutes < 60
    ? `${String(minutes).padStart(2, '0')}:${seconds}`
    : `${Math.floor(minutes / 60)}:${String(minutes % 60).padStart(2, '0')}:${seconds}`
}

export function boardClock(room, now) {
  if (!room) return { total: 0, turn: 0, players: [0, 0] }
  const running = !room.game.finished && !room.undoOffer && room.turnStartedAt > 0
  const extra = running ? Math.max(0, now - room.turnStartedAt) : 0
  const players = [...(room.thinkMillis || [0, 0])]
  if (running) players[room.game.turn - 1] += extra
  return {
    total: room.startedAt ? Math.max(0, (room.endedAt || now) - room.startedAt) : 0,
    turn: (room.turnMillis || 0) + extra,
    players,
  }
}
