<script setup>
import { computed, ref, watch, nextTick, onUnmounted } from 'vue'
const props = defineProps({ game: Object, interactive: Boolean, selected: Number })
defineEmits(['play'])
const chess = computed(() => props.game.kind === 'xiangqi')
const lastMove = computed(
  () =>
    chess.value &&
    props.game.moves > 0 &&
    Number.isInteger(props.game.lastFrom) &&
    props.game.lastFrom >= 0 &&
    props.game.last >= 0,
)
const surface = ref(null)
let motion
watch(
  () => [props.game.moves, props.game.lastFrom, props.game.last],
  async (now, old) => {
    motion?.cancel()
    if (!old || now[0] !== old[0] + 1 || !lastMove.value) return
    await nextTick()
    if (window.matchMedia?.('(prefers-reduced-motion: reduce)').matches) return
    const buttons = surface.value?.querySelectorAll('.board-grid button')
    const from = buttons?.[props.game.lastFrom]?.getBoundingClientRect()
    const target = buttons?.[props.game.last]?.querySelector('.board-piece')
    const to = buttons?.[props.game.last]?.getBoundingClientRect()
    if (!from || !to || !target?.animate) return
    // Animate the actual destination piece, never an extra duplicate piece.
    const scale = surface.value.getBoundingClientRect().width / surface.value.offsetWidth || 1
    motion = target.animate(
      [
        { transform: `translate(${(from.x - to.x) / scale}px, ${(from.y - to.y) / scale}px)` },
        { transform: 'translate(0, 0)' },
      ],
      { duration: 650, easing: 'cubic-bezier(.22,.7,.25,1)' },
    )
  },
)
onUnmounted(() => motion?.cancel())
const stars = computed(() => {
  if (chess.value) return []
  const n = props.game.size,
    edge = n === 9 ? 2 : 3,
    mid = Math.floor((n - 1) / 2)
  const axes = [edge, mid, n - 1 - edge]
  return axes.flatMap((y) =>
    axes
      .filter(
        (x) =>
          props.game.kind === 'go' || (x !== mid && y !== mid) || (n % 2 && x === mid && y === mid),
      )
      .map((x) => ({ x: x * 100 + 50, y: y * 100 + 50 })),
  )
})
const marks = computed(() => [19, 25, 27, 29, 31, 33, 35, 54, 56, 58, 60, 62, 64, 70])
function piece(v) {
  return (
    (v > 0
      ? ['', '帅', '仕', '相', '马', '车', '炮', '兵']
      : ['', '将', '士', '象', '马', '车', '砲', '卒'])[Math.abs(v)] || ''
  )
}
function label(v, i) {
  return `${Math.floor(i / props.game.size) + 1}行${(i % props.game.size) + 1}列${v ? (chess.value ? piece(v) : v === 1 ? '黑棋' : '白棋') : '空位'}`
}
</script>

