package game

import "testing"

func TestEveryRockPaperScissorsOutcome(t *testing.T) {
	beats := map[string]string{"rock": "scissors", "scissors": "paper", "paper": "rock"}
	for _, a := range []string{"rock", "paper", "scissors"} {
		for _, b := range []string{"rock", "paper", "scissors"} {
			g := New("test", 1)
			_, _ = g.Add("a", false, "")
			_, _ = g.Add("b", false, "")
			_ = g.Start()
			if g.Submit("p1", Action{Kind: "choose", Color: "black"}) == nil {
				t.Fatal("duel accepted black-white")
			}
			_ = g.Submit("p1", Action{Kind: "choose", Color: a})
			if g.View("p2").Player("p1").Choice != "" {
				t.Fatal("gesture leaked before reveal")
			}
			_ = g.Submit("p2", Action{Kind: "choose", Color: b})
			if a == b {
				if g.Phase != "dealer" {
					t.Fatal("tie should repeat")
				}
			} else {
				want := 1
				if beats[a] == b {
					want = 0
				}
				if g.Dealer != want || g.Phase != "playing" {
					t.Fatalf("%s vs %s wrong winner", a, b)
				}
			}
		}
	}
}
func TestBlackWhiteTransitionsToDuel(t *testing.T) {
	g := New("test", 2)
	for i := 0; i < 5; i++ {
		_, _ = g.Add("player", false, "")
	}
	_ = g.Start()
	for i := 0; i < 5; i++ {
		c := "black"
		if i >= 3 {
			c = "white"
		}
		_ = g.Submit(g.Turn, Action{Kind: "choose", Color: c})
	}
	if len(g.Candidates) != 2 || g.Phase != "dealer" {
		t.Fatal("minority two must proceed to duel")
	}
	_ = g.Submit("p4", Action{Kind: "choose", Color: "rock"})
	_ = g.Submit("p5", Action{Kind: "choose", Color: "scissors"})
	if g.Dealer != 3 || g.Contest[1].Mode != "rps" {
		t.Fatal("final duel did not resolve")
	}
}

func TestSimultaneousChoiceDoesNotResetDeadline(t *testing.T) {
	g := New("simultaneous", 42)
	for i := 0; i < 3; i++ {
		_, _ = g.Add("player", false, "")
	}
	_ = g.Start()
	g.Tick(1000)
	deadline, seq := g.Deadline, g.TurnSeq
	if err := g.Submit("p3", Action{Kind: "choose", Color: "white"}); err != nil {
		t.Fatal(err)
	}
	if g.Deadline != deadline || g.TurnSeq != seq {
		t.Fatal("submission reset shared clock")
	}
	if err := g.Submit("p3", Action{Kind: "choose", Color: "black"}); err == nil {
		t.Fatal("duplicate choice accepted")
	}
	if len(g.Contest) != 0 {
		t.Fatal("early reveal")
	}
	_ = g.Submit("p2", Action{Kind: "choose", Color: "black"})
	_ = g.Submit("p1", Action{Kind: "choose", Color: "black"})
	if g.Phase != "playing" || g.Dealer != 2 {
		t.Fatal("out-of-order simultaneous choices failed")
	}
}

func TestDealerRevealReservesReadingTime(t *testing.T) {
	g := New("read", 9)
	for i := 0; i < 3; i++ {
		_, _ = g.Add("player", false, "")
	}
	_ = g.Start()
	g.Tick(1000)
	for _, id := range []string{"p1", "p2", "p3"} {
		if e := g.Submit(id, Action{Kind: "choose", Color: "black"}); e != nil {
			t.Fatal(e)
		}
	}
	if g.DealerRevealUntil != 7000 {
		t.Fatal("missing reading window")
	}
	if g.Submit("p1", Action{Kind: "choose", Color: "white"}) == nil {
		t.Fatal("next round accepted too early")
	}
	if g.Step(true) {
		t.Fatal("test step bypassed reading window")
	}
	g.Tick(6999)
	if g.Deadline != 0 || len(g.Contest) != 1 {
		t.Fatal("next round started during reveal")
	}
	g.Tick(7000)
	if g.DealerRevealUntil != 0 || g.Deadline != 17000 {
		t.Fatal("next round did not get a full choice timer")
	}
	if e := g.Submit("p1", Action{Kind: "choose", Color: "white"}); e != nil {
		t.Fatal(e)
	}
}
