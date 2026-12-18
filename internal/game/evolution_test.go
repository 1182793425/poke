package game

import "testing"

func TestMinimumOpeningAndDealerRotation(t *testing.T) {
	g := New("custom", 1)
	_ = g.Configure(1000, 60)
	if g.ConfigureOpening(0, "skills") != nil || g.ConfigureOpening(1001, "") == nil {
		t.Fatal("opening validation")
	}
	if e := g.ConfigureOpening(25, "skills"); e != nil {
		t.Fatal(e)
	}
	for i := 0; i < 3; i++ {
		_, _ = g.Add("player", false, "")
	}
	_ = g.Start()
	for g.Phase == "dealer" {
		if !g.Step(true) {
			t.Fatal("election stuck")
		}
	}
	first := g.Dealer
	if g.CurrentBet != 25 || g.Player(g.Turn).Points != 2 {
		t.Fatal("opening amount or dealer energy incorrect")
	}
	if g.Submit(g.Turn, Action{Kind: "bet", Amount: 24}) == nil {
		t.Fatal("below opening accepted")
	}
	for g.Phase == "playing" {
		if err := g.Submit(g.Turn, Action{Kind: "fold"}); err != nil {
			t.Fatal(err)
		}
	}
	if err := g.Next(); err != nil {
		t.Fatal(err)
	}
	if g.Phase != "playing" || g.Dealer != (first+1)%3 || len(g.Candidates) != 0 || g.CurrentBet != 25 {
		t.Fatal("subsequent hand did not rotate dealer")
	}
}
func TestEnergyPerDecisionAndCap(t *testing.T) {
	g := setup(t, 3)
	p := g.Player(g.Turn)
	before := p.Points
	g.Tick(1000)
	g.Tick(1001)
	if p.Points != before {
		t.Fatal("poll grants energy")
	}
	p.Points = 0
	g.Street = "flop"
	g.setTurn(p.ID)
	if p.Points != 2 {
		t.Fatal("ordinary decision grant")
	}
	p.Points = 0
	g.Street = "turn"
	g.setTurn(p.ID)
	if p.Points != 2 {
		t.Fatal("third stage decision grant")
	}
	p.Points = 14
	g.setTurn(p.ID)
	if p.Points != 15 {
		t.Fatal("cap exceeded")
	}
}
func TestPassiveAndPreparedDefenseDoNotLeakIntel(t *testing.T) {
	for _, passive := range []bool{true, false} {
		g := flop(t, 3)
		p := g.Player(g.Turn)
		target := g.Players[(g.index(p.ID)+1)%3]
		p.Mode = "blind"
		p.Points = 5
		p.SkillCards = []SkillCard{{901, "peek"}, {902, "peek"}}
		if passive {
			target.SkillCards = []SkillCard{{903, "aegis"}}
		} else {
			target.SkillCards = nil
			target.Shield = true
		}
		if e := g.Submit(p.ID, Action{Kind: "skill", CardID: 901, Target: target.ID}); e != nil {
			t.Fatal(e)
		}
		if len(p.Intel) != 0 || p.Points != 4 || target.Shield || len(target.SkillCards) != 0 {
			t.Fatal("defense did not consume exactly once")
		}
		if e := g.Submit(p.ID, Action{Kind: "skill", CardID: 902, Target: target.ID}); e != nil {
			t.Fatal(e)
		}
		if len(p.Intel) != 1 || len(g.View(target.ID).Player(p.ID).Intel) != 0 {
			t.Fatal("subsequent intel or privacy incorrect")
		}
	}
}
func TestSupplyDisarmAndClassicVariant(t *testing.T) {
	g := flop(t, 3)
	p := g.Player(g.Turn)
	other := g.Players[(g.index(p.ID)+1)%3]
	p.Mode = "blind"
	p.Points = 5
	p.SkillCards = []SkillCard{{901, "draw"}, {902, "disarm"}}
	other.SkillCards = []SkillCard{{903, "suit"}}
	if e := g.Submit(p.ID, Action{Kind: "skill", CardID: 901}); e != nil || len(p.SkillCards) != 3 {
		t.Fatal("supply failed", e)
	}
	if e := g.Submit(p.ID, Action{Kind: "skill", CardID: 902, Target: other.ID}); e != nil || len(other.SkillCards) != 0 {
		t.Fatal("disarm failed", e)
	}
	g.Gameplay = "classic"
	p.SkillCards = []SkillCard{{904, "counter"}}
	if g.Submit(p.ID, Action{Kind: "skill", CardID: 904}) == nil {
		t.Fatal("classic allowed skill")
	}
	for kind, def := range SkillDefinitions {
		if !def.Passive && skillEffects[kind] == nil {
			t.Fatal("missing effect handler", kind)
		}
	}
}
func TestManyRefreshesCannotExhaustDeck(t *testing.T) {
	g := flop(t, 3)
	for i := 0; i < 150; i++ {
		_ = g.draw()
	}
}
func TestFirstHumanReclaimsWaitingBotRoom(t *testing.T) {
	g := New("waiting", 1)
	bot, _ := g.Add("bot", true, "")
	if g.Host != bot.ID {
		t.Fatal("initial test setup")
	}
	p, e := g.Add("new human", false, "")
	if e != nil || g.Host != p.ID {
		t.Fatal("human could not reclaim bot-only lobby", e)
	}
	second, _ := g.Add("another human", false, "")
	if g.Host == second.ID {
		t.Fatal("later arrival stole an existing human host")
	}
}

