package game

import "testing"

func TestTableChatIsIndependentOfDecisionTurn(t *testing.T) {
	g := flop(t, 3)
	turn := g.Turn
	seq := g.TurnSeq
	for _, p := range g.Players {
		if e := g.Submit(p.ID, Action{Kind: "speak", Text: "[gif:cheer]"}); e != nil {
			t.Fatal(e)
		}
		if g.Turn != turn || g.TurnSeq != seq {
			t.Fatal("chat advanced the decision turn")
		}
	}
}
func TestLatestContributionSurvivesStreetChange(t *testing.T) {
	g := setup(t, 3)
	for g.Street == "opening" {
		if e := g.Submit(g.Turn, Action{Kind: "bet", Amount: 10}); e != nil {
			t.Fatal(e)
		}
	}
	for _, p := range g.Players {
		if p.Bet != 10 || p.Total != 10 {
			t.Fatal("latest payment disappeared at next street")
		}
	}
}
