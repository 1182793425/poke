package game

import "sort"

type Card struct {
	Rank int `json:"rank"`
	Suit int `json:"suit"`
}

var HandNames = []string{"高牌", "一对", "两对", "三条", "顺子", "同花", "葫芦", "四条", "同花顺"}

func five(cards []Card) int {
	counts := map[int]int{}
	ranks := []int{}
	flush := true
	for _, c := range cards {
		counts[c.Rank]++
		if c.Suit != cards[0].Suit {
			flush = false
		}
	}
	for r := range counts {
		ranks = append(ranks, r)
	}
	sort.Sort(sort.Reverse(sort.IntSlice(ranks)))
	straight := 0
	if len(ranks) == 5 {
		if ranks[0]-ranks[4] == 4 {
			straight = ranks[0]
		}
		if ranks[0] == 14 && ranks[1] == 5 && ranks[4] == 2 {
			straight = 5
		}
	}
	sort.Slice(ranks, func(i, j int) bool {
		if counts[ranks[i]] != counts[ranks[j]] {
			return counts[ranks[i]] > counts[ranks[j]]
		}
		return ranks[i] > ranks[j]
	})
	cat := 0
	kick := append([]int{}, ranks...)
	switch {
	case flush && straight > 0:
		cat = 8
		kick = []int{straight}
	case counts[ranks[0]] == 4:
		cat = 7
	case counts[ranks[0]] == 3 && counts[ranks[1]] == 2:
		cat = 6
	case flush:
		cat = 5
		kick = []int{}
		for _, c := range cards {
			kick = append(kick, c.Rank)
		}
		sort.Sort(sort.Reverse(sort.IntSlice(kick)))
	case straight > 0:
		cat = 4
		kick = []int{straight}
	case counts[ranks[0]] == 3:
		cat = 3
	case counts[ranks[0]] == 2 && counts[ranks[1]] == 2:
		cat = 2
	case counts[ranks[0]] == 2:
		cat = 1
	}
	score := cat
	for i := 0; i < 5; i++ {
		score *= 15
		if i < len(kick) {
			score += kick[i]
		}
	}
	return score
}
func BestFive(cards []Card) (int, string, []Card) {
	selected := []Card{}
	best := 0
	for a := 0; a < len(cards)-4; a++ {
		for b := a + 1; b < len(cards)-3; b++ {
			for c := b + 1; c < len(cards)-2; c++ {
				for d := c + 1; d < len(cards)-1; d++ {
					for e := d + 1; e < len(cards); e++ {
						v := five([]Card{cards[a], cards[b], cards[c], cards[d], cards[e]})
						if v > best {
							best = v
							selected = []Card{cards[a], cards[b], cards[c], cards[d], cards[e]}
						}
					}
				}
			}
		}
	}
	return best, HandNames[best/(15*15*15*15*15)], selected
}

func Evaluate(cards []Card) (int, string) { score, name, _ := BestFive(cards); return score, name }
