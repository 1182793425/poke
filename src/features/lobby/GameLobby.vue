<script setup>
import MessageNotice from '../../shared/MessageNotice.vue'
import { ref, watch, onUnmounted } from 'vue'
import { subscribeLive } from '../../shared/live.js'
import ProfileAvatar from '../../ProfileAvatar.vue'
import MatchSettings from '../../MatchSettings.vue'
import BalanceEditor from './BalanceEditor.vue'
const props = defineProps({ user: Object, token: String, busy: Boolean })
const emit = defineEmits(['create', 'join', 'account', 'update', 'boards'])
const rooms = ref([]),
  invitations = ref([]),
  query = ref(''),
  type = ref(''),
  mode = ref(''),
  error = ref(''),
  creating = ref(false),
  joining = ref(null),
  password = ref(''),
  code = ref('')
const config = ref({
  roomName: '欢乐小队',
  type: 'custom',
  public: true,
  password: '',
  startingChips: 1000,
  minimumBet: 10,
  actionSeconds: 60,
  gameplay: 'skills',
  rules: { mode: 'rounds', rounds: 5, target: 2000, minutes: 30 },
})
let generation = 0
let refreshing = false,
  queued = false
async function refresh() {
  if (refreshing) {
    queued = true
    return
  }
  const current = ++generation,
    token = props.token
  if (!token) {
    rooms.value = []
    invitations.value = []
    return
  }
  refreshing = true
  try {
    const headers = { Authorization: 'Bearer ' + token }
    const results = await Promise.all([
      fetch(
        '/api/rooms?' + new URLSearchParams({ q: query.value, type: type.value, mode: mode.value }),
        { headers },
      ),
      fetch('/api/invitations', { headers }),
    ])
    const values = await Promise.all(results.map((r) => r.json()))
    if (current !== generation || token !== props.token) return
    if (results.some((r) => !r.ok))
      throw Error(values.find((v) => v.error)?.error || '大厅读取失败')
    rooms.value = values[0]
    invitations.value = values[1]
    error.value = ''
  } catch (e) {
    if (current === generation) error.value = e.message
  } finally {
    refreshing = false
    if (queued) {
      queued = false
      refresh()
    }
  }
}
watch(() => [props.token, query.value, type.value, mode.value], refresh, { immediate: true })
let stopLobby = () => {},
  stopSocial = () => {}
