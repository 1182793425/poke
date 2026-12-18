<script setup>
import { vWagerPulse } from './features/game/wager-pulse.js'
defineProps({
  total: { type: Number, default: 0 },
  current: { type: Number, default: 0 },
  blind: Boolean,
})
</script>
<template>
  <div
    class="contribution"
    :class="{
      'blind-contribution': blind,
      'long-amount': Math.max(String(total).length, String(current).length) > 4,
    }"
    :aria-label="`总投入 ${total}，本轮投入 ${current}`"
  >
    <span class="total-contribution" title="本局总投入">{{ total }}</span
    ><strong v-wager-pulse="total" class="current-contribution" title="本轮投入"
      >{{ blind ? '++' : '+' }}{{ current }}</strong
    >
  </div>
</template>
