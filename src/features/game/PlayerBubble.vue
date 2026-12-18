<script setup>
import { ref, onMounted, onUnmounted, nextTick } from 'vue'
import { uiScalePercent } from '../../shared/ui-scale.js'
import { placeBubble } from './bubble-position.js'
import { registerBubble, scheduleBubbles as schedule } from './bubble-layout.js'
defineProps({ tone: { type: String, default: 'normal' } })
const anchor = ref(null),
  bubble = ref(null),
  placement = ref(null)
let disposed = false
let observer,
  source,
  unregister = () => {}
function measure(occupied) {
  if (!source?.isConnected || !bubble.value) return
  const scale = uiScalePercent.value / 100
  const header = document
    .querySelector('.game-shell.ingame > .game-header')
    ?.getBoundingClientRect()
  placement.value = placeBubble(
    source.getBoundingClientRect(),
    bubble.value.getBoundingClientRect(),
    {
      width: window.innerWidth,
      height: window.innerHeight,
      top: (header?.bottom || 0) + 8 * scale,
    },
    source.classList.contains('footer-self-avatar'),
    scale,
    occupied,
  )
  return {
    x: placement.value.x * scale,
    y: placement.value.y * scale,
    width: bubble.value.getBoundingClientRect().width,
    height: bubble.value.getBoundingClientRect().height,
  }
}
onMounted(async () => {
  await nextTick()
  if (disposed) return
  source = anchor.value?.parentElement?.closest(
    '.player-seat, .footer-self-avatar, [data-skill-player]',
  )
  unregister = registerBubble(measure)
  if (typeof ResizeObserver !== 'undefined') {
    observer = new ResizeObserver(schedule)
    if (source) observer.observe(source)
    if (bubble.value) observer.observe(bubble.value)
    const arena = document.querySelector('.arena')
    if (arena) observer.observe(arena)
  }
  window.addEventListener('resize', schedule)
  window.addEventListener('scroll', schedule, true)
  window.addEventListener('ui-scale-change', schedule)
  window.visualViewport?.addEventListener('resize', schedule)
})
onUnmounted(() => {
  disposed = true
  observer?.disconnect()
  unregister()
  window.removeEventListener('resize', schedule)
  window.removeEventListener('scroll', schedule, true)
  window.removeEventListener('ui-scale-change', schedule)
  window.visualViewport?.removeEventListener('resize', schedule)
})
</script>
<template>
  <span ref="anchor" hidden aria-hidden="true"></span>
  <Teleport to="body">
    <div
      ref="bubble"
      class="player-bubble portal-player-bubble"
      :data-tone="tone"
      :data-direction="placement?.direction"
      :style="{
        left: (placement?.x || 0) + 'px',
        top: (placement?.y || 0) + 'px',
        '--bubble-tail': (placement?.tail || 16) + 'px',
        visibility: placement ? 'visible' : 'hidden',
      }"
      role="status"
    >
      <slot />
    </div>
  </Teleport>
</template>
