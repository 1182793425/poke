<script setup>
import MessageNotice from '../../shared/MessageNotice.vue'
import { ref, computed, watch, onUnmounted } from 'vue'
import { subscribeLive } from '../../shared/live.js'
import Card from '../../Card.vue'
import BoardSurface from './BoardSurface.vue'
import { boardClock, formatBoardTime } from './board-clock.js'
const props = defineProps({ token: String, user: Object })
const emit = defineEmits(['close'])
const names = { gomoku: '五子棋', go: '围棋', xiangqi: '象棋' }
const gomokuSize = ref(15),
  confirmation = ref('')
const loading = ref(true)
const validGomokuSize = computed(
  () => Number.isInteger(gomokuSize.value) && gomokuSize.value >= 9 && gomokuSize.value <= 25,
)
const rooms = ref([]),
  cards = ref([]),
  room = ref(null),
  watching = ref(false),
  cardRoom = ref(null),
  error = ref(''),
  busy = ref(false),
  selected = ref(-1)
const ownedRoom = computed(() =>
  rooms.value.find(
    (r) =>
      (!r.game.finished || r.rematch?.[props.user?.id]) &&
      r.players.some((p) => p.id === props.user?.id && !p.left),
  ),
)
const canCreate = computed(() => !loading.value && !busy.value && !ownedRoom.value)
let disposed = false,
  requestSeq = 0,
  stopCard = () => {},
  stopBoard = () => {}
const clockNow = ref(Date.now()),
  turnNotice = ref(false)
let clockTimer,
  noticeTimer,
  clockServer = Date.now(),
  clockLocal = performance.now()