func TestEnergySharedOnEachActionTurn(t *testing.T) {
	g := setup(t, 3)
	for _, p := range g.Players {
		p.Points = 0
	}
	a, b, c := g.Players[0], g.Players[1], g.Players[2]
	c.Folded = true
	g.setTurn(a.ID)
	if a.Points != 2 || b.Points != 1 || c.Points != 1 {
		t.Fatal("actor +2 and all other seated players +1 required")
	}
	g.setTurn(b.ID)
	if a.Points != 3 || b.Points != 3 || c.Points != 2 {
		t.Fatal("next actor grant incorrect")
	}
	a.Points = 14
	b.Points = 15
	c.Points = 14
	g.setTurn(a.ID)
	if a.Points != 15 || b.Points != 15 || c.Points != 15 {
		t.Fatal("shared gain exceeded cap")
	}
	g.Tick(1000)
	g.Tick(1001)
	if a.Points != 15 || b.Points != 15 || c.Points != 15 {
		t.Fatal("tick changed energy")
	}
}

func TestEachHandResetsEnergyBeforeOpeningTurn(t *testing.T) {
	g := setup(t, 3)
	for _, p := range g.Players {
		p.Points = 15
	}
	for g.Phase == "playing" {
		if err := g.Submit(g.Turn, Action{Kind: "fold"}); err != nil {
			t.Fatal(err)
		}
	}
	if err := g.Next(); err != nil {
		t.Fatal(err)
	}
	if g.Hand != 2 || g.Phase != "playing" {
		t.Fatal("second hand did not start")
	}
	for _, p := range g.Players {
		want := 1
		if p.ID == g.Turn {
			want = 2
		}
		if p.Points != want || p.PointStart != 0 {
			t.Fatalf("%s starts with %d energy, want %d and zero baseline", p.ID, p.Points, want)
		}
	}
}
func TestFirstMatchDoesNotGrantEnergyDuringDealerContest(t *testing.T) {
	g := New("fresh", 24)
	for i := 0; i < 3; i++ {
		_, _ = g.Add("player", false, "")
	}
	if err := g.Start(); err != nil {
		t.Fatal(err)
	}
	for _, p := range g.Players {
		if p.Points != 0 {
			t.Fatal("fresh contest starts with energy")
		}
	}
	for i := 0; i < 3; i++ {
		if err := g.Submit(g.Turn, Action{Kind: "choose", Color: "black"}); err != nil {
			t.Fatal(err)
		}
	}
	for _, p := range g.Players {
		if p.Points != 0 {
			t.Fatal("tied contest grants energy")
		}
	}
}
