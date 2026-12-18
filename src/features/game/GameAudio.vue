<script setup>
import { ref, onMounted, onUnmounted, watch } from 'vue'
import Card from '../../Card.vue'
import { uiScalePercent, scaleLimits, setUiScale } from '../../shared/ui-scale.js'
import { interfaceThemes, cardThemes } from '../../shared/themes.js'
const props = defineProps({ room: Object, settingsOpen: Boolean })
const emit = defineEmits(['close'])
const music = ref(Number(localStorage.getItem('music-volume') ?? 0.15)),
  effects = ref(Number(localStorage.getItem('effects-volume') ?? 0.5))
let ctx,
  timer,
  step = 0,
  last = 0,
  activeRoom = ''
function tone(freq, duration, volume, type = 'sine', delay = 0) {
  if (!ctx || volume <= 0) return
  const o = ctx.createOscillator(),
    g = ctx.createGain(),
    t = ctx.currentTime + delay
  o.type = type
  o.frequency.value = freq
  o.connect(g)
  g.connect(ctx.destination)
  g.gain.setValueAtTime(0, t)
  g.gain.linearRampToValueAtTime(volume * 0.13, t + 0.015)
  g.gain.exponentialRampToValueAtTime(0.001, t + duration)
  o.start(t)
  o.stop(t + duration + 0.03)
  o.onended = () => {
    o.disconnect()
    g.disconnect()
  }
}
function boardTurn() {
  tone(784, 0.18, effects.value)
  tone(1047, 0.25, effects.value, 'sine', 0.14)
}
function unlock() {
  const Audio = window.AudioContext || window.webkitAudioContext
  if (!Audio) return
  ctx ||= new Audio()
  ctx.resume()
}
watch(music, (v) => localStorage.setItem('music-volume', v))
watch(effects, (v) => localStorage.setItem('effects-volume', v))
watch(
  () => props.room?.events?.at(-1)?.id,
  () => {
    if (activeRoom !== props.room?.id) {
      activeRoom = props.room?.id
      last = props.room?.events?.at(-1)?.id || 0
      return
    }
    for (const e of props.room?.events || []) {
      if (e.id <= last) continue
      if (e.effect === 'bet' || e.effect === 'allin') {
        tone(880, 0.12, effects.value, 'triangle')
        tone(1320, 0.16, effects.value, 'sine', 0.07)
      } else if (e.effect === 'look') {
        tone(620, 0.2, effects.value, 'triangle')
      } else if (e.effect && e.effect !== 'speak') {
        tone(523, 0.22, effects.value)
        tone(784, 0.32, effects.value, 'sine', 0.1)
      }
      last = e.id
    }
  },
)
watch(
  () => props.room?.id,
  () => (last = props.room?.events?.at(-1)?.id || 0),
)
watch(
  () => props.room?.turnSeq,
  () => {
    if (props.room) tone(880, 0.14, effects.value * 0.6)
  },
)
watch(
  () => props.room?.board?.length,
  (n, old) => {
    if (n > old)
      for (let i = 0; i < n - old; i++)
        tone(450 + i * 120, 0.13, effects.value, 'triangle', i * 0.09)
  },
)
onMounted(() => {
  window.addEventListener('pointerdown', unlock)
  window.addEventListener('board-turn', boardTurn)
  timer = setInterval(() => {
    if (!props.room || document.hidden) return
    const melody = [523, 659, 784, 659, 587, 698, 880, 698, 440, 554, 659, 554, 392, 494, 587, 494]
    tone(melody[step % 16], 0.6, music.value)
    if (step % 4 === 0) tone(melody[step % 16] / 2, 1.7, music.value * 0.7)
    step++
  }, 450)
})
onUnmounted(() => {
  clearInterval(timer)
  window.removeEventListener('pointerdown', unlock)
  window.removeEventListener('board-turn', boardTurn)
  ctx?.close()
})
</script>
<template>
  <Teleport to="body">
    <div v-if="settingsOpen" class="modal-shade settings-shade" @click.self="emit('close')">
      <section class="dialog settings-page" role="dialog" aria-modal="true" aria-label="游戏设置">
        <button class="close" aria-label="关闭游戏设置" @click="emit('close')">×</button>
        <h2>游戏设置</h2>
        <div class="settings-grid">
          <section class="settings-appearance" aria-label="当前主题">
            <div class="settings-theme-summary">
              <span
                >界面主题<b>{{ interfaceThemes[0].name }}</b></span
              >
              <span
                >牌面主题<b>{{ cardThemes[0].name }}</b></span
              >
            </div>
            <div class="card-theme-preview" aria-label="牌面主题预览">
              <Card v-for="suit in [0, 2, 3, 1]" :key="suit" :card="{ rank: 9, suit }" />
              <Card back />
            </div>
          </section>
          <section class="settings-controls" aria-label="显示与声音">
            <label class="setting-row ui-scale-setting">
              <span>界面缩放</span>
              <input
                type="range"
                :min="scaleLimits.min"
                :max="scaleLimits.max"
                step="1"
                :value="uiScalePercent"
                :style="{
                  '--range-progress':
                    ((uiScalePercent - scaleLimits.min) / (scaleLimits.max - scaleLimits.min)) *
                      100 +
                    '%',
                }"
                aria-label="界面缩放百分比"
                @input="setUiScale($event.target.value)"
              />
              <output>{{ uiScalePercent }}%</output>
            </label>
            <label class="setting-row"
              ><span>游戏音乐</span>
              <input
                v-model.number="music"
                :style="{ '--range-progress': music * 100 + '%' }"
                type="range"
                min="0"
                max="1"
                step=".01"
                aria-label="背景音乐音量"
              />
              <output>{{ Math.round(music * 100) }}%</output>
            </label>
            <label class="setting-row"
              ><span>游戏音效</span>
              <input
                v-model.number="effects"
                :style="{ '--range-progress': effects * 100 + '%' }"
                type="range"
                min="0"
                max="1"
                step=".01"
                aria-label="游戏音效音量"
              />
              <output>{{ Math.round(effects * 100) }}%</output>
            </label>
            <div class="settings-actions">
              <button type="button" data-reset-scale @click="setUiScale(100)">恢复 100%</button
              ><slot />
            </div>
          </section>
        </div>
      </section>
    </div>
  </Teleport>
</template>
