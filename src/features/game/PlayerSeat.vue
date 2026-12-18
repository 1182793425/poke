<script setup>
import { vWagerPulse } from './wager-pulse.js'
import { ref, watch, onUnmounted } from 'vue'
import ProfileAvatar from '../../ProfileAvatar.vue'
import Avatar from '../../Avatar.vue'
import Card from '../../Card.vue'
import TableChat from './TableChat.vue'
import { skillRestriction } from './skill-rules.js'
const props = defineProps({
  token: String,
  phase: String,
  player: Object,
  events: Array,
  index: Number,
  seat: Number,
  active: Boolean,
  dealer: Boolean,
  seconds: Number,
  duration: Number,
  paused: Boolean,
  targetable: Boolean,
  effect: Object,
  stage: String,
  amount: Number,
  label: String,
})
const accountRank = ref('')
let rankRequest
watch(
  () => [props.player?.userId, props.player?.level, props.token],
  async () => {
    rankRequest?.abort()
    accountRank.value = ''
    if (props.player?.level || !props.player?.userId || !props.token) return
    const controller = new AbortController()
    rankRequest = controller
    try {
      const response = await fetch('/api/users/' + encodeURIComponent(props.player.userId), {
        headers: { Authorization: 'Bearer ' + props.token },
        signal: controller.signal,
      })
      const data = await response.json()
      if (response.ok && !controller.signal.aborted) accountRank.value = data.level || ''
    } catch {}
  },
  { immediate: true },
)
onUnmounted(() => rankRequest?.abort())
const emit = defineEmits(['target', 'profile'])
</script>
<template>
  <article
    class="player-seat compact-seat"
    :data-skill-player="player.id"
    :class="[
      'seat-' + index,
      {
        active,
        'turn-urgent': active && seconds <= 10 && !paused,
        folded: player.folded,
        'skill-can-target': targetable,
        'skill-source': effect?.actor === player.id,
        'skill-affected': effect?.target === player.id,
        'seat-revealed': stage !== 'idle' && !player.folded,
      },
    ]"
    @click="emit('target', player.id)"
  >
    <TableChat :events="events" :player-id="player.id" />
    <div class="seat-top">
      <button
        class="seat-person"
        :aria-label="'查看' + player.name + '本场统计'"
        @click.stop="emit('profile', player.id)"
      >
        <span class="portrait-ring"
          ><span
            v-if="active"
            class="avatar-countdown"
            role="timer"
            :aria-label="paused ? '已暂停' : `剩余 ${seconds} 秒`"
            >{{ paused ? 'Ⅱ' : seconds }}</span
          ><ProfileAvatar v-else-if="player.userId" :index="player.avatar" :size="30" /><Avatar
            v-else
            :seat="seat"
          /><i v-if="dealer" class="dealer-badge" aria-label="先手">先</i></span
        ><b
          ><span v-if="active" class="turn-name-arrow" aria-label="当前行动">➜ </span
          >{{ player.name }}</b
        >
      </button>
      <div
        v-if="!['lobby', 'confirming'].includes(phase)"
        class="contribution opponent-wager"
        :aria-label="`总投入 ${amount}，本轮投入 ${player.bet || 0}`"
      >
        <strong v-wager-pulse="player.total || 0"
          >{{ stage === 'idle' && player.lastBlind ? '++' : '+'
          }}{{ stage === 'collect' || stage === 'ranking' ? 0 : player.bet || 0 }}</strong
        ><small class="opponent-total" :aria-label="`本局累计投入 ${player.total || 0}`">{{
          player.total || 0
        }}</small>
        <div class="opponent-rank" aria-label="玩家段位">
          {{ player.level || accountRank || (player.bot ? '练习人机' : '—') }}
        </div>
      </div>
    </div>
    <div v-if="!['lobby', 'confirming', 'dealer'].includes(phase)" class="opponent-cards">
      <Card
        v-for="n in 2"
        :key="player.id + '-' + n"
        :data-skill-player="player.id"
        :data-skill-slot="n - 1"
        :card="player.hole?.[n - 1]"
        :back="!player.hole?.[n - 1]"
      />
    </div>
    <div v-if="['lobby', 'confirming'].includes(phase)" class="seat-ready">
      {{
        phase === 'confirming'
          ? player.ready
            ? '已确认'
            : '待确认'
          : player.bot
            ? '人机就绪'
            : '已入座'
      }}
    </div>
    <div v-else class="seat-caption" :title="skillRestriction(player)">
      <span>{{
        player.withdrawn
          ? '已离场'
          : player.folded
            ? '退出本轮'
            : [
                player.flowBlocked ? '断流' : '',
                player.skillLimited ? '禁咒' : '',
                player.comboTax ? '连招税' : '',
              ]
                .filter(Boolean)
                .join(' · ') || label
      }}</span
      ><small v-if="stage === 'idle'">余 {{ player.chips }}</small
      ><strong v-else-if="stage === 'collect' || stage === 'ranking'">{{
        player.won ? '+ ' + player.won : '0'
      }}</strong>
    </div>
  </article>
</template>
