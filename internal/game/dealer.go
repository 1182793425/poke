package game

import "fmt"

func (g *Game) dealerChoices() []string {
	if len(g.Candidates) == 2 {
		return []string{"rock", "paper", "scissors"}
	}
	return []string{"black", "white"}
}

// Choices remain secret until everyone submits; the final two play rock-paper-scissors.
func (g *Game) choose(id, color string) error {
	if g.DealerRevealUntil > g.ServerNow {
		return fmt.Errorf("请先查看本轮揭晓结果")
	}
	eligible := false
	for _, candidate := range g.Candidates {
		if candidate == id {
			eligible = true
		}
	}
	if g.Phase != "dealer" || !eligible || g.Player(id) == nil || g.Player(id).Choice != "" {
		return fmt.Errorf("本轮无法重复选择或你已不在候选名单")
	}
	valid := false
	for _, c := range g.dealerChoices() {
		if c == color {
			valid = true
		}
	}
	if !valid {
		return fmt.Errorf("请选择当前阶段支持的手势")
	}
	g.Player(id).Choice = color
	for _, cid := range g.Candidates {
		if g.Player(cid).Choice == "" {
			g.Turn = cid
			return nil
		}
	}
	blacks, whites := []string{}, []string{}
	choices := map[string]string{}
	for _, cid := range g.Candidates {
		p := g.Player(cid)
		choices[cid] = p.Choice
		if p.Choice == "black" {
			blacks = append(blacks, cid)
		} else {
			whites = append(whites, cid)
		}
	}
	qualified := append([]string{}, g.Candidates...)
	note := "平局，继续黑白配"
	mode := "blackwhite"
	if len(g.Candidates) == 2 {
		mode = "rps"
		note = "石头剪刀布平局，重新出拳"
		first, second := g.Candidates[0], g.Candidates[1]
		a, b := choices[first], choices[second]
		if a != b {
			winner := second
			if (a == "rock" && b == "scissors") || (a == "scissors" && b == "paper") || (a == "paper" && b == "rock") {
				winner = first
			}
			qualified = []string{winner}
			note = g.Player(winner).Name + " 赢得石头剪刀布，成为庄家"
		}
	} else if len(blacks) > 0 && len(whites) > 0 && len(blacks) != len(whites) {
		qualified = blacks
		if len(whites) < len(blacks) {
			qualified = whites
		}
		note = "少数方晋级"
	}

	if mode == "blackwhite" && len(g.Contest) >= 7 && len(qualified) > 2 {
		qualified = []string{qualified[g.RNG.Intn(len(qualified))]}
		note = "连续比拼达到八轮，系统等概率抽签决庄"
	}
	g.Contest = append(g.Contest, ContestRound{Mode: mode, Number: len(g.Contest) + 1, Choices: choices, Qualified: append([]string{}, qualified...), Note: note})
	g.effect("", "", "dealer_reveal", note)
	result := g.Contest[len(g.Contest)-1]
	g.Events[len(g.Events)-1].Contest = &result
	g.Candidates = qualified
	for _, p := range g.Players {
		p.Choice = ""
	}
	if len(qualified) == 1 {
		g.Dealer = g.index(qualified[0])
		g.Phase = "playing"
		g.log(g.Player(qualified[0]).Name + " 成为庄家，从庄家开始首圈盲下注")
		g.setTurn(qualified[0])
	} else {
		g.setTurn(qualified[0])
	}
	if g.ServerNow > 0 {
		g.DealerRevealUntil = g.ServerNow + DealerRevealMillis
	}
	return nil
}
