package game

import "testing"

func TestRoomConfigurationAndReset(t *testing.T) {
	g := New("test", 1)
	_, _ = g.Add("owner", false, "")
	if err := g.Configure(1000, 90); err != nil {
		t.Fatal(err)
	}
	p, _ := g.Add("guest", true, "")
	if g.Player("p1").Chips != 1000 || p.Chips != 1000 {
		t.Fatal("starting money not applied to all seats")
	}
	if err := g.Configure(1, 90); err == nil {
		t.Fatal("invalid funds accepted")
	}
	if err := g.Configure(1000, 1); err == nil {
		t.Fatal("invalid countdown accepted")
	}
	_ = g.Start()
	if g.Configure(200, 60) == nil {
		t.Fatal("configuration changed during play")
	}
	g.Reset()
	if p.Chips != 1000 || g.ActionSeconds != 90 {
		t.Fatal("reset lost configuration")
	}
	g.Phase = "playing"
	g.setTurn("p1")
	g.Tick(1000)
	if g.Deadline != 91000 {
		t.Fatal("configured clock ignored")
	}
}
func TestFoldedOwnerNeverAutoRevealed(t *testing.T) {
	for _, seen := range []bool{false, true} {
		g := flop(t, 3)
		p := g.Player(g.Turn)
		p.Seen = seen
		_ = g.Submit(p.ID, Action{Kind: "fold"})
		for _, phase := range []string{"playing", "showdown", "finished"} {
			g.Phase = phase
			if len(g.View(p.ID).Player(p.ID).Hole) != 0 {
				t.Fatalf("folded hand exposed in %s, seen %v", phase, seen)
			}
		}
	}
}
func TestSkillPresentationNeverBlocksActions(t *testing.T) {
	g := flop(t, 3)
	p := g.Player(g.Turn)
	p.Bot = false
	p.Mode = "blind"
	p.Points = 5
	p.SkillCards = []SkillCard{{991, "counter"}, {992, "disguise"}}
	g.Tick(1000)
	before := g.Deadline
	for _, id := range []int{991, 992} {
		if err := g.Submit(p.ID, Action{Kind: "skill", CardID: id}); err != nil {
			t.Fatal(err)
		}
	}
	if g.Deadline != before {
		t.Fatal("presentation changed authoritative clock")
	}
	if err := g.Submit(p.ID, Action{Kind: "bet", Amount: g.CurrentBet}); err != nil {
		t.Fatal(err)
	}
}
