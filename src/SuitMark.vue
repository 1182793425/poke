<script setup>
defineProps({ suit: Number })
</script>
<template>
  <svg
    class="suit-mark"
    viewBox="0 0 48 48"
    aria-hidden="true"
    fill="none"
    stroke="currentColor"
    stroke-width="2.4"
    stroke-linecap="round"
    stroke-linejoin="round"
  >
    <g v-if="suit === 0">
      <path d="M24 5 41 22 24 42 7 22Z" />
      <path d="m7 22 17 5 17-5M24 5v22l-7-13h14l-7 13v15" />
      <path class="suit-detail" d="M4 7v8M0 11h8M40 34v10M35 39h10" />
    </g>
    <g v-else-if="suit === 2">
      <path
        d="M24 43V22M24 32C7 32 5 20 7 8c14 0 21 9 17 24ZM24 27C23 12 33 5 43 6c2 12-4 22-19 21Z"
      />
      <path d="M24 32 12 16M24 27 36 13" />
      <path class="suit-detail" d="M16 43h16M12 8l3 9-8 1M42 13l-8 1 1-8" />
    </g>
    <g v-else-if="suit === 3">
      <path d="M24 4C20 13 8 22 8 31a16 16 0 0 0 32 0C40 22 28 13 24 4Z" />
      <path d="M11 30q7-7 13 0t13 0M14 36q5-5 10 0t10 0" />
      <path class="suit-detail" d="M20 17q-8 9-8 13" />
    </g>
    <g v-else>
      <path
        d="M25 3c4 14 14 15 14 28a15 15 0 0 1-30 0c0-7 4-12 9-17-1 8 2 10 4 11 4-7 6-12 3-22Z"
      />
      <path d="M25 25c-2 6-8 9-6 15 2 4 10 4 12 0 2-5-3-9-6-15Z" />
      <path class="suit-detail" d="M5 19 3 24M42 17l3 5" />
    </g>
  </svg>
</template>
