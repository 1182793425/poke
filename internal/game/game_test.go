package game

import (
	"encoding/json"
	"math/rand"
	"testing"
)

func setup(t *testing.T, n int) *Game {
	t.Helper()
	g := New("test", 42)
	for i := 0; i < n; i++ {
		_, _ = g.Add("player", i > 0, "random")
	}
	if e := g.Start(); e != nil {
		t.Fatal(e)
	}
	for g.Phase == "dealer" {
		color := "black"
		if g.Turn == g.Candidates[len(g.Candidates)-1] {
			color = "white"
		}
		if len(g.Candidates) == 2 {
			color = "rock"
			if g.Turn == g.Candidates[1] {
				color = "scissors"
			}
		}
		if e := g.Submit(g.Turn, Action{Kind: "choose", Color: color}); e != nil {
			t.Fatal(e)
		}
	}
	return g
}
func finishTalk(g *Game) {
	for g.Phase == "speaking" {
		_ = g.Speak(g.Turn, "测试")
	}
}
func flop(t *testing.T, n int) *Game {
	t.Helper()
	g := setup(t, n)
	for g.Street == "opening" {
		if e := g.Submit(g.Turn, Action{Kind: "bet", Amount: g.CurrentBet}); e != nil {
			t.Fatal(e)
		}
	}
	finishTalk(g)
	return g
}
func TestHiddenOpeningAndDealerOrder(t *testing.T) {
	g := New("test", 2)
	for i := 0; i < 5; i++ {
		_, _ = g.Add("human", false, "random")
	}
	_ = g.Start()
	for _, p := range g.View("p1").Players {
		if len(p.Hole) != 0 || len(p.SkillCards) != 0 {
			t.Fatal("opening leaked card information")
		}
	}
	if e := g.Submit("p1", Action{Kind: "choose", Color: "black"}); e != nil {
		t.Fatal(e)
	}
	if g.View("p2").Player("p1").Choice != "" || !g.View("p2").Player("p1").ChoiceReady {
		t.Fatal("contest choice privacy")
	}
	for g.Phase == "dealer" {
		color := "black"
		if g.Turn == "p5" {
			color = "white"
		}
		_ = g.Submit(g.Turn, Action{Kind: "choose", Color: color})
	}
	if g.Dealer != 4 || g.Turn != "p5" || g.Pot != 0 {
		t.Fatal("dealer must bet first, no blinds")
	}
	for _, kind := range []string{"look", "blind", "skill", "peek", "call", "raise"} {
		if g.Submit("p5", Action{Kind: kind}) == nil {
			t.Fatalf("opening allowed %s", kind)
		}
	}
	if e := g.Submit("p5", Action{Kind: "bet", Amount: 10}); e != nil {
		t.Fatal(e)
	}
	if g.Turn != "p1" || g.Pot != 10 {
		t.Fatal("clockwise opening failed")
	}
}
func TestOneCircleNoReopeningAndBounds(t *testing.T) {
	g := setup(t, 3)
	if g.Dealer != 2 {
		t.Fatal("fixture dealer")
	}
	for _, bad := range []int{0, 9, 21} {
		if g.Submit(g.Turn, Action{Kind: "bet", Amount: bad}) == nil {
			t.Fatal("invalid amount accepted")
		}
	}
	for _, amount := range []int{10, 20, 40} {
		if e := g.Submit(g.Turn, Action{Kind: "bet", Amount: amount}); e != nil {
			t.Fatal(e)
		}
	}
	if g.Street != "flop" || len(g.Board) != 3 || g.Phase != "playing" || g.Pot != 70 || g.CurrentBet != 40 {
		t.Fatal("one circle must reveal flop, with no top-up")
	}
	if g.Player("p3").Total != 10 || g.Player("p1").Total != 20 {
		t.Fatal("earlier players were charged again")
	}
	for _, p := range g.Players {
		if len(p.SkillCards) != 2 {
			t.Fatal("skills must begin on flop")
		}
	}
}
func TestBlindDiscountAndPersistentLook(t *testing.T) {
	g := flop(t, 3)
	g.CurrentBet = 11
	p := g.Player(g.Turn)
	if g.Submit(p.ID, Action{Kind: "bet", Amount: 11}) == nil {
		t.Fatal("must choose look or blind")
	}
	_ = g.Submit(p.ID, Action{Kind: "blind"})
	before := p.Chips
	_ = g.Submit(p.ID, Action{Kind: "bet", Amount: 11})
	if p.Chips != before-5.5 || len(g.View(p.ID).Player(p.ID).Hole) != 0 {
		t.Fatal("blind price/privacy")
	}
	q := g.Player(g.Turn)
	_ = g.Submit(q.ID, Action{Kind: "look"})
	if len(g.View(q.ID).Player(q.ID).Hole) != 2 {
		t.Fatal("look did not reveal")
	}
	if g.Submit(q.ID, Action{Kind: "blind"}) == nil {
		t.Fatal("looked player regained discount")
	}
	before = q.Chips
	_ = g.Submit(q.ID, Action{Kind: "bet", Amount: 11})
	if q.Chips != before-11 {
		t.Fatal("seen price")
	}
	for g.Phase == "playing" && g.Street == "flop" {
		_ = g.Submit(g.Turn, Action{Kind: "blind"})
		_ = g.Submit(g.Turn, Action{Kind: "bet", Amount: g.CurrentBet})
	}
	if !q.Seen || q.Mode != "seen" || len(g.Board) != 4 {
		t.Fatal("look not persistent on turn")
	}
}
func TestFinalCircleAndNoCheck(t *testing.T) {
	g := flop(t, 5)
	for step := 0; step < 100 && g.Phase != "showdown"; step++ {
		if g.Phase == "speaking" {
			finishTalk(g)
			continue
		}
		if g.Submit(g.Turn, Action{Kind: "call"}) == nil {
			t.Fatal("check/call must not exist")
		}
		_ = g.Submit(g.Turn, Action{Kind: "blind"})
		_ = g.Submit(g.Turn, Action{Kind: "bet", Amount: g.CurrentBet})
	}
	if g.Phase != "showdown" || len(g.Board) != 5 || g.Street != "river" {
		t.Fatal("final betting circle missing")
	}
	if g.Pot != 125 {
		t.Fatalf("expected 50 opening + 75 blind, got %g", g.Pot)
	}
	sum := 0.0
	for _, p := range g.Players {
		sum += p.Chips
	}
	if sum != 1000 {
		t.Fatal("lost chips")
	}
}
func TestAllInWinsWholePool(t *testing.T) {
	g := flop(t, 3)
	p := g.Player(g.Turn)
	_ = g.Submit(p.ID, Action{Kind: "blind"})
	p.Chips = 2.5
	if e := g.Submit(p.ID, Action{Kind: "allin"}); e != nil {
		t.Fatal(e)
	}
	if !p.AllIn || p.Chips != 0 || p.Total != 12.5 {
		t.Fatal("allin payment")
	}
	g.Board = []Card{{2, 0}, {4, 1}, {6, 2}, {8, 3}, {10, 0}}
	for _, q := range g.Players {
		q.Hole = []Card{{11, 1}, {12, 2}}
	}
	p.Hole = []Card{{14, 0}, {14, 1}}
	pool := g.Pot
	g.settle(true)
	if p.Won != pool || p.Chips != pool || len(g.History[0].Pots) != 1 {
		t.Fatal("winner must receive the whole pool")
	}
}
func TestTiedWinnersSplitPool(t *testing.T) {
	g := flop(t, 3)
	g.Board = []Card{{10, 0}, {11, 0}, {12, 0}, {13, 0}, {14, 0}}
	for _, p := range g.Players {
		p.Chips = 0
	}
	g.Players[1].Folded = true
	g.Pot = 30.5
	g.settle(true)
	if g.Player("p3").Chips != 15.5 || g.Player("p1").Chips != 15 {
		t.Fatal("tied winners must split the full pool")
	}
}
func TestSimulationManySeeds(t *testing.T) {
	for seed := int64(0); seed < 100; seed++ {
		g := New("test", seed)
		n := 2 + int(seed%4)
		for i := 0; i < n; i++ {
			_, _ = g.Add("bot", true, []string{"careful", "aggressive", "random"}[i%3])
		}
		_ = g.Start()
		done := false
		for step := 0; step < 2000; step++ {
			sum := 0.0
			for _, p := range g.Players {
				sum += p.Chips
				if p.Chips < 0 || p.Points < 0 {
					t.Fatal("negative balance")
				}
				if !p.Seen && !p.Revealed && g.Phase != "showdown" && g.Phase != "finished" && len(g.View(p.ID).Player(p.ID).Hole) != 0 {
					t.Fatal("own cards leaked")
				}
			}
			if g.Phase != "showdown" && g.Phase != "finished" {
				sum += g.Pot
			}
			if sum != float64(n*200) {
				t.Fatalf("seed %d chips %g phase %s", seed, sum, g.Phase)
			}
			if g.Phase == "finished" {
				done = true
				break
			}
			if g.Phase == "showdown" {
				_ = g.Next()
			} else if !g.Step(true) {
				t.Fatalf("seed %d stalled", seed)
			}
		}
		if !done {
			t.Fatal("simulation failed to terminate")
		}
	}
}
func TestBlindBotDoesNotReadAnyHoleCards(t *testing.T) {
	g := flop(t, 5)
	p := g.Player(g.Turn)
	p.Mode = "blind"
	g.RNG = rand.New(rand.NewSource(99))
	a := g.BotAction(p.ID)
	for _, q := range g.Players {
		q.Hole = []Card{{14, 0}, {14, 1}}
	}
	g.RNG = rand.New(rand.NewSource(99))
	b := g.BotAction(p.ID)
	aa, _ := json.Marshal(a)
	bb, _ := json.Marshal(b)
	if string(aa) != string(bb) {
		t.Fatal("blind bot inspected private cards")
	}
}
