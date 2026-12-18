<script setup>
import catalog from './index.js'
import SkillArt from './SkillArt.vue'
defineProps({ kind: String, cost: Number })
</script>
<template>
  <div class="skill-card-face" :data-skill-kind="kind">
    <span class="skill-cost" :aria-label="'消耗 ' + (cost ?? catalog[kind]?.cost)">{{
      cost ?? catalog[kind]?.cost
    }}</span>
    <div class="skill-face-content">
      <SkillArt :kind="kind" /><b>{{ catalog[kind]?.name }}</b>
    </div>
  </div>
</template>
