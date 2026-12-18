<script setup>
import { computed } from 'vue'
const props = defineProps({ seat: { type: Number, default: 0 } })
const colors = ['#5c8fe6', '#e985a0', '#6ca88e', '#a77ac8', '#e6a256']
const tone = computed(() => colors[props.seat % 5])
</script>
<template>
  <svg class="character" viewBox="0 0 140 150" aria-hidden="true">
    <defs>
      <linearGradient :id="'coat' + seat" x2="0" y2="1">
        <stop :stop-color="tone" />
        <stop offset="1" stop-color="#34303b" />
      </linearGradient>
    </defs>
    <ellipse cx="70" cy="145" rx="60" ry="18" fill="#34303b" opacity=".3" />
    <path d="M15 150 Q15 106 50 103 L90 103 Q125 106 125 150" :fill="`url(#coat${seat})`" />
    <path d="M54 97 L54 113 Q70 127 86 113 L86 97" fill="#efb38f" />
    <path d="M47 107 L70 124 L57 138 L40 111 M93 107 L70 124 L83 138 L100 111" fill="#fff1d2" />
    <path
      d="M32 59 Q24 12 69 12 Q114 11 109 61 L105 100 L36 100Z"
      :fill="seat === 1 ? '#34303b' : seat === 3 ? '#34303b' : '#34303b'"
    />
    <ellipse cx="33" cy="72" rx="8" ry="12" fill="#efb38f" />
    <ellipse cx="107" cy="72" rx="8" ry="12" fill="#efb38f" />
    <path d="M35 47 Q70 24 105 47 L103 79 Q100 108 70 113 Q40 108 37 79Z" fill="#efb38f" />
    <path d="M31 56 Q32 4 75 12 Q111 11 109 60 Q91 47 85 34 Q60 57 31 56" fill="#34303b" />
    <path
      d="M41 64 Q49 58 58 63 M82 63 Q91 58 99 65"
      fill="none"
      stroke="#34303b"
      stroke-width="4"
      stroke-linecap="round"
    />
    <ellipse cx="51" cy="73" rx="4" ry="6" fill="#34303b" />
    <ellipse cx="89" cy="73" rx="4" ry="6" fill="#34303b" />
    <circle cx="52" cy="71" r="1.4" fill="#fff1d2" />
    <circle cx="90" cy="71" r="1.4" fill="#fff1d2" />
    <path d="M68 75 L64 86 L73 87" fill="none" stroke="#efb38f" stroke-width="2" />
    <path
      d="M56 94 Q70 105 84 94"
      fill="#fff1d2"
      stroke="#efb38f"
      stroke-width="2"
      stroke-linejoin="round"
    />
    <ellipse cx="43" cy="87" rx="7" ry="4" fill="#efb38f" opacity=".5" />
    <ellipse cx="97" cy="87" rx="7" ry="4" fill="#efb38f" opacity=".5" />
    <template v-if="seat === 2">
      <g fill="none" stroke="#efb38f" stroke-width="3">
        <rect x="38" y="64" width="25" height="19" rx="6" />
        <rect x="77" y="64" width="25" height="19" rx="6" />
        <path d="M63 71H77" />
      </g>
      <path d="M58 99 Q70 116 82 99" fill="#34303b" />
    </template>
    <template v-if="seat === 1">
      <path d="M25 41 Q14 88 28 122 L41 99 L33 50 M105 41 Q127 91 110 124 L99 99" fill="#34303b" />
      <path d="M29 37 L15 22 L16 47Z M29 37 L46 21 L45 47Z" fill="#a0b3c8" />
      <circle cx="29" cy="37" r="5" fill="#fff1d2" />
    </template>
    <template v-if="seat === 3">
      <path d="M28 42 L40 9 L99 9 L113 43Z" fill="#34303b" />
      <path d="M22 42 Q70 30 118 42" stroke="#a0b3c8" stroke-width="8" stroke-linecap="round" />
    </template>
    <path
      v-if="seat === 4"
      d="M34 45 Q38 5 80 15 Q99 18 108 40 L95 29 L80 41 L69 26 L53 42Z"
      fill="#efb38f"
    />
    <circle cx="70" cy="139" r="3" fill="#efb38f" />
  </svg>
</template>
