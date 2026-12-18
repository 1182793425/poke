package board

import (
	"encoding/json"
	"fmt"
)

type Game struct {
	Kind        string          `json:"kind"`
	Size        int             `json:"size"`
	Rows        int             `json:"rows"`
	Cells       []int           `json:"cells"`
	Turn        int             `json:"turn"`
	Winner      int             `json:"winner"`
	Finished    bool            `json:"finished"`
	Passes      int             `json:"passes"`
	Moves       int             `json:"moves"`
	Last        int             `json:"last"`
	LastFrom    int             `json:"lastFrom"`
	Scores      [2]float64      `json:"scores"`
	Repetitions map[string]int  `json:"-"`
	Positions   map[string]bool `json:"-"`
	history     []Game
}

func New(kind string) (*Game, error) {
	return NewSized(kind, 0)
}

func NewSized(kind string, size int) (*Game, error) {
	n, r := 15, 15
	switch kind {
	case "gomoku":
		if size != 0 && (size < 9 || size > 25) {
			return nil, fmt.Errorf("五子棋棋盘请输入9到25之间的整数")
		}
		if size != 0 {
			n, r = size, size
		}
	case "go":
		n = 19
		r = 19
	case "xiangqi":
		n = 9
		r = 10
	default:
		return nil, fmt.Errorf("未知棋种")
	}
	g := &Game{Kind: kind, Size: n, Rows: r, Cells: make([]int, n*r), Turn: 1, Last: -1, LastFrom: -1, Positions: map[string]bool{}}
	if kind == "xiangqi" {
		back := []int{5, 4, 3, 2, 1, 2, 3, 4, 5}
		for x, v := range back {
			g.Cells[x] = -v
			g.Cells[81+x] = v
		}
		for _, x := range []int{1, 7} {
			g.Cells[18+x] = -6
			g.Cells[63+x] = 6
		}
		for x := 0; x < 9; x += 2 {
			g.Cells[27+x] = -7
			g.Cells[54+x] = 7
		}
	}
	g.Positions[g.key()] = true
	g.Repetitions = map[string]int{g.key() + "1": 1}
	return g, nil
}
func (g *Game) key() string { b, _ := json.Marshal(g.Cells); return string(b) }
func (g *Game) neighbors(i int) []int {
	v := []int{}
	x, y := i%g.Size, i/g.Size
	for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
		a, b := x+d[0], y+d[1]
		if a >= 0 && a < g.Size && b >= 0 && b < g.Rows {
			v = append(v, b*g.Size+a)
		}
	}
	return v
}
func (g *Game) group(i int) ([]int, bool) {
	q := []int{i}
	seen := map[int]bool{i: true}
	lib := false
	for k := 0; k < len(q); k++ {
		for _, j := range g.neighbors(q[k]) {
			if g.Cells[j] == 0 {
				lib = true
			}
			if !seen[j] && g.Cells[j] == g.Cells[i] {
				seen[j] = true
				q = append(q, j)
			}
		}
	}
	return q, lib
}
func (g *Game) Move(from, to int, pass bool) error {
	// History stores board positions, not copies of the growing repetition maps.
	before := *g
	before.Cells = append([]int(nil), g.Cells...)
	before.Positions, before.Repetitions, before.history = nil, nil, nil
	if err := g.move(from, to, pass); err != nil {
		return err
	}
	g.history = append(g.history, before)
	return nil
}

// Undo restores captures, passes and repetition rules as well as the visible pieces.
func (g *Game) Undo(count int) error {
	if count < 1 || count > len(g.history) {
		return fmt.Errorf("没有可以撤回的落子")
	}
	i := len(g.history) - count
	history := g.history[:i]
	restore := g.history[i]
	clear(g.history[i:])
	*g = restore
	g.history = history
	g.Positions = map[string]bool{}
	g.Repetitions = map[string]int{}
	for _, p := range append(history[:len(history):len(history)], *g) {
		key := p.key()
		g.Positions[key] = true
		g.Repetitions[key+fmt.Sprint(p.Turn)]++
	}
	return nil
}

