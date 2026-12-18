<script setup>
import Card from '../../Card.vue'
defineProps({ result: Object, playerName: String, face: Function, displayText: Function })
const emit = defineEmits(['close'])
</script>
<template>
  <Teleport to="body">
    <div class="private-result-shade private-intel-modal">
      <section
        class="private-result-dialog"
        role="dialog"
        aria-modal="true"
        aria-label="私人技能结果"
      >
        <button class="close" aria-label="关闭私人技能结果" @click="emit('close')">×</button>
        <span>仅你可见 · 私人技能结果</span>
        <h2>{{ playerName }} 的符文</h2>
        <div class="private-intel-body">
          <div class="private-reveal-card"><Card :card="result.card" /></div>
          <div class="private-intel-description">
            <strong>{{ face(result.card) }}</strong>
            <p>{{ displayText(result.note) }}</p>
            <small>结果已保存在情报中；新刷新符文后，这条情报可能过期。</small>
          </div>
        </div>
        <button class="gold" @click="emit('close')">已看清 · 继续</button>
      </section>
    </div>
  </Teleport>
</template>
