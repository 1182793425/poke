<script>
import { reactive } from 'vue'
const stack = reactive([])
let serial = 0
</script>
<script setup>
import { ref, computed, watch, nextTick, onUnmounted } from 'vue'
const props = defineProps({
  text: String,
  type: { type: String, default: 'info' },
  duration: { type: Number, default: 4000 },
})
const id = ++serial,
  panel = ref(null)
let timer,
  observer,
  generation = 0
const index = computed(() => stack.findIndex((item) => item.id === id))
const visible = computed(() => !!props.text && index.value >= 0)
const offset = computed(() =>
  stack.slice(0, Math.max(0, index.value)).reduce((n, item) => n + item.height + 8, 0),
)
function close() {
  generation++
  clearTimeout(timer)
  observer?.disconnect()
  const i = stack.findIndex((item) => item.id === id)
  if (i >= 0) stack.splice(i, 1)
}
watch(
  () => props.text,
  async (text) => {
    close()
    const current = generation
    if (!text) return
    stack.push({ id, height: 48 })
    if (stack.length > 3) stack.shift()
    timer = setTimeout(close, Math.max(1000, props.duration))
    await nextTick()
    if (current !== generation || !panel.value || !visible.value) return
    const measure = () => {
      const item = stack.find((item) => item.id === id)
      if (item && panel.value) item.height = panel.value.offsetHeight
    }
    measure()
    if (typeof ResizeObserver !== 'undefined') {
      observer = new ResizeObserver(measure)
      observer.observe(panel.value)
    }
  },
  { immediate: true },
)
onUnmounted(close)
</script>
<template>
  <Teleport to="body">
    <Transition name="app-message">
      <div
        v-if="visible"
        ref="panel"
        class="app-message"
        :class="'app-message-' + type"
        :style="{ '--message-offset': offset + 'px' }"
        :role="type === 'error' ? 'alert' : 'status'"
        aria-atomic="true"
      >
        <span class="app-message-icon" aria-hidden="true">{{
          type === 'success' ? '✓' : type === 'error' || type === 'warning' ? '!' : 'i'
        }}</span>
        <span class="app-message-text">{{ text }}</span>
        <button type="button" class="app-message-close" aria-label="关闭消息" @click="close">
          ×
        </button>
      </div>
    </Transition>
  </Teleport>
</template>
<style>
.app-message {
  position: fixed;
  top: calc(
    env(safe-area-inset-top, 0px) / var(--ui-scale, 1) + var(--space-lg, 20px) +
      var(--message-offset)
  );
  left: 50%;
  transform: translateX(-50%);
  z-index: var(--layer-toast, 600);
  display: flex;
  align-items: center;
  gap: var(--space-sm, 8px);
  width: max-content;
  max-width: min(560px, calc(var(--ui-viewport-width, 100vw) - 2 * var(--space-md, 12px)));
  box-sizing: border-box;
  padding: var(--space-sm, 8px) var(--space-md, 12px);
  color: var(--color-text, #292929);
  background: var(--color-panel, white);
  border: 1px solid var(--control-border, #707070);
  border-radius: var(--radius-ui, 15px);
  box-shadow: 0 6px 24px color-mix(in srgb, var(--color-text) 16%, transparent);
  font-size: var(--text-md, 16px);
  line-height: 1.5;
  pointer-events: auto;
}
.app-message-text {
  min-width: 0;
  overflow-wrap: anywhere;
  max-height: 25dvh;
  overflow: auto;
}
.app-message-icon {
  flex: none;
  display: grid;
  place-items: center;
  border: 1px solid currentColor;
  border-radius: 50%;
  width: 1.4em;
  height: 1.4em;
  font-size: var(--text-sm, 12px);
  font-weight: 700;
}
.app-message-close {
  flex: none;
  display: grid;
  place-items: center;
  width: var(--control-sm, 32px);
  height: var(--control-sm, 32px);
  min-height: 0;
  padding: 0;
  border: 0;
  background: transparent;
  color: inherit;
  box-shadow: none;
  font: inherit;
  line-height: 1;
  cursor: pointer;
  border-radius: var(--radius-ui, 15px);
}
.app-message-close:focus-visible {
  outline: 2px solid var(--color-text);
  outline-offset: -3px;
}
.app-message-enter-active,
.app-message-leave-active {
  transition:
    opacity 0.18s ease,
    translate 0.18s ease;
}
.app-message-enter-from,
.app-message-leave-to {
  opacity: 0;
  translate: 0 -8px;
}
@media (prefers-reduced-motion: reduce) {
  .app-message-enter-active,
  .app-message-leave-active {
    transition: none;
  }
}
</style>
