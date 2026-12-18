<script setup>
import MessageNotice from './shared/MessageNotice.vue'
import { computed, ref, watch, onUnmounted } from 'vue'
import SkillCardFace from './skills/SkillCardFace.vue'
import SuitMark from './SuitMark.vue'
import { toUiPoint } from './shared/ui-scale.js'
const props = defineProps({
  card: Object,
  info: Object,
  players: Array,
  selfId: String,
  hole: Array,
  allowed: Boolean,
  index: Number,
  suit: Number,
  target: String,
  peekIndex: Number,
  busy: Boolean,
  gesture: Object,
})
const emit = defineEmits(['close', 'use', 'drag', 'update:index', 'update:suit'])
const dragging = ref(false),
  pending = ref(false),
  point = ref({ x: 0, y: 0 }),
  hover = ref(null),
  hint = ref(''),
  sourceSlot = ref(null),
  elementStage = ref(false),
  submitting = ref(false),
  rankNumber = ref(2)
let startPoint,
  activePointerId,
  marked = []
const combo = computed(() => sourceSlot.value !== null)
const mode = computed(() =>
  props.card.kind === 'exchange'
    ? combo.value
      ? 'enemy-card'
      : 'own-card'
    : props.info.targetMode || 'self',
)
const guidance = computed(() =>
  elementStage.value
    ? '选择要更换的元素'
    : props.card.kind === 'exchange'
      ? combo.value
        ? '从选中的符文拖向对手的一张符文'
        : '先把置换拖到自己的一张符文'
      : mode.value === 'own-card'
        ? '拖向自己的一张符文'
        : mode.value === 'enemy-card'
          ? '拖向对手的一张符文'
          : mode.value === 'enemy-player'
            ? '拖向对手头像'
            : mode.value === 'scene'
              ? '拖向中央场景'
              : '拖向自己的头像或手牌区',
)
const transparent = computed(
  () => dragging.value || pending.value || (combo.value && !elementStage.value),
)
function locate(x, y) {
  if (mode.value === 'scene') {
    return (document.elementsFromPoint?.(x, y) || []).some((el) =>
      el.closest('[data-skill-player="board"]'),
    )
      ? { id: 'board', index: null, name: '公共符文区' }
      : null
  }
  for (const el of document.elementsFromPoint?.(x, y) || []) {
    const owner = el.closest('[data-skill-player]')
    if (!owner) continue
    const id = owner.dataset.skillPlayer,
      p = props.players.find((p) => p.id === id)
    if (!p || p.folded || p.out || p.withdrawn) continue
    const slot = el.closest('[data-skill-slot]'),
      index = slot ? Number(slot.dataset.skillSlot) : null
    if (mode.value.startsWith('enemy') && id === props.selfId) continue
    if (['own-card', 'self'].includes(mode.value) && id !== props.selfId) continue
    if (['own-card', 'enemy-card'].includes(mode.value) && index === null) continue
    return { id, index, name: p.name }
  }
  return null
}
function clearMarks() {
  for (const el of marked) el.classList.remove('skill-drop-candidate', 'skill-combo-source')
  marked = []
}
function mark() {
  clearMarks()
  if (mode.value === 'scene') {
    marked = [...document.querySelectorAll('[data-skill-player="board"]')]
    marked.forEach((el) => el.classList.add('skill-drop-candidate'))
    return
  }
  const selector = mode.value.endsWith('card')
    ? '[data-skill-slot]'
    : '[data-skill-player] .portrait-ring'
  for (const el of document.querySelectorAll(selector)) {
    const owner = el.closest('[data-skill-player]'),
      p = props.players.find((p) => p.id === owner?.dataset.skillPlayer)
    if (!p || p.folded || p.out || p.withdrawn) continue
    if (mode.value.startsWith('enemy') ? p.id === props.selfId : p.id !== props.selfId) continue
    el.classList.add('skill-drop-candidate')
    marked.push(el)
  }
  for (const el of document.querySelectorAll('[data-skill-slot]'))
    if (
      combo.value &&
      el.dataset.skillPlayer === props.selfId &&
      Number(el.dataset.skillSlot) === sourceSlot.value
    ) {
      el.classList.add('skill-combo-source')
      marked.push(el)
    }
}
function arm(e) {
  if (props.busy) return
  startPoint = { x: e.clientX ?? e.x, y: e.clientY ?? e.y }
  activePointerId = e.pointerId
  point.value = toUiPoint(startPoint.x, startPoint.y)
  pending.value = true
  hover.value = null
  window.addEventListener('pointermove', move, { passive: false })
  window.addEventListener('pointerup', end)
  window.addEventListener('pointercancel', cancel)
  window.addEventListener('blur', cancel)
}
function move(e) {
  if (activePointerId !== undefined && e.pointerId !== undefined && activePointerId !== e.pointerId)
    return
  if (!props.allowed || props.info.passive) return
  if (!dragging.value && Math.hypot(e.clientX - startPoint.x, e.clientY - startPoint.y) < 6) return
  if (e.cancelable) e.preventDefault()
  pending.value = false
  dragging.value = true
  emit('drag', true)
  point.value = toUiPoint(e.clientX, e.clientY)
  hover.value = locate(e.clientX, e.clientY)
  mark()
}
function detach() {
  pending.value = false
  dragging.value = false
  emit('drag', false)
  window.removeEventListener('pointermove', move)
  window.removeEventListener('pointerup', end)
  window.removeEventListener('pointercancel', cancel)
  window.removeEventListener('blur', cancel)
  clearMarks()
}
function cancel() {
  detach()
  hint.value = '已取消，未消耗技能'
  if (combo.value || elementStage.value) mark()
}
function end(e) {
  if (activePointerId !== undefined && e.pointerId !== undefined && activePointerId !== e.pointerId)
    return
  const wasDragging = dragging.value,
    hit = locate(e.clientX, e.clientY)
  detach()
  if (!wasDragging) return
  if (!props.allowed || props.busy || props.info.passive) {
    hint.value = '当前无法使用技能'
    return
  }
  if (!hit) {
    hint.value = '拖到有效目标后松开'
    if (combo.value || elementStage.value) mark()
    return
  }
  if (props.card.kind === 'exchange' && !combo.value) {
    sourceSlot.value = hit.index
    emit('update:index', hit.index)
    hint.value = ''
    mark()
    return
  }
  if (['suit', 'rank'].includes(props.card.kind)) {
    sourceSlot.value = hit.index
    elementStage.value = true
    emit('update:index', hit.index)
    hint.value = ''
    clearMarks()
    return
  }
  emit('use', {
    index: props.card.kind === 'exchange' ? sourceSlot.value : (hit.index ?? 0),
    suit: props.suit ?? 0,
    target: hit.id,
    ...(props.card.kind === 'exchange' ? { targetIndex: hit.index } : {}),
  })
}
function chooseSuit(suit) {
  if (submitting.value || props.busy) return
  if (
    !props.allowed ||
    props.info.passive ||
    !elementStage.value ||
    ![0, 1].includes(sourceSlot.value)
  ) {
    hint.value = '当前无法使用技能'
    return
  }
  submitting.value = true
  if (props.card.kind === 'rank') {
    const rank = Number(rankNumber.value)
    if (!Number.isInteger(rank) || rank < 2 || rank > 14) {
      submitting.value = false
      hint.value = '请输入2至14的整数'
      return
    }
    emit('use', { index: sourceSlot.value, rank, target: props.selfId })
  } else {
    emit('update:suit', suit)
    emit('use', { index: sourceSlot.value, suit, target: props.selfId })
  }
}
watch(
  () => props.busy,
  (busy, wasBusy) => {
    if (wasBusy && !busy) submitting.value = false
  },
)
function comboStart(e) {
  if (props.card.kind !== 'exchange' || !combo.value || pending.value || dragging.value) return
  const hit = (document.elementsFromPoint?.(e.clientX, e.clientY) || []).find((el) => {
    const slot = el.closest('[data-skill-slot]')
    return (
      slot?.dataset.skillPlayer === props.selfId &&
      Number(slot.dataset.skillSlot) === sourceSlot.value
    )
  })
  if (hit) arm(e)
}
function key(e) {
  if (e.key === 'Escape') {
    detach()
    emit('close')
  }
}
watch(
  () => props.gesture,
  (g) => {
    if (g) {
      detach()
      arm({ clientX: g.x, clientY: g.y, pointerId: g.pointerId })
    }
  },
  { immediate: true },
)
window.addEventListener('pointerdown', comboStart)
window.addEventListener('keydown', key)
onUnmounted(() => {
  detach()
  window.removeEventListener('pointerdown', comboStart)
  window.removeEventListener('keydown', key)
})
</script>
<template>
  <MessageNotice :text="hint" type="warning" />
  <Teleport to="body"
    ><div class="skill-inspection-shade skill-caster" :class="{ dragging: transparent }">
      <section
        v-if="elementStage"
        class="card-popover suit-choice-dialog"
        role="dialog"
        aria-modal="true"
        :aria-label="card.kind === 'rank' ? '选择数字' : '选择花色'"
      >
        <button
          class="close"
          aria-label="取消更换花色"
          :disabled="busy || submitting"
          @click="emit('close')"
        >
          ×
        </button>
        <h2>{{ card.kind === 'rank' ? '选择数字' : '选择花色' }}</h2>
        <p>更换自己的第 {{ sourceSlot + 1 }} 张符文</p>
        <div v-if="card.kind === 'rank'" class="rank-choice-controls">
          <label
            >数字（2–14）<input
              v-model="rankNumber"
              type="number"
              min="2"
              max="14"
              step="1"
              aria-label="手牌新数字"
              :disabled="!allowed || busy || submitting"
              @keydown.enter="chooseSuit(0)"
          /></label>
          <button :disabled="!allowed || busy || submitting" @click="chooseSuit(0)">
            确定数字
          </button>
        </div>
        <div v-else class="suit-choice-options">
          <button
            v-for="(label, i) in ['金', '火', '木', '水']"
            :key="i"
            :disabled="!allowed || busy || submitting"
            @click="chooseSuit(i)"
          >
            <SuitMark :suit="i" /><b>{{ label }}</b>
          </button>
        </div>

        <button :disabled="busy || submitting" @click="emit('close')">取消</button>
      </section>
      <section
        v-else-if="!transparent"
        class="card-popover skill-details"
        role="dialog"
        aria-modal="true"
        aria-label="技能说明"
      >
        <button class="close" aria-label="关闭技能" @click="emit('close')">×</button>
        <div class="skill-detail-art"><SkillCardFace :kind="card.kind" :cost="info.cost" /></div>
        <div class="skill-detail-copy">
          <h2>{{ info.name }}</h2>
          <p>{{ info.text }}</p>
          <p v-if="info.limitation" class="skill-limit-explanation">{{ info.limitation }}</p>
          <h3>使用方式</h3>
          <p>{{ info.usage || guidance }}</p>
          <small>{{
            info.passive
              ? '持有生效'
              : allowed
                ? '返回技能库，按住卡牌拖动'
                : '需在你的行动回合且能量足够'
          }}</small>

          <button @click="emit('close')">返回牌局</button>
        </div>
      </section>
      <aside v-if="!elementStage && (dragging || combo)" class="skill-drag-guide" role="status">
        <strong>{{ guidance }}</strong
        ><small v-if="hover"
          >松开 → {{ hover.name
          }}{{ hover.index !== null ? ' · 第' + (hover.index + 1) + '张' : '' }}</small
        ><small v-else-if="hint">{{ hint }}</small>
        <button class="cancel-skill-drag" @click="emit('close')">取消</button>
      </aside>
      <div
        v-if="dragging"
        class="skill-drag-ghost compact-skill-ghost"
        :class="{ valid: hover }"
        :style="{ left: point.x + 'px', top: point.y + 'px' }"
      >
        <SkillCardFace :kind="card.kind" :cost="info.cost" />
      </div></div
  ></Teleport>
</template>
