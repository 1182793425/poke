<script setup>
import { computed } from 'vue'
import catalog from '../../skills/index.js'
import SkillCardFace from '../../skills/SkillCardFace.vue'
import Card from '../../Card.vue'
const props = defineProps({
  events: Array,
  players: Array,
  selfId: String,
  streets: Object,
  displayText: Function,
})
const visible = computed(() =>
  [...(props.events || [])]
    .reverse()
    .filter(
      (e) =>
        !(catalog[e.effect]?.private || e.effect?.startsWith('predict_')) ||
        e.actor === props.selfId,
    ),
)
const ordinary = computed(() => visible.value.filter((e) => !catalog[e.effect]))
const skills = computed(() => visible.value.filter((e) => catalog[e.effect]))
const name = (id) =>
  id === 'board'
    ? '公共符文区'
    : id === props.selfId
      ? '你'
      : props.players?.find((p) => p.id === id)?.name || '玩家'
function action(e) {
  if (e.reverted) return '已被回溯恢复'
  if (e.effect === 'rollback')
    return e.slot == null ? '已准备 · 等待触发' : `触发 · 第 ${e.slot + 1} 张符文已恢复`
  if (e.blocked) return '被抵挡'
  if (e.effect === 'counter')
    return e.slot == null ? '已准备 · 等待触发' : '触发 · 获得对手符文情报'
  if (e.effect === 'ward')
    return e.target && e.target !== e.actor ? '触发 · 抵挡技能' : '已准备 · 等待触发'
  if (e.effect === 'aegis') return '自动触发 · 抵挡技能'
  if (e.effect === 'peek') return `查看第 ${(e.slot ?? 0) + 1} 张符文`
  if (e.effect === 'swap') return '左右符文换位'
  if (e.effect === 'disguise') return '伪装已就绪'
  if (e.effect === 'draw') return '补充技能牌'
  if (e.effect === 'flow_block') return '封锁回合外圣水回复'
  if (e.effect === 'siphon') return '汲取圣水'
  if (e.effect === 'skill_limit') return '下回合限用1张主动技能'
  if (e.effect === 'combo_tax') return '下回合第2张起加收2圣水'
  if (e.effect === 'steal') return '随机偷取技能'
  if (e.effect === 'rank') return '修改指定符文数字'
  if (e.effect === 'board_refresh') return '刷新全部公共符文'
  if (e.effect === 'disarm') return '移除一张技能牌'
  return e.effect === 'exchange' ? '交换符文' : e.effect === 'random' ? '刷新符文' : '更换元素'
}
</script>
<template>
  <h2>对局记录</h2>
  <div class="game-history-columns">
    <section aria-label="对局动态" class="history-column">
      <h3>对局动态</h3>
      <div class="history-scroll logs">
        <p v-if="!ordinary.length" class="history-empty">暂无对局动态</p>
        <article v-for="e in ordinary" :key="e.id" class="history-general-entry">
          <small>第 {{ e.hand }} 局 · {{ streets[e.street] || '准备' }}</small>
          <p>{{ displayText(e.text) }}</p>
        </article>
      </div>
    </section>
    <section aria-label="技能记录" class="history-column">
      <h3>技能记录</h3>
      <div class="history-scroll skill-history-list">
        <p v-if="!skills.length" class="history-empty">尚无可见的技能记录</p>
        <article
          v-for="e in skills"
          :key="e.id"
          class="skill-history-entry"
          :class="{ blocked: e.blocked }"
        >
          <div class="history-skill-art" aria-hidden="true"><SkillCardFace :kind="e.effect" /></div>
          <div class="history-skill-body">
            <small
              >第 {{ e.hand }} 局 · {{ streets[e.street] || '准备'
              }}<span v-if="catalog[e.effect].private"> · 仅自己可见</span></small
            >
            <div class="history-skill-route">
              <b>{{ name(e.actor) }}</b
              ><span aria-hidden="true">→</span
              ><b>{{ e.target === e.actor || !e.target ? '自身' : name(e.target) }}</b>
            </div>
            <p>
              <strong>{{ catalog[e.effect].name }}</strong
              ><small v-if="e.actor === selfId && e.cost"> · {{ e.cost }} 圣水</small> ·
              {{ action(e) }}
            </p>
            <div v-for="(c, i) in e.changes || []" :key="i" class="history-slot-change">
              <span>{{ name(c.player) }} · 第 {{ c.index + 1 }} 张</span>
              <template v-if="c.before && c.after"
                ><Card :card="c.before" small /><span aria-hidden="true">→</span
                ><Card :card="c.after" small
              /></template>
              <small v-else>牌面保密</small>
            </div>
          </div>
        </article>
      </div>
    </section>
  </div>
</template>
