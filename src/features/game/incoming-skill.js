// Only externally caused, visible interactions with this player's private runes.
export function isIncomingRuneSkill(event, selfId) {
  return Boolean(
    selfId &&
      event?.actor &&
      event.actor !== selfId &&
      ['peek', 'counter', 'exchange'].includes(event.effect) &&
      (event.target === selfId || event.changes?.some((c) => c.player === selfId)),
  )
}
export const incomingRuneDuration = 4500
