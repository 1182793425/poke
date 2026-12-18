package game

import (
	"encoding/json"
	"strings"
	"testing"
)

func use(t *testing.T, g *Game, id, kind, target string, index, suit int) {
	t.Helper()
	p := g.Player(id)
	g.setTurn(id)
	g.Phase = "playing"
	p.Mode = "blind"
	p.Points = 20
	p.SkillCards = []SkillCard{{100, kind}}
	if e := g.Submit(id, Action{Kind: "skill", CardID: 100, Target: target, Index: index, Suit: suit}); e != nil {
		t.Fatal(e)
	}
}
func TestRegisteredSkillCatalog(t *testing.T) {
	if len(SkillNames) != 19 {
		t.Fatal("catalog must include eleven skills")
	}
	g := flop(t, 3)
	for _, p := range g.Players {
		for _, c := range p.SkillCards {
			if SkillNames[c.Kind] == "" {
				t.Fatal("unknown skill")
			}
		}
	}
}
func TestSuitChangesHiddenCardWithoutOracle(t *testing.T) {
	g := flop(t, 3)
	p := g.Player(g.Turn)
	old := p.Hole[0]
	use(t, g, p.ID, "suit", "", 0, (old.Suit+1)%4)
	if p.Hole[0].Rank != old.Rank || p.Hole[0].Suit == old.Suit || p.Seen {
		t.Fatal("suit change failed")
	}
	if len(g.View(p.ID).Player(p.ID).Hole) != 0 {
		t.Fatal("changed card leaked")
	}
	use(t, g, p.ID, "suit", "", 0, p.Hole[0].Suit)
	if len(p.SkillCards) != 0 {
		t.Fatal("same-suit cast should consume without revealing through an error")
	}
}
func TestPeekDisguiseCounterUsesRealCards(t *testing.T) {
	g := flop(t, 3)
	p, q := g.Player("p1"), g.Player("p2")
	use(t, g, q.ID, "disguise", "", 0, 0)
	real := q.Hole[0]
	fake := q.Fake[0]
	if fake == real {
		t.Fatal("fake must differ")
	}
	use(t, g, q.ID, "counter", "", 0, 0)
	use(t, g, p.ID, "disguise", "", 0, 0)
	use(t, g, p.ID, "peek", q.ID, 0, 0)
	if p.Intel[0].Card != fake || q.Hole[0] != real {
		t.Fatal("peek must see facade, score must retain real card")
	}
	if q.Counter || len(q.Intel) != 1 {
		t.Fatal("counter not triggered/consumed")
	}
	found := false
	for _, c := range p.Hole {
		if c == q.Intel[0].Card {
			found = true
		}
	}
	if !found {
		t.Fatal("counter did not bypass disguise")
	}
	if p.Seen || q.Seen {
		t.Fatal("opponent intel should not reveal own hand")
	}
	raw, _ := json.Marshal(g.View("p3"))
	if strings.Contains(string(raw), "底牌快照") || len(g.View("p3").Player(p.ID).Intel) != 0 {
		t.Fatal("private intel leaked")
	}
	if len(g.View(p.ID).Player(p.ID).Fake) > 0 {
		t.Fatal("private fake state leaked")
	}
}
func TestExchangeTrueCardsMaintainsBlindness(t *testing.T) {
	g := flop(t, 3)
	p, q := g.Player("p1"), g.Player("p2")
	before := p.Hole[1]
	qBefore := append([]Card{}, q.Hole...)
	use(t, g, p.ID, "exchange", q.ID, 1, 0)
	if p.Hole[1] != qBefore[0] && p.Hole[1] != qBefore[1] {
		t.Fatal("did not receive opponent true card")
	}
	if q.Hole[0] != before && q.Hole[1] != before {
		t.Fatal("did not send own true card")
	}
	if p.Seen || q.Seen || len(g.View(p.ID).Player(p.ID).Hole) != 0 {
		t.Fatal("exchange revealed unopened hand")
	}
}
func TestRandomChangesExactlyOneCard(t *testing.T) {
	g := flop(t, 3)
	p := g.Player("p1")
	before := append([]Card{}, p.Hole...)
	top := g.Deck[0]
	use(t, g, p.ID, "random", "", 0, 0)
	changed := 0
	for i, c := range p.Hole {
		if c != before[i] {
			changed++
			if c != top {
				t.Fatal("replacement not from deck")
			}
		}
	}
	if changed != 1 {
		t.Fatal("random replacement count")
	}
}
func TestForgedSkillNoMutationAndMultiplePerTurn(t *testing.T) {
	g := flop(t, 3)
	p := g.Player(g.Turn)
	p.Mode = "blind"
	before, _ := json.Marshal(p)
	if g.Submit(p.ID, Action{Kind: "skill", CardID: 99999}) == nil {
		t.Fatal("forged card accepted")
	}
	after, _ := json.Marshal(p)
	if string(before) != string(after) {
		t.Fatal("invalid skill mutated state")
	}
	use(t, g, p.ID, "counter", "", 0, 0)
	p.SkillCards = []SkillCard{{101, "random"}}
	if g.Submit(p.ID, Action{Kind: "skill", CardID: 101}) != nil {
		t.Fatal("second skill rejected despite sufficient energy")
	}
}
func TestVirtualFlushKickers(t *testing.T) {
	a, _ := Evaluate([]Card{{14, 0}, {14, 0}, {12, 0}, {8, 0}, {7, 0}})
	b, _ := Evaluate([]Card{{14, 0}, {13, 0}, {12, 0}, {8, 0}, {7, 0}})
	if a <= b {
		t.Fatal("duplicate suits lost flush kicker")
	}
}

