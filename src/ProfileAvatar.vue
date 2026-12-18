<script setup>
defineProps({ index: { type: Number, default: 0 }, size: { type: Number, default: 44 } })
const icons = [
  '🦊',
  '🐼',
  '🐱',
  '🐯',
  '🐻',
  '🐰',
  '🐸',
  '🦁',
  '🐨',
  '🐵',
  '🦉',
  '🐧',
  '🐲',
  '🦄',
  '🐶',
  '🐹',
]
const colors = [
  '#fae2bd',
  '#d5edf3',
  '#f8dce7',
  '#ffe9b1',
  '#e8d8c8',
  '#e8ddf8',
  '#d9efcb',
  '#ffe2ae',
]
</script>
<template>
  <span
    class="preset-avatar"
    :style="{
      width: size + 'px',
      height: size + 'px',
      fontSize: size * 0.62 + 'px',
      background: colors[index % colors.length],
    }"
    role="img"
    :aria-label="'预设头像 ' + (index + 1)"
    >{{ icons[index % 16] }}</span
  >
</template>
