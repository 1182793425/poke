package game

import "sort"

type MatchStats struct {
	PointGain   float64 `json:"pointGain"`
	PointLoss   float64 `json:"pointLoss"`
	Hands       int     `json:"hands"`
	Wins        int     `json:"wins"`
	Decisions   int     `json:"decisions"`
	ThinkMillis int64   `json:"thinkMillis"`
	Gain        float64 `json:"gain"`
	Loss        float64 `json:"loss"`
}
type Standing struct {
	PlayerID string  `json:"playerId"`
	Name     string  `json:"name"`
	Rank     int     `json:"rank"`
	Cards    []Card  `json:"cards"`
	HandName string  `json:"handName"`
	Folded   bool    `json:"folded"`
	Winner   bool    `json:"winner"`
	Won      float64 `json:"won"`
	Net      float64 `json:"net"`
	Score    int     `json:"-"`
}

func (g *Game) recordThinking(p *Player) {
	if g.TurnStarted <= 0 || g.ServerNow <= 0 {
		return
	}
	elapsed := g.ServerNow - g.TurnStarted - g.ThinkExcluded
	if g.Paused && g.PauseStarted > 0 && g.ServerNow > g.PauseStarted {
		elapsed -= g.ServerNow - g.PauseStarted
	}
	if elapsed < 0 {
		elapsed = 0
	}
	p.Stats.Decisions++
	p.Stats.ThinkMillis += elapsed
}
func (g *Game) recordHand(winners []*Player) {
	for _, p := range g.Players {
		if p.Out {
			continue
		}
		p.Stats.Hands++
		pd := p.Points - p.PointStart
		if pd > 0 {
			p.Stats.PointGain += float64(pd)
		} else {
			p.Stats.PointLoss -= float64(pd)
		}
		for _, w := range winners {
			if w.ID == p.ID {
				p.Stats.Wins++
				break
			}
		}
		net := p.Won - p.Total
		if net > 0 {
			p.Stats.Gain += net
		} else {
			p.Stats.Loss -= net
		}
	}
}
func (g *Game) standings() []Standing {
	rows := []Standing{}
	if g.Phase != "showdown" && g.Phase != "finished" {
		return rows
	}
	for _, p := range g.Players {
		r := Standing{PlayerID: p.ID, Name: p.Name, Cards: []Card{}, Folded: p.Folded, Won: p.Won, Net: p.Won - p.Total, Score: -1}
		if !p.Folded {
			r.Winner = p.Won > 0
			r.Score = 0
			r.HandName = "其他玩家弃牌，直接获胜"
			if p.Revealed {
				r.Score, r.HandName, r.Cards = BestFive(append(append([]Card{}, p.Hole...), g.Board...))
			}
		} else {
			r.HandName = "弃牌 · 手牌隐藏"
		}
		rows = append(rows, r)
	}
	sort.SliceStable(rows, func(i, j int) bool {
		if rows[i].Winner != rows[j].Winner {
			return rows[i].Winner
		}
		return rows[i].Score > rows[j].Score
	})
	rank := 0
	for i := range rows {
		if i == 0 || rows[i].Score != rows[i-1].Score || rows[i].Folded != rows[i-1].Folded {
			rank = i + 1
		}
		rows[i].Rank = rank
	}
	return rows
}
