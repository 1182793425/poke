package game

import "testing"

func winnerRound(g *Game) {
	for _, p := range g.Players {
		g.pay(p, 10)
		p.Folded = p != g.Players[0]
	}
	g.settle(false)
}
func TestMatchRoundAndTargetConditions(t *testing.T) {
	g := setup(t, 3)
	g.Rules = MatchRules{Mode: "rounds", Rounds: 2}
	winnerRound(g)
	if g.Phase != "showdown" {
		t.Fatal("ended before configured rounds")
	}
	balance := g.Players[0].Chips
	_ = g.Next()
	if g.Players[0].Chips != balance {
		t.Fatal("points reset")
	}
	winnerRound(g)
	if g.Phase != "finished" {
		t.Fatal("round limit ignored")
	}
	g = setup(t, 3)
	g.Rules = MatchRules{Mode: "target", Target: 220}
	winnerRound(g)
	if g.Phase != "finished" || g.Players[0].Chips != 220 {
		t.Fatal("target limit ignored")
	}
}
func TestBankruptAndDurationWaitForHandEnd(t *testing.T) {
	g := setup(t, 3)
	g.Rules = MatchRules{Mode: "bankrupt"}
	g.Players[1].Chips = 10
	winnerRound(g)
	if g.Phase != "finished" {
		t.Fatal("bankruptcy must end match")
	}
	g = setup(t, 3)
	g.Rules = MatchRules{Mode: "duration", Minutes: 1}
	g.MatchStartedAt = 1000
	g.Paused = true
	g.Tick(61001)
	if g.Phase != "playing" {
		t.Fatal("time limit interrupted unfinished hand")
	}
	winnerRound(g)
	if g.Phase != "finished" {
		t.Fatal("expired match did not finish after hand")
	}
}
func TestWithdrawConservesPointsAndRejectsDuplicate(t *testing.T) {
	g := setup(t, 3)
	g.pay(g.Players[0], 10)
	g.pay(g.Players[1], 10)
	if err := g.Withdraw("p1"); err != nil {
		t.Fatal(err)
	}
	if !g.Players[0].Withdrawn || g.Players[0].Chips != 0 || g.Players[0].Total != 0 {
		t.Fatal("leaver still holds assets")
	}
	sum := g.Pot
	for _, p := range g.Players {
		sum += p.Chips
	}
	if sum != 600 {
		t.Fatalf("points minted/lost: %g", sum)
	}
	if g.Players[1].Chips != 290 || g.Players[2].Chips != 300 || g.Pot != 10 {
		t.Fatal("remaining assets including current contribution not distributed correctly")
	}
	if g.Withdraw("p1") == nil {
		t.Fatal("duplicate withdrawal allowed")
	}
}
func TestSelectedExchangeTargetCard(t *testing.T) {
	g := flop(t, 3)
	p := g.Player(g.Turn)
	p.Mode = "blind"
	other := g.Players[(g.index(p.ID)+1)%3]
	p.SkillCards = []SkillCard{{ID: 999, Kind: "exchange"}}
	slot := 1
	mine, theirs := p.Hole[0], other.Hole[1]
	if err := g.Submit(p.ID, Action{Kind: "skill", CardID: 999, Index: 0, Target: other.ID, TargetIndex: &slot}); err != nil {
		t.Fatal(err)
	}
	if p.Hole[0] != theirs || other.Hole[1] != mine {
		t.Fatal("drop on a specific opposing slot ignored")
	}
}