<template>
  <div class="board-stage">
    <div
      ref="surface"
      class="board-surface"
      :class="{ 'is-chess': chess }"
      :style="{ '--columns': game.size, '--rows': game.rows }"
    >
      <svg
        class="board-lines"
        :viewBox="`0 0 ${game.size * 100} ${game.rows * 100}`"
        aria-hidden="true"
      >
        <g class="grid-lines">
          <line
            v-for="y in game.rows"
            :key="`h${y}`"
            x1="50"
            :x2="game.size * 100 - 50"
            :y1="y * 100 - 50"
            :y2="y * 100 - 50"
          />
          <template v-for="x in game.size" :key="`v${x}`">
            <template v-if="chess && x > 1 && x < 9">
              <line :x1="x * 100 - 50" :x2="x * 100 - 50" y1="50" y2="450" />
              <line :x1="x * 100 - 50" :x2="x * 100 - 50" y1="550" y2="950" />
            </template>
            <line v-else :x1="x * 100 - 50" :x2="x * 100 - 50" y1="50" :y2="game.rows * 100 - 50" />
          </template>
          <rect
            x="50"
            y="50"
            :width="(game.size - 1) * 100"
            :height="(game.rows - 1) * 100"
            class="board-edge"
          />
          <template v-if="chess">
            <path d="M350 50L550 250M550 50L350 250M350 750L550 950M550 750L350 950" />
            <g
              v-for="i in marks"
              :key="i"
              :transform="`translate(${(i % 9) * 100 + 50},${Math.floor(i / 9) * 100 + 50})`"
            >
              <path v-if="i % 9 > 0" d="M-12 -28V-12H-28M-12 28V12H-28" />
              <path v-if="i % 9 < 8" d="M12 -28V-12H28M12 28V12H28" />
            </g>
          </template>
        </g>
        <g v-if="!chess" class="board-stars">
          <circle v-for="(s, i) in stars" :key="i" :cx="s.x" :cy="s.y" r="8" />
        </g>
        <g v-if="lastMove" class="last-move-trail">
          <line
            :x1="(game.lastFrom % 9) * 100 + 50"
            :y1="Math.floor(game.lastFrom / 9) * 100 + 50"
            :x2="(game.last % 9) * 100 + 50"
            :y2="Math.floor(game.last / 9) * 100 + 50"
          />
          <circle
            :cx="(game.lastFrom % 9) * 100 + 50"
            :cy="Math.floor(game.lastFrom / 9) * 100 + 50"
            r="28"
          />
          <circle
            :cx="(game.last % 9) * 100 + 50"
            :cy="Math.floor(game.last / 9) * 100 + 50"
            r="46"
            class="move-destination"
          />
        </g>
        <g class="board-coordinates">
          <template v-if="!chess">
            <text v-for="x in game.size" :key="`x${x}`" :x="x * 100 - 50" :y="game.rows * 100 - 8">
              {{ String.fromCharCode(64 + x) }}
            </text>
            <text v-for="y in game.rows" :key="`y${y}`" x="12" :y="y * 100 - 43">{{ y }}</text>
          </template>
          <template v-else>
            <text x="250" y="517" class="river-label">楚 河</text>
            <text x="650" y="517" class="river-label">汉 界</text>
          </template>
        </g>
      </svg>
      <div class="board-grid" :class="[game.kind, { playable: interactive }]">
        <button
          v-for="(v, i) in game.cells"
          :key="i"
          type="button"
          :class="{ selected: selected === i, last: game.last === i && v, empty: !v }"
          :aria-label="label(v, i)"
          :aria-pressed="selected === i"
          :disabled="!interactive"
          @click="$emit('play', i)"
        >
          <span
            v-if="v"
            :key="v"
            :class="[
              'board-piece',
              chess ? (v > 0 ? 'chess-red' : 'black') : v === 1 ? 'black' : 'white',
            ]"
          >
            <img
              v-if="chess"
              :src="`/assets/xiangqi/${v > 0 ? 'red' : 'black'}-${Math.abs(v)}.svg`"
              alt=""
              aria-hidden="true"
              draggable="false"
            />
          </span>
        </button>
      </div>
    </div>
  </div>
</template>

