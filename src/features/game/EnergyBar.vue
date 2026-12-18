<script setup>
defineProps({ value: Number })
</script>
<template>
  <div class="energy-meter" :aria-label="`技能能量 ${value} / 15`">
    <b>✦ {{ value }}<small>/15</small></b>
    <div class="energy-track">
      <span
        class="energy-fill"
        :style="{ width: (Math.max(0, Math.min(15, value || 0)) / 15) * 100 + '%' }"
      ></span
      ><i v-for="n in 15" :key="n" />
    </div>
  </div>
</template>
<style scoped>
.energy-meter {
  display: flex;
  align-items: center;
  gap: 8px;
  min-width: 160px;
  color: var(--color-text);
}
.energy-meter b {
  font-size: var(--text-lg);
  color: var(--color-text);
  text-shadow: 0 2px 4px var(--color-panel);
}
.energy-meter small {
  font-size: var(--text-sm);
}
.energy-meter > div {
  display: flex;
  gap: 3px;
  flex: 1;
  height: 20px;
  padding: 3px;
  background: var(--color-panel);
  border: 1px solid var(--color-muted);
  border-radius: var(--radius-ui);
}
.energy-meter i {
  flex: 1;
  border-radius: var(--radius-ui);
  background: var(--color-panel);
}
.energy-meter i.filled {
  background: linear-gradient(var(--color-text), var(--color-panel));
  box-shadow: 0 0 5px color-mix(in srgb, var(--color-muted) 53.33%, transparent);
  transition: background 0.25s;
}
@media (max-width: 650px) {
  .energy-meter {
    min-width: 130px;
  }
  .energy-meter b {
    font-size: var(--text-md);
  }
}
.energy-track {
  position: relative;
  overflow: hidden;
}
.energy-track .energy-fill {
  position: absolute;
  inset: 0 auto 0 0;
  background: linear-gradient(90deg, var(--color-panel), var(--color-muted), var(--color-accent));
  transition: width 650ms cubic-bezier(0.22, 0.8, 0.25, 1);
  box-shadow: 0 0 16px var(--color-muted);
}
.energy-track i {
  z-index: 1;
  background: transparent;
  border-right: 1px solid color-mix(in srgb, var(--color-panel) 40%, transparent);
}
</style>
