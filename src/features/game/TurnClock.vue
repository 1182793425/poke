<script setup>
defineProps({
  seconds: Number,
  duration: { type: Number, default: 60 },
  paused: Boolean,
  self: Boolean,
})
</script>
<template>
  <div class="decision-clock" :class="{ self }" aria-label="当前决策人倒计时">
    <svg viewBox="0 0 48 48" aria-hidden="true">
      <circle
        cx="24"
        cy="24"
        r="21"
        :style="{
          strokeDasharray: 132,
          strokeDashoffset: 132 * (1 - Math.min(1, seconds / (duration || 60))),
        }"
      /></svg
    ><b>{{ paused ? 'Ⅱ' : seconds }}</b
    ><span class="direction-arrow" aria-hidden="true">➜</span>
  </div>
</template>
<style scoped>
.decision-clock {
  position: absolute;
  left: calc(100% + 9px);
  top: 20px;
  width: 44px;
  height: 44px;
  display: grid;
  place-items: center;
  border-radius: 50%;
  background: var(--color-text);
  color: var(--color-panel);
  filter: drop-shadow(0 3px 5px color-mix(in srgb, var(--color-panel) 18.82%, transparent));
  z-index: 8;
  pointer-events: none;
}
.decision-clock svg {
  position: absolute;
  inset: 0;
  width: 100%;
  height: 100%;
  fill: none;
  stroke: var(--color-accent);
  stroke-width: 4;
}
.decision-clock b {
  font-size: var(--text-md);
  font-variant-numeric: tabular-nums;
}
.direction-arrow {
  position: absolute;
  left: -17px;
  top: 10px;
  color: var(--color-accent);
  transform: rotate(180deg);
  font-size: var(--text-lg);
}
.self {
  left: -52px;
  top: 15px;
}
.self .direction-arrow {
  left: auto;
  right: -17px;
  transform: none;
}
@media (max-width: 650px) {
  .decision-clock {
    width: 29px;
    height: 29px;
    left: calc(100% + 3px);
    top: 12px;
  }
  .decision-clock b {
    font-size: var(--text-sm);
  }
  .direction-arrow {
    font-size: var(--text-md);
    left: -12px;
    top: 5px;
  }
  .self {
    left: -34px;
  }
  .self .direction-arrow {
    right: -12px;
  }
}
</style>
