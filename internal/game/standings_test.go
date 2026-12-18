package game

import "testing"

func TestShowdownRanksBestFiveAndHidesFoldedHands(t *testing.T) {
	g := flop(t, 3)
	g.Board = []Card{{2, 0}, {3, 1}, {6, 2}, {8, 3}, {10, 0}}
	g.Players[0].Hole = []Card{{14, 0}, {14, 1}}
	g.Players[1].Hole = []Card{{13, 0}, {13, 1}}
	g.Players[2].Folded = true
	g.settle(true)
	v := g.View("p3")
	if len(v.Showdown) != 3 || v.Showdown[0].PlayerID != "p1" || v.Showdown[0].Rank != 1 || !v.Showdown[0].Winner || len(v.Showdown[0].Cards) != 5 {
		t.Fatal("best-five ranking incorrect")
	}
	if len(v.Showdown[2].Cards) != 0 || !v.Showdown[2].Folded {
		t.Fatal("folded cards leaked in standings")
	}
	if g.Players[0].Stats.Wins != 1 || g.Players[1].Stats.Wins != 0 || g.Players[2].Stats.Hands != 1 {
		t.Fatal("match win rate incorrect")
	}
	before := g.Players[0].Stats
	if err := g.Next(); err != nil {
		t.Fatal(err)
	}
	if g.Players[0].Stats != before {
		t.Fatal("stats lost across hands")
	}
	g.Reset()
	if g.Players[0].Stats.Hands != 0 {
		t.Fatal("new match stats not cleared")
	}
}
func TestThinkingTimeExcludesAnimation(t *testing.T) {
	g := setup(t, 3)
	p := g.Player(g.Turn)
	p.Bot = false
	g.Tick(1000)
	g.ThinkExcluded = 4500
	g.ServerNow = 10500
	if e := g.Submit(p.ID, Action{Kind: "fold"}); e != nil {
		t.Fatal(e)
	}
	if p.Stats.Decisions != 1 || p.Stats.ThinkMillis != 5000 {
		t.Fatal("incorrect average thinking sample")
	}
}
func TestBidAnnouncementHasSnapshotAmounts(t *testing.T) {
	g := setup(t, 3)
	id := g.Turn
	_ = g.Submit(id, Action{Kind: "bet", Amount: 15})
	found := false
	for _, e := range g.View("p1").Events {
		if e.Effect == "bet" && e.Actor == id {
			found = true
			if e.Amount != 15 || e.Declared != 15 || e.Pool != 15 {
				t.Fatal("bid snapshot incorrect")
			}
		}
	}
	if !found {
		t.Fatal("missing announcement")
	}
}

func TestPoolAwardAndPointsCarryIntoNextRound(t *testing.T) {
	g := flop(t, 3)
	g.Board = []Card{{2, 0}, {3, 1}, {6, 2}, {8, 3}, {10, 0}}
	g.Players[0].Hole = []Card{{14, 0}, {14, 1}}
	g.Players[1].Hole = []Card{{13, 0}, {13, 1}}
	g.Players[2].Folded = true
	pool, before := g.Pot, g.Players[0].Chips
	g.settle(true)
	if g.Players[0].Chips != before+pool || g.Players[0].Won != pool {
		t.Fatal("pool not awarded")
	}
	if err := g.Next(); err != nil {
		t.Fatal(err)
	}
	if g.Players[0].Chips != before+pool {
		t.Fatal("match points must carry across rounds")
	}
}
func TestPredictionIsFreeAndFixedReward(t *testing.T) {
	g := flop(t, 3)
	p := g.Player(g.Turn)
	var other *Player
	for _, q := range g.Players {
		if q != p {
			other = q
			break
		}
	}
	p.Points = 0
	_ = g.Submit(p.ID, Action{Kind: "blind"})
	if err := g.Submit(p.ID, Action{Kind: "predict", Target: other.ID, PredictKind: "bet", Stake: 2}); err == nil {
		t.Fatal("resource wager accepted")
	}
	if err := g.Submit(p.ID, Action{Kind: "predict", Target: other.ID, PredictKind: "bet"}); err != nil {
		t.Fatal(err)
	}
	if p.Points != 0 {
		t.Fatal("prediction spent energy")
	}
	g.resolvePredictions(other.ID, "bet")
	if p.Points != 1 {
		t.Fatal("prediction reward must be fixed at one")
	}
	g.resolvePredictions(other.ID, "bet")
	if p.Points != 1 {
		t.Fatal("prediction was rewarded twice")
	}
}
