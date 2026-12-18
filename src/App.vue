<script setup>
import MessageNotice from './shared/MessageNotice.vue'
import { vWagerPulse } from './features/game/wager-pulse.js'
import { skillCost, skillRestriction } from './features/game/skill-rules.js'
import { ref, computed } from 'vue'
const settingsOpen = ref(false)
const chatTab = ref('language')
const skillGesture = ref(null)
const castOrigin = ref(null)
function showSkillDetails(card, event) {
  skillGesture.value = null
  selected.value = card.id
}
function beginSkillGesture(card, event) {
  if (event.button !== undefined && event.button !== 0) return
  const r = event.currentTarget.getBoundingClientRect()
  castOrigin.value = { x: r.left + r.width / 2, y: r.top + r.height / 2 }
  selected.value = card.id
  skillGesture.value = { x: event.clientX, y: event.clientY, pointerId: event.pointerId }
}
import EnergyBar from './features/game/EnergyBar.vue'
import GameAudio from './features/game/GameAudio.vue'
import TableChat from './features/game/TableChat.vue'
import Card from './Card.vue'
import SkillCaster from './SkillCaster.vue'
import SkillCardFace from './skills/SkillCardFace.vue'
import SkillFlight from './SkillFlight.vue'
import GameHistory from './features/game/GameHistory.vue'
import AccountHub from './AccountHub.vue'
import ProfileAvatar from './ProfileAvatar.vue'
import MatchSettings from './MatchSettings.vue'
import GameLobby from './features/lobby/GameLobby.vue'
import BoardGames from './features/lobby/BoardGames.vue'
const boardGamesOpen = ref(false)
import MatchResults from './features/game/MatchResults.vue'
import PlayerSeat from './features/game/PlayerSeat.vue'
import { opponentSlot } from './features/game/seat-layout.js'
import PrivateSkillResult from './features/game/PrivateSkillResult.vue'
import TurnClock from './features/game/TurnClock.vue'
import BetControls from './features/game/BetControls.vue'
import Contribution from './Contribution.vue'
import Avatar from './Avatar.vue'
import { useGameController } from './features/game/useGameController.js'
const {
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
} = useGameController()
const currentTurn = computed(() =>
  !contestRevealing.value && ['playing', 'speaking'].includes(room.value?.phase)
    ? room.value.players.find((p) => p.id === room.value.turn)
    : null,
)
const turnCaption = computed(() =>
  !currentTurn.value
    ? ''
    : room.value.paused
      ? `已暂停 · ${currentTurn.value.name}`
      : `${currentTurn.value.id === me.value?.id ? '轮到你' : currentTurn.value.name} · ${room.value.phase === 'speaking' ? '发言' : '行动'}`,
)
const headerSummary = computed(() => {
  const game = room.value
  if (!game) return ''
  if (game.phase === 'lobby') return '等待入座'
  if (game.phase === 'confirming') return '等待确认'
  const progress =
    game.rules?.mode === 'rounds'
      ? `第 ${game.hand}/${game.rules.rounds} 局`
      : `第 ${game.hand} 局 · ${ruleCaption.value}`
  const state = game.paused
    ? '暂停'
    : game.phase === 'dealer'
      ? '选先手'
      : game.phase === 'speaking'
        ? '发言'
        : game.phase === 'showdown'
          ? '结算'
          : game.phase === 'finished'
            ? '已结束'
            : '行动'
  const stage =
    game.phase === 'playing' || game.phase === 'speaking'
      ? { opening: '首圈', flop: '三枚公共符文', turn: '第四枚', river: '最后一轮' }[game.street]
      : ''
  return [progress, stage, state, matchClock.value].filter(Boolean).join(' · ')
})
</script>
<template>
  <main
    class="game-shell"
    :class="{
      ingame: !!room,
      preparing: ['lobby', 'confirming'].includes(room?.phase),
      'skill-dropping': draggingSkill,
      'scene-targeting': draggingSkill && chosenInfo?.category === 'scene',
    }"
  >
    <div class="scenery" aria-hidden="true">
      <div class="sun"></div>
      <div class="cloud cloud-one"></div>
      <div class="cloud cloud-two"></div>
      <div class="hill hill-back"></div>
      <div class="hill hill-front"></div>
      <div class="tree tree-left"></div>
      <div class="tree tree-right"></div>
      <div class="lantern lantern-left">福</div>
      <div class="lantern lantern-right">运</div>
    </div>
    <header class="game-header">
      <button v-if="session" class="back-button" @click="leave">‹ 退出</button>
      <div v-if="!room" class="brand">
        <h1>欢乐元素派对</h1>
        <small>{{ room ? '房间 ' + room.id : '符文竞技 · 欢乐同行' }}</small>
      </div>
      <div v-if="room" class="header-match-summary">
        <span class="match-stage-line" :title="headerSummary">{{ headerSummary }}</span>
        <strong
          v-if="currentTurn"
          class="current-turn-banner"
          :class="{ 'your-turn': myTurn || mySpeech, urgent: seconds <= 10 && !room.paused }"
          :key="room.turn + '-' + room.turnSeq"
          role="status"
          ><span class="turn-caption">{{ turnCaption }}</span
          ><span class="turn-seconds">{{ room.paused ? 'Ⅱ' : seconds + ' 秒' }}</span></strong
        >
      </div>
      <div class="header-controls">
        <AccountHub
          ref="accountHub"
          :token="authToken"
          :user="account"
          :in-match="!!room && !me?.withdrawn"
          :room-id="room?.phase === 'lobby' ? room.id : ''"
          @auth="accountAuth"
          @update="accountUpdate"
          @logout="accountLogout"
        />
        <button v-if="room" @click="panel = 'intel'">◉ 情报</button>
        <button @click="panel = 'rules'">玩法</button>
        <button @click="settingsOpen = true">⚙ 设置</button>
      </div>
    </header>
    <MessageNotice :text="error" type="error" />
    <GameLobby
      v-if="!room"
      :user="account"
      :token="authToken"
      :busy="busy || !!session"
      @account="accountHub.open($event)"
      @boards="authToken ? (boardGamesOpen = true) : accountHub.open('profile')"
      @update="accountUpdate"
      @create="enter($event.quick ? 'quick' : 'create', $event)"
      @join="enter('join', $event)"
    />
    <template v-else>
      <section class="arena" data-seat-layout="five" :data-opponents="opponents.length">
        <div class="table-shadow"></div>
        <div class="table-rim">
          <div class="table-felt">
            <div class="felt-emblem">符 文 阵 <span>RUNE ARENA</span></div>
          </div>
        </div>
        <div class="opponent-seats">
          <PlayerSeat
            v-for="(p, i) in opponents"
            :key="p.id"
            :player="p"
            :phase="room.phase"
            :token="authToken"
            :events="room.events"
            :index="opponentSlot(i, opponents.length)"
            :seat="seatNo(p.id)"
            :active="room.turn === p.id && room.phase === 'playing' && !contestRevealing"
            :dealer="room.players[room.dealer]?.id === p.id"
            :seconds="seconds"
            :duration="room.actionSeconds"
            :paused="room.paused"
            :targetable="targetable(p)"
            :effect="effect"
            :stage="showdownStage"
            :amount="showdown.contribution(p)"
            :label="
              showdownStage === 'idle'
                ? p.allIn
                  ? '全部投入'
                  : p.seen
                    ? '已查看'
                    : '隐藏中'
                : displayText(p.handName || '无需亮符文')
            "
            @target="target = $event"
            @profile="
              ($event) => {
                selectedPlayer = $event
                panel = 'stats'
              }
            "
          />
        </div>
        <div v-if="room.phase === 'lobby'" class="table-center lobby-center">
          <header class="room-preparation-header">
            <div>
              <h2>伙伴就位，准备开始</h2>
              <p>
                {{ room.players.length }} / 5 人 · 起始 {{ room.startingChips || 200 }} 积分 ·
                {{ room.actionSeconds || 60 }} 秒
              </p>
            </div>
            <button @click="accountHub.open('friends')">邀请好友</button>
          </header>
          <template v-if="host"
            ><MatchSettings
              v-model:chips="initialChips"
              v-model:minimum="minimumBet"
              v-model:seconds="actionSeconds"
              v-model:rules="matchRules"
            />
            <div class="room-preparation-toolbar">
              <div class="lobby-bot-tools">
                <select v-model="strategy" aria-label="人机策略">
                  <option value="random">混合型人机</option>
                  <option value="careful">谨慎型人机</option>
                  <option value="aggressive">激进型人机</option>
                </select>
                <button
                  :disabled="busy || room.players.length === 5"
                  @click="command('bot', { strategy })"
                >
                  添加人机
                </button>
                <button :disabled="busy || room.players.length === 5" @click="command('fill')">
                  补齐人机
                </button>
              </div>
              <div class="lobby-start-actions">
                <button
                  :disabled="busy"
                  @click="
                    command('settings', {
                      startingChips: initialChips,
                      minimumBet,
                      gameplay,
                      actionSeconds,
                      rules: matchRules,
                    })
                  "
                >
                  保存比赛设置
                </button>
                <button
                  class="gold"
                  :disabled="busy || room.players.length < 2"
                  @click="command('start')"
                >
                  开局 · 暗符文与黑白配
                </button>
              </div>
            </div>
          </template>
          <p v-else>等房主开局…</p>
        </div>
        <div v-else-if="room.phase === 'confirming'" class="table-center confirmation-center">
          <h2>{{ me?.ready ? '已确认，等待其他玩家' : '确认参加比赛' }}</h2>
          <p>{{ ruleCaption }} · 每人入场 {{ room.startingChips }} 积分</p>
          <div class="ready-actions">
            <button
              class="gold"
              :disabled="busy || me?.ready"
              @click="command('ready', { value: true })"
            >
              {{ me?.ready ? '已确认参与' : '确认参与' }}</button
            ><button :disabled="busy" @click="command('ready', { value: false })">返回准备</button>
          </div>
          <small>全员确认且积分足够才锁定入场积分并开局。</small>
        </div>
        <div v-else-if="room.phase === 'dealer'" class="table-center dealer-center">
          <h2>{{ isDuel ? '石头 · 剪刀 · 布' : '黑 · 白 · 配' }}</h2>
          <p>第 {{ room.contest.length + 1 }} 轮 · {{ room.candidates.length }} 人争先</p>
          <div class="contest-seats">
            <span
              v-for="id in room.candidates"
              :key="id"
              :class="{ ready: room.players.find((p) => p.id === id)?.choiceReady }"
              >{{ pname(id) }}
              {{ room.players.find((p) => p.id === id)?.choiceReady ? '✓' : '…' }}</span
            >
          </div>
          <p v-if="room.contest.length" class="contest-last">
            {{ displayText(room.contest.at(-1).note) }}<br /><span
              v-for="(color, id) in room.contest.at(-1).choices"
              :key="id"
              >{{ pname(id) }} {{ gestures[color]?.icon }}　</span
            >
          </p>
          <div class="turn-indicator">
            <b>{{
              myDealer ? '大家同时选择' : me?.choiceReady ? '已提交，等大家选好' : '等待本轮结果'
            }}</b
            ><strong>{{ room.paused ? 'Ⅱ' : seconds + 's' }}</strong>
          </div>
          <small>选择先保密，全部选好后一起揭晓</small>
        </div>
        <div v-else class="table-center">
          <div class="pot reward-core" :class="{ settled: room.phase === 'showdown' }">
            <span v-if="potBurst && room.phase === 'playing'" :key="potBurst" class="deposit-flight"
              >+{{ lastDeposit }}</span
            ><span>{{ showdownStage === 'ranking' ? '已由胜者收取' : '本局积分池' }}</span
            ><strong>{{ showdown.pool(room) }}<small> 积分</small></strong>
          </div>
          <TransitionGroup name="deal" tag="div" class="community-cards"
            ><Card
              v-for="n in 5"
              :key="`${room.hand}-${n}`"
              data-skill-player="board"
              :data-skill-slot="n - 1"
              :card="room.board[n - 1]"
          /></TransitionGroup>
          <p
            class="round-note"
            :class="{ 'match-ended-note': ['finished', 'showdown'].includes(room.phase) }"
          >
            {{
              room.phase === 'finished'
                ? '比赛已结束，积分已结算回账户'
                : room.phase === 'showdown'
                  ? '本局结束，查看结算'
                  : room.phase === 'speaking'
                    ? '先听大家说，再决定怎么出符文'
                    : room.phase === 'playing'
                      ? opening
                        ? '首圈所有私有符文封存；投入前禁止任何查看符文'
                        : '每圈行动一次；隐藏符文半价，查看符文后不能再蒙'
                      : ''
            }}
          </p>
        </div>
        <MatchResults
          v-if="showdownStage === 'ranking'"
          :key="room.id + '-' + room.hand"
          :room="room"
          :host="host"
          :busy="busy"
          :display-text="displayText"
          @next="command(room.phase === 'finished' ? 'reset' : 'next')"
        />
      </section>
      <section v-if="!['lobby', 'confirming'].includes(room.phase)" class="hand-dock">
        <div
          class="self-player"
          :class="{
            'skill-can-target': targetable(me || {}),
            'skill-source': effect?.actor === me?.id,
            'skill-affected': effect?.target === me?.id,
            active: myTurn || mySpeech || myDealer,
          }"
        >
          <div class="self-seat-top">
            <div
              class="contribution self-wager"
              :aria-label="`总投入 ${me?.total || 0}，本轮投入 ${me?.bet || 0}`"
            >
              <span class="wager-summary-label">本局累计</span><b>{{ me?.total || 0 }}</b
              ><span class="wager-summary-label">上次投入</span
              ><strong v-wager-pulse="me?.total || 0"
                >{{ me?.lastBlind ? '++' : '+' }}{{ me?.bet || 0 }}</strong
              >
            </div>
          </div>
          <small v-if="me?.folded || me?.allIn">{{
            me?.folded ? '已退出本轮' : '已全部投入'
          }}</small>
        </div>

        <div class="dock-main">
          <div class="action-bar">
            <strong v-if="contestRevealing" class="contest-reading"
              >本轮结果展示中 · 请查看各玩家出招</strong
            >
            <template v-else-if="myDealer"
              ><template v-if="isDuel"
                ><button
                  v-for="kind in ['rock', 'scissors', 'paper']"
                  :key="kind"
                  class="duel-choice"
                  :disabled="busy"
                  @click="act('choose', { color: kind })"
                >
                  {{ gestures[kind].icon }} {{ gestures[kind].label }}</button
                ><small>同时揭晓，胜者先行动；平局重新出拳</small></template
              ><template v-else
                ><button
                  class="choose-black"
                  :disabled="busy"
                  @click="act('choose', { color: 'black' })"
                >
                  ● 选黑</button
                ><button
                  class="choose-white"
                  :disabled="busy"
                  @click="act('choose', { color: 'white' })"
                >
                  ○ 选白</button
                ><small>少数方晋级，剩两人改为石头剪刀布</small></template
              ></template
            >

            <template v-else-if="!['lobby', 'confirming', 'dealer'].includes(room.phase)"
              ><BetControls
                :minimum="room.currentBet"
                :chips="me.chips"
                :blind="blindDiscount"
                :busy="busy || !myTurn"
                @bet="commit"
                @fold="act('fold')"
                @allin="act('allin')"
            /></template>
            <template v-else
              ><div v-if="!['finished', 'showdown'].includes(room.phase)" class="waiting-pill">
                {{
                  room.phase === 'lobby'
                    ? '等待开始，先分配封印符文，再黑白配选先手'
                    : room.phase === 'dealer'
                      ? '已提交，等待大家一起揭晓'
                      : room.phase === 'finished'
                        ? '比赛已结束，积分已结算回账户'
                        : room.phase === 'showdown'
                          ? '本局已结束，查看组合排行'
                          : room.paused
                            ? '对局已暂停，可在测试台继续'
                            : room.phase === 'speaking'
                              ? `听听 ${pname(room.turn)} 怎么说…`
                              : room.phase === 'playing'
                                ? `等待 ${pname(room.turn)} 出招…`
                                : '本局结束，查看本局结算'
                }}
              </div>
              <button v-if="me?.prediction" @click="panel = 'predict'">查看读心</button></template
            >
          </div>
          <div class="hand-row">
            <div
              class="hole-area"
              :data-skill-player="me?.id"
              :class="{ 'skill-can-target': targetable(me || {}) }"
            >
              <div class="own-contribution-mobile">
                <Contribution
                  :total="me ? showdown.contribution(me) : 0"
                  :current="['collect', 'ranking'].includes(showdownStage) ? 0 : me?.bet || 0"
                />
              </div>
              <span class="hand-label"
                >我的符文
                <small>{{
                  me?.folded
                    ? '已退出本轮 · 不展示'
                    : me?.seen
                      ? '已查看符文 · 全价'
                      : '未查看符文 · 已封存'
                }}</small></span
              >

              <div class="hole-cards">
                <div
                  v-for="n in 2"
                  :key="n"
                  class="card-button"
                  :data-skill-player="me?.id"
                  :data-skill-slot="n - 1"
                  role="group"
                  :aria-label="`我的第 ${n} 张私有符文`"
                >
                  <Card
                    :card="me?.folded ? undefined : me?.hole?.[n - 1]"
                    :back="!(me?.folded ? undefined : me?.hole?.[n - 1])"
                  /><small v-if="changeFor(n - 1)" class="card-change-tag"
                    >{{ catalog[changeFor(n - 1).effect]?.name }} · 第{{ n }}张</small
                  >
                </div>
                <button
                  v-if="!opening && !me?.seen && !me?.folded && room.phase === 'playing'"
                  class="reveal-own reveal-highlight"
                  :disabled="busy || !myTurn"
                  @click="act('look')"
                >
                  查看符文
                </button>
              </div>
            </div>
            <div class="hand-divider"></div>
            <div v-if="room.gameplay !== 'classic'" class="skill-hand">
              <div class="hand-label">
                技能库
                <small :title="skillRestriction(me)"
                  >圣水 {{ me?.points }} / 15 ·
                  {{ skillRestriction(me) || '点数够可连续使用' }}</small
                >
              </div>
              <TransitionGroup v-if="heldCards.length" name="draw" tag="div" class="skill-cards"
                ><button
                  v-for="(c, i) in heldCards"
                  :key="c.id"
                  class="skill-card"
                  :class="[c.kind, { picked: selected === c.id }]"
                  :style="{ '--i': i }"
                  @pointerdown="beginSkillGesture(c, $event)"
                  @click="showSkillDetails(c, $event)"
                  :data-skill-card-id="c.id"
                  :aria-label="catalog[c.kind].name"
                >
                  <SkillCardFace :kind="c.kind" :cost="skillCost(c.kind, me)" /></button
              ></TransitionGroup>
              <p v-if="!me?.skillCards?.length" class="empty-hand">
                {{
                  ['lobby', 'confirming'].includes(room.phase)
                    ? '揭示三枚公共符文后发放技能'
                    : opening
                      ? '完成首圈隐藏阶段后发技能'
                      : '本轮技能已用完，下一轮补发'
                }}
              </p>
            </div>
          </div>
        </div>
        <div class="dock-tools">
          <button v-if="personalChanges.length" class="change-alert" @click="panel = 'changes'">
            ⚑ 私有符文变动 {{ personalChanges.length }}</button
          ><button class="quick-chat-trigger" @click="panel = 'chat'">💬 快捷发言</button
          ><button v-if="myTurn && !opening" @click="panel = 'predict'">读心预测</button
          ><button class="dock-intel" @click="panel = 'intel'">
            ◉ 情报 <span>{{ me?.intel?.length || 0 }}</span></button
          ><button @click="panel = 'logs'">☷ 对局记录</button
          ><button v-if="host" @click="panel = 'dev'">⚙ 测试台</button>
        </div>
        <SkillCaster
          v-if="chosen"
          :key="chosen.id"
          :card="chosen"
          :info="chosenInfo"
          :players="room.players"
          :self-id="me.id"
          :hole="me.folded ? [] : me.hole"
          :allowed="skillAllowed"
          :busy="busy"
          :gesture="skillGesture"
          v-model:index="swapIndex"
          v-model:suit="suit"
          v-model:target="target"
          v-model:peek-index="peekIndex"
          @close="selected = null"
          @use="castSkill"
          @drag="draggingSkill = $event"
        />
        <SkillFlight
          v-if="effect && catalog[effect.effect]"
          :key="effect.id"
          :event="effect"
          :players="room.players"
          :self-id="me?.id"
          :origin="castOrigin"
        />
      </section>
    </template>
    <footer v-if="room" class="game-status-bar">
      <div
        class="self-player footer-self-avatar"
        :class="{ 'own-turn': myTurn || mySpeech, urgent: seconds <= 10 && !room.paused }"
        :data-skill-player="me?.id"
      >
        <TableChat :events="room.events" :player-id="me?.id" />
        <button
          class="portrait-ring avatar-button"
          aria-label="查看我的本场统计"
          @click="
            () => {
              selectedPlayer = me.id
              panel = 'stats'
            }
          "
        >
          <span
            v-if="myTurn || mySpeech"
            class="avatar-countdown"
            role="timer"
            :aria-label="room.paused ? '已暂停' : `你的行动剩余 ${seconds} 秒`"
            >{{ room.paused ? 'Ⅱ' : seconds }}</span
          >
          <ProfileAvatar v-else-if="me?.userId" :index="me.avatar" :size="44" /><Avatar
            v-else
            :seat="selfSeat"
          /><span
            v-if="me?.counterReady || me?.rollbackReady"
            class="counter-badge"
            :title="
              [me?.counterReady ? '反窥已准备' : '', me?.rollbackReady ? '回溯已准备' : '']
                .filter(Boolean)
                .join(' · ')
            "
            >{{ me?.rollbackReady ? '↶' : '⬡' }}</span
          >
        </button>
      </div>

      <span class="rank-badge">{{ account?.level || '初入牌桌' }}</span
      ><span
        >本场剩余积分 <b>{{ me?.chips || 0 }}</b></span
      ><EnergyBar :value="me?.points || 0" /><button
        @click="panel = panel === 'chat' ? '' : 'chat'"
      >
        💬 聊天
      </button>
    </footer>
    <div v-if="resumeCandidate && !room" class="modal-shade confirm-shade">
      <section class="dialog" role="dialog" aria-modal="true" aria-label="返回已参加的对局">
        <h2>返回当前对局？</h2>
        <p>你已参加房间 {{ resumeCandidate.name || resumeCandidate.id }}，是否重新进入？</p>
        <div class="button-row">
          <button class="gold" :disabled="busy" @click="resumeGame">返回对局</button
          ><button :disabled="busy" @click="dismissResume">暂留大厅</button>
        </div>
        <small>暂留大厅不会退出比赛或退还入场积分。</small>
      </section>
    </div>
    <GameAudio :room="room" :settings-open="settingsOpen" @close="settingsOpen = false">
      <button @click="fullscreen">切换全屏</button
      ><button
        @click="
          () => {
            panel = 'disclaimer'
            settingsOpen = false
          }
        "
      >
        纯游戏 · 说明
      </button>
    </GameAudio>
    <aside v-if="panel === 'chat'" class="quick-chat-panel" aria-label="快捷交流">
      <nav>
        <button
          :class="{ active: chatTab === 'language' }"
          :aria-pressed="chatTab === 'language'"
          @click="chatTab = 'language'"
        >
          语言</button
        ><button
          :class="{ active: chatTab === 'emoji' }"
          :aria-pressed="chatTab === 'emoji'"
          @click="chatTab = 'emoji'"
        >
          表情
        </button>
      </nav>
      <div v-if="chatTab === 'language'" class="preset-lines">
        <button
          v-for="line in quickLines"
          :key="line"
          @click="
            () => {
              act('speak', { text: line })
              panel = ''
            }
          "
        >
          {{ line }}
        </button>
      </div>
      <div v-else class="preset-emoji">
        <button
          v-for="(icon, key) in { laugh: '😆', shock: '😲', sleep: '😴', cheer: '🥳' }"
          :key="key"
          @click="
            () => {
              act('speak', { text: '[gif:' + key + ']' })
              panel = ''
            }
          "
        >
          {{ icon }}
        </button>
      </div>
    </aside>
    <div v-if="exitOpen" class="modal-shade">
      <section class="dialog exit-dialog" role="dialog" aria-modal="true" aria-label="退出比赛">
        <h2>确认强制退出比赛？</h2>
        <p>
          你仍持有的全部比赛积分（含本局已投入部分）会平分给其他在场玩家，本次入场不会返还账户积分。
        </p>
        <p>
          当前预计放弃
          {{
            (me?.chips || 0) + (['showdown', 'finished'].includes(room.phase) ? 0 : me?.total || 0)
          }}
          积分。以前局数已经输掉的积分不会重复分配。
        </p>
        <div class="button-row">
          <button class="fold" :disabled="busy" @click="withdraw">确认强退并分出积分</button
          ><button @click="exitOpen = false">继续比赛</button>
        </div>
      </section>
    </div>
    <PrivateSkillResult
      v-if="privateResults.length"
      :result="privateResults[0]"
      :player-name="pname(privateResults[0].target)"
      :face="face"
      :display-text="displayText"
      @close="privateResults.shift()"
    />

    <div v-if="panel && panel !== 'chat'" class="modal-shade" @click.self="panel = ''">
      <section
        class="dialog"
        :class="{ wide: panel === 'rules', 'history-dialog': panel === 'logs' }"
      >
        <button class="close" @click="panel = ''">×</button>
        <template v-if="panel === 'stats'"
          ><h2>{{ profile?.name }} · 本场统计</h2>
          <button v-if="profile?.userId" @click="accountHub.openPlayer(profile.userId)">
            查看玩家主页 / 添加好友
          </button>
          <div class="stats-grid">
            <article>
              <span>平均思考时间</span
              ><b>{{ avg((profileStats.thinkMillis || 0) / 1000, profileStats.decisions) }} 秒</b
              ><small>{{ profileStats.decisions || 0 }} 次已计时行动</small>
            </article>
            <article>
              <span>本场胜率</span
              ><b>{{
                profileStats.hands
                  ? (((profileStats.wins || 0) / profileStats.hands) * 100).toFixed(1) + '%'
                  : '—'
              }}</b
              ><small>{{ profileStats.wins || 0 }} 胜 / {{ profileStats.hands || 0 }} 手</small>
            </article>
            <article>
              <span>每局平均积分变化</span
              ><b>{{
                avg((profileStats.gain || 0) - (profileStats.loss || 0), profileStats.hands)
              }}</b
              ><small
                >平均增加 {{ avg(profileStats.gain || 0, profileStats.hands) }} / 减少
                {{ avg(profileStats.loss || 0, profileStats.hands) }}</small
              >
            </article>
            <article>
              <span>每手平均洞察变化</span
              ><b>{{
                avg(
                  (profileStats.pointGain || 0) - (profileStats.pointLoss || 0),
                  profileStats.hands,
                )
              }}</b
              ><small
                >增加 {{ avg(profileStats.pointGain || 0, profileStats.hands) }} / 减少
                {{ avg(profileStats.pointLoss || 0, profileStats.hands) }}</small
              >
            </article>
          </div>
          <p class="stat-note">
            仅统计当前房间本场，并列胜者平分本局积分池；思考时间排除暂停。快速模拟不计未实际计时的操作。样本少时波动较大，不能用于预测下一手。
          </p></template
        >
        <template v-else-if="panel === 'disclaimer'"
          ><h2>游戏说明与开发状态</h2>
          <p>
            本项目是尚在开发的玩法原型，不代表已获准公开出版或运营。名称与美术调整不能替代监管要求。
          </p>
          <p>
            积分与技能能量都是游戏虚拟数值，不具备现金价值。无充值、提现、兑换、账户间赠送或现金与实物奖品。
          </p>
          <p>
            入场时从账户锁定房间设定的初始积分。胜者收取本局全部积分池，并列胜者平分；比赛结束将实际剩余积分返还账户。强退会将该次入场仍持有的比赛资产分给其他在场玩家。
          </p>
          <p>
            当前未接入正式实名验证、防沉迷系统，也未完成游戏出版审批核验；不得将此原型宣称为已合规上线。正式向公众提供服务前应核实并落实适用要求。
          </p>
          <p>
            这是数字与元素组合玩法，符文属性可能重复。请勿用于真实财物结算、抽成、场外兑换或其他赌博活动。测试房间和数据可能重置。
          </p>
          <button class="gold" @click="panel = ''">了解，返回游戏</button></template
        >
        <template v-else-if="panel === 'changes'"
          ><h2>我的私有符文变动</h2>
          <p>按时间倒序显示。未查看符文时，只提示操作和位置，不揭示真实符文。</p>
          <article v-for="e in personalChanges" :key="e.id" class="personal-change">
            <small>第 {{ e.hand }} 手 · {{ streets[e.street] }} · {{ pname(e.actor) }}</small>
            <h3>{{ catalog[e.effect]?.name }}</h3>
            <div v-for="(c, i) in e.changes.filter((c) => c.player === me.id)" :key="i">
              <p>
                你的第 {{ c.index + 1 }} 张符文
                {{ c.suit !== undefined ? ' · 新元素 ' + suits[c.suit] : '' }}
              </p>
              <div v-if="c.before && c.after" class="private-card-diff">
                <Card :card="c.before" small /><span>→</span><Card :card="c.after" small /><small
                  >{{ face(c.before) }} → {{ face(c.after) }}</small
                >
              </div>
              <small v-else>当时未查看符文：封印面已更新，仍保持隐藏符文状态。</small>
            </div>
          </article></template
        >
        <template v-else-if="panel === 'rules'"
          ><h2>欢乐元素派对 · 玩法</h2>
          <ol>
            <li>
              房主设置初始积分和四种比赛胜法之一。全员确认参加后，服务端检查余额并锁定入场积分；积分跨局保留。
            </li>
            <li>每人两枚封印符文；同时黑白配、最后两人猜拳决定先手，全部提交后统一揭晓。</li>
            <li>
              先手开始，每人行动一次；可消耗积分或退出本轮。随后依次揭示三枚、第四枚、第五枚公共符文。
            </li>
            <li>
              查看自己的符文后按全额消耗；保持封印时消耗减半，首圈没有减半。行动量在当前基准至两倍之间选择，积分不足时可用尽剩余积分。
            </li>
            <li>
              按技能点消耗使用技能，点数足够可连续使用；守护符持有时被动生效。窥探可能看到伪装。
            </li>
            <li>
              最终用两枚私有符文和五枚公共符文选最佳五枚比较。由低到高为最大数字、两枚同数、双组同数、三枚同数、数字五连、五枚同元素、三加二、四枚同数、同元素五连；数字五连中
              14 也可作为最小值与 2、3、4、5 组合。
            </li>
            <li>
              胜者收取整个积分池，并列胜者平分。比赛按指定局数、达到目标积分、有人输光、或时间上限四选一结束；限时赛等待当前局结束再结算。最终按比赛积分排名。
            </li>
            <li>
              每局可免费预测一次对手动作，命中 +1
              技能能量，失败不扣资源。技能能量每局从0开始，每到一位玩家的行动回合，该玩家增加2，其他在场玩家各增加1，上限15。
            </li>
            <li>游戏积分与技能能量均不可购买、提现或兑换，没有现金或实物奖品。</li>
          </ol></template
        >
        <template v-else-if="panel === 'predict'"
          ><span class="eyebrow">猜动作，不是猜随机数</span>
          <h2>读心预测</h2>
          <p>听完他的发言，看看他的投入。下一步他会怎么做？</p>
          <template v-if="!me?.prediction"
            ><label
              >预测对手<select v-model="target">
                <option v-for="p in targets.filter((p) => !p.allIn)" :key="p.id" :value="p.id">
                  {{ p.name }}
                </option>
              </select></label
            >
            <div class="prediction-options">
              <button
                v-for="(label, key) in actionNames"
                :key="key"
                :class="{ selected: prediction === key }"
                @click="prediction = key"
              >
                {{ label }}
              </button>
            </div>
            <p>免费预测，命中 +1 技能能量，失败不扣除。</p>
            <button
              class="purple"
              :disabled="busy || !myTurn || !target || targets.find((p) => p.id === target)?.allIn"
              @click="act('predict', { target, predictKind: prediction })"
            >
              锁定预测</button
            ><small>每手一次，仅在你的行动回合提交。</small></template
          >
          <div v-else class="prediction-result">
            <h3>{{ pname(me.prediction.target) }} · {{ actionNames[me.prediction.kind] }}</h3>
            <p>
              {{
                {
                  pending: '预测已锁定，等待其下一次行动',
                  hit: '猜中了！洞察积分已到账',
                  miss: '猜错了，对手没有按你的预期行动',
                  refund: '没有后续动作，预测自动取消',
                }[me.prediction.status]
              }}
            </p>
          </div></template
        >
        <template v-else-if="panel === 'intel'"
          ><h2>你的私人情报</h2>
          <p v-if="!me?.intel?.length">使用「窥探」或触发「反窥」后，情报会出现在这里。</p>
          <div v-for="(i, n) in me?.intel" :key="n" class="intel-item">
            <b>{{ pname(i.target) }}</b
            ><Card v-if="i.card.rank" :card="i.card" /><small>{{ displayText(i.note) }}</small>
          </div></template
        >
        <template v-else-if="panel === 'logs'">
          <GameHistory
            :events="room.events || []"
            :players="room.players"
            :self-id="me?.id"
            :streets="streets"
            :display-text="displayText"
          />
        </template>
        <template v-else-if="panel === 'dev'"
          ><h2>开发测试台</h2>
          <p>暂停时可单步推进，方便观察每个人的私有符文效果与回合变化。</p>
          <div class="dev-buttons">
            <button :disabled="busy" @click="command('pause', { value: !room.paused })">
              {{ room.paused ? '▶ 恢复计时' : 'Ⅱ 暂停对局与计时' }}</button
            ><button
              :disabled="busy || !['playing', 'speaking', 'dealer'].includes(room.phase)"
              @click="command('step', { all: false })"
            >
              人机单步</button
            ><button
              :disabled="busy || !['playing', 'speaking', 'dealer'].includes(room.phase)"
              @click="command('step', { all: true })"
            >
              代打当前座位一步</button
            ><button
              :disabled="busy || room.phase === 'lobby' || room.phase === 'finished'"
              @click="command('simulate')"
            >
              模拟到整场结束</button
            ><button
              :disabled="busy"
              @click="
                ($event) => {
                  command('reset')
                  panel = ''
                }
              "
            >
              重置房间
            </button>
          </div></template
        >
      </section>
    </div>
  </main>
  <BoardGames
    v-if="boardGamesOpen && authToken"
    :token="authToken"
    :user="account"
    @close="boardGamesOpen = false"
  />
</template>
