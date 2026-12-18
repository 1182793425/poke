<script setup>
import MessageNotice from '../../shared/MessageNotice.vue'
import { ref, watch, onUnmounted } from 'vue'
const props = defineProps({ user: Object, token: String, busy: Boolean })
const emit = defineEmits(['update', 'login'])
const opened = ref(false),
  amount = ref(0),
  saving = ref(false),
  error = ref('')
let request
function open() {
  if (!props.token) {
    emit('login')
    return
  }
  amount.value = props.user?.balance || 0
  error.value = ''
  opened.value = true
}
function close() {
  if (!saving.value) opened.value = false
}
async function save() {
  if (saving.value) return
  const balance = Number(amount.value)
  if (
    String(amount.value).trim() === '' ||
    !Number.isFinite(balance) ||
    balance < 0 ||
    balance > Number.MAX_SAFE_INTEGER
  ) {
    error.value = '请输入有效的非负积分数值'
    return
  }
  const token = props.token
  if (!token) return
  saving.value = true
  error.value = ''
  request = new AbortController()
  try {
    const r = await fetch('/api/me/balance', {
      method: 'POST',
      headers: { Authorization: 'Bearer ' + token, 'Content-Type': 'application/json' },
      body: JSON.stringify({ balance }),
      signal: request.signal,
    })
    const data = await r.json()
    if (token !== props.token || request.signal.aborted) return
    if (!r.ok) throw Error(data.error || '积分修改失败')
    emit('update', data)
    opened.value = false
  } catch (e) {
    if (e.name !== 'AbortError') error.value = e.message
  } finally {
    saving.value = false
  }
}
watch(
  () => props.token,
  () => {
    request?.abort()
    opened.value = false
    error.value = ''
  },
)
onUnmounted(() => request?.abort())
</script>
<template>
  <button :disabled="busy" @click="open">修改积分</button>
  <Teleport to="body">
    <div v-if="opened" class="modal-shade" @click.self="close" @keydown.esc="close">
      <form
        class="dialog balance-editor-dialog"
        role="dialog"
        aria-modal="true"
        aria-label="修改可用积分"
        @submit.prevent="save"
      >
        <button
          type="button"
          class="close"
          aria-label="关闭修改积分"
          :disabled="saving"
          @click="close"
        >
          ×
        </button>
        <h2>修改可用积分</h2>
        <label
          >可用积分<input
            v-model="amount"
            type="number"
            min="0"
            step="any"
            :max="Number.MAX_SAFE_INTEGER"
            :disabled="saving"
            aria-label="新的可用积分"
            required
        /></label>
        <MessageNotice :text="error" type="error" />
        <div class="button-row">
          <button type="button" :disabled="saving" @click="close">取消</button
          ><button class="gold" :disabled="saving">{{ saving ? '保存中…' : '保存' }}</button>
        </div>
      </form>
    </div>
  </Teleport>
</template>
