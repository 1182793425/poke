<script setup>
import MessageNotice from './shared/MessageNotice.vue'
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { isIncomingRuneSkill } from './features/game/incoming-skill.js'
import SkillCardFace from './skills/SkillCardFace.vue'
import { animateRuneInteraction } from './features/game/rune-motion.js'
import { toUiPoint } from './shared/ui-scale.js'
const props = defineProps({ event: Object, players: Array, selfId: String, origin: Object })
const incoming = computed(() => isIncomingRuneSkill(props.event, props.selfId))
const incomingText = computed(() => {
  const e = props.event
  const actor = props.players.find((p) => p.id === e.actor)?.name || '对手'
  const slot = e.slot ?? e.changes?.find((c) => c.player === props.selfId)?.index
  const card = slot == null ? '你的符文' : `你的第 ${slot + 1} 张符文`
  if (e.reverted) return `${actor} 的置换已被回溯恢复`
  if (e.blocked)
    return `${actor} 的${e.effect === 'exchange' ? '置换' : '窥探'}已被抵挡，符文未受影响`
  return e.effect === 'exchange' ? `${actor} 换走了${card}` : `${actor} 查看了${card}`
})
const flights = ref([])
let marked = []
let stopRuneMotion = () => {}
function find(id, index = null) {
  const all = [...document.querySelectorAll('[data-skill-player]')].filter(
    (e) => e.dataset.skillPlayer === id && e.getBoundingClientRect().width > 0,
  )
  if (index !== null && index !== undefined) {
    const slot = all.find(
      (e) => Number(e.dataset.skillSlot) === index && e.hasAttribute('data-skill-slot'),
    )
    if (slot) return slot
  }
  const owner =
    all.find((e) => e.classList.contains('player-seat')) ||
    all.find((e) => e.classList.contains('footer-self-avatar')) ||
    all[0]
  return owner?.querySelector('.portrait-ring') || owner
}
function center(el) {
  if (!el) return toUiPoint(innerWidth / 2, innerHeight / 2)
  const r = el.getBoundingClientRect()
  return toUiPoint(r.left + r.width / 2, r.top + r.height / 2)
}
function highlight(el) {
  if (!el) return
  el.dataset.skillFlash = String(props.event.id)
  el.classList.add('skill-effect-hit')
  if (
    incoming.value &&
    (el.dataset.skillPlayer || el.closest('[data-skill-player]')?.dataset.skillPlayer) ===
      props.selfId
  )
    el.classList.add('skill-incoming-hit')
  marked.push(el)
}
function measure() {
  const e = props.event,
    changes = e.changes || [],
    actor = find(e.actor),
    source =
      e.actor === props.selfId && props.origin
        ? toUiPoint(props.origin.x, props.origin.y)
        : center(actor)
  if (
    !e.blocked &&
    ['exchange', 'swap', 'random', 'suit', 'rank', 'board_refresh'].includes(e.effect) &&
    changes.length
  ) {
    for (const c of changes) {
      const slot = find(c.player, c.index)
      highlight(
        slot?.matches('.playing-card') ? slot : slot?.querySelector('.playing-card') || slot,
      )
    }
    stopRuneMotion = animateRuneInteraction(e, find)
    flights.value = []
  } else {
    const changed = changes.find((c) => c.player === (e.target || e.actor)) || changes[0]
    const target = find(e.target || e.actor, e.slot ?? changed?.index ?? null)
    highlight(target)
    flights.value = [{ from: source, to: center(target) }]
  }
}
function style(f) {
  return {
    left: f.from.x + 'px',
    top: f.from.y + 'px',
    '--flight-x': f.to.x - f.from.x + 'px',
    '--flight-y': f.to.y - f.from.y + 'px',
  }
}
onMounted(measure)
onUnmounted(() => {
  stopRuneMotion()
  for (const el of marked)
    if (el.dataset.skillFlash === String(props.event.id)) {
      el.classList.remove('skill-effect-hit', 'skill-incoming-hit')
      delete el.dataset.skillFlash
    }
})
</script>
<template>
  <Teleport to="body">
    <MessageNotice :text="incoming ? incomingText : ''" type="warning" :duration="4500" />
    <div
      class="skill-flight-layer direct-flight-layer"
      :class="{ 'incoming-rune-flight': incoming }"
      aria-hidden="true"
    >
      <div v-for="(f, i) in flights" :key="i" class="direct-skill-flight" :style="style(f)">
        <SkillCardFace :kind="event.effect" />
      </div></div
  ></Teleport>
</template>
