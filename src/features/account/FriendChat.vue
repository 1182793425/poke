<script setup>
import MessageNotice from '../../shared/MessageNotice.vue'
import { ref, watch, onUnmounted } from 'vue'
import { subscribeLive } from '../../shared/live.js'
const emit = defineEmits(['profile'])
const props = defineProps({ token: String, friend: Object })
const messages = ref([]),
  text = ref(''),
  error = ref(''),
  sending = ref(false)
let generation = 0
let stopLive = () => {}
const pending = new Set(),
  queued = new Set()
async function load(body) {
  const current = generation,
    token = props.token,
    id = props.friend?.id
  if (!id || !token) return
  const key = token + id + (body ? 'POST' : 'GET')
  if (pending.has(key)) {
    if (!body) queued.add(key)
    return
  }
  pending.add(key)
  try {
    const r = await fetch('/api/chats' + (body ? '' : '?userId=' + encodeURIComponent(id)), {
      method: body ? 'POST' : 'GET',
      headers: { 'Content-Type': 'application/json', Authorization: 'Bearer ' + token },
      ...(body ? { body: JSON.stringify({ userId: id, text: body }) } : {}),
    })
    const d = await r.json()
    if (current !== generation || token !== props.token) return
    if (!r.ok) throw Error(d.error)
    messages.value = d.messages
    if (body && text.value === body) text.value = ''
    error.value = ''
  } catch (e) {
    if (current === generation) error.value = e.message
  } finally {
    pending.delete(key)
    if (!body && queued.delete(key) && current === generation) load()
  }
}
async function send() {
  if (sending.value || !text.value.trim()) return
  sending.value = true
  const current = generation
  await load(text.value)
  if (current === generation) sending.value = false
}
watch(
  () => [props.friend?.id, props.token],
  () => {
    generation++
    messages.value = []
    text.value = ''
    error.value = ''
    sending.value = false
    stopLive()
    load()
    stopLive = subscribeLive(props.token, 'social', {}, () => load())
  },
  { immediate: true },
)
onUnmounted(() => {
  generation++
  stopLive()
})
</script>
<template>
  <section class="friend-chat" aria-label="好友聊天">
    <small>消息于北京时间 00:00 清空。</small>
    <MessageNotice :text="error" type="error" />
    <div class="chat-messages">
      <p v-if="!messages.length">今天还没有消息。</p>
      <article v-for="m in messages" :key="m.id" :class="{ mine: m.from !== friend.id }">
        <div class="message-meta">
          <button
            v-if="m.from === friend.id"
            class="message-name"
            @click="emit('profile', friend.id)"
          >
            {{ friend.name }}</button
          ><span v-else>我</span><time>{{ new Date(m.time).toLocaleTimeString('zh-CN') }}</time>
        </div>
        <p>{{ m.text }}</p>
      </article>
    </div>
    <form @submit.prevent="send">
      <input
        v-model="text"
        maxlength="300"
        aria-label="好友消息"
        placeholder="给好友发消息"
      /><button :disabled="sending || !text.trim()">发送</button>
    </form>
  </section>
</template>
