import { ref, computed, watch, onMounted, onUnmounted } from 'vue'
import { useShowdown } from './useShowdown.js'
import { roomClient } from '../../shared/http.js'
import { useEventPresentation } from './useEventPresentation.js'
import { useAccountSession } from './useAccountSession.js'
import { subscribeLive } from '../../shared/live.js'
import catalog from '../../skills/index.js'
import { skillCost, skillRestriction } from './skill-rules.js'

// Application facade: owns the active room, delegates account, transport and presentation.
export function useGameController() {
  const room = ref(null),
    session = ref(null),
    name = ref('玩家'),
    code = ref(''),
    error = ref(''),
    busy = ref(false)
  const target = ref(''),
    swapIndex = ref(null),
    suit = ref(1),
    selected = ref(null),
    speech = ref(''),
    prediction = ref('bet'),
    panel = ref(''),
    sound = ref(true),
    now = ref(Date.now()),
    offset = ref(0),
    potBurst = ref(0),
    lastDeposit = ref(0),
    strategy = ref('random')
  const accountHub = ref(null)
  const {
    authToken,
    account,
    accountUpdate,
    accountAuth,
    accountLogout,
    refreshAccount,
    syncAccountStorage,
  } = useAccountSession(clearRoom)
  watch(account, (value) => (name.value = value?.name || '玩家'))
  localStorage.removeItem('game-theme')
  delete document.documentElement.dataset.gameTheme
  const draggingSkill = ref(false),
    exitOpen = ref(false)
  const matchRules = ref({ mode: 'rounds', rounds: 5, target: 2000, minutes: 30 })
  const minimumBet = ref(10),
    gameplay = ref('skills')
  const showdown = useShowdown(),
    showdownStage = showdown.stage
  const ruleCaption = computed(() => {
    const r = room.value?.rules || matchRules.value
    return r.mode === 'rounds'
      ? r.rounds + '局赛'
      : r.mode === 'target'
        ? '目标 ' + r.target + ' 积分'
        : r.mode === 'bankrupt'
          ? '有人输光结束'
          : r.minutes + '分钟限时赛'
  })
  const matchClock = computed(() => {
    const r = room.value?.rules
    if (r?.mode !== 'duration' || !room.value?.matchStartedAt || room.value?.phase === 'finished')
      return ''
    const sec = Math.max(
      0,
      Math.ceil((room.value.matchStartedAt + r.minutes * 60000 - now.value - offset.value) / 1000),
    )
    return sec ? Math.floor(sec / 60) + ':' + String(sec % 60).padStart(2, '0') : '本局后结算'
  })
  const skillAllowed = computed(
    () =>
      !chosenInfo.value?.passive &&
      myTurn.value &&
      !opening.value &&
      chosen.value &&
      !(me.value?.limitsActive && me.value?.skillLimited && me.value?.skillUses >= 1) &&
      me.value?.points >= chosenInfo.value?.cost &&
      !busy.value,
  )
  const targetable = (p) =>
    !!chosen.value &&
    draggingSkill.value &&
    chosenInfo.value?.category !== 'scene' &&
    !p.folded &&
    !p.out &&
    !p.withdrawn &&
    (chosenInfo.value?.targetMode?.startsWith('enemy')
      ? p.id !== me.value?.id
      : p.id === me.value?.id)
  const streets = {
      opening: '首圈隐藏阶段',
      flop: '三张公共符文',
      turn: '第四张符文',
      river: '第五张符文 · 最后博弈',
    },
    suits = ['金 ◇', '火 ✹', '木 ❋', '水 ≋']
  const displayText = (value) =>
    String(value || '')
      .replace(/同花顺/g, '同元素五连')
      .replace(/葫芦/g, '三加二')
      .replace(/同花/g, '五枚同元素')
      .replace(/顺子/g, '数字五连')
      .replace(/四条/g, '四枚同数')
      .replace(/三条/g, '三枚同数')
      .replace(/两对/g, '双组同数')
      .replace(/一对/g, '两枚同数')
      .replace(/高牌/g, '最大数字')
      .replace(/庄家/g, '先手')
      .replace(/下注/g, '投入')
      .replace(/弃牌/g, '退出本轮')
      .replace(/蒙牌/g, '隐藏符文')
      .replace(/看牌/g, '查看符文')
      .replace(/手牌|底牌/g, '私有符文')
      .replace(/花色/g, '元素')
      .replace(/换牌/g, '刷新符文')
      .replace(/牌/g, '符文')
      .replace(/筹码|资金/g, '积分')
      .replace(/梭哈/g, '全部投入')
  const actionNames = { fold: '退出本轮', bet: '投入', allin: '全部投入' }
  const quickLines = [
    '我的脑袋正在加载妙招。',
    '先别眨眼，好戏还在后头！',
    '我的符文今天有点叛逆。',
    '蜗牛都到终点啦，轮到你咯！',
  ]
  const skillNotice = ref(''),
    selectedPlayer = ref('')
  const profile = computed(() => room.value?.players.find((p) => p.id === selectedPlayer.value))
  const profileStats = computed(() => profile.value?.stats || {})
  const avg = (value, count) => (count ? Number((value / count).toFixed(1)) : '—')
  const initialChips = ref(1000),
    actionSeconds = ref(60),
    privateResults = ref([])
  watch(initialChips, (value) => {
    if (matchRules.value.target <= value)
      matchRules.value = { ...matchRules.value, target: value * 2 }
  })
  const peekIndex = ref(0)
  const heldCards = computed(() => me.value?.skillCards || [])
  const isDuel = computed(() => room.value?.candidates?.length === 2)
  const gestures = {
    rock: { label: '石头', icon: '✊' },
    paper: { label: '布', icon: '✋' },
    scissors: { label: '剪刀', icon: '✌' },
    black: { label: '黑', icon: '●' },
    white: { label: '白', icon: '○' },
  }
  const contestRevealing = computed(
    () => (room.value?.dealerRevealUntil || 0) > now.value + offset.value,
  )
  const myDealer = computed(
    () =>
      room.value?.phase === 'dealer' &&
      !contestRevealing.value &&
      room.value.candidates?.includes(me.value?.id) &&
      !me.value?.choiceReady,
  )
  const me = computed(() => room.value?.players.find((p) => p.id === session.value?.playerId))
  const selfSeat = computed(() => room.value?.players.findIndex((p) => p.id === me.value?.id) || 0)
  const opponents = computed(() => {
    const ps = room.value?.players || []
    const i = ps.findIndex((p) => p.id === me.value?.id)
    return [...ps.slice(i + 1), ...ps.slice(0, i)]
  })
  const targets = computed(() => opponents.value.filter((p) => !p.folded && !p.out))
  const host = computed(() => !!me.value && room.value?.host === me.value.id)
  const myTurn = computed(
    () =>
      room.value?.phase === 'playing' &&
      !contestRevealing.value &&
      room.value?.turn === me.value?.id,
  )
  const mySpeech = computed(
    () => room.value?.phase === 'speaking' && room.value?.turn === me.value?.id,
  )
  const opening = computed(() => room.value?.street === 'opening')
  const blindDiscount = computed(() => !opening.value && !me.value?.seen)
  const seconds = computed(() => {
    if (!room.value?.deadline) return 0
    const current = now.value + offset.value
    return Math.max(0, Math.ceil((room.value.deadline - current) / 1000))
  })
  const logs = computed(() => [...(room.value?.events || [])].reverse().slice(0, 60))
  const chosen = computed(() => me.value?.skillCards?.find((c) => c.id === selected.value))
  const chosenInfo = computed(() => {
    const kind = chosen.value?.kind,
      info = catalog[kind]
    return info
      ? { ...info, cost: skillCost(kind, me.value), limitation: skillRestriction(me.value) }
      : undefined
  })
  watch(selected, () => {
    swapIndex.value = null
  })
  const pname = (id) => room.value?.players.find((p) => p.id === id)?.name || id
  const seatNo = (id) => room.value?.players.findIndex((p) => p.id === id) || 0
  const presentation = useEventPresentation(
      (event) => cue(event.effect === 'dealer_reveal' ? 720 : 440),
      () => me.value?.id,
    ),
    effect = presentation.effect
  const personalChanges = computed(() =>
    [...(room.value?.events || [])]
      .reverse()
      .filter((e) => e.changes?.some((c) => c.player === me.value?.id))
      .slice(0, 5),
  )
  const changeFor = (index) =>
    [...(room.value?.events || [])]
      .reverse()
      .find(
        (e) =>
          e.hand === room.value.hand &&
          e.changes?.some((c) => c.player === me.value?.id && c.index === index),
      )
  const cardMotion = (id, index) =>
    effect.value?.changes?.some((c) => c.player === id && c.index === index)
      ? effect.value.effect
      : ''
  const face = (c) => (c ? c.rank + ' · ' + suits[c.suit] : '未查看的符文')
  let audioContext, timer, noticeTimer
  function cue() {}
  function chipSound() {}
  const api = roomClient(
    () => authToken.value,
    () => session.value,
  )
  function update(data, silent = false) {
    if (silent) {
      presentation.reset()
      privateResults.value = []
    }
    const old = room.value
    const lastID = old?.events?.at(-1)?.id || 0
    if (data.turnSeq !== old?.turnSeq) {
      speech.value = ''
      selected.value = null
      if (data.turn === session.value?.playerId) cue(880)
    }
    if (data.serverNow) offset.value = data.serverNow - Date.now()
    if (old && data.hand === old.hand && data.pot > old.pot) {
      potBurst.value++
      lastDeposit.value = data.pot - old.pot
      chipSound()
    }
    if (old && old.phase !== 'showdown' && data.phase === 'showdown') {
      chipSound(true)
    }
    const oldIntel =
      old?.hand === data.hand
        ? old.players.find((p) => p.id === session.value?.playerId)?.intel?.length || 0
        : 0
    const mine = data.players.find((p) => p.id === session.value?.playerId)
    if (!silent && old && data.hand === old.hand && (mine?.intel?.length || 0) > oldIntel) {
      privateResults.value.push(...mine.intel.slice(oldIntel))
      selected.value = null
    }
    if (old && data.hand !== old.hand) {
      privateResults.value = []
    }
    if (data.phase === 'lobby' && (!old || old.phase !== 'lobby' || old.id !== data.id)) {
      minimumBet.value = data.minimumBet || 10
      gameplay.value = data.gameplay || 'skills'
      initialChips.value = data.startingChips || initialChips.value
      actionSeconds.value = data.actionSeconds || actionSeconds.value
      if (data.rules) matchRules.value = { ...data.rules }
    }
    if (old && data.hand === old.hand && mine) {
      const known = new Set(
        old.players.find((p) => p.id === mine.id)?.skillCards?.map((c) => c.id) || [],
      )
      const added = mine.skillCards?.filter((c) => !known.has(c.id)) || []
      if (added.length) {
        skillNotice.value =
          added.map((c) => '「' + catalog[c.kind].name + '」').join('、') + ' 已加入技能库'
        clearTimeout(noticeTimer)
        noticeTimer = setTimeout(() => (skillNotice.value = ''), 6000)
      }
    }
    showdown.receive(data, silent)
    room.value = data
    if (
      (old?.phase === 'confirming' && data.phase === 'dealer') ||
      (old?.phase !== 'finished' && data.phase === 'finished')
    )
      refreshAccount()

    if (old && data.hand !== old.hand) presentation.reset()
    const fresh =
      old && !silent ? (data.events || []).filter((e) => e.id > lastID && e.hand === data.hand) : []
    presentation.enqueue(fresh)

    if (!targets.value.some((p) => p.id === target.value)) target.value = targets.value[0]?.id || ''
    if (!me.value?.skillCards?.some((c) => c.id === selected.value)) selected.value = null
  }
  async function run(fn) {
    if (busy.value) return
    busy.value = true
    error.value = ''
    try {
      await fn()
    } catch (e) {
      if (e.name !== 'StaleResponse') {
        if (e.message.includes('请先完成或退出当前比赛')) {
          await refreshAccount()
          const match = account.value?.currentMatch || (await findLegacyMatch())
          if (match?.id) {
            resumeCandidate.value = match
            error.value = ''
            return
          }
          error.value = '当前对局恢复信息暂时不可用，请稍后重试。'
        } else error.value = displayText(e.message)
      }
    } finally {
      busy.value = false
    }
  }
  async function enter(mode, options = {}) {
    if (!authToken.value) {
      accountHub.value?.open()
      return
    }
    cue()
    await run(async () => {
      const d = await api(
        mode === 'join' ? '/' + (options.id || code.value.trim().toLowerCase()) + '/join' : '',
        {
          name: name.value,
          startingChips: initialChips.value,
          actionSeconds: actionSeconds.value,
          rules: matchRules.value,
          minimumBet: minimumBet.value,
          gameplay: gameplay.value,
          ...options,
        },
      )
      session.value = { id: d.room.id, playerId: d.playerId, token: d.token }
      sessionStorage.setItem('hidden-skills-v4', JSON.stringify(session.value))
      if (account.value?.id)
        localStorage.setItem('active-match:' + account.value.id, JSON.stringify({ id: d.room.id }))
      update(d.room)
      if (mode === 'quick') {
        update(await api('/' + session.value.id + '/fill', {}))
        update(await api('/' + session.value.id + '/start', {}))
      }
      cue()
    })
  }
  async function command(op, body = {}) {
    await run(async () => {
      const s = session.value
      const d = await api('/' + s.id + '/' + op, body, s)
      if (session.value === s) update(d, op === 'simulate')
    })
  }
  function act(kind, extra = {}) {
    return run(async () => {
      const s = session.value
      const path = '/' + s.id + '/action'
      if (['bet', 'allin', 'skill', 'predict'].includes(kind) && !opening.value && !me.value.mode) {
        const d = await api(path, { action: { kind: 'blind' } }, s)
        if (session.value !== s) return
        update(d)
      }
      const d = await api(path, { action: { kind, ...extra } }, s)
      if (session.value === s) update(d)
    })
  }
  function commit(amount) {
    return act('bet', { amount })
  }
  function clearRoom() {
    showdown.cancel()
    privateResults.value = []
    presentation.reset()
    skillNotice.value = ''
    session.value = null
    room.value = null
    panel.value = ''
    selected.value = null
    error.value = ''
    sessionStorage.removeItem('hidden-skills-v4')
    if (account.value?.id) localStorage.removeItem('active-match:' + account.value.id)
  }
  async function leave() {
    if (!room.value) {
      clearRoom()
      return
    }
    if (!['lobby', 'confirming', 'finished'].includes(room.value.phase) && !me.value?.withdrawn) {
      exitOpen.value = true
      return
    }
    await withdraw()
  }
  async function withdraw() {
    await run(async () => {
      try {
        const d = await api('/' + session.value.id + '/leave', {})
        if (d.user) accountUpdate(d.user)
      } catch (e) {
        if (!e.message.includes('房间不存在')) throw e
      }
      exitOpen.value = false
      clearRoom()
      refreshAccount()
    })
  }
  async function castSkill(action) {
    await act('skill', { cardId: chosen.value.id, ...action })
    if (!error.value) selected.value = null
  }
  async function fullscreen() {
    try {
      if (document.fullscreenElement) await document.exitFullscreen()
      else await document.documentElement.requestFullscreen()
    } catch {
      error.value = '当前窗口不支持全屏，可在浏览器中使用 F11。'
    }
  }
  let stopRoomLive = () => {}
  watch(
    () => [authToken.value, session.value?.id, session.value?.token],
    () => {
      stopRoomLive()
      const current = session.value
      if (!current || !authToken.value) return
      stopRoomLive = subscribeLive(
        authToken.value,
        'room',
        { room: current.id, seat: current.token },
        (data) => {
          if (session.value !== current) return
          if (data.type === 'expired') {
            clearRoom()
            refreshAccount()
            return
          }
          update(data)
        },
      )
    },
    { immediate: true },
  )
  async function findLegacyMatch() {
    const token = authToken.value
    if (!token) return null
    try {
      const response = await fetch('/api/recovery', {
        headers: { Authorization: 'Bearer ' + token },
      })
      const data = await response.json()
      return response.ok && token === authToken.value ? data.currentMatch : null
    } catch {
      return null
    }
  }
  const resumeCandidate = ref(null)
  let restoringSession = true
  let dismissedResume = ''
  watch(
    () => [authToken.value, account.value?.currentMatch?.id],
    () => {
      const match = account.value?.currentMatch
      if (!restoringSession && !session.value && match?.id && match.id !== dismissedResume)
        resumeCandidate.value = match
    },
  )
  async function resumeGame() {
    const candidate = resumeCandidate.value
    if (!candidate) return
    await enter('join', { id: candidate.id })
    if (session.value) {
      resumeCandidate.value = null
      error.value = ''
    }
  }
  function dismissResume() {
    dismissedResume = resumeCandidate.value?.id || ''
    resumeCandidate.value = null
  }
  onMounted(async () => {
    window.addEventListener('storage', syncAccountStorage)
    const token = authToken.value
    try {
      const saved = JSON.parse(sessionStorage.getItem('hidden-skills-v4') || 'null')
      if (saved?.id && saved?.token && token) {
        const response = await fetch('/api/rooms/' + encodeURIComponent(saved.id), {
          headers: { Authorization: 'Bearer ' + token, 'X-Player-Token': saved.token },
        })
        const data = await response.json()
        if (token === authToken.value && response.ok && data.id === saved.id) {
          session.value = saved
          update(data, true)
          resumeCandidate.value = null
        } else if (response.status === 400 || response.status === 401 || response.status === 403)
          sessionStorage.removeItem('hidden-skills-v4')
      }
    } catch {}
    restoringSession = false
    await refreshAccount()
    if (!session.value && authToken.value) {
      const match = account.value?.currentMatch || (await findLegacyMatch())
      if (match?.id && !session.value && match.id !== dismissedResume) resumeCandidate.value = match
    }
    timer = setInterval(() => {
      now.value = Date.now()
    }, 250)
  })
  onUnmounted(() => {
    stopRoomLive()
    window.removeEventListener('storage', syncAccountStorage)
    clearInterval(timer)
    clearTimeout(noticeTimer)
    audioContext?.close()
  })
  return {
    resumeCandidate,
    resumeGame,
    dismissResume,
    room,
    session,
    name,
    error,
    busy,
    target,
    swapIndex,
    suit,
    selected,
    speech,
    prediction,
    panel,
    sound,
    potBurst,
    lastDeposit,
    strategy,
    catalog,
    accountHub,
    authToken,
    account,
    accountUpdate,
    accountAuth,
    accountLogout,
    draggingSkill,
    exitOpen,
    matchRules,
    minimumBet,
    gameplay,
    showdown,
    showdownStage,
    ruleCaption,
    matchClock,
    skillAllowed,
    targetable,
    streets,
    suits,
    displayText,
    actionNames,
    quickLines,
    skillNotice,
    selectedPlayer,
    profile,
    profileStats,
    avg,
    initialChips,
    actionSeconds,
    privateResults,
    peekIndex,
    heldCards,
    isDuel,
    gestures,
    myDealer,
    contestRevealing,
    me,
    selfSeat,
    opponents,
    targets,
    host,
    myTurn,
    mySpeech,
    opening,
    blindDiscount,
    seconds,
    logs,
    chosen,
    chosenInfo,
    pname,
    seatNo,
    effect,
    personalChanges,
    changeFor,
    cardMotion,
    face,
    cue,
    update,
    enter,
    command,
    act,
    commit,
    leave,
    withdraw,
    castSkill,
    fullscreen,
  }
}
