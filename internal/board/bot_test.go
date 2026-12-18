package board

import (
	"reflect"
	"testing"
)

func TestGomokuBotWinsThenBlocks(t *testing.T) {
	g, _ := New("gomoku")
	g.Turn = 2
	for x := 0; x < 4; x++ {
		g.Cells[4*g.Size+x] = 2
		g.Cells[7*g.Size+x] = 1
	}
	m, ok := g.ChooseBotMove()
	if !ok || m.To != 4*g.Size+4 {
		t.Fatalf("did not take immediate win: %+v", m)
	}
	g, _ = New("gomoku")
	g.Turn = 2
	for x := 0; x < 4; x++ {
		g.Cells[7*g.Size+x] = 1
	}
	m, ok = g.ChooseBotMove()
	if !ok || m.To != 7*g.Size+4 {
		t.Fatalf("did not block four: %+v", m)
	}
	g, _ = NewSized("gomoku", 25)
	m, ok = g.ChooseBotMove()
	if !ok || m.To != 312 {
		t.Fatalf("custom board center: %+v", m)
	}
}

func TestGoBotCapturesAndAcceptsPass(t *testing.T) {
	g, _ := New("go")
	g.Cells[20] = 2
	for _, i := range []int{1, 19, 21} {
		g.Cells[i] = 1
	}
	m, ok := g.ChooseBotMove()
	if !ok || m.To != 39 || m.Pass {
		t.Fatalf("missed capture: %+v", m)
	}
	if e := g.Move(m.From, m.To, m.Pass); e != nil || g.Cells[20] != 0 {
		t.Fatal("capture failed", e)
	}
	if e := g.Move(-1, -1, true); e != nil {
		t.Fatal(e)
	}
	m, ok = g.ChooseBotMove()
	if !ok || !m.Pass {
		t.Fatal("bot did not accept end offer")
	}
	if e := g.Move(m.From, m.To, m.Pass); e != nil || !g.Finished {
		t.Fatal("bot pass did not finish game", e)
	}
}

func TestXiangqiBotFindsKingCapture(t *testing.T) {
	g, _ := New("xiangqi")
	g.Cells = make([]int, 90)
	g.Cells[85] = 1
	g.Cells[4] = -1
	g.Cells[13] = 5
	m, ok := g.ChooseBotMove()
	if !ok || m.From != 13 || m.To != 4 {
		t.Fatalf("missed winning move %+v", m)
	}
	if e := g.Move(m.From, m.To, false); e != nil || !g.Finished || g.Winner != 1 {
		t.Fatal("winning move illegal", e)
	}
}

func TestBotsReturnLegalMovesWithoutChangingPosition(t *testing.T) {
	for _, kind := range []string{"gomoku", "go", "xiangqi"} {
		t.Run(kind, func(t *testing.T) {
			g, _ := New(kind)
			for n := 0; n < 12 && !g.Finished; n++ {
				before := g.AnalysisCopy()
				m, ok := g.ChooseBotMove()
				if !reflect.DeepEqual(g.Cells, before.Cells) || !reflect.DeepEqual(g.Positions, before.Positions) || !reflect.DeepEqual(g.Repetitions, before.Repetitions) || g.Turn != before.Turn {
					t.Fatal("search mutated live position")
				}
				if !ok {
					t.Fatal("no move for playable position")
				}
				if e := g.Move(m.From, m.To, m.Pass); e != nil {
					t.Fatalf("illegal bot move %+v: %v", m, e)
				}
			}
		})
	}
}
