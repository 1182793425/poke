<script setup>
import { computed, ref, onUnmounted } from 'vue'
import SuitMark from './SuitMark.vue'
import { cardTheme, cardThemes, cardElements } from './shared/themes.js'
const artwork = computed(() => cardThemes.find((t) => t.id === cardTheme.value) || cardThemes[0])
const props = defineProps({ card: Object, back: Boolean, small: Boolean, selected: Boolean })
const morphing = ref(false),
  priorFace = ref(null)
const card = computed(() => (morphing.value ? priorFace.value : props.card))
const back = computed(() => (morphing.value ? !priorFace.value : props.back))
let morphTimer
function endMorph() {
  clearTimeout(morphTimer)
  morphing.value = false
}
function beginMorph(event) {
  endMorph()
  priorFace.value = event.detail.before || null
  morphing.value = true
  morphTimer = setTimeout(() => {
    morphing.value = false
  }, event.detail.duration / 2)
}
onUnmounted(endMorph)
const elements = cardElements
</script>
<template>
  <div
    class="playing-card rune-tile"
    @rune-morph="beginMorph"
    @rune-morph-end="endMorph"
    :class="{ back, small, selected, ['element-' + card?.suit]: !back && !!card }"
    :aria-label="
      back
        ? '封印符文'
        : card
          ? `${card.rank} · ${elements[card.suit].name} ${elements[card.suit].icon}`
          : '待揭示符文'
    "
  >
    <span v-if="back" class="rune-seal">{{ artwork.seal }}</span
    ><template v-else-if="card"
      ><i class="element-frame" aria-hidden="true"></i
      ><span class="rune-element"><SuitMark :suit="card.suit" /></span
      ><strong class="rune-value">{{ card.rank }}</strong
      ><small class="rune-name">{{ elements[card.suit].name }}</small></template
    ><span v-else class="empty-card">＋</span>
  </div>
</template>