const clock = computed(() => boardClock(room.value, clockNow.value))
watch(room, (r) => {
  clockServer = r?.serverNow || Date.now()
  clockLocal = performance.now()
  clockNow.value = clockServer
})
const seat = computed(() =>
  watching.value
    ? 0
    : (room.value?.players.findIndex((p) => p.id === props.user?.id && !p.left) ?? -1) + 1,
)
const yourTurn = computed(
  () =>
    !!room.value &&
    seat.value === room.value.game.turn &&
    room.value.players.filter((p) => !p.left).length === 2 &&
    !room.value.game.finished &&
    !room.value.undoOffer,
)
watch(
  () =>
    yourTurn.value
      ? `${room.value.id}:${room.value.round || 1}:${room.value.turnSerial ?? room.value.game.moves}:${room.value.game.turn}`
      : '',
  (key) => {
    clearTimeout(noticeTimer)
    turnNotice.value = !!key
    if (key) {
      window.dispatchEvent(new Event('board-turn'))
      noticeTimer = setTimeout(() => {
        turnNotice.value = false
      }, 4000)
    }
  },
)
const canMove = computed(
  () =>
    room.value &&
    seat.value === room.value.game.turn &&
    room.value.players.length === 2 &&
    !room.value.game.finished &&
    !room.value.undoOffer &&
    !busy.value &&
    yourTurn.value,
)
const activeGame = computed(
  () => seat.value && room.value?.players.length === 2 && !room.value.game.finished,
)
const canAddBot = computed(
  () =>
    seat.value > 0 &&
    room.value?.players.length === 1 &&
    !room.value.game.finished &&
    room.value.game.moves === 0,
)
const hasBot = computed(() => room.value?.players.some((p) => p.bot))
const canUndo = computed(
  () =>
    activeGame.value &&
    !busy.value &&
    !room.value.undoOffer &&
    room.value.game.moves >= (room.value.game.turn === seat.value ? 2 : 1),
)
const status = computed(() => {
  const r = room.value
  if (!r) return ''
  if (r.game.finished)
    return r.game.winner ? `${r.players[r.game.winner - 1]?.name} 获胜` : '本局和棋'
  if (r.players.length < 2) return '等待对手入座'
  if (r.undoOffer) return '悔棋协商中'
  return seat.value === r.game.turn ? '轮到你落子' : `${r.players[r.game.turn - 1]?.name} 思考中`
})
function sideName(i) {
  return room.value.game.kind === 'xiangqi'
    ? i === 0
      ? '红方'
      : '黑方'
    : i === 0
      ? '黑方'
      : '白方'
}
function acceptSnapshot(data) {
  if (data.id !== room.value?.id || data.version < room.value.version) return
  if (data.game.moves !== room.value.game.moves || data.undoOffer) selected.value = -1
  room.value = data
}
async function api(path, body) {
  const r = await fetch(path, {
    method: body ? 'POST' : 'GET',
    headers: { Authorization: 'Bearer ' + props.token, 'Content-Type': 'application/json' },
    ...(body ? { body: JSON.stringify(body) } : {}),
  })
  const d = await r.json()
  if (!r.ok) {
    const e = Error(d.error || '请求失败')
    e.status = r.status
    throw e
  }
  return d
}
async function load() {
  const seq = ++requestSeq
  const currentID = room.value?.id
  try {
    const [r, c, current] = await Promise.all([
      api('/api/boards'),
      api('/api/spectate'),
      room.value
        ? api('/api/boards/' + room.value.id).catch((e) => {
            if (e.status !== 404) throw e
            return null
          })
        : Promise.resolve(null),
    ])
    if (disposed || seq !== requestSeq) return
    rooms.value = r
    cards.value = c
    if (
      currentID &&
      room.value?.id === currentID &&
      !r.some((r) => r.id === currentID) &&
      !current
    ) {
      room.value = null
      error.value = '棋局已关闭，已返回列表'
    }
    if (current && current.id === room.value?.id && current.version >= room.value.version)
      acceptSnapshot(current)
  } catch (e) {
    if (!disposed) error.value = e.message
  } finally {
    if (!disposed && seq === requestSeq) loading.value = false
  }
}
async function run(fn) {
  if (busy.value) return
  busy.value = true
  error.value = ''
  try {
    await fn()
  } catch (e) {
    error.value = e.message
    await load()
  } finally {
    busy.value = false
  }
}
function create(kind) {
  if (!canCreate.value || (kind === 'gomoku' && !validGomokuSize.value)) return
  run(async () => {
    stopCard()
    cardRoom.value = null
    room.value = await api('/api/boards', {
      kind,
      ...(kind === 'gomoku' ? { size: gomokuSize.value } : {}),
    })
    watching.value = false
    selected.value = -1
  })
}
function enter(r, watch) {
  run(async () => {
    stopCard()
    cardRoom.value = null
    room.value = await api('/api/boards/' + r.id, { action: watch ? 'watch' : 'join' })
    watching.value = watch
    selected.value = -1
  })
}
function action(action, from = -1, to = -1) {
  run(async () => {
    const updated = await api('/api/boards/' + room.value.id, {
      action,
      from,
      to,
      version: room.value.version,
    })
    if (!disposed) acceptSnapshot(updated)
    selected.value = -1
  })
}
function click(i) {
  if (!canMove.value) return
  const g = room.value.game
  if (g.kind !== 'xiangqi') {
    action('move', -1, i)
    return
  }
  const own = seat.value === 1 ? g.cells[i] > 0 : g.cells[i] < 0
  if (own) {
    selected.value = i
    return
  }
  if (selected.value >= 0) action('move', selected.value, i)
}
function leaveRoom() {
  if (activeGame.value && room.value.game.moves > 0) {
    confirmation.value = 'leave'
    return
  }
  confirmAction('leave')
}
function confirmAction(kind) {
  confirmation.value = ''
  if (kind === 'resign') {
    action('resign')
    return
  }
  run(async () => {
    await api('/api/boards/' + room.value.id, { action: watching.value ? 'unwatch' : 'leave' })
    room.value = null
    await load()
  })
}
function returnList() {
  stopCard()
  cardRoom.value = null
}
function watchCards(r) {
  run(async () => {
    room.value = null
    stopCard()
    cardRoom.value = await api('/api/spectate/' + r.id)
    stopCard = subscribeLive(props.token, 'room', { room: r.id, seat: 'spectator' }, (d) => {
      if (d.players) cardRoom.value = d
      else if (d.type === 'expired') {
        error.value = '房间已关闭'
        stopCard()
      }
    })
  })
}
watch(
  () => room.value?.id,
  (id) => {
    stopBoard()
    clearInterval(clockTimer)
    if (id)
      clockTimer = setInterval(() => {
        clockNow.value = clockServer + performance.now() - clockLocal
      }, 500)
    if (id)
      stopBoard = subscribeLive(props.token, 'board', { room: id }, (data) => {
        if (data.id === id) acceptSnapshot(data)
        else if (data.type === 'expired') {
          error.value = '棋局已关闭，已返回列表'
          stopBoard()
          room.value = null
          load()
        }
      })
  },
)
const stop = subscribeLive(props.token, 'lobby', {}, load)
load()
onUnmounted(() => {
  disposed = true
  requestSeq++
  stop()
  stopCard()
  stopBoard()
  clearInterval(clockTimer)
  clearTimeout(noticeTimer)
})
</script>
<template>
  <div class="board-games-screen">
    <header class="board-header">
      <button @click="room ? leaveRoom() : cardRoom ? returnList() : emit('close')">
        {{ room || cardRoom ? '返回列表' : '返回大厅' }}
      </button>
      <h2>{{ room ? names[room.game.kind] : cardRoom ? '符文对局观战' : '棋艺馆' }}</h2>
      <MessageNotice :text="turnNotice ? '轮到你了，请落子' : ''" />
      <span class="board-header-meta">{{
        room
          ? '房号 ' + room.id + (seat ? ' · 执' + sideName(seat - 1).slice(0, 1) : ' · 观战')
          : '与友对弈 · 随时观战'
      }}</span>
    </header>
    <MessageNotice :text="error" type="error" />
    <main v-if="!room && !cardRoom" class="board-lobby">
      <section v-if="ownedRoom" class="board-resume" aria-label="已有棋局">
        <div>
          <b>你已在{{ names[ownedRoom.game.kind] }}房间</b
          ><small>{{ ownedRoom.name }} · {{ ownedRoom.id }} · 完成或离开后可新建</small>
        </div>
        <button class="board-primary" :disabled="busy" @click="enter(ownedRoom, false)">
          返回已有棋局
        </button>
      </section>
      <section class="board-create-options" aria-label="创建棋局">
        <article class="board-mode">
          <div class="mode-heading">
            <span class="mode-icon" aria-hidden="true">●<i>○</i></span>
            <div>
              <h3>五子棋</h3>
              <p>黑棋先手 · 五子连线</p>
            </div>
          </div>
          <div class="board-size-control">
            <label for="gomoku-size">棋盘路数</label>
            <input
              id="gomoku-size"
              v-model.number="gomokuSize"
              type="number"
              inputmode="numeric"
              min="9"
              max="25"
              step="1"
              :aria-invalid="!validGomokuSize"
              aria-describedby="gomoku-size-hint"
            />
            <small id="gomoku-size-hint">9–25 路</small>
          </div>
          <button
            class="board-primary"
            :disabled="!canCreate || !validGomokuSize"
            @click="create('gomoku')"
          >
            创建五子棋
          </button>
        </article>
        <article class="board-mode">
          <div class="mode-heading">
            <span class="mode-icon mode-grid" aria-hidden="true">●</span>
            <div>
              <h3>围棋</h3>
              <p>19路对弈 · 白贴7.5目</p>
            </div>
          </div>
          <p class="mode-description">围地取势，落子无悔亦可协商。</p>
          <button class="board-primary" :disabled="!canCreate" @click="create('go')">
            创建围棋
          </button>
        </article>
        <article class="board-mode">
          <div class="mode-heading">
            <span class="mode-icon mode-chess" aria-hidden="true">帅</span>
            <div>
              <h3>象棋</h3>
              <p>楚河汉界 · 红方先行</p>
            </div>
          </div>
          <p class="mode-description">点击己方棋子，再选择目标落点。</p>
          <button class="board-primary" :disabled="!canCreate" @click="create('xiangqi')">
            创建象棋
          </button>
        </article>
      </section>
      <div class="room-section-title">
        <h3>棋局列表</h3>
        <span>{{ rooms.length }} 桌</span>
      </div>
      <div class="board-room-list">
        <p v-if="!rooms.length" class="board-empty">暂时没有棋局，选一个棋种，邀请朋友入座。</p>
        <article v-for="r in rooms" :key="r.id">
          <span class="room-kind"
            >{{ names[r.game.kind]
            }}<small>{{ r.game.size }}{{ r.game.kind === 'xiangqi' ? '×10' : '路' }}</small></span
          >
          <div class="room-title">
            <b>{{ r.name }}</b
            ><small>{{ r.players.map((p) => p.name).join(' / ') || '空桌' }}</small>
          </div>
          <span class="room-state">{{
            r.game.finished ? '已结束' : r.players.length < 2 ? '等候入座' : '对弈中'
          }}</span>
          <button
            :disabled="
              busy ||
              (ownedRoom && ownedRoom.id !== r.id && !r.game.finished) ||
              ((r.players.length >= 2 || r.game.finished) &&
                !r.players.some((p) => p.id === user?.id && !p.left))
            "
            @click="enter(r, false)"
          >
            {{ r.players.some((p) => p.id === user?.id && !p.left) ? '返回棋局' : '加入' }}
          </button>
          <button :disabled="busy" @click="enter(r, true)">观战</button>
        </article>
      </div>
      <div class="room-section-title">
        <h3>符文公开房间</h3>
        <span>仅展示公开信息</span>
      </div>
      <div class="board-room-list">
        <p v-if="!cards.length" class="board-empty">暂无开放观战的符文房间</p>
        <article v-for="r in cards" :key="r.id">
          <b class="room-title">{{ r.name }}</b
          ><button @click="watchCards(r)">观战</button>
        </article>
      </div>
    </main>
    <div v-else-if="room" class="board-play-layout">
      <BoardSurface :game="room.game" :interactive="!!canMove" :selected="selected" @play="click" />
      <aside class="board-game-info">
        <section class="board-status" :class="{ 'your-turn': yourTurn }">
          <span class="board-eyebrow">{{
            room.game.finished
              ? '对局结束'
              : room.game.moves
                ? '第 ' + (room.game.moves + 1) + ' 手'
                : '开局'
          }}</span>
          <h3 aria-live="polite">{{ status }}</h3>
          <div class="board-clocks">
            <span v-if="!room.game.finished"
              >{{ room.undoOffer ? '思考暂停' : '本回合' }}
              <time>{{ formatBoardTime(clock.turn) }}</time></span
            ><span
              >对局 <time>{{ formatBoardTime(clock.total) }}</time></span
            >
          </div>
        </section>
        <div class="board-players">
          <article
            v-for="i in [0, 1]"
            :key="i"
            :class="[
              'board-player',
              {
                current:
                  room.players.length === 2 && room.game.turn === i + 1 && !room.game.finished,
              },
            ]"
          >
            <span
              :class="[
                'player-stone',
                { 'chess-red': room.game.kind === 'xiangqi' && i === 0 },
                (i === 0 && room.game.kind !== 'xiangqi') ||
                (i === 1 && room.game.kind === 'xiangqi')
                  ? 'dark'
                  : 'light',
              ]"
              ><img
                v-if="room.game.kind === 'xiangqi'"
                :src="`/assets/xiangqi/${i === 0 ? 'red' : 'black'}-1.svg`"
                alt=""
                aria-hidden="true"
                draggable="false"
            /></span>
            <div>
              <b>{{ room.players[i]?.name || '虚位以待' }}</b
              ><small
                >{{ sideName(i)
                }}{{
                  room.players[i]?.left
                    ? ' · 已离开'
                    : room.players[i]?.id === user?.id
                      ? ' · 你'
                      : ''
                }}</small
              >
            </div>
            <span
              v-if="room.players.length === 2 && room.game.turn === i + 1 && !room.game.finished"
              class="turn-mark"
              aria-label="当前回合"
              >◀</span
            >
            <div class="board-player-times">
              <small
                >累计 <time>{{ formatBoardTime(clock.players[i]) }}</time></small
              ><small
                >上手 <time>{{ formatBoardTime(room.lastThinkMillis?.[i]) }}</time></small
              >
            </div>
          </article>
        </div>
        <p v-if="!room.game.finished" class="board-instruction">
          {{
            room.game.kind === 'xiangqi'
              ? selected >= 0
                ? '已选棋子 · 点击目标位置'
                : '点选己方棋子，再点目标位置'
              : room.game.size + '路棋盘 · 点击交叉点落子'
          }}
        </p>
        <div v-if="canAddBot" class="board-button-row">
          <button class="board-primary" :disabled="busy" @click="action('bot')">加入人机</button>
        </div>
        <section v-if="room.undoOffer" class="board-request" aria-live="polite">
          <b>{{ room.undoOffer === user?.id ? '等待对手同意悔棋' : '对手申请悔棋' }}</b>
          <p>撤回{{ room.undoCount }}手，回到申请者上次落子前。</p>
          <div v-if="seat" class="board-button-row">
            <template v-if="room.undoOffer !== user?.id"
              ><button class="board-primary" :disabled="busy" @click="action('undo_accept')">
                同意</button
              ><button :disabled="busy" @click="action('undo_reject')">拒绝</button></template
            ><button v-else :disabled="busy" @click="action('undo_cancel')">取消申请</button>
          </div>
        </section>
        <section v-if="confirmation" class="board-request" role="alert">
          <b>{{ confirmation === 'leave' ? '离开将视为认输' : '确认认输？' }}</b>
          <div class="board-button-row">
            <button class="board-primary" :disabled="busy" @click="confirmAction(confirmation)">
              确认</button
            ><button @click="confirmation = ''">取消</button>
          </div>
        </section>
        <p v-if="room.drawOffer && !room.game.finished" class="board-instruction">
          {{
            room.drawOffer === user?.id ? '已申请和棋，等待对手同意' : '对手希望和棋，可在下方接受'
          }}
        </p>
        <section v-if="seat && room.game.finished" class="board-request">
          <b>{{
            room.rematch?.[user?.id]
              ? '已准备，等待对方'
              : room.rematch && Object.keys(room.rematch).length
                ? '对方邀请再来一把'
                : '再来一把？'
          }}</b>
          <p>
            {{
              room.players.some((p) => p.left)
                ? '对方已离开，请返回列表开新房间。'
                : hasBot
                  ? '人机会自动准备，下一局交换先手，保留棋盘大小。'
                  : '双方同意后交换先手，保留棋种与棋盘大小。'
            }}
          </p>
          <button
            :class="{ 'board-primary': !room.rematch?.[user?.id] }"
            :disabled="busy || room.players.some((p) => p.left)"
            @click="action(room.rematch?.[user?.id] ? 'rematch_cancel' : 'rematch')"
          >
            {{ room.rematch?.[user?.id] ? '取消等待' : '再来一把' }}
          </button>
        </section>
        <div v-else-if="seat && room.players.length === 2" class="board-actions">
          <button :disabled="!canUndo" @click="action('undo')">申请悔棋</button>
          <button
            :disabled="!activeGame || busy || !!room.undoOffer || room.drawOffer === user?.id"
            @click="action('draw')"
          >
            {{ room.drawOffer && room.drawOffer !== user?.id ? '接受和棋' : '申请和棋' }}
          </button>
          <button v-if="room.game.kind === 'go'" :disabled="!canMove" @click="action('pass')">
            停一手
          </button>
          <button :disabled="!activeGame || busy" @click="confirmation = 'resign'">认输</button>
        </div>
        <p v-else-if="!seat" class="board-instruction">观战中 · 棋局实时同步</p>
        <div class="board-rules">
          <p v-if="room.game.kind === 'go'">白贴7.5目，双方连续停一手结算。请先提净死子。</p>
          <p v-else-if="room.game.kind === 'gomoku'">黑棋先手，连成五子获胜，无禁手。</p>
          <p v-else>红方先行，困毙判负，三次重复局面和棋。</p>
          <p v-if="room.game.finished && room.game.kind === 'go'">
            黑 {{ room.game.scores[0] }} / 白 {{ room.game.scores[1] }}
          </p>
        </div>
      </aside>
    </div>
    <main v-else class="board-lobby">
      <p class="board-instruction">观战模式 · 不显示私有手牌、技能和情报</p>
      <div class="spectator-community">
        <Card v-for="(c, i) in cardRoom.board" :key="i" :card="c" />
      </div>
      <div class="board-room-list">
        <article v-for="p in cardRoom.players" :key="p.id">
          <b class="room-title">{{ p.name }} {{ cardRoom.turn === p.id ? '← 当前回合' : '' }}</b
          ><span>剩余 {{ p.chips }} · 投入 {{ p.total }}</span
          ><Card v-for="n in 2" :key="n" :card="p.hole?.[n - 1]" :back="!p.hole?.[n - 1]" small />
        </article>
      </div>
    </main>
  </div>