<style scoped>
.last-move-trail {
  fill: none;
  stroke: var(--color-accent);
  stroke-width: 5;
  pointer-events: none;
}
.last-move-trail line {
  stroke-dasharray: 12 10;
  opacity: 0.65;
}
.last-move-trail .move-destination {
  stroke-width: 7;
}
.board-grid button.last {
  z-index: 2;
}
.board-stage {
  container-type: size;
  min-width: 0;
  min-height: 0;
  display: grid;
  place-items: center;
  padding: var(--space-sm);
}
.board-surface {
  position: relative;
  width: min(100cqw, calc(100cqh * var(--columns) / var(--rows)));
  aspect-ratio: var(--columns) / var(--rows);
  background: var(--color-panel);
  border-radius: var(--radius-ui);
  box-shadow:
    0 4px 18px color-mix(in srgb, var(--color-text) 9%, transparent),
    0 0 0 1px color-mix(in srgb, var(--color-muted) 25%, transparent);
}
.is-chess {
  background:
    repeating-linear-gradient(4deg, transparent 0 9px, #855b2d06 10px 11px),
    linear-gradient(115deg, #f5e4c5, #e8cda3 48%, #f4dfbd);
  box-shadow:
    0 5px 20px #49332025,
    0 0 0 2px #9c794e;
}
.is-chess::before {
  content: '';
  position: absolute;
  inset: 0.7%;
  border: 1px solid #9c794e;
  border-radius: calc(var(--radius-ui) * 0.7);
  pointer-events: none;
}
.is-chess .grid-lines {
  stroke: #735436;
}
.is-chess .grid-lines line {
  opacity: 0.7;
}
.is-chess .board-coordinates {
  fill: #735436;
}
.is-chess .river-label {
  font-family: 'KaiTi', 'STKaiti', serif;
}
.is-chess .last-move-trail {
  stroke: #a32324;
}
.board-lines {
  position: absolute;
  inset: 0;
  width: 100%;
  height: 100%;
  pointer-events: none;
  overflow: visible;
}
.grid-lines {
  fill: none;
  stroke: var(--color-muted);
  stroke-width: 1;
}
.grid-lines line,
.grid-lines path,
.grid-lines rect {
  vector-effect: non-scaling-stroke;
}
.grid-lines line {
  opacity: 0.5;
}
.board-edge {
  stroke-width: 1.5;
}
.board-stars {
  fill: var(--color-muted);
}
.board-coordinates {
  fill: var(--color-muted);
  text-anchor: middle;
  font-size: 23px;
  font-family: Georgia, serif;
}
.river-label {
  font-size: 46px;
  letter-spacing: 8px;
  font-family: serif;
}
.board-grid {
  position: absolute;
  inset: 0;
  display: grid;
  grid-template-columns: repeat(var(--columns), 1fr);
  grid-template-rows: repeat(var(--rows), 1fr);
}
.board-grid button {
  all: unset;
  box-sizing: border-box;
  position: relative;
  display: grid;
  place-items: center;
  min-width: 0;
  min-height: 0;
  width: 100%;
  height: 100%;
  border-radius: 50%;
  cursor: pointer;
  touch-action: manipulation;
  -webkit-tap-highlight-color: transparent;
}
.board-grid button:disabled {
  cursor: default;
  opacity: 1;
}
.board-grid button:focus-visible {
  outline: 2px solid var(--color-text);
  outline-offset: -2px;
}
.board-piece {
  width: 84%;
  aspect-ratio: 1;
  border-radius: 50%;
  box-sizing: border-box;
  position: relative;
  display: grid;
  place-items: center;
  font-size: clamp(12px, calc(66cqh / var(--rows)), 34px);
  line-height: 1;
  font-family: 'KaiTi', 'STKaiti', serif;
  font-weight: 700;
  pointer-events: none;
  border: 1px solid var(--color-text);
  animation: stone-in 0.18s ease-out;
}
.black {
  background: radial-gradient(circle at 32% 25%, var(--color-muted), var(--color-text) 65%);
  color: var(--color-panel);
  box-shadow:
    0 2px 3px color-mix(in srgb, var(--color-text) 28%, transparent),
    inset 0 1px 1px color-mix(in srgb, var(--color-panel) 30%, transparent);
}
.white {
  background: radial-gradient(circle at 32% 25%, var(--color-panel) 30%, var(--color-page) 80%);
  color: var(--color-text);
  box-shadow:
    0 2px 3px color-mix(in srgb, var(--color-text) 20%, transparent),
    inset 0 0 0 2px var(--color-panel);
}
.chess-red {
  background: radial-gradient(
    circle at 32% 25%,
    color-mix(in srgb, var(--chess-red, #b4232c) 80%, white),
    var(--chess-red, #b4232c) 65%
  );
  color: var(--color-panel);
  border-color: var(--chess-red, #b4232c);
  box-shadow:
    0 2px 3px color-mix(in srgb, var(--color-text) 28%, transparent),
    inset 0 1px 1px color-mix(in srgb, var(--color-panel) 30%, transparent);
}
.is-chess .board-piece {
  width: 85%;
}
.is-chess .board-piece::before {
  content: '';
  position: absolute;
  inset: 8%;
  border: 1px solid currentColor;
  opacity: 0.55;
  border-radius: 50%;
}
.selected .board-piece {
  outline: 2px solid var(--color-accent);
  outline-offset: 2px;
  transform: translateY(-2px);
}
.last .board-piece::after {
  content: '';
  position: absolute;
  width: 17%;
  aspect-ratio: 1;
  border-radius: 50%;
  background: var(--color-panel);
  box-shadow: 0 0 0 1px var(--color-text);
}
.last .white::after {
  background: var(--color-text);
  box-shadow: 0 0 0 1px var(--color-panel);
}
.is-chess .last .board-piece::after {
  width: 12%;
  bottom: -5%;
}
.is-chess .board-piece {
  background: transparent;
  border: 0;
  box-shadow: none;
  animation: none;
}
.is-chess .board-piece::before {
  display: none;
}
.is-chess .board-piece img {
  display: block;
  width: 100%;
  height: 100%;
  pointer-events: none;
  user-select: none;
  filter: drop-shadow(0 2px 1px #49332065);
}

@media (hover: hover) {
  .playable button.empty:hover::before {
    content: '';
    width: 45%;
    aspect-ratio: 1;
    border-radius: 50%;
    background: color-mix(in srgb, var(--color-text) 20%, transparent);
  }
}
@keyframes stone-in {
  from {
    transform: scale(0.85);
    opacity: 0.6;
  }
  to {
    transform: scale(1);
    opacity: 1;
  }
}
@media (prefers-reduced-motion: reduce) {
  .board-piece {
    animation: none;
  }
}
</style>
