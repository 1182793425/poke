<script setup>
import MessageNotice from './shared/MessageNotice.vue'
import { ref, watch, onUnmounted, nextTick } from 'vue'
import ProfileAvatar from './ProfileAvatar.vue'
import FriendChat from './features/account/FriendChat.vue'
import { useAccountHub } from './features/account/useAccountHub.js'
const props = defineProps({
  token: String,
  user: Object,
  inMatch: Boolean,
  roomId: String,
  overlay: Boolean,
  knownFriends: Array,
})
const emit = defineEmits(['auth', 'update', 'logout', 'close', 'relationships'])
const {
  opened,
  tab,
  register,
  username,
  password,
  nickname,
  signature,
  avatar,
  error,
  busy,
  query,
  found,
  friends,
  requests,
  viewed,
  message,
  subject,
  loading,
  display,
  stats,
  tabs,
  average,
  open,
  openPlayer,
  close: closeHub,
  save,
  search,
  friend,
  visit,
  logout,
  authenticate,
  invite,
} = useAccountHub(props, emit)
const friendProfile = ref(null)
async function openFriendProfile(id) {
  await nextTick()
  friendProfile.value?.openPlayer(id)
}
function close() {
  friendProfile.value?.close()
  closeHub()
  emit('close')
}
const chatting = ref(null)
const removeConfirm = ref(false)
const copyStatus = ref('')
let copyTimer
async function copyPlayerId() {
  const id = display.value?.id
  if (!id) return
  clearTimeout(copyTimer)
  try {
    await navigator.clipboard.writeText(String(id))
    copyStatus.value = 'ID 已复制'
  } catch {
    copyStatus.value = '复制失败，请重试'
  }
  copyTimer = setTimeout(() => {
    copyStatus.value = ''
  }, 2500)
}
watch(
  () => display.value?.id,
  () => {
    clearTimeout(copyTimer)
    copyStatus.value = ''
  },
)
onUnmounted(() => clearTimeout(copyTimer))

