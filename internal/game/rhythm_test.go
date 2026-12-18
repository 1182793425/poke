package game

import "testing"

func TestBlackWhiteTieAndFinalDuel(t *testing.T) {
	g := New("test", 42)
	_, _ = g.Add("one", false, "")
	_, _ = g.Add("two", false, "")
	_ = g.Start()
	_ = g.Submit("p1", Action{Kind: "choose", Color: "rock"})
	_ = g.Submit("p2", Action{Kind: "choose", Color: "rock"})
	if g.Phase != "dealer" || len(g.Contest) != 1 {
		t.Fatal("same color should replay")
	}
	_ = g.Submit("p1", Action{Kind: "choose", Color: "rock"})
	_ = g.Submit("p2", Action{Kind: "choose", Color: "paper"})
	if g.Dealer != 1 || g.Turn != "p2" || g.Phase != "playing" {
		t.Fatal("paper should defeat rock")
	}
}
func TestContestBoundedTies(t *testing.T) {
	g := New("test", 42)
	for i := 0; i < 4; i++ {
		_, _ = g.Add("player", false, "")
	}
	_ = g.Start()
	for i := 0; i < 32; i++ {
		_ = g.Submit(g.Turn, Action{Kind: "choose", Color: "black"})
	}
	if g.Phase != "playing" || len(g.Contest) != 8 {
		t.Fatal("black-white ties should resolve after eight rounds")
	}
}
func TestTimerPauseAndNoAutomaticCheck(t *testing.T) {
	g := setup(t, 3)
	p := g.Player(g.Turn)
	p.Bot = false
	g.Tick(1000)
	if g.Deadline != 61000 {
		t.Fatal("action time")
	}
	g.SetPaused(true, 6000)
	g.Tick(100000)
	if p.Folded {
		t.Fatal("paused action advanced")
	}
	g.SetPaused(false, 100000)
	if g.Deadline != 155000 {
		t.Fatal("remaining time lost")
	}
	g.Tick(155000)
	if !p.Folded {
		t.Fatal("timeout must always fold")
	}
}
func TestSpeechAndDealerTimers(t *testing.T) {
	g := flop(t, 3)
	g.startRound(0)
	p := g.Player(g.Turn)
	p.Bot = false
	g.Tick(1000)
	if g.Phase != "playing" || g.Deadline != 61000 {
		t.Fatal("round must enter action directly")
	}
	seq := g.TurnSeq
	deadline := g.Deadline
	if err := g.Speak(p.ID, "聊一句，不结束行动"); err != nil {
		t.Fatal(err)
	}
	if g.TurnSeq != seq || g.Deadline != deadline {
		t.Fatal("chat must not consume or reset turn")
	}
	g = New("test", 1)
	_, _ = g.Add("one", false, "")
	_, _ = g.Add("two", true, "")
	_ = g.Start()
	g.Tick(1000)
	if g.Deadline != 11000 {
		t.Fatal("dealer timer")
	}
	g.Tick(11000)
	if len(g.Contest) != 1 {
		t.Fatal("shared deadline must resolve everyone together")
	}
}