func (g *Game) move(from, to int, pass bool) error {
	if g.Finished {
		return fmt.Errorf("对局已结束")
	}
	if pass {
		if g.Kind != "go" {
			return fmt.Errorf("该棋种不能停一手")
		}
		g.Passes++
		if g.Passes == 2 {
			g.score()
			g.Finished = true
		}
		g.Turn = 3 - g.Turn
		g.Moves++
		return nil
	}
	if to < 0 || to >= len(g.Cells) {
		return fmt.Errorf("落点超出棋盘")
	}
	if g.Kind == "xiangqi" {
		return g.chess(from, to)
	}
	if g.Cells[to] != 0 {
		return fmt.Errorf("此处已有棋子")
	}
	old := append([]int(nil), g.Cells...)
	g.Cells[to] = g.Turn
	if g.Kind == "go" {
		for _, j := range g.neighbors(to) {
			if g.Cells[j] != 0 && g.Cells[j] != g.Turn {
				group, lib := g.group(j)
				if !lib {
					for _, k := range group {
						g.Cells[k] = 0
					}
				}
			}
		}
		_, lib := g.group(to)
		if !lib || g.Positions[g.key()] {
			g.Cells = old
			return fmt.Errorf("禁入点或全局同形")
		}
		g.Positions[g.key()] = true
	} else {
		for _, d := range [][2]int{{1, 0}, {0, 1}, {1, 1}, {1, -1}} {
			count := 1
			for _, s := range []int{-1, 1} {
				for k := 1; k < g.Size; k++ {
					x, y := to%g.Size+d[0]*k*s, to/g.Size+d[1]*k*s
					if x < 0 || x >= g.Size || y < 0 || y >= g.Rows || g.Cells[y*g.Size+x] != g.Turn {
						break
					}
					count++
				}
			}
			if count >= 5 {
				g.Winner = g.Turn
				g.Finished = true
			}
		}
		full := true
		for _, v := range g.Cells {
			if v == 0 {
				full = false
			}
		}
		if full {
			g.Finished = true
		}
	}
	g.Last = to
	g.Passes = 0
	g.Moves++
	g.Turn = 3 - g.Turn
	return nil
}
func (g *Game) score() {
	counts := [2]float64{}
	seen := map[int]bool{}
	for i, v := range g.Cells {
		if v > 0 {
			counts[v-1]++
			continue
		}
		if seen[i] {
			continue
		}
		q := []int{i}
		seen[i] = true
		colors := map[int]bool{}
		for k := 0; k < len(q); k++ {
			for _, j := range g.neighbors(q[k]) {
				if g.Cells[j] > 0 {
					colors[g.Cells[j]] = true
				} else if !seen[j] {
					seen[j] = true
					q = append(q, j)
				}
			}
		}
		if len(colors) == 1 {
			for c := range colors {
				counts[c-1] += float64(len(q))
			}
		}
	}
	counts[1] += 7.5
	g.Scores = counts
	if counts[0] > counts[1] {
		g.Winner = 1
	} else {
		g.Winner = 2
	}
}
func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}
func side(v int) int {
	if v > 0 {
		return 1
	}
	if v < 0 {
		return 2
	}
	return 0
}
func (g *Game) legal(from, to int) bool {
	if from < 0 || from >= 90 || to < 0 || to >= 90 || from == to {
		return false
	}
	v := g.Cells[from]
	s := side(v)
	if s == 0 || side(g.Cells[to]) == s {
		return false
	}
	x, y, a, b := from%9, from/9, to%9, to/9
	dx, dy := abs(a-x), abs(b-y)
	palace := a >= 3 && a <= 5 && ((s == 1 && b >= 7) || (s == 2 && b <= 2))
	between := 0
	if dx == 0 || dy == 0 {
		sx, sy := 0, 0
		if a > x {
			sx = 1
		} else if a < x {
			sx = -1
		}
		if b > y {
			sy = 1
		} else if b < y {
			sy = -1
		}
		for j, k := x+sx, y+sy; j != a || k != b; j, k = j+sx, k+sy {
			if g.Cells[k*9+j] != 0 {
				between++
			}
		}
	}
	switch abs(v) {
	case 1:
		if dx == 0 && abs(g.Cells[to]) == 1 && between == 0 {
			return true
		}
		return palace && dx+dy == 1
	case 2:
		return palace && dx == 1 && dy == 1
	case 3:
		return dx == 2 && dy == 2 && ((s == 1 && b >= 5) || (s == 2 && b <= 4)) && g.Cells[((y+b)/2)*9+(x+a)/2] == 0
	case 4:
		if dx == 2 && dy == 1 {
			return g.Cells[y*9+(x+a)/2] == 0
		}
		if dx == 1 && dy == 2 {
			return g.Cells[((y+b)/2)*9+x] == 0
		}
	case 5:
		return (dx == 0 || dy == 0) && between == 0
	case 6:
		return (dx == 0 || dy == 0) && ((g.Cells[to] == 0 && between == 0) || (g.Cells[to] != 0 && between == 1))
	case 7:
		forward := -1
		if s == 2 {
			forward = 1
		}
		return (a == x && b-y == forward) || (((s == 1 && y <= 4) || (s == 2 && y >= 5)) && dy == 0 && dx == 1)
	}
	return false
}
func (g *Game) check(s int) bool {
	king := -1
	for i, v := range g.Cells {
		if abs(v) == 1 && side(v) == s {
			king = i
		}
	}
	if king < 0 {
		return true
	}
	for i, v := range g.Cells {
		if side(v) != 0 && side(v) != s && g.legal(i, king) {
			return true
		}
	}
	return false
}
func (g *Game) safe(from, to, s int) bool {
	if !g.legal(from, to) {
		return false
	}
	v, t := g.Cells[from], g.Cells[to]
	g.Cells[to] = v
	g.Cells[from] = 0
	ok := !g.check(s)
	g.Cells[from] = v
	g.Cells[to] = t
	return ok
}
func (g *Game) chess(from, to int) error {
	if from < 0 || from >= 90 || side(g.Cells[from]) != g.Turn || !g.safe(from, to, g.Turn) {
		return fmt.Errorf("不合法的走法，或行棋后己方被将军")
	}
	g.Cells[to] = g.Cells[from]
	g.Cells[from] = 0
	g.Last = to
	g.LastFrom = from
	g.Moves++
	g.Turn = 3 - g.Turn
	available := false
	for i, v := range g.Cells {
		if side(v) == g.Turn {
			for j := range g.Cells {
				if g.safe(i, j, g.Turn) {
					available = true
					break
				}
			}
		}
	}
	if !available {
		g.Finished = true
		g.Winner = 3 - g.Turn
	}
	key := g.key() + fmt.Sprint(g.Turn)
	g.Repetitions[key]++
	if !g.Finished && g.Repetitions[key] >= 3 {
		g.Finished = true
		g.Winner = 0
	}
	return nil
}