func TestPrivateSwapAndDisguiseViews(t *testing.T) {
	g := flop(t, 3)
	p, q := g.Player("p1"), g.Player("p2")
	p.Seen = true
	old := append([]Card(nil), p.Hole...)
	use(t, g, p.ID, "disguise", "", 0, 0)
	fake := append([]Card(nil), p.Fake...)
	use(t, g, p.ID, "swap", "", 1, 0)
	if p.Hole[0] != old[1] || p.Hole[1] != old[0] || p.Fake[0] != fake[1] {
		t.Fatal("swap did not preserve paired faces")
	}
	other := g.View(q.ID)
	for _, e := range other.Events {
		if e.Effect == "swap" || e.Effect == "disguise" {
			t.Fatal("private skill leaked")
		}
	}
	if other.Player(p.ID).Disguised || other.Player(p.ID).SkillCount != 0 || other.Player(p.ID).Points != 0 {
		t.Fatal("private state leaked")
	}
	found := false
	for _, e := range g.View(p.ID).Events {
		if e.Effect == "swap" && len(e.Changes) == 2 {
			found = true
		}
	}
	if !found {
		t.Fatal("owner missing swap event")
	}
}
func TestRandomTargetsSelectedSlot(t *testing.T) {
	for _, slot := range []int{0, 1} {
		g := flop(t, 3)
		p := g.Player(g.Turn)
		old := append([]Card(nil), p.Hole...)
		use(t, g, p.ID, "random", "", slot, 0)
		if p.Hole[1-slot] != old[1-slot] {
			t.Fatal("wrong slot replaced")
		}
		e := g.Events[len(g.Events)-1]
		if len(e.Changes) != 1 || e.Changes[0].Index != slot {
			t.Fatal("wrong replacement event")
		}
	}
}

func TestPeekTargetsExactSlot(t *testing.T) {
	for _, slot := range []int{0, 1} {
		g := flop(t, 3)
		p, q := g.Player("p1"), g.Player("p2")
		use(t, g, p.ID, "peek", q.ID, slot, 0)
		if len(p.Intel) != 1 || p.Intel[0].Card != q.Hole[slot] {
			t.Fatal("peek did not select requested slot")
		}
	}
}
func TestRandomRejectsInvalidSlotWithoutConsuming(t *testing.T) {
	g := flop(t, 3)
	p := g.Player(g.Turn)
	p.Mode = "blind"
	p.Points = 8
	p.SkillCards = []SkillCard{{100, "random"}}
	if err := g.Submit(p.ID, Action{Kind: "skill", CardID: 100, Index: 2}); err == nil {
		t.Fatal("invalid slot accepted")
	}
	if p.Points != 8 || len(p.SkillCards) != 1 {
		t.Fatal("invalid slot consumed resources")
	}
}

