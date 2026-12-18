import catalog from '../../skills/index.js'
export function skillCost(kind, player) {
  const base = catalog[kind]?.cost || 0
  return (
    base +
    (player?.limitsActive && player?.comboTax && player?.skillUses >= 1 && !catalog[kind]?.passive
      ? 2
      : 0)
  )
}
export function skillRestriction(player) {
  if (!player) return ''
  return [
    player.flowBlocked ? '断流：其他回合不回复' : '',
    player.skillLimited ? `禁咒：${player.limitsActive ? '本回合' : '下回合'}限1张` : '',
    player.comboTax ? `连招税：${player.limitsActive ? '本回合' : '下回合'}第2张起+2费` : '',
  ]
    .filter(Boolean)
    .join(' · ')
}
