package board

import (
	"sort"
	"strconv"
)

type BotMove struct {
	From int
	To   int
	Pass bool
}

// Search works on an isolated position, with no mutable references to a live game.
func (g *Game) AnalysisCopy() *Game {
	c := *g
	c.Cells = append([]int(nil), g.Cells...)
	c.history = nil
	c.Positions = make(map[string]bool, len(g.Positions))
	for k, v := range g.Positions {
		c.Positions[k] = v
	}
	c.Repetitions = make(map[string]int, len(g.Repetitions))
	for k, v := range g.Repetitions {
		c.Repetitions[k] = v
	}
	return &c
}

// Beginner opponents use bounded local evaluation, without an external engine/service.
func (g *Game) ChooseBotMove() (BotMove, bool) {
	if g.Finished {
		return BotMove{}, false
	}
	switch g.Kind {
	case "gomoku":
		return g.gomokuBot()
	case "go":
		return g.goBot(), true
	case "xiangqi":
		return g.chessBot()
	}
	return BotMove{}, false
}

func (g *Game) lineValue(to, color int) int {
	value := 0
	for _, d := range [][2]int{{1, 0}, {0, 1}, {1, 1}, {1, -1}} {
		count, open := 1, 0
		for _, sign := range []int{-1, 1} {
			for k := 1; k < g.Size; k++ {
				x, y := to%g.Size+d[0]*k*sign, to/g.Size+d[1]*k*sign
				if x < 0 || x >= g.Size || y < 0 || y >= g.Rows {
					break
				}
				v := g.Cells[y*g.Size+x]
				if v != color {
					if v == 0 {
						open++
					}
					break
				}
				count++
			}
		}
		if count >= 5 {
			return 100000000
		}
		if open == 0 {
			continue
		}
		weights := []int{0, 2, 50, 1500, 30000}
		v := weights[count]
		if open == 2 {
			v *= 6
		}
		value += v
	}
	return value
}

func (g *Game) gomokuBot() (BotMove, bool) {
	best, score := -1, -1
	for i, v := range g.Cells {
		if v != 0 {
			continue
		}
		attack, defend := g.lineValue(i, g.Turn), g.lineValue(i, 3-g.Turn)
		value := attack*2 + defend
		// Stable center preference breaks ties without making illegal/random moves.
		value = value*100 + 2*g.Size - abs(2*(i%g.Size)-(g.Size-1)) - abs(2*(i/g.Size)-(g.Rows-1))
		if value > score {
			best, score = i, value
		}
	}
	return BotMove{From: -1, To: best}, best >= 0
}

func (g *Game) liberties(i int) int {
	group, _ := g.group(i)
	seen := map[int]bool{}
	for _, p := range group {
		for _, j := range g.neighbors(p) {
			if g.Cells[j] == 0 {
				seen[j] = true
			}
		}
	}
	return len(seen)
}

func (g *Game) goBot() BotMove {
	pass := BotMove{From: -1, To: -1, Pass: true}
	// Human passing is an explicit offer to finish this casual, area-scored game.
	if g.Passes > 0 {
		return pass
	}
	best, score := -1, -1<<30
	for i, v := range g.Cells {
		if v != 0 {
			continue
		}
		probe := *g
		probe.Cells = append([]int(nil), g.Cells...)
		probe.Positions = map[string]bool{}
		if probe.move(-1, i, false) != nil || g.Positions[probe.key()] {
			continue
		}
		captured := 0
		for j, old := range g.Cells {
			if old == 3-g.Turn && probe.Cells[j] == 0 {
				captured++
			}
		}
		neighbors := g.neighbors(i)
		friendly, saved, pressure := 0, 0, 0
		for _, j := range neighbors {
			if g.Cells[j] == g.Turn {
				friendly++
				if g.liberties(j) == 1 {
					saved++
				}
			}
			if probe.Cells[j] == 3-g.Turn && probe.liberties(j) == 1 {
				pressure++
			}
		}
		// Preserve eyes rather than filling every legal own-territory intersection.
		if friendly == len(neighbors) && captured == 0 {
			continue
		}
		lib := probe.liberties(i)
		value := captured*500 + saved*250 + pressure*50 + friendly*8 + min(lib, 6)*5
		if lib == 1 {
			value -= 600
		}
		x, y := i%g.Size, i/g.Size
		edge := min(x, y, g.Size-1-x, g.Rows-1-y)
		value += min(edge, 3) * 3
		if g.Moves < 10 && (x == 3 || x == g.Size-4) && (y == 3 || y == g.Rows-4) {
			value += 40
		}
		if value > score {
			best, score = i, value
		}
	}
	if best < 0 {
		return pass
	}
	return BotMove{From: -1, To: best}
}

func (g *Game) chessMoves(color int) []BotMove {
	moves := []BotMove{}
	for from, v := range g.Cells {
		if side(v) != color {
			continue
		}
		for to := range g.Cells {
			if g.safe(from, to, color) {
				moves = append(moves, BotMove{From: from, To: to})
			}
		}
	}
	return moves
}

func (g *Game) chessValue(color int) int {
	values := []int{0, 100000, 200, 200, 400, 900, 450, 100}
	value := 0
	for i, v := range g.Cells {
		if v == 0 {
			continue
		}
		score := values[abs(v)]
		if abs(v) == 7 {
			progress := i / 9
			if v > 0 {
				progress = 9 - progress
			}
			score += progress * 10
			if progress >= 5 {
				score += 60
			}
		}
		if abs(v) == 4 {
			score += 16 - abs(i%9-4)*4
		}
		if side(v) == color {
			value += score
		} else {
			value -= score
		}
	}
	return value
}

func (g *Game) chessBot() (BotMove, bool) {
	color := g.Turn
	moves := g.chessMoves(color)
	if len(moves) == 0 {
		return BotMove{}, false
	}
	type candidate struct {
		move  BotMove
		value int
	}
	candidates := make([]candidate, 0, len(moves))
	for _, m := range moves {
		v, t := g.Cells[m.From], g.Cells[m.To]
		if abs(t) == 1 {
			return m, true
		}
		g.Cells[m.To], g.Cells[m.From] = v, 0
		value := g.chessValue(color)
		if g.check(3 - color) {
			value += 30
		}
		g.Cells[m.From], g.Cells[m.To] = v, t
		candidates = append(candidates, candidate{m, value})
	}
	sort.SliceStable(candidates, func(i, j int) bool { return candidates[i].value > candidates[j].value })
	// Two-ply search, capped at 24 root moves to bound CPU work per room.
	if len(candidates) > 24 {
		candidates = candidates[:24]
	}
	best, bestScore := candidates[0].move, -1<<30
	for _, c := range candidates {
		m := c.move
		v, t := g.Cells[m.From], g.Cells[m.To]
		g.Cells[m.To], g.Cells[m.From] = v, 0
		replies := g.chessMoves(3 - color)
		worst := 1000000
		for _, r := range replies {
			a, b := g.Cells[r.From], g.Cells[r.To]
			g.Cells[r.To], g.Cells[r.From] = a, 0
			value := g.chessValue(color)
			g.Cells[r.From], g.Cells[r.To] = a, b
			worst = min(worst, value)
		}
		// Prefer progress over repeating the immediately previous position.
		if g.Repetitions[g.key()+strconv.Itoa(3-color)] > 0 {
			worst -= 15
		}
		g.Cells[m.From], g.Cells[m.To] = v, t
		value := worst*100 + c.value
		if value > bestScore {
			best, bestScore = m, value
		}
	}
	return best, true
}
