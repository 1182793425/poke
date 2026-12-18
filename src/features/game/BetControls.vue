<script setup>
import { computed, ref, watch } from 'vue'
const props = defineProps({ minimum: Number, chips: Number, blind: Boolean, busy: Boolean })
const emit = defineEmits(['bet', 'fold', 'allin'])
const amount = ref(props.minimum)
watch(
  () => props.minimum,
  (v) => (amount.value = v),
)
const cost = computed(() => amount.value / (props.blind ? 2 : 1))
const progress = computed(() =>
  props.minimum > 0
    ? Math.max(0, Math.min(100, ((amount.value - props.minimum) / props.minimum) * 100))
    : 0,
)
const minimumCost = computed(() => props.minimum / (props.blind ? 2 : 1))
</script>
<template>
  <div class="inline-bet-controls">
    <label class="bet-amount-control"
      ><span class="bet-amount-caption"
        >投入量 <b>{{ amount }}</b></span
      ><span class="bet-range-rail" :style="{ '--range-progress': progress + '%' }"
        ><i class="bet-range-track" aria-hidden="true"></i
        ><input
          :disabled="busy || chips < minimumCost"
          v-model.number="amount"
          type="range"
          :style="{ '--range-progress': progress + '%' }"
          :min="minimum"
          :max="minimum * 2"
          step="1"
          aria-label="投入量滑杆" /></span
    ></label>
    <button
      v-if="chips >= minimumCost"
      class="gold bet-submit"
      :disabled="busy || cost > chips"
      @click="emit('bet', amount)"
    >
      投入 {{ cost }}</button
    ><button v-else class="gold bet-submit" :disabled="busy" @click="emit('allin')">
      全部投入 {{ chips }}</button
    ><button class="fold" :disabled="busy" @click="emit('fold')">退出本轮</button>
  </div>
</template>
<style scoped>
.inline-bet-controls {
  display: grid;
  grid-template-columns: minmax(0, 1fr) auto auto;
  align-items: center;
  width: 100%;
  height: 100%;
  min-width: 0;
  gap: var(--space-sm);
  box-sizing: border-box;
}
.bet-amount-control {
  display: grid !important;
  grid-template-columns: max-content minmax(0, 1fr) !important;
  align-items: center !important;
  align-content: center !important;
  gap: var(--space-sm) !important;
  width: 100% !important;
  min-width: 0 !important;
  height: 100% !important;
  margin: 0 !important;
  padding: 0 !important;
  overflow: visible !important;
  font-size: var(--text-sm) !important;
  line-height: 1.3 !important;
}
.bet-amount-caption {
  display: inline-flex;
  align-items: baseline;
  gap: var(--space-sm);
  white-space: nowrap;
  font-size: var(--text-sm) !important;
}
.bet-amount-caption b {
  font-size: var(--text-md) !important;
  font-variant-numeric: tabular-nums;
}
.bet-amount-control input[type='range'] {
  display: block !important;
  width: 100% !important;
  min-width: 0 !important;
  max-width: none !important;
  height: var(--control-sm) !important;
  min-height: var(--control-sm) !important;
  max-height: var(--control-sm) !important;
  margin: 0 !important;
  padding: 0 var(--space-sm) !important;
  box-sizing: border-box !important;
}
.inline-bet-controls > button {
  white-space: nowrap;
  align-self: center;
}
</style>
