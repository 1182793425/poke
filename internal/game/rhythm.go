package game

import (
	"fmt"
	"strings"
)

const TalkMillis int64 = 15000
const ActionMillis int64 = 60000
const DealerMillis int64 = 10000
const DealerRevealMillis int64 = 6000

func (g *Game) endSkillTurn() {
	if previous := g.Player(g.Turn); previous != nil && previous.LimitsActive {
		previous.FlowBlocked = false
		previous.SkillLimited = false
		previous.ComboTax = false
		previous.LimitsActive = false
	}
}
func (g *Game) setTurn(id string) {
	if g.Phase == "playing" && g.Player(id) != nil {
		g.endSkillTurn()
		actor := g.Player(id)
		actor.SkillUses = 0
		actor.LimitsActive = actor.FlowBlocked || actor.SkillLimited || actor.ComboTax
		for _, p := range g.Players {
			if p.Withdrawn || p.Out || (p.ID != id && p.FlowBlocked) {
				continue
			}
			gain := 1
			if p.ID == id {
				gain = 2
			}
			g.addEnergy(p, gain)
		}
	}

	g.Turn = id
	g.TurnSeq++
	g.Deadline = 0
	g.Remaining = 0
	g.TurnStarted = 0
	g.ThinkExcluded = 0
	g.PauseStarted = 0
}
func (g *Game) startRound(draw int) {
	g.TalkQueue = []string{}
	for _, p := range g.Players {
		p.Message = ""
		if !p.Folded && !p.Out {
			if g.Gameplay != "classic" {
				g.dealSkills(p, draw)
			}
		}
	}
	g.Phase = "playing"
	g.log("公共牌已翻出，技能已发放，直接轮流行动")
	g.advance(g.Dealer - 1)
}

func (g *Game) Speak(id, text string) error {
	if g.Player(id) == nil || g.Player(id).Withdrawn {
		return fmt.Errorf("你已离开房间")
	}
	text = strings.TrimSpace(text)
	if len([]rune(text)) > 80 {
		return fmt.Errorf("最多80字")
	}
	if text == "" {
		text = "这轮我先观察。"
	}
	g.Player(id).Message = text
	g.effect(id, "", "speak", g.Player(id).Name+"："+text)
	if g.Phase != "speaking" || g.Turn != id {
		return nil
	}
	g.TalkQueue = g.TalkQueue[1:]
	if len(g.TalkQueue) > 0 {
		g.setTurn(g.TalkQueue[0])
	} else {
		g.Phase = "playing"
		g.advance(g.Dealer - 1)
	}
	return nil
}
func (g *Game) SetPaused(paused bool, now int64) {
	if paused == g.Paused {
		return
	}
	g.Paused = paused
	if paused {
		g.PauseStarted = now

		g.Remaining = g.Deadline - now
		if g.Remaining < 0 {
			g.Remaining = 0
		}
		g.Deadline = 0
	} else {
		if g.PauseStarted > 0 && g.TurnStarted > 0 && now > g.PauseStarted {
			g.ThinkExcluded += now - g.PauseStarted
		}
		if g.DealerRevealUntil > 0 && g.PauseStarted > 0 {
			g.DealerRevealUntil += now - g.PauseStarted
		}
		g.PauseStarted = 0
		g.Deadline = 0
		g.arm(now)
	}
}
func (g *Game) arm(now int64) {
	if g.DealerRevealUntil > now || g.Paused || g.Turn == "" || g.Deadline != 0 || (g.Phase != "playing" && g.Phase != "speaking" && g.Phase != "dealer") {
		return
	}
	duration := int64(g.ActionSeconds) * 1000
	if g.Phase == "speaking" {
		duration = TalkMillis
	}
	if g.Phase == "dealer" {
		duration = DealerMillis
	}
	if p := g.Player(g.Turn); p != nil && p.Bot && g.Phase != "dealer" {
		duration = int64(g.ActionSeconds) * 1000
		if g.Phase == "speaking" {
			duration = 2800
		}
		if g.Phase == "dealer" {
			duration = 1400
		}
	}
	if g.Remaining > 0 {
		duration = g.Remaining
		g.Remaining = 0
	}
	g.Deadline = now + duration
	if g.TurnStarted == 0 {
		g.TurnStarted = now
	}
}
func (g *Game) Tick(now int64) {
	g.ServerNow = now
	if g.MatchStartedAt == 0 && g.Hand > 0 {
		g.MatchStartedAt = now
	}
	if g.Phase == "showdown" {
		g.CheckFinish()
	}
	if g.Paused {
		return
	}
	if g.DealerRevealUntil > now {
		return
	}
	if g.DealerRevealUntil > 0 {
		g.DealerRevealUntil = 0
		g.effect("", "", "dealer_ready", "本轮揭晓结束，继续对局")
	}
	g.arm(now)
	if g.Phase == "dealer" {
		seq := g.TurnSeq
		for _, id := range append([]string{}, g.Candidates...) {
			p := g.Player(id)
			if p.Choice == "" && (now >= g.Deadline || (p.Bot && now >= g.Deadline-DealerMillis+1400)) {
				choices := g.dealerChoices()
				_ = g.choose(id, choices[g.RNG.Intn(len(choices))])
				if g.TurnSeq != seq {
					break
				}
			}
		}
		return
	}
	due := g.Deadline != 0 && now >= g.Deadline
	if p := g.Player(g.Turn); p != nil && p.Bot && g.Phase == "playing" && g.Deadline != 0 && now >= g.Deadline-int64(g.ActionSeconds)*1000+3500 {
		due = true
	}
	if !due {
		return
	}
	p := g.Player(g.Turn)
	if p == nil {
		return
	}
	if p.Bot {
		g.Step(false)
	} else {
		switch g.Phase {
		case "dealer":
			colors := g.dealerChoices()
			_ = g.choose(p.ID, colors[g.RNG.Intn(len(colors))])
		case "speaking":
			_ = g.Speak(p.ID, "发言时间结束，本轮先观察。")
		case "playing":
			g.log(p.Name + " 未在时限内下注，自动弃牌")
			_ = g.Submit(p.ID, Action{Kind: "fold"})
		}
	}
	g.arm(now)
}

// Granted once on entering a decision turn, never by clock polling.
func (g *Game) addEnergy(p *Player, amount int) {
	p.Points += amount
	if p.Points > 15 {
		p.Points = 15
	}
}
