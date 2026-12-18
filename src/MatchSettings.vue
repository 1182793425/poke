<script setup>
const props = defineProps({
  chips: Number,
  minimum: { type: Number, default: 10 },
  seconds: Number,
  rules: Object,
})
const emit = defineEmits(['update:minimum', 'update:chips', 'update:seconds', 'update:rules'])
const set = (key, value) => emit('update:rules', { ...props.rules, [key]: value })
</script>
<template>
  <div class="match-settings">
    <label
      >初始积分<input
        :value="chips"
        type="number"
        min="10"
        max="1000000"
        aria-label="初始积分"
        @input="emit('update:chips', Number($event.target.value))" /></label
    ><label
      >最小起注<input
        :value="minimum"
        type="number"
        min="1"
        :max="chips"
        aria-label="最小起注"
        @input="emit('update:minimum', Number($event.target.value))" /></label
    ><label
      >行动时间（秒）<input
        :value="seconds"
        type="number"
        min="15"
        max="300"
        aria-label="回合倒计时"
        @input="emit('update:seconds', Number($event.target.value))" /></label
    ><label class="match-mode"
      >比赛胜法<select
        :value="rules.mode"
        aria-label="比赛胜法"
        @change="set('mode', $event.target.value)"
      >
        <option value="rounds">完成指定局数</option>
        <option value="target">率先达到目标积分</option>
        <option value="bankrupt">有人输光后结算</option>
        <option value="duration">时间上限，当前局结束后结算</option>
      </select></label
    ><label v-if="rules.mode === 'rounds'"
      >比赛局数<input
        :value="rules.rounds"
        type="number"
        min="1"
        max="1000"
        aria-label="比赛局数"
        @input="set('rounds', Number($event.target.value))" /></label
    ><label v-if="rules.mode === 'target'"
      >目标积分<input
        :value="rules.target"
        type="number"
        :min="chips + 1"
        max="5000000"
        aria-label="目标积分"
        @input="set('target', Number($event.target.value))" /></label
    ><label v-if="rules.mode === 'duration'"
      >时间上限（分钟）<input
        :value="rules.minutes"
        type="number"
        min="1"
        max="1440"
        aria-label="时间上限"
        @input="set('minutes', Number($event.target.value))" /></label
    ><small class="match-setting-note">积分跨局保留；不足两人持有积分时提前结算。</small>
  </div>
</template>
