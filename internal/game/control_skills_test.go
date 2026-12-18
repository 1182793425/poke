package game

import "testing"

func TestFlowBlockSuppressesOthersGainUntilOwnTurnEnds(t *testing.T) {
	g := flop(t, 3)
	a, b, c := g.Players[0], g.Players[1], g.Players[2]
	use(t, g, a.ID, "flow_block", b.ID, 0, 0)
	b.Points = 3
	g.setTurn(c.ID)
	if b.Points != 3 {
		t.Fatal("flow block allowed passive gain")
	}
	g.setTurn(b.ID)
	if b.Points != 5 || !b.LimitsActive {
		t.Fatal("own +2 must remain available")
	}
	g.setTurn(a.ID)
	if b.Points != 6 || b.FlowBlocked || b.LimitsActive {
		t.Fatal("flow block failed to expire before next player's gain")
	}
}
func TestSkillLimitBlocksSecondSkillButAllowsBet(t *testing.T) {
	g := flop(t, 3)
	b := g.Players[1]
	b.SkillLimited = true
	g.setTurn(b.ID)
	b.Points = 15
	b.Mode = "blind"
	b.SkillCards = []SkillCard{{1000, "random"}, {1001, "rank"}}
	if e := g.Submit(b.ID, Action{Kind: "skill", CardID: 1000, Index: 0}); e != nil {
		t.Fatal(e)
	}
	before := b.Points
	if g.Submit(b.ID, Action{Kind: "skill", CardID: 1001, Index: 0, Rank: 9}) == nil {
		t.Fatal("second active skill accepted")
	}
	if b.Points != before || len(b.SkillCards) != 1 || b.SkillUses != 1 {
		t.Fatal("rejected skill consumed resources")
	}
	if e := g.Submit(b.ID, Action{Kind: "bet", Amount: g.CurrentBet}); e != nil {
		t.Fatal("restriction blocked normal bet", e)
	}
	if b.SkillLimited || b.LimitsActive {
		t.Fatal("restriction survived end of turn")
	}
}
func TestComboTaxChargesActualCostAndPreservesPrivateUses(t *testing.T) {
	g := flop(t, 3)
	b := g.Players[1]
	b.ComboTax = true
	g.setTurn(b.ID)
	b.Points = 15
	b.SkillCards = []SkillCard{{1000, "random"}, {1001, "rank"}, {1002, "random"}}
	if e := g.playSkill(b, Action{CardID: 1000, Index: 0}); e != nil {
		t.Fatal(e)
	}
	if b.Points != 13 {
		t.Fatal("first skill taxed")
	}
	if e := g.playSkill(b, Action{CardID: 1001, Index: 0, Rank: 10}); e != nil {
		t.Fatal(e)
	}
	if b.Points != 8 || b.SkillUses != 2 {
		t.Fatal("second skill missing two-point tax")
	}
	own := g.View(b.ID)
	other := g.View(g.Players[0].ID)
	if own.Events[len(own.Events)-1].Cost != 5 || other.Events[len(other.Events)-1].Cost != 0 || other.Player(b.ID).SkillUses != 0 {
		t.Fatal("fee/count visibility incorrect")
	}
	b.Points = 3
	if g.playSkill(b, Action{CardID: 1002, Index: 0}) == nil || b.Points != 3 || b.SkillUses != 2 {
		t.Fatal("insufficient taxed energy consumed card")
	}
	g.setTurn(g.Players[0].ID)
	if b.ComboTax {
		t.Fatal("tax did not expire")
	}
}
func TestSiphonUsesActualDeductionAndRoundsDown(t *testing.T) {
	for _, points := range []int{0, 1, 3, 6} {
		g := flop(t, 3)
		a, b := g.Players[0], g.Players[1]
		a.Points = 15
		b.Points = points
		b.SkillCards = nil
		a.SkillCards = []SkillCard{{1000, "siphon"}}
		if e := g.playSkill(a, Action{CardID: 1000, Target: b.ID}); e != nil {
			t.Fatal(e)
		}
		taken := points
		if taken > 4 {
			taken = 4
		}
		if b.Points != points-taken || a.Points != 12+taken/2 {
			t.Fatal("incorrect siphon transfer")
		}
	}
}
func TestControlSkillsRespectGuardianAndDontStack(t *testing.T) {
	for _, kind := range []string{"flow_block", "siphon", "skill_limit", "combo_tax"} {
		g := flop(t, 3)
		a, b := g.Players[0], g.Players[1]
		a.Points = 15
		b.Points = 8
		a.SkillCards = []SkillCard{{1000, kind}}
		b.SkillCards = []SkillCard{{1001, "aegis"}}
		if e := g.playSkill(a, Action{CardID: 1000, Target: b.ID}); e != nil {
			t.Fatal(e)
		}
		if b.FlowBlocked || b.SkillLimited || b.ComboTax || b.Points != 8 || !g.Events[len(g.Events)-1].Blocked {
			t.Fatal("guardian did not stop control effect")
		}
	}
	g := flop(t, 3)
	a, b := g.Players[0], g.Players[1]
	for i := 0; i < 2; i++ {
		use(t, g, a.ID, "combo_tax", b.ID, 0, 0)
	}
	g.setTurn(b.ID)
	b.Points = 15
	b.SkillCards = []SkillCard{{1002, "random"}, {1003, "random"}}
	_ = g.playSkill(b, Action{CardID: 1002, Index: 0})
	_ = g.playSkill(b, Action{CardID: 1003, Index: 0})
	if b.Points != 9 {
		t.Fatal("tax stacked instead of refreshing")
	}
}
