package board

import "testing"

func TestGomokuWinAndRejectOverwrite(t *testing.T) {
	g, _ := New("gomoku")
	for i := 0; i < 4; i++ {
		if e := g.Move(-1, i, false); e != nil {
			t.Fatal(e)
		}
		_ = g.Move(-1, 30+i, false)
	}
	if e := g.Move(-1, 4, false); e != nil || !g.Finished || g.Winner != 1 {
		t.Fatal("missing five-in-row")
	}
	if g.Move(-1, 20, false) == nil {
		t.Fatal("finished game accepted move")
	}
}
func TestGoCaptureSuicideAndScoring(t *testing.T) {
	g, _ := New("go")
	g.Cells[20] = 2
	for _, i := range []int{1, 19, 21} {
		g.Cells[i] = 1
	}
	if e := g.Move(-1, 39, false); e != nil || g.Cells[20] != 0 {
		t.Fatal("capture failed")
	}
	g.Turn = 2
	if g.Move(-1, 20, false) == nil {
		t.Fatal("suicide accepted")
	}
	if e := g.Move(-1, 0, true); e != nil {
		t.Fatal(e)
	}
	_ = g.Move(-1, 0, true)
	if !g.Finished || g.Scores[1] < 7.5 {
		t.Fatal("pass scoring failed")
	}
}
func TestXiangqiRulesAndKingSafety(t *testing.T) {
	g, _ := New("xiangqi")
	if g.Cells[19] != -6 || g.Cells[25] != -6 {
		t.Fatal("cannon placement")
	}
	if g.Move(81, 72, false) != nil {
		t.Fatal("rook should move one step")
	}
	if g.Move(0, 1, false) == nil {
		t.Fatal("cannot capture own horse")
	}
	g, _ = New("xiangqi")
	g.Cells[73] = 7
	if g.Move(83, 63, false) == nil {
		t.Fatal("elephant blocked eye or invalid move")
	}
	g.Cells = make([]int, 90)
	g.Cells[4] = -1
	g.Cells[85] = 1
	g.Cells[49] = 5
	g.Turn = 1
	if g.Move(49, 48, false) == nil {
		t.Fatal("facing kings allowed")
	}
}
func TestGoSuperkoRestoresRejectedBoard(t *testing.T) {
	g, _ := New("go")
	g.Cells[0] = 1
	key := g.key()
	g.Cells[0] = 0
	g.Positions[key] = true
	if g.Move(-1, 0, false) == nil || g.Cells[0] != 0 {
		t.Fatal("positional repetition not rejected atomically")
	}
}

func TestGomokuSizesAndUndo(t *testing.T) {
	for n := 9; n <= 25; n++ {
		g, err := NewSized("gomoku", n)
		if err != nil || g.Size != n || len(g.Cells) != n*n {
			t.Fatalf("size %d: %v", n, err)
		}
		for _, to := range []int{n*n - 1, 0} {
			if err := g.Move(-1, to, false); err != nil {
				t.Fatal(err)
			}
		}
		if err := g.Undo(2); err != nil || g.Moves != 0 || g.Turn != 1 || g.Last != -1 || g.Cells[n*n-1] != 0 {
			t.Fatal("undo failed", err)
		}
		if g.Undo(1) == nil {
			t.Fatal("undo accepted with empty history")
		}
		if err := g.Move(-1, n*n-1, false); err != nil {
			t.Fatal("cannot replay after undo", err)
		}
	}
	if _, err := NewSized("gomoku", 26); err == nil {
		t.Fatal("unsupported size accepted")
	}
}
func TestUndoRestoresGoCapturePassAndRepetition(t *testing.T) {
	g, _ := New("go")
	for _, to := range []int{1, 0, 19} {
		if err := g.Move(-1, to, false); err != nil {
			t.Fatal(err)
		}
	}
	if g.Cells[0] != 0 {
		t.Fatal("capture missing")
	}
	if err := g.Undo(1); err != nil {
		t.Fatal(err)
	}
	if g.Cells[0] != 2 || g.Cells[19] != 0 || g.Last != 0 || g.Turn != 1 {
		t.Fatal("capture not restored")
	}
	if err := g.Move(-1, 19, false); err != nil {
		t.Fatal("undone position remains in superko map", err)
	}
	_ = g.Move(-1, -1, true)
	_ = g.Move(-1, -1, true)
	if !g.Finished {
		t.Fatal("missing score")
	}
	_ = g.Undo(1)
	if g.Finished || g.Winner != 0 || g.Passes != 1 || g.Scores != [2]float64{} {
		t.Fatal("pass scoring not restored")
	}
	if g.Move(-1, 1, false) == nil {
		t.Fatal("occupied move accepted")
	}
	before := g.Moves
	_ = g.Undo(1)
	if g.Moves != before-1 || g.Passes != 0 {
		t.Fatal("rejected move polluted history")
	}
}
func TestUndoRestoresXiangqiCapturedPieceAndRepetitions(t *testing.T) {
	g, _ := New("xiangqi")
	if err := g.Move(64, 1, false); err != nil {
		t.Fatal(err)
	}
	if g.Cells[1] != 6 {
		t.Fatal("cannon capture missing")
	}
	key := g.key() + "2"
	_ = g.Undo(1)
	if g.Cells[1] != -4 || g.Cells[64] != 6 || g.Repetitions[key] != 0 {
		t.Fatal("capture or repetition map not restored")
	}
	if err := g.Move(64, 1, false); err != nil {
		t.Fatal(err)
	}
	if g.Repetitions[key] != 1 {
		t.Fatal("repetition counted undone move")
	}
}
