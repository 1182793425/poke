package game

import "fmt"

type MatchRules struct {
	Mode    string  `json:"mode"`
	Rounds  int     `json:"rounds"`
	Target  float64 `json:"target"`
	Minutes int     `json:"minutes"`
}

func DefaultMatchRules() MatchRules {
	return MatchRules{Mode: "rounds", Rounds: 5, Target: 1000, Minutes: 30}
}
func (g *Game) ConfigureMatch(r MatchRules) error {
	if g.Phase != "lobby" {
		return fmt.Errorf("比赛开始后不能修改胜法")
	}
	if r.Mode == "" {
		r = DefaultMatchRules()
	}
	if r.Rounds == 0 {
		r.Rounds = 5
	}
	if r.Minutes == 0 {
		r.Minutes = 30
	}
	if r.Target == 0 {
		r.Target = float64(g.StartingChips) * 2
	}
	switch r.Mode {
	case "rounds", "target", "bankrupt", "duration":
	default:
		return fmt.Errorf("比赛胜法无效")
	}
	if r.Rounds < 1 || r.Rounds > 1000 || r.Minutes < 1 || r.Minutes > 1440 {
		return fmt.Errorf("局数1–1000，时长1–1440分钟")
	}
	if r.Mode == "target" && r.Target <= float64(g.StartingChips) {
		return fmt.Errorf("目标积分必须大于入场积分")
	}
	g.Rules = r
	return nil
}
func (g *Game) finish(reason string) {
	g.Phase = "finished"
	g.Turn = ""
	g.Deadline = 0
	g.FinishReason = reason
}
func (g *Game) CheckFinish() bool {
	if g.Phase == "finished" {
		return true
	}
	if g.Hand == 0 {
		return false
	}
	alive := 0
	for _, p := range g.Players {
		if !p.Withdrawn && p.Chips > 0 {
			alive++
		}
	}
	if alive < 2 {
		g.finish("仅剩一名玩家持有比赛积分")
		return true
	}
	switch g.Rules.Mode {
	case "rounds":
		if g.Hand >= g.Rules.Rounds {
			g.finish("设定对局数已完成")
			return true
		}
	case "target":
		for _, p := range g.Players {
			if !p.Withdrawn && p.Chips >= g.Rules.Target {
				g.finish(p.Name + " 达到目标积分")
				return true
			}
		}
	case "bankrupt":
		for _, p := range g.Players {
			if !p.Withdrawn && p.Chips <= 0 {
				g.finish("有玩家输光比赛积分")
				return true
			}
		}
	case "duration":
		if g.MatchStartedAt > 0 && g.ServerNow >= g.MatchStartedAt+int64(g.Rules.Minutes)*60000 {
			g.finish("时间上限已到，本局已完成")
			return true
		}
	}
	return false
}

// Withdraw forfeits all funds still held in this match, including this hand's contributions.
// Past losses have already been paid to their winners and cannot be paid twice.
func (g *Game) Withdraw(id string) error {
	p := g.Player(id)
	if p == nil || p.Withdrawn {
		return fmt.Errorf("该玩家已离场")
	}
	if g.Phase == "lobby" || g.Phase == "confirming" {
		return fmt.Errorf("准备阶段请取消入场")
	}
	if g.Phase == "finished" {
		return fmt.Errorf("比赛已结算")
	}
	recipients := []*Player{}
	for _, q := range g.Players {
		if q != p && !q.Withdrawn {
			recipients = append(recipients, q)
		}
	}
	if len(recipients) == 0 {
		return fmt.Errorf("没有可以接收积分的在场玩家")
	}
	amount := p.Chips
	if g.Phase != "showdown" {
		amount += p.Total
		g.Pot -= p.Total
		p.Total = 0
		p.Bet = 0
	}
	units := int64(amount * 2)
	for i, q := range recipients {
		v := units / int64(len(recipients))
		if int64(i) < units%int64(len(recipients)) {
			v++
		}
		q.Chips += float64(v) / 2
	}
	p.Chips = 0
	p.Withdrawn = true
	p.Out = true
	p.Folded = true
	p.Ready = false
	g.effect(id, "", "withdraw", fmt.Sprintf("%s 强制退出，剩余比赛资产 %g 平分给 %d 位在场玩家", p.Name, amount, len(recipients)))
	if g.Host == id {
		g.Host = recipients[0].ID
		for _, q := range recipients {
			if !q.Bot {
				g.Host = q.ID
				break
			}
		}
	}
	if g.Phase == "dealer" {
		ids := []string{}
		for _, cid := range g.Candidates {
			if cid != id {
				ids = append(ids, cid)
			}
		}
		g.Candidates = ids
		if len(ids) == 1 {
			g.Dealer = g.index(ids[0])
			g.Phase = "playing"
			g.setTurn(ids[0])
			g.advance(g.Dealer - 1)
		} else if len(ids) > 1 {
			for _, cid := range ids {
				g.Player(cid).Choice = ""
			}
			g.setTurn(ids[0])
		}
	} else if g.Phase == "playing" {
		if g.Turn == id {
			g.advance(g.index(id))
		} else {
			live := 0
			for _, q := range g.Players {
				if !q.Folded {
					live++
				}
			}
			if live <= 1 {
				g.settle(false)
			}
		}
	}
	if g.Phase == "showdown" {
		g.CheckFinish()
	}
	return nil
}