func TestDefenseAndPredictionHistoryArePrivate(t *testing.T) {
	g := flop(t, 3)
	p, q := g.Player("p1"), g.Player("p2")
	use(t, g, p.ID, "counter", "", 0, 0)
	use(t, g, p.ID, "ward", "", 0, 0)
	p.Prediction = &Prediction{Target: q.ID, Kind: "bet", Status: "pending"}
	g.resolvePredictions(q.ID, "bet")
	for _, viewer := range []string{q.ID, "p3", ""} {
		for _, e := range g.View(viewer).Events {
			if e.Actor == p.ID && (e.Effect == "counter" || e.Effect == "ward" || e.Effect == "predict_hit") {
				t.Fatal("private defense/prediction leaked")
			}
		}
		if g.View(viewer).Player(p.ID).CounterReady || g.View(viewer).Player(p.ID).ShieldReady {
			t.Fatal("defense state leaked")
		}
	}
	seen := map[string]bool{}
	for _, e := range g.View(p.ID).Events {
		seen[e.Effect] = true
	}
	if !seen["counter"] || !seen["ward"] || !seen["predict_hit"] {
		t.Fatal("owner lost private history")
	}
}

func TestStealTransfersCardAndCanBeBlocked(t *testing.T) {
	for _, blocked := range []bool{false, true} {
		g := flop(t, 3)
		p, q := g.Player("p1"), g.Player("p2")
		q.SkillCards = []SkillCard{{700, "suit"}}
		if blocked {
			q.SkillCards = append(q.SkillCards, SkillCard{701, "aegis"})
		}
		use(t, g, p.ID, "steal", q.ID, 0, 0)
		if blocked {
			if len(p.SkillCards) != 0 || len(q.SkillCards) != 1 || q.SkillCards[0].ID != 700 || !g.Events[len(g.Events)-1].Blocked {
				t.Fatal("guardian failed to block theft")
			}
		} else if len(p.SkillCards) != 1 || p.SkillCards[0].ID != 700 || len(q.SkillCards) != 0 {
			t.Fatal("theft did not transfer existing card")
		}
	}
}
func TestRankChangesOnlySelectedNumberAndValidates(t *testing.T) {
	g := flop(t, 3)
	p := g.Player(g.Turn)
	p.Mode = "blind"
	p.Points = 10
	p.SkillCards = []SkillCard{{900, "rank"}}
	old := append([]Card(nil), p.Hole...)
	if e := g.Submit(p.ID, Action{Kind: "skill", CardID: 900, Index: 1, Rank: 15}); e == nil {
		t.Fatal("invalid rank accepted")
	}
	if p.Points != 10 || len(p.SkillCards) != 1 {
		t.Fatal("invalid rank consumed resources")
	}
	if e := g.Submit(p.ID, Action{Kind: "skill", CardID: 900, Index: 1, Rank: 14}); e != nil {
		t.Fatal(e)
	}
	if p.Hole[1].Rank != 14 || p.Hole[1].Suit != old[1].Suit || p.Hole[0] != old[0] {
		t.Fatal("wrong selected card changed")
	}
	if len(g.View(p.ID).Player(p.ID).Hole) != 0 {
		t.Fatal("unseen rank edit revealed private hand")
	}
}
func TestBoardRefreshIsRiverOnlyAndPublic(t *testing.T) {
	g := flop(t, 3)
	p := g.Player(g.Turn)
	p.Mode = "blind"
	p.Points = 10
	p.SkillCards = []SkillCard{{900, "board_refresh"}}
	if e := g.Submit(p.ID, Action{Kind: "skill", CardID: 900}); e == nil {
		t.Fatal("early board refresh allowed")
	}
	g.Street = "river"
	g.Board = append(g.Board, g.draw(), g.draw())
	old := append([]Card(nil), g.Board...)
	if e := g.Submit(p.ID, Action{Kind: "skill", CardID: 900}); e != nil {
		t.Fatal(e)
	}
	for i, c := range g.Board {
		if c == old[i] {
			t.Fatal("board slot not refreshed")
		}
	}
	for _, viewer := range []string{p.ID, "p2", ""} {
		events := g.View(viewer).Events
		e := events[len(events)-1]
		if len(e.Changes) != 5 {
			t.Fatal("missing public changes")
		}
		for _, c := range e.Changes {
			if c.Before == nil || c.After == nil {
				t.Fatal("public board face masked")
			}
		}
	}
}
func TestRareRefreshDrawEligibilityAndProbability(t *testing.T) {
	g := New("probability", 51)
	p := &Player{}
	for _, street := range []string{"opening", "flop", "turn"} {
		g.Street = street
		for i := 0; i < 1000; i++ {
			p.SkillCards = nil
			g.dealSkills(p, 1)
			if p.SkillCards[0].Kind == "board_refresh" {
				t.Fatal("rare card drawn before river")
			}
		}
	}
	g.Street = "river"
	count := 0
	for i := 0; i < 10000; i++ {
		p.SkillCards = nil
		g.dealSkills(p, 1)
		if p.SkillCards[0].Kind == "board_refresh" {
			count++
		}
	}
	if count < 900 || count > 1100 {
		t.Fatalf("unexpected rare draw count %d", count)
	}
}
func TestEachPublicRoundDealsTwoSkills(t *testing.T) {
	g := flop(t, 3)
	for _, expected := range []int{4, 6} {
		for _, p := range g.Players {
			p.Acted = true
		}
		g.advance(0)
		for _, p := range g.Players {
			if len(p.SkillCards) != expected {
				t.Fatalf("expected %d skills, got %d", expected, len(p.SkillCards))
			}
		}
	}
}

