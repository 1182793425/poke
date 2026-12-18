package game

// Unopened-hand decisions never inspect Hole or the deck. Only Seen unlocks own-card evaluation.
func (g *Game) BotAction(id string) Action {
	p := g.Player(id)
	strength := 0.55
	if p.Seen && len(g.Board) >= 3 {
		score, _ := Evaluate(append(append([]Card{}, p.Hole...), g.Board...))
		strength = .2 + float64(score/(15*15*15*15*15))*.13
	}
	if p.Strategy == "aggressive" {
		strength += .15
	}
	if p.Strategy == "careful" {
		strength -= .1
	}
	minimum := g.Price(p, g.CurrentBet)
	if g.Street != "opening" && strength < .42 && g.RNG.Intn(4) == 0 {
		return Action{Kind: "fold"}
	}
	if p.Chips <= minimum {
		return Action{Kind: "allin"}
	}
	amount := g.CurrentBet
	if strength > .65 && g.RNG.Intn(3) == 0 {
		amount += 1 + g.RNG.Intn(g.CurrentBet)
	}
	if g.Price(p, amount) > p.Chips {
		amount = g.CurrentBet
	}
	return Action{Kind: "bet", Amount: amount}
}
func (g *Game) Step(all bool) bool {
	if g.DealerRevealUntil > g.ServerNow {
		return false
	}
	if g.Phase == "dealer" {
		for _, id := range g.Candidates {
			p := g.Player(id)
			if p.Choice == "" && (p.Bot || all) {
				choices := g.dealerChoices()
				return g.choose(id, choices[g.RNG.Intn(len(choices))]) == nil
			}
		}
		return false
	}
	p := g.Player(g.Turn)
	if p == nil || (!p.Bot && !all) {
		return false
	}
	switch g.Phase {
	case "dealer":
		colors := g.dealerChoices()
		_ = g.choose(p.ID, colors[g.RNG.Intn(len(colors))])
		return true
	case "speaking":
		lines := []string{"我还没看，先跟你们玩一圈。", "牌好不好不重要，你敢不敢下？", "我先观察，这轮不一定加。", "别太相信窥探看到的牌。"}
		text := lines[g.RNG.Intn(len(lines))]
		if p.Seen && text == lines[0] {
			text = "这手牌，我有自己的判断。"
		}
		_ = g.Speak(p.ID, text)
		return true
	case "playing":
	default:
		return false
	}
	if g.Street != "opening" && p.Mode == "" {
		kind := "blind"
		if g.RNG.Intn(3) == 0 || p.Strategy == "careful" {
			kind = "look"
		}
		_ = g.Submit(p.ID, Action{Kind: kind})
	}
	if g.Street != "opening" && g.RNG.Intn(2) == 0 {
		for _, c := range p.SkillCards {
			if p.Points < SkillCosts[c.Kind] {
				continue
			}
			a := Action{Kind: "skill", CardID: c.ID, Index: g.RNG.Intn(2), Suit: g.RNG.Intn(4)}
			if c.Kind == "peek" || c.Kind == "exchange" || c.Kind == "disarm" {
				for _, q := range g.Players {
					if q != p && !q.Folded {
						a.Target = q.ID
						break
					}
				}
			}
			if g.Submit(p.ID, a) == nil {
				break
			}
		}
	}
	if g.Street != "opening" && p.Prediction == nil && p.Points > 0 {
		for _, q := range g.Players {
			if q != p && !q.Folded && !q.AllIn {
				kind := "bet"
				if q.Chips <= g.Price(q, g.CurrentBet) {
					kind = "allin"
				}
				_ = g.Submit(p.ID, Action{Kind: "predict", Target: q.ID, PredictKind: kind, Stake: 0})
				break
			}
		}
	}
	a := g.BotAction(p.ID)
	if g.Submit(p.ID, a) != nil {
		_ = g.Submit(p.ID, Action{Kind: "fold"})
	}
	return true
}