</template>
<style scoped>
.board-games-screen {
  --chess-red: #b4232c; /* Piece artwork: explicit red/black sides, independent of UI theme. */
  position: fixed;
  inset: 0;
  z-index: 150;
  height: var(--ui-viewport-height, 100dvh);
  box-sizing: border-box;
  display: flex;
  flex-direction: column;
  gap: var(--space-md);
  padding: var(--space-md);
  padding-left: max(var(--space-md), env(safe-area-inset-left));
  padding-right: max(var(--space-md), env(safe-area-inset-right));
  background: var(--color-page);
  color: var(--color-text);
  overflow: hidden;
}
.board-games-screen :is(h2, h3, p) {
  margin: 0;
}
.board-games-screen h2 {
  font-size: var(--text-lg);
  line-height: 1.25;
}
.board-games-screen h3 {
  font-size: var(--text-md);
  line-height: 1.3;
}
.board-games-screen
  :is(small, .board-instruction, .board-header-meta, .board-rules, .board-eyebrow, .room-state) {
  font-size: var(--text-sm);
  color: var(--color-muted);
}
.board-games-screen button {
  min-height: var(--control-sm);
  border: 1px solid var(--control-border);
  border-radius: var(--radius-ui);
  padding: var(--space-sm) var(--space-md);
  background: var(--color-panel);
  color: var(--color-text);
  font-size: var(--text-md);
  line-height: 1.2;
  font-family: inherit;
  cursor: pointer;
  white-space: nowrap;
}
.board-games-screen button:disabled {
  opacity: 0.45;
  cursor: default;
}
.board-games-screen button:focus-visible {
  outline: 2px solid var(--color-text);
  outline-offset: 2px;
}
.board-games-screen .board-primary {
  background: var(--color-text);
  color: var(--color-panel);
  border-color: var(--color-text);
}
.board-header {
  display: flex;
  align-items: center;
  gap: var(--space-md);
  flex: none;
  padding-bottom: var(--space-md);
  border-bottom: 1px solid var(--control-border);
}
.board-header h2 {
  flex: 1;
}
.board-header-meta {
  text-align: right;
}
.board-error {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--space-sm);
  flex: none;
  padding: var(--space-sm);
  background: var(--color-panel);
  border: 1px solid var(--color-muted);
  border-radius: var(--radius-ui);
  font-size: var(--text-sm);
}
.board-error button {
  padding: 0;
  width: var(--control-sm);
}
.board-lobby {
  min-height: 0;
  overflow: auto;
  padding: var(--space-sm);
}
.board-resume {
  display: flex;
  align-items: center;
  gap: var(--space-md);
  padding: var(--space-sm) var(--space-md);
  margin-bottom: var(--space-md);
  background: var(--color-panel);
  border: 1px solid var(--control-border);
  border-radius: var(--radius-ui);
}
.board-resume > div {
  flex: 1;
  min-width: 0;
}
.board-resume b {
  font-size: var(--text-md);
}
.board-resume small {
  display: block;
  overflow-wrap: anywhere;
}
.board-create-options {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: var(--space-md);
}
.board-mode {
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: var(--space-md);
  padding: var(--space-md);
  border: 1px solid var(--control-border);
  border-radius: var(--radius-ui);
  background: var(--color-panel);
}
.mode-heading {
  display: flex;
  gap: var(--space-md);
  align-items: center;
}
.mode-heading p,
.mode-description {
  font-size: var(--text-sm);
  color: var(--color-muted);
}
.mode-description {
  flex: 1;
  display: flex;
  align-items: center;
}
.mode-icon {
  flex: none;
  position: relative;
  display: grid;
  place-items: center;
  width: var(--control-lg);
  height: var(--control-lg);
  font-size: var(--text-lg);
  border-radius: var(--radius-ui);
  background: var(--color-page);
}
.mode-icon i {
  position: absolute;
  right: 6%;
  bottom: 0;
  font-style: normal;
}
.mode-chess {
  border: 3px double var(--color-muted);
  border-radius: 50%;
  box-sizing: border-box;
  font-family: serif;
}
.mode-grid {
  background:
    repeating-linear-gradient(0deg, transparent 0 31%, var(--control-border) 31% 33%),
    repeating-linear-gradient(90deg, transparent 0 31%, var(--control-border) 31% 33%);
}
.board-button-row {
  display: flex;
  gap: var(--space-sm);
}
.board-button-row button {
  flex: 1;
  min-width: 0;
}
.board-size-control {
  display: flex;
  align-items: center;
  gap: var(--space-sm);
  flex: 1;
}
.board-size-control label {
  font-size: var(--text-sm);
  white-space: nowrap;
}
.board-size-control input {
  min-width: 0;
  width: 4em;
  min-height: var(--control-sm);
  padding: var(--space-sm);
  border: 1px solid var(--control-border);
  border-radius: var(--radius-ui);
  background: var(--color-panel);
  color: var(--color-text);
  font: inherit;
  font-size: var(--text-md);
  text-align: center;
}
.board-size-control input:focus-visible {
  outline: 2px solid var(--color-text);
  outline-offset: -3px;
}
.board-size-control small {
  white-space: nowrap;
}
.room-section-title {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--space-sm);
  margin: var(--space-lg) 0 var(--space-sm);
}
.room-section-title span {
  font-size: var(--text-sm);
  color: var(--color-muted);
}
.board-room-list article {
  display: flex;
  align-items: center;
  gap: var(--space-md);
  padding: var(--space-sm) 0;
  border-bottom: 1px solid var(--control-border);
}
.room-kind {
  width: 5em;
  flex: none;
  font-size: var(--text-md);
}
.room-kind small,
.room-title small {
  display: block;
}
.room-title {
  flex: 1;
  min-width: 0;
}
.room-title b,
.room-title small {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.room-title b {
  display: block;
  font-size: var(--text-md);
  font-weight: 500;
}
.board-empty {
  padding: var(--space-md) 0;
  font-size: var(--text-sm);
  color: var(--color-muted);
}
.board-play-layout {
  display: grid;
  grid-template-columns: minmax(0, 1fr) clamp(230px, 28vw, 380px);
  flex: 1;
  min-height: 0;
  gap: var(--space-lg);
}
.board-game-info {
  display: flex;
  flex-direction: column;
  align-items: stretch;
  min-height: 0;
  gap: var(--space-md);
  overflow: auto;
  padding: var(--space-sm);
  scrollbar-width: thin;
}
.board-status {
  padding-bottom: var(--space-sm);
  border-bottom: 1px solid var(--control-border);
}
.board-status h3 {
  margin-top: var(--space-sm);
  overflow-wrap: anywhere;
}
.board-status {
  padding: var(--space-sm);
  border-radius: var(--radius-ui);
}
.board-status.your-turn {
  background: var(--color-text);
  color: var(--color-panel);
  border-color: var(--color-text);
}
.board-status.your-turn .board-eyebrow {
  color: var(--color-panel);
}
.board-turn-notice {
  flex: none;
  height: var(--control-sm);
  box-sizing: border-box;
  display: inline-flex;
  align-items: center;
  line-height: 1;
  white-space: nowrap;
  font-size: var(--text-md);
  font-weight: 700;
  padding: var(--space-sm) var(--space-md);
  border: 1px solid var(--color-text);
  border-radius: var(--radius-ui);
  animation: board-turn-pulse 0.7s ease-out 3;
}
.board-clocks {
  display: flex;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: var(--space-sm);
  font-size: var(--text-sm);
  margin-top: var(--space-sm);
}
.board-clocks time,
.board-player-times time {
  font-variant-numeric: tabular-nums;
}
.board-player {
  flex-wrap: wrap;
}
.board-player > .board-player-times {
  flex: 0 0 100%;
  display: flex;
  justify-content: space-between;
  gap: var(--space-sm);
  flex-wrap: wrap;
}
@keyframes board-turn-pulse {
  50% {
    background: var(--color-text);
    color: var(--color-panel);
  }
}
@media (prefers-reduced-motion: reduce) {
  .board-turn-notice {
    animation: none;
    background: var(--color-text);
    color: var(--color-panel);
  }
}
.board-player {
  display: flex;
  align-items: center;
  gap: var(--space-md);
  padding: var(--space-sm);
  border: 1px solid transparent;
  border-radius: var(--radius-ui);
}
.board-player.current {
  background: var(--color-panel);
  border-color: var(--control-border);
}
.board-player > div {
  flex: 1;
  min-width: 0;
}
.board-player b {
  display: block;
  font-size: var(--text-md);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-weight: 500;
}
.board-player small {
  display: block;
}
.player-stone {
  width: var(--control-sm);
  height: var(--control-sm);
  flex: none;
  border-radius: 50%;
  display: grid;
  place-items: center;
  border: 1px solid var(--color-muted);
  box-shadow: 0 2px 3px var(--control-border);
  font-family: serif;
  font-size: var(--text-md);
}
.player-stone.dark {
  background: var(--color-text);
  color: var(--color-panel);
}
.player-stone.light {
  background: var(--color-panel);
  color: var(--color-text);
}
.player-stone.chess-red {
  background: var(--chess-red);
  color: var(--color-panel);
  border-color: var(--chess-red);
}
.mode-chess {
  color: var(--chess-red);
  border-color: var(--chess-red);
}
.player-stone:has(img) {
  background: transparent;
  border: 0;
  box-shadow: none;
}
.player-stone img {
  width: 100%;
  height: 100%;
  object-fit: contain;
}
.turn-mark {
  font-size: var(--text-sm);
}
.board-actions {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: var(--space-sm);
}
.board-actions button:last-child:nth-child(odd) {
  grid-column: 1 / -1;
}
.board-request {
  background: var(--color-panel);
  border: 1px solid var(--control-border);
  border-radius: var(--radius-ui);
  padding: var(--space-sm);
  display: flex;
  flex-direction: column;
  gap: var(--space-sm);
}
.board-request b {
  font-size: var(--text-md);
}
.board-request p {
  font-size: var(--text-sm);
  color: var(--color-muted);
}
.board-rules {
  margin-top: auto;
  padding-top: var(--space-sm);
  border-top: 1px solid var(--control-border);
}
.spectator-community {
  display: flex;
  gap: var(--space-sm);
  justify-content: center;
}
@media (orientation: landscape) and (max-height: 540px) {
  .board-games-screen {
    gap: var(--space-sm);
    padding-top: var(--space-sm);
    padding-bottom: var(--space-sm);
  }
  .board-header {
    padding-bottom: var(--space-sm);
  }
  .board-game-info {
    gap: var(--space-sm);
  }
  .board-play-layout {
    grid-template-columns: minmax(0, 1fr) clamp(220px, 30vw, 300px);
    gap: var(--space-md);
  }
  .board-players {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: var(--space-sm);
  }
  .board-player {
    gap: var(--space-sm);
    flex-wrap: wrap;
    position: relative;
  }
  .board-player > div {
    flex-basis: calc(100% - var(--control-sm) - var(--space-sm));
  }
  .turn-mark {
    position: absolute;
    right: var(--space-sm);
    top: var(--space-sm);
    font-size: var(--text-sm);
  }
  .board-player.current .player-stone {
    outline: 2px solid var(--color-muted);
    outline-offset: 2px;
  }
  .board-player .turn-mark {
    display: none;
  }
}
@media (orientation: portrait) and (max-width: 600px) {
  .board-games-screen {
    overflow: auto;
  }
  .board-header-meta {
    display: none;
  }
  .board-play-layout {
    flex: none;
    grid-template-columns: 1fr;
  }
  .board-play-layout :deep(.board-stage) {
    height: 75vw;
  }
  .board-game-info {
    overflow: visible;
  }
  .board-create-options {
    grid-template-columns: 1fr;
  }
  .room-state {
    display: none;
  }
}
</style>