func TestRollbackRestoresExchangePrivatelyAndCostsAttack(t *testing.T) {
	g := flop(t, 3)
	a, b := g.Player("p1"), g.Player("p2")
	use(t, g, b.ID, "rollback", "", 0, 0)
	if !g.View(b.ID).Player(b.ID).RollbackReady || g.View(a.ID).Player(b.ID).RollbackReady {
		t.Fatal("rollback readiness visibility incorrect")
	}
	for _, e := range g.View(a.ID).Events {
		if e.Effect == "rollback" {
			t.Fatal("preparation leaked")
		}
	}
	oldA, oldB := a.Hole[0], b.Hole[0]
	// Guarantee the attack really changes a card; equal faces must not consume rollback.
	if oldA == oldB {
		b.Hole[0] = Card{2 + (oldB.Rank-1)%13, oldB.Suit}
		oldB = b.Hole[0]
	}
	use(t, g, a.ID, "exchange", b.ID, 0, 0)
	if a.Hole[0] != oldA || b.Hole[0] != oldB || b.Rollback {
		t.Fatal("exchange not fully reverted")
	}
	if a.Points != 18 || len(a.SkillCards) != 0 {
		t.Fatal("attacker refunded unexpectedly")
	}
	e := g.Events[len(g.Events)-2]
	if !e.Reverted || len(e.Changes) != 0 {
		t.Fatal("misleading change event after rollback")
	}
}
func TestRollbackIgnoresPeekAndOwnChanges(t *testing.T) {
	g := flop(t, 3)
	a, b := g.Player("p1"), g.Player("p2")
	use(t, g, b.ID, "rollback", "", 0, 0)
	use(t, g, a.ID, "peek", b.ID, 0, 0)
	if !b.Rollback {
		t.Fatal("peek consumed rollback")
	}
	use(t, g, b.ID, "random", "", 1, 0)
	if !b.Rollback {
		t.Fatal("own change consumed rollback")
	}
	b.SkillCards = []SkillCard{{900, "rollback"}}
	before := b.Points
	if g.playSkill(b, Action{CardID: 900}) == nil || b.Points != before || len(b.SkillCards) != 1 {
		t.Fatal("duplicate preparation consumed resources")
	}
}
