<script setup>
import { ref, computed } from 'vue'
import Card from '../../Card.vue'
const props = defineProps({ room: Object, host: Boolean, busy: Boolean, displayText: Function })
const emit = defineEmits(['next'])
const opened = ref(true)
function hole(row) {
  return props.room.players.find((p) => p.id === row.playerId)?.hole || []
}
function used(row, card) {
  return row.cards.some((c) => c.rank === card?.rank && c.suit === card?.suit)
}
const ranking = computed(() => [...props.room.players].sort((a, b) => b.chips - a.chips))
</script>
<template>
  <div v-if="!opened" class="results-reopen-anchor">
    <button class="reopen-results" @click="opened = true">查看本局结算</button>
  </div>
  <Teleport to="body"
    ><div v-if="opened" class="modal-shade match-results-shade">
      <section
        class="result-banner ranked-result match-results"
        role="dialog"
        aria-modal="true"
        aria-label="对局结算排行"
      >
        <button class="close" aria-label="返回桌面" @click="opened = false">×</button
        ><span>✦ {{ room.phase === 'finished' ? '本场结算' : '答案揭晓' }} ✦</span>
        <h2>{{ room.phase === 'finished' ? '本场积分排行' : '组合排行 · 获胜者置顶' }}</h2>
        <div class="showdown-list">
          <article
            v-for="row in room.showdown"
            :key="row.playerId"
            class="showdown-row"
            :class="{ winner: row.winner, folded: row.folded }"
          >
            <div class="standing-name">
              <strong>{{ row.rank }}</strong
              ><b class="standing-identity"
                ><span>{{ row.name }}</span
                ><i v-if="row.folded" class="folded-badge" aria-label="已弃牌">弃</i></b
              ><small>{{ row.folded ? '手牌不公开' : displayText(row.handName) }}</small>
            </div>
            <div class="standing-cards">
              <div class="result-hole">
                <Card
                  v-for="n in 2"
                  :key="n"
                  :card="hole(row)[n - 1]"
                  :back="!hole(row)[n - 1]"
                  :class="{ unused: !used(row, hole(row)[n - 1]) }"
                  small
                />
              </div>
              <i class="result-divider"></i>
              <div class="result-board">
                <Card
                  v-for="(c, i) in room.board"
                  :key="i"
                  :card="c"
                  :class="{ unused: !used(row, c) }"
                  small
                />
              </div>
            </div>
            <div class="standing-reward">
              <b>{{ row.won ? '赢得 ' + row.won : '' }}</b
              ><small>{{ row.net >= 0 ? '+' : '' }}{{ row.net }} 积分</small>
            </div>
          </article>
        </div>
        <div v-if="room.phase === 'finished'" class="ranking">
          <span
            v-for="(p, i) in ranking"
            :key="p.id"
            :class="{ champion: p.chips === ranking[0]?.chips }"
            >{{ ranking.findIndex((q) => q.chips === p.chips) + 1 }}. {{ p.name }}
            <b>{{ p.chips }} 积分</b></span
          >
        </div>
        <p v-if="room.phase === 'finished'">{{ room.finishReason }} · 比赛积分已结算回账户</p>
        <button v-if="host" class="gold" :disabled="busy" @click="emit('next')">
          {{ room.phase === 'finished' ? '再来一场' : '下一局，顺序轮值先手' }} →</button
        ><small v-else>等待房主开始下一手</small>
      </section>
    </div></Teleport
  >
</template>
<style scoped>
.match-results-shade {
  z-index: 75;
}
.match-results.result-banner {
  position: relative;
  left: auto;
  top: auto;
  transform: none;
  width: 700px;
  max-width: 96vw;
  max-height: 92dvh;
  overflow: auto;
  padding: 24px;
  animation: none;
  margin: 0;
}
.match-results h2 {
  font-size: var(--text-lg);
  margin: 10px 0 18px;
}
.match-results .showdown-list {
  max-height: none;
  overflow: visible;
}
.match-results .showdown-row {
  background: var(--panel-inner);
  border-color: var(--line);
  padding: 9px 12px;
  min-height: 66px;
}
.match-results .showdown-row.winner {
  background: color-mix(in srgb, var(--panel-inner) 80%, var(--color-accent));
  border-color: var(--accent);
}
.match-results .standing-name small {
  color: var(--muted);
}
.match-results .standing-reward b {
  color: var(--accent);
}
.match-results .ranking {
  font-size: var(--text-sm);
  gap: 7px;
}
.match-results > p {
  font-size: var(--text-sm);
}
.match-results > .gold {
  margin-top: 15px;
}
.results-reopen-anchor {
  position: absolute;
  inset-inline: 0;
  top: 65%;
  display: flex;
  justify-content: center;
  pointer-events: none;
  z-index: 10;
}
.reopen-results {
  position: static;
  transform: none;
  pointer-events: auto;
  flex: none;
}
@media (max-width: 650px) {
  .match-results.result-banner {
    padding: 18px 10px;
  }
  .match-results h2 {
    font-size: var(--text-md);
  }
  .match-results .showdown-row {
    padding: 8px 5px;
    gap: 6px;
    grid-template-columns: 85px minmax(0, 1fr) 60px;
  }
  .match-results .standing-name b {
    font-size: var(--text-sm);
  }
  .match-results .standing-name small {
    font-size: var(--text-sm);
    max-width: 85px;
  }
  .match-results .standing-cards {
    gap: 2px;
  }
  .match-results .standing-cards .playing-card {
    width: 25px;
    height: 37px;
  }
  .match-results .standing-reward b {
    font-size: var(--text-sm);
  }
  .match-results .standing-reward small {
    font-size: var(--text-sm);
  }
}
</style>

<style scoped>
.showdown-row.winner,
.ranking .champion {
  position: relative;
  border: 2px solid transparent !important;
  background:
    linear-gradient(var(--color-panel), var(--color-panel)) padding-box,
    linear-gradient(
        var(--winner-angle),
        var(--color-muted),
        var(--color-panel),
        var(--color-accent),
        var(--color-panel),
        var(--color-muted)
      )
      border-box !important;
  animation: winner-border 5s linear infinite;
  box-shadow: 0 0 10px color-mix(in srgb, var(--color-accent) 20%, transparent);
  border-radius: var(--radius-ui);
}
@keyframes winner-border {
  to {
    --winner-angle: 360deg;
  }
}
@media (prefers-reduced-motion: reduce) {
  .showdown-row.winner,
  .ranking .champion {
    animation: none;
  }
}
</style>
