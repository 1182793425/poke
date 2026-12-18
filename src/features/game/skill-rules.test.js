import { test, expect } from 'vitest'
import { skillCost, skillRestriction } from './skill-rules.js'
test('taxed cost reflects active turn and counts only after first active skill', () => {
  expect(skillCost('rank', { comboTax: true, limitsActive: false, skillUses: 2 })).toBe(3)
  expect(skillCost('rank', { comboTax: true, limitsActive: true, skillUses: 0 })).toBe(3)
  expect(skillCost('rank', { comboTax: true, limitsActive: true, skillUses: 1 })).toBe(5)
  expect(skillCost('aegis', { comboTax: true, limitsActive: true, skillUses: 2 })).toBe(0)
})
test('restriction text distinguishes pending and current-turn limits', () => {
  expect(skillRestriction({ skillLimited: true })).toContain('下回合限1张')
  expect(skillRestriction({ skillLimited: true, limitsActive: true })).toContain('本回合限1张')
  expect(skillRestriction({ flowBlocked: true, comboTax: true })).toContain('第2张起+2费')
})
