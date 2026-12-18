<script setup>
import { ref, watch, onUnmounted } from 'vue'
import PlayerBubble from './PlayerBubble.vue'
const props = defineProps({ events: Array, playerId: String })
const shown = ref(''),
  tone = ref('normal'),
  choice = ref(''),
  result = ref('')
let timer,
  last = props.events?.at(-1)?.id || 0
const gestures = {
  black: '● 黑',
  white: '○ 白',
  rock: '✊ 石头',
  paper: '✋ 布',
  scissors: '✌ 剪刀',
}
watch(
  () => props.events?.at(-1)?.id,
  () => {
    for (const e of props.events || []) {
      if (e.id <= last) continue
      last = e.id
      let text = '',
        variant = 'normal'
      if (e.effect === 'dealer_reveal' && e.contest?.choices?.[props.playerId]) {
        text = gestures[e.contest.choices[props.playerId]] || ''
        variant = e.contest.qualified.includes(props.playerId) ? 'qualified' : 'eliminated'
      } else if (e.actor === props.playerId && e.effect === 'speak')
        text = e.text.split('：').slice(1).join('：')
      if (!text) continue
      if (variant === 'normal' && choice.value) continue
      choice.value = variant === 'normal' ? '' : e.contest.choices[props.playerId]
      result.value =
        variant === 'normal'
          ? ''
          : e.contest.qualified.length === 1
            ? variant === 'qualified'
              ? '先手'
              : '淘汰'
            : e.contest.qualified.length === Object.keys(e.contest.choices).length
              ? '平局'
              : variant === 'qualified'
                ? '晋级'
                : '淘汰'
      shown.value = text
      tone.value = variant
      clearTimeout(timer)
      timer = setTimeout(
        () => {
          shown.value = ''
          choice.value = ''
          result.value = ''
        },
        variant === 'normal' ? 5000 : 6000,
      )
    }
  },
)
onUnmounted(() => clearTimeout(timer))
</script>
<template>
  <PlayerBubble v-if="shown" :tone="tone"
    ><span v-if="choice" class="contest-choice-result" :data-choice="choice">
      <i class="contest-choice-disc" :data-choice="choice">{{
        ['black', 'white'].includes(choice) ? '' : gestures[choice]?.split(' ')[0]
      }}</i>
      <b>{{ { black: '黑', white: '白', rock: '石头', paper: '布', scissors: '剪刀' }[choice] }}</b
      ><small>{{ result }}</small> </span
    ><span
      v-else-if="/^\[gif:(laugh|shock|sleep|cheer)\]$/.test(shown)"
      class="reaction-sticker"
      role="img"
      aria-label="动态表情"
      >{{ { laugh: '😆', shock: '😲', sleep: '😴', cheer: '🥳' }[shown.slice(5, -1)] }}</span
    ><span v-else>{{ shown }}</span></PlayerBubble
  >
</template>
