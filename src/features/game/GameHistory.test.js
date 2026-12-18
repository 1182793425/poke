import { mount } from '@vue/test-utils'
import { expect, test } from 'vitest'
import GameHistory from './GameHistory.vue'
test('history separates illustrated skills and excludes other players private defenses', () => {
  const w = mount(GameHistory, {
    props: {
      selfId: 'me',
      players: [
        { id: 'me', name: '本人' },
        { id: 'enemy', name: '对手' },
      ],
      streets: { flop: '三枚公共符文' },
      displayText: (s) => s,
      events: [
        { id: 1, hand: 1, street: 'flop', effect: 'bet', text: '投入10' },
        {
          id: 2,
          hand: 1,
          street: 'flop',
          effect: 'counter',
          actor: 'enemy',
          target: 'enemy',
          text: '私密反窥',
        },
        { id: 3, hand: 1, street: 'flop', effect: 'ward', actor: 'me', target: 'me' },
        {
          id: 4,
          hand: 1,
          street: 'flop',
          effect: 'peek',
          actor: 'enemy',
          target: 'me',
          slot: 1,
          blocked: true,
        },
      ],
    },
  })
  expect(w.get('[aria-label="对局动态"]').text()).toContain('投入10')
  expect(w.findAll('.skill-history-entry')).toHaveLength(2)
  expect(w.find('[data-skill-kind="counter"]').exists()).toBe(false)
  expect(w.get('[aria-label="技能记录"]').text()).toContain('仅自己可见')
  expect(w.get('.skill-history-entry.blocked').text()).toContain('被抵挡')
  expect(w.get('.history-skill-route').text()).toContain('对手')
  w.unmount()
})
