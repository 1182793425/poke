import { ref, computed, watch, onUnmounted } from 'vue'
import { subscribeLive } from '../../shared/live.js'
import { requestScope } from '../../shared/requestScope.js'

export function useAccountHub(props, emit) {
  const opened = ref(false),
    tab = ref('profile'),
    register = ref(false),
    username = ref(''),
    password = ref(''),
    nickname = ref(''),
    signature = ref(''),
    avatar = ref(0),
    error = ref(''),
    busy = ref(false),
    query = ref(''),
    found = ref([]),
    friends = ref([...(props.knownFriends || [])]),
    requests = ref([]),
    viewed = ref(null),
    message = ref(''),
    subject = ref(''),
    loading = ref(false)
  watch(
    () => props.knownFriends,
    (value) => {
      if (value) friends.value = [...value]
    },
    { deep: true },
  )
  const scope = requestScope(),
    visitor = requestScope()
  const display = computed(() => (subject.value ? viewed.value : props.user))
  const stats = computed(() => display.value?.stats || {})
  const tabs = computed(() =>
    subject.value
      ? { profile: '玩家主页', history: '历史战绩' }
      : { profile: '玩家主页', edit: '个人资料', friends: '好友', history: '历史战绩' },
  )
  const average = (v, n) => (n ? Number((v / n).toFixed(1)) : '—')
  async function api(path, body) {
    const token = props.token
    const valid = scope.ticket()
    const r = await fetch('/api' + path, {
      method: body === undefined ? 'GET' : 'POST',
      headers: { 'Content-Type': 'application/json', Authorization: 'Bearer ' + (token || '') },
      ...(body === undefined ? {} : { body: JSON.stringify(body) }),
    })
    const d = await r.json()
    if (token !== props.token || !valid()) throw Error('页面已切换，请重新操作')
    if (!r.ok) throw Error(d.error || '请求失败')
    return d
  }
  let refreshQueued = false
  async function run(fn) {
    if (busy.value) return
    const valid = scope.ticket()
    busy.value = true
    error.value = ''
    message.value = ''
    try {
      await fn()
    } catch (e) {
      if (valid()) error.value = e.message
    } finally {
      if (valid()) {
        busy.value = false
        if (refreshQueued && opened.value) {
          refreshQueued = false
          refresh()
        }
      }
    }
  }
  function invalidate() {
    refreshQueued = false
    scope.invalidate()
    visitor.invalidate()
    busy.value = false
    loading.value = false
  }
  function close() {
    invalidate()
    opened.value = false
    subject.value = ''
    viewed.value = null
  }
  watch(
    () => props.token,
    () => {
      invalidate()
      subject.value = ''
      viewed.value = null
      friends.value = []
      requests.value = []
      found.value = []
      password.value = ''
      username.value = ''
      nickname.value = ''
      signature.value = ''
      avatar.value = 0
      query.value = ''
      message.value = ''
      error.value = ''
      tab.value = 'profile'
    },
  )
  function open(next = 'profile') {
    invalidate()
    opened.value = true
    tab.value = next
    subject.value = ''
    viewed.value = null
    nickname.value = props.user?.name || ''
    signature.value = props.user?.signature || ''
    avatar.value = props.user?.avatar || 0
    password.value = ''
    if (props.token) refresh()
  }
  async function refresh() {
    if (busy.value) {
      refreshQueued = true
      return
    }
    await run(async () => {
      const user = await api('/me')
      emit('update', user)
      const d = await api('/friends')
      friends.value = d.friends
      requests.value = d.requests
    })
  }
  async function authenticate() {
    await run(async () => {
      const d = await api('/auth/' + (register.value ? 'register' : 'login'), {
        username: username.value,
        password: password.value,
        name: nickname.value,
        avatar: avatar.value,
      })
      password.value = ''
      emit('auth', d)
      opened.value = false
    })
  }
  async function save() {
    if (subject.value) return
    await run(async () => {
      const d = await api('/me', {
        name: nickname.value,
        signature: signature.value,
        avatar: avatar.value,
      })
      emit('update', d)
      message.value = '资料已保存'
      tab.value = 'profile'
    })
  }
  async function search() {
    await run(async () => {
      found.value = await api('/users?q=' + encodeURIComponent(query.value))
    })
  }
  async function friend(userId, kind) {
    await run(async () => {
      const d = await api('/friends', { userId, kind })
      friends.value = d.friends
      requests.value = d.requests
      emit('relationships', d.friends)
      message.value = kind === 'request' ? '好友申请已发送' : '好友列表已更新'
    })
  }
  async function visit(id) {
    if (id === props.user?.id) {
      open()
      return
    }
    scope.invalidate()
    busy.value = false
    visitor.invalidate()
    const valid = visitor.ticket()
    subject.value = id
    viewed.value = null
    tab.value = 'profile'
    loading.value = true
    error.value = ''
    try {
      const d = await api('/users/' + id)
      if (valid() && subject.value === id) viewed.value = d
    } catch (e) {
      if (valid()) error.value = e.message
    } finally {
      if (valid()) loading.value = false
    }
  }
  async function invite(id) {
    await run(async () => {
      await api('/invitations', { userId: id, room: props.roomId })
      message.value = '房间邀请已发送'
    })
  }
  async function logout() {
    await run(async () => {
      await api('/auth/logout', {})
      emit('logout')
      opened.value = false
    })
  }
  function openPlayer(id) {
    invalidate()
    opened.value = true
    visit(id)
  }
  let stopLive = () => {}
  watch(
    () => [props.token, opened.value],
    () => {
      stopLive()
      if (opened.value && props.token) stopLive = subscribeLive(props.token, 'social', {}, refresh)
    },
  )
  onUnmounted(() => stopLive())
  return {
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
    close,
    save,
    search,
    friend,
    visit,
    logout,
    authenticate,
    invite,
  }
}