watch(
  () => props.token,
  (token) => {
    stopLobby()
    stopSocial()
    stopLobby = subscribeLive(token, 'lobby', {}, refresh)
    stopSocial = subscribeLive(token, 'social', {}, refresh)
  },
  { immediate: true },
)
onUnmounted(() => {
  generation++
  stopLobby()
  stopSocial()
})
function create(quick = false) {
  if (!props.token) {
    emit('account', 'profile')
    return
  }
  emit('create', {
    ...config.value,
    type: quick ? 'bot' : config.value.type,
    public: quick ? false : config.value.public,
    quick,
  })
}
function join(room) {
  if (room.locked) {
    joining.value = room
    password.value = ''
    return
  }
  emit('join', { id: room.id })
}
</script>
<template>
  <section class="game-lobby">
    <div class="lobby-portals">
      <button class="practice-portal" :disabled="busy" @click="create(true)">
        <span>✦</span><b>人机场</b><small>与四位人机练习 · 可暂停 / 模拟</small></button
      ><button :disabled="busy" @click="creating = true">
        <span>＋</span><b>自定义开房</b><small>房名、玩法、起注、密码自由设定</small></button
      ><button @click="emit('account', 'friends')">
        <span>☏</span><b>好友</b><small>查看主页 · 当日聊天 · 房间邀请</small>
      </button>
    </div>
    <div v-if="invitations.length" class="lobby-invites">
      <button
        v-for="i in invitations"
        :key="i.id"
        :disabled="busy"
        @click="emit('join', { id: i.room, invitation: i.id })"
      >
        {{ i.name }} · 接受邀请 →
      </button>
    </div>
    <section class="room-directory">
      <header>
        <h3>公开房间</h3>
        <div class="lobby-directory-actions">
          <button @click="emit('boards')">棋类／观战</button>
          <BalanceEditor
            :user="user"
            :token="token"
            :busy="busy"
            @update="emit('update', $event)"
            @login="emit('account', 'profile')"
          /><button @click="refresh">刷新</button>
        </div>
      </header>
      <div class="room-filters">
        <input v-model="query" aria-label="搜索房间" placeholder="搜索房名" /><select
          v-model="type"
          aria-label="房间类型"
        >
          <option value="">全部房型</option>
          <option value="free">自由场</option>
          <option value="custom">自定义房间</option></select
        ><select v-model="mode" aria-label="筛选玩法">
          <option value="">全部玩法</option>
          <option value="skills">技能对战</option>
          <option value="classic">基础组合</option>
        </select>
      </div>
      <MessageNotice :text="error" type="error" />
      <p v-if="!rooms.length" class="empty-rooms">
        {{ token ? '暂无符合条件的房间。' : '登录后查看公开房间。' }}
      </p>
      <div class="room-grid">
        <article v-for="r in rooms" :key="r.id">
          <div>
            <h4>{{ r.locked ? '🔒 ' : '' }}{{ r.name }}</h4>
            <small
              >{{ r.id }} · {{ r.players }} / {{ r.capacity }} 人 ·
              {{ r.gameplay === 'classic' ? '基础组合' : '技能对战' }}</small
            >
          </div>
          <p>
            入场 <b>{{ r.startingChips }}</b> · 起注 <b>{{ r.minimumBet }}</b> ·
            {{ r.actionSeconds }} 秒
          </p>
          <button :disabled="busy" @click="join(r)">加入房间 →</button>
        </article>
      </div>
      <form
        class="join-code"
        @submit.prevent="
          ($event) => {
            joining = { id: code.trim().toLowerCase() }
            password = ''
          }
        "
      >
        <input
          v-model="code"
          maxlength="6"
          placeholder="或输入6位房间号"
          aria-label="房间码"
        /><button :disabled="busy || code.length !== 6">凭房间号加入</button>
      </form>
    </section>
    <small class="lobby-footnote">开发测试原型 · 积分仅供游戏，不可充值、提现或兑换。</small>
    <Teleport to="body"
      ><div v-if="creating" class="modal-shade" @click.self="creating = false">
        <form
          class="dialog room-create-dialog"
          role="dialog"
          aria-label="自定义开房"
          @submit.prevent="create(false)"
        >
          <button class="close" type="button" @click="creating = false">×</button>
          <h2>创建房间</h2>
          <label>房间名称<input v-model="config.roomName" maxlength="30" required /></label>
          <div class="room-option-row">
            <label
              >房型<select v-model="config.type">
                <option value="custom">自定义房间</option>
                <option value="free">自由场</option>
              </select></label
            >
            <label
              >玩法<select v-model="config.gameplay">
                <option value="skills">技能对战</option>
                <option value="classic">基础组合（不发技能）</option>
              </select></label
            ><label
              >房间可见性<select v-model="config.public">
                <option :value="true">公开 · 大厅可见</option>
                <option :value="false">私密 · 凭房号或邀请加入</option>
              </select></label
            >
          </div>
          <label
            >密码（可选）<input
              v-model="config.password"
              maxlength="64"
              type="password"
              autocomplete="new-password"
              placeholder="留空则不需要密码" /></label
          ><MatchSettings
            v-model:chips="config.startingChips"
            v-model:minimum="config.minimumBet"
            v-model:seconds="config.actionSeconds"
            v-model:rules="config.rules"
          /><button class="gold" :disabled="busy">创建房间</button>
        </form>
      </div>
      <div v-if="joining" class="modal-shade" @click.self="joining = null">
        <form
          class="dialog join-room-dialog"
          @submit.prevent="emit('join', { id: joining.id, password })"
        >
          <button class="close" type="button" @click="joining = null">×</button>
          <h2>加入 {{ joining.name || joining.id }}</h2>
          <label
            >房间密码<input
              v-model="password"
              type="password"
              placeholder="无密码房间可直接加入"
              aria-label="房间密码" /></label
          ><button class="gold" :disabled="busy">加入</button>
        </form>
      </div></Teleport
    >
  </section>
</template>