watch(
  () => [props.token, opened.value, subject.value],
  () => {
    chatting.value = null
  },
)
defineExpose({ open, openPlayer, close })
</script>
<template>
  <button
    v-if="!overlay"
    class="account-entry"
    :aria-label="user ? '玩家中心' : '注册 / 登录'"
    @click="open()"
  >
    <ProfileAvatar :index="user?.avatar || 0" :size="44" /></button
  ><Teleport to="body"
    ><div
      v-if="opened"
      :class="['modal-shade account-shade', { 'friend-profile-overlay': overlay }]"
      @click.self="close"
    >
      <section
        :class="['account-dialog', { 'friends-page': token && tab === 'friends' }]"
        :data-account-tab="token ? tab : 'login'"
        role="dialog"
        aria-modal="true"
        :aria-label="token ? '玩家中心' : '账号登录'"
      >
        <button class="close" aria-label="关闭玩家中心" @click="close">
          <svg
            viewBox="0 0 24 24"
            aria-hidden="true"
            fill="none"
            stroke="currentColor"
            stroke-width="2"
            stroke-linecap="round"
          >
            <path d="m6 6 12 12M18 6 6 18" />
          </svg>
        </button>
        <MessageNotice :text="error" type="error" />
        <MessageNotice :text="message" type="success" />
        <template v-if="!token"
          ><h2>{{ register ? '创建游戏账号' : '欢迎回来' }}</h2>
          <p class="subtle">注册获得 100000 游戏积分 · 无充值或兑换</p>
          <form @submit.prevent="authenticate">
            <label
              >账号<input
                v-model="username"
                autocomplete="username"
                minlength="3"
                maxlength="32"
                required
                placeholder="字母、数字、下划线，3–32位" /></label
            ><label
              >密码<input
                v-model="password"
                type="password"
                :autocomplete="register ? 'new-password' : 'current-password'"
                minlength="8"
                maxlength="128"
                required
                placeholder="至少8位" /></label
            ><template v-if="register"
              ><label
                >玩家名称<input v-model="nickname" maxlength="20" placeholder="最多20字"
              /></label>
              <div class="avatar-options" role="group" aria-label="选择头像" tabindex="0">
                <button
                  v-for="i in 16"
                  :key="i"
                  type="button"
                  :class="{ chosen: avatar === i - 1 }"
                  :aria-label="'选择头像 ' + i"
                  @click="avatar = i - 1"
                >
                  <ProfileAvatar :index="i - 1" :size="38" />
                </button></div></template
            ><button class="gold account-submit" :disabled="busy">
              {{ register ? '注册' : '登录' }}
            </button>
          </form>
          <button class="link-button" @click="register = !register">
            {{ register ? '已有账号，去登录' : '没有账号，创建一个' }}
          </button></template
        >
        <template v-else
          ><nav class="account-tabs">
            <button
              v-for="(label, key) in tabs"
              :key="key"
              :class="{ active: tab === key }"
              :aria-pressed="tab === key"
              @click="subject ? (tab = key) : open(key)"
            >
              {{ label }}
            </button>
          </nav>
          <div class="account-content">
            <p v-if="loading" role="status">正在载入该玩家资料…</p>
            <template v-if="tab === 'profile' && !loading"
              ><header class="profile-hero">
                <ProfileAvatar :index="display?.avatar || 0" :size="76" />
                <div>
                  <h2>{{ display?.name }}</h2>
                  <span class="rank-badge">{{ display?.level }}</span>
                  <div class="profile-identifiers">
                    <button
                      class="copy-player-id"
                      type="button"
                      :title="display?.id"
                      aria-label="复制完整玩家ID"
                      @click="copyPlayerId"
                    >
                      <span class="player-id-label">ID</span
                      ><span class="player-id-value">{{ display?.id }}</span
                      ><span aria-hidden="true">⧉</span></button
                    ><MessageNotice :text="copyStatus" type="success" />
                  </div>
                  <p>{{ display?.signature || '这位玩家还没留下签名。' }}</p>
                </div>
              </header>
              <div class="profile-points">
                <article>
                  <span>可用积分</span><b>{{ display?.balance || 0 }}</b>
                </article>
                <template v-if="display?.locked"
                  ><article>
                    <span>比赛中积分</span><b>{{ display.locked }}</b>
                  </article>
                  <article>
                    <span>总积分</span><b>{{ display.total }}</b>
                  </article></template
                >
              </div>
              <div class="profile-metrics">
                <article>
                  <b>{{ stats.matches || 0 }}</b
                  ><span>完成比赛</span>
                </article>
                <article>
                  <b>{{
                    stats.rounds ? (((stats.wins || 0) / stats.rounds) * 100).toFixed(1) + '%' : '—'
                  }}</b
                  ><span>对局胜率</span>
                </article>
                <article>
                  <b>{{ average((stats.thinkMillis || 0) / 1000, stats.decisions) }} 秒</b
                  ><span>平均思考时间</span>
                </article>
                <article>
                  <b>{{ average((stats.gain || 0) - (stats.loss || 0), stats.matches) }}</b
                  ><span>每场平均积分变化</span>
                </article>
              </div>
              <button
                v-if="viewed && !friends.some((f) => f.id === viewed.id)"
                :disabled="busy"
                @click="friend(viewed.id, 'request')"
              >
                添加好友</button
              ><button
                v-if="viewed && friends.some((f) => f.id === viewed.id)"
                @click="removeConfirm = true"
              >
                删除好友</button
              ><small class="subtle"
                >统计来自已结算比赛；退出比赛也会记录。积分等级依据可用积分与比赛中资产合计动态显示。</small
              ></template
            >
            <template v-else-if="tab === 'edit'"
              ><div class="profile-edit-grid">
                <div class="profile-edit-fields">
                  <label>玩家名称<input v-model="nickname" maxlength="20" /></label
                  ><label
                    >个性签名<textarea
                      v-model="signature"
                      maxlength="80"
                      rows="2"
                      placeholder="写点自己的风格，最多80字"
                    ></textarea>
                  </label>
                </div>
                <section class="profile-avatar-picker">
                  <p>头像</p>
                  <div class="avatar-options" role="group" aria-label="选择头像" tabindex="0">
                    <button
                      v-for="i in 16"
                      :key="i"
                      :class="{ chosen: avatar === i - 1 }"
                      :aria-label="'选择头像 ' + i"
                      @click="avatar = i - 1"
                    >
                      <ProfileAvatar :index="i - 1" :size="38" />
                    </button>
                  </div>
                </section>
                <div class="button-row">
                  <button class="gold" :disabled="busy" @click="save">保存资料</button
                  ><button class="link-button" :disabled="inMatch" @click="logout">
                    {{ inMatch ? '请先离开比赛再退出账号' : '退出账号' }}
                  </button>
                </div>
              </div></template
            >
            <template v-else-if="tab === 'friends'">
              <div class="friends-workspace">
                <aside class="friends-sidebar">
                  <form class="friend-search" @submit.prevent="search">
                    <input
                      v-model="query"
                      placeholder="搜索昵称、账号或完整ID"
                      aria-label="搜索玩家"
                    /><button :disabled="busy || !query.trim()">搜索</button>
                  </form>
                  <div v-for="u in found" :key="u.id" class="friend-row">
                    <button class="friend-person" @click="openFriendProfile(u.id)">
                      <ProfileAvatar :index="u.avatar" :size="36" /><span class="friend-person-info"
                        ><b>{{ u.name }}</b
                        ><small>{{ u.level }}</small></span
                      ></button
                    ><button
                      :disabled="busy || friends.some((f) => f.id === u.id)"
                      @click="friend(u.id, 'request')"
                    >
                      添加好友
                    </button>
                  </div>
                  <h3>收到的申请 · {{ requests.length }}</h3>
                  <div v-for="u in requests" :key="u.id" class="friend-row">
                    <button class="friend-person" @click="openFriendProfile(u.id)">
                      <ProfileAvatar :index="u.avatar" :size="36" /><span class="friend-person-info"
                        ><b>{{ u.name }}</b></span
                      ></button
                    ><button :disabled="busy" @click="friend(u.id, 'accept')">接受</button
                    ><button :disabled="busy" @click="friend(u.id, 'decline')">忽略</button>
                  </div>
                  <h3>我的好友 · {{ friends.length }}</h3>
                  <p v-if="!friends.length" class="subtle">
                    搜索玩家并发送好友申请，对方接受后显示在这里。
                  </p>
                  <div
                    v-for="u in friends"
                    :key="u.id"
                    class="friend-row"
                    :class="{ 'friend-row-selected': chatting?.id === u.id }"
                  >
                    <button class="friend-person" @click="chatting = u">
                      <ProfileAvatar :index="u.avatar" :size="36" /><span class="friend-person-info"
                        ><b>{{ u.name }}</b></span
                      ></button
                    ><button
                      v-if="roomId"
                      class="friend-invite"
                      :disabled="busy"
                      :aria-label="'邀请' + u.name + '入房'"
                      @click="invite(u.id)"
                    >
                      <svg
                        viewBox="0 0 24 24"
                        aria-hidden="true"
                        fill="none"
                        stroke="currentColor"
                        stroke-width="1.8"
                        stroke-linecap="round"
                        stroke-linejoin="round"
                      >
                        <path d="M14 4h6v16h-6M3 12h12m-4-4 4 4-4 4" /></svg
                      ><span>邀请</span>
                    </button>
                  </div>
                </aside>
                <div class="friends-conversation">
                  <p v-if="!chatting" class="conversation-empty">选择左侧好友，开始聊天</p>
                  <FriendChat
                    v-if="chatting && friends.some((f) => f.id === chatting.id)"
                    :key="token + chatting.id"
                    :token="token"
                    :friend="chatting"
                    @profile="openFriendProfile"
                  />
                </div></div
            ></template>
            <template v-else-if="tab === 'history'"
              ><h2>{{ display?.name }} · 历史战绩</h2>
              <p v-if="!display?.history?.length" class="subtle">
                完成比赛后，结算记录会保存在这里。
              </p>
              <article v-for="h in display?.history" :key="h.id" class="history-row">
                <div>
                  <b>房间 {{ h.room }}</b
                  ><small>{{ new Date(h.time).toLocaleString('zh-CN') }}</small>
                </div>
                <strong :class="{ positive: h.net >= 0 }"
                  >{{ h.net >= 0 ? '+' : '' }}{{ h.net }}</strong
                >
                <p>{{ h.reason }} · {{ h.wins }} 胜 / {{ h.rounds }} 局</p>
                <small
                  >入场 {{ h.entry }} · 离场 {{ h.exit }} · 对手
                  {{ h.opponents?.join('、') }}</small
                >
              </article></template
            >
          </div>
        </template>
      </section>
    </div>
    <div v-if="removeConfirm" class="modal-shade confirm-shade">
      <section class="dialog" role="alertdialog" aria-label="删除好友确认">
        <h2>删除这位好友？</h2>
        <p>删除后需要重新申请才能聊天。</p>
        <div class="button-row">
          <button
            :disabled="busy"
            @click="
              async () => {
                await friend(viewed.id, 'remove')
                removeConfirm = false
              }
            "
          >
            确认删除</button
          ><button @click="removeConfirm = false">取消</button>
        </div>
      </section>
    </div></Teleport
  >
  <AccountHub
    v-if="!overlay"
    ref="friendProfile"
    :token="token"
    :user="user"
    :in-match="inMatch"
    :room-id="roomId"
    :known-friends="friends"
    @relationships="friends = $event"
    overlay
    @update="emit('update', $event)"
  />
</template>
