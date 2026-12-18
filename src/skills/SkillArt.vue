<script setup>
defineProps({ kind: String })
const paths = {
  flow_block: ['M24 4C19 15 10 23 10 31a14 14 0 0 0 28 0C38 23 29 15 24 4Z', 'M7 41 41 7'],
  siphon: ['M8 4v32m-5-6 5 6 5-6M40 44V12m-5 6 5-6 5 6', 'M20 12h8v24h-8Z'],
  skill_limit: ['M10 7h28v34H10Z', 'M24 17v16M19 21l5-4M17 11h14'],
  combo_tax: ['M7 8h34v32H7Z', 'M14 17h9m-4-4v8M28 24h8m-4-4v8M13 33h22'],
  rollback: ['M10 16V6m0 10h10M10 16a17 17 0 1 1-2 20', 'M24 14v12l-8 5'],
  steal: ['M6 27h20l-7-7m7 7-7 7', 'M28 6h14v24H28Z'],
  rank: ['M9 6h30v36H9Z', 'M17 17h14M17 24h14M24 10v28'],
  board_refresh: ['M8 12h32v25H8Z', 'M10 8V3m0 5h6M38 40v5m0-5h-6', 'M16 20h16M16 28h16'],
  swap: ['M7 16h34l-8-8M41 32H7l8 8', 'M24 10v28'],
  counter: ['M38 17H13l8-8M13 17l8 8', 'M10 33h25l-8 8m8-8-8-8'],
  disguise: ['M6 14q18-8 36 0l-3 18-15 10L9 32Z', 'M12 22l8 3m8 0 8-3M20 33h8'],
  exchange: ['M5 16h36l-9-9M41 32H5l9 9', 'm5 16 9 9m27 7-9-9'],
  peek: ['M3 24Q24 2 45 24 24 46 3 24Z', 'M31 24a7 7 0 1 1-14 0 7 7 0 0 1 14 0Z'],
  random: ['M10 13V5M10 13h9M10 13a17 17 0 1 1-2 23', 'M21 19h9v10h-9Z'],
  suit: [
    'm24 4 8 12-8 8-8-8Z',
    'm24 24 8 8-8 12-8-12Z',
    'M4 24l12-8 8 8-8 8ZM24 24l8-8 12 8-12 8Z',
  ],
  ward: ['M24 4 41 10v14q0 12-17 20Q7 36 7 24V10Z', 'M24 14v19M15 24h18'],
  draw: ['M8 12h22v30H8Z', 'M18 6h22v30h-6', 'M14 27h10m-5-5v10'],
  disarm: ['M5 17h38M5 34h12m14 0h12M10 17v17m28-17v17', 'm26 12-9 12 13 2-9 15'],
  aegis: ['m24 3 18 11v20L24 45 6 34V14Z', 'm24 12 4 8 9 4-9 4-4 8-4-8-9-4 9-4Z'],
}
</script>
<template>
  <svg
    class="skill-emblem"
    viewBox="0 0 48 48"
    aria-hidden="true"
    fill="none"
    stroke="currentColor"
    stroke-width="2"
    stroke-linecap="round"
    stroke-linejoin="round"
  >
    <path v-for="(d, i) in paths[kind] || paths.aegis" :key="i" :d="d" />
  </svg>
</template>
