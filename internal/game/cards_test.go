package game

import "testing"

func TestHandEvaluation(t *testing.T) {
	cases := []struct {
		cards []Card
		name  string
	}{
		{[]Card{{14, 0}, {13, 0}, {12, 0}, {11, 0}, {10, 0}, {2, 1}, {2, 2}}, "同花顺"},
		{[]Card{{9, 0}, {9, 1}, {9, 2}, {9, 3}, {14, 0}, {2, 1}, {3, 2}}, "四条"},
		{[]Card{{14, 0}, {14, 1}, {14, 2}, {9, 0}, {9, 1}, {9, 2}, {2, 1}}, "葫芦"},
		{[]Card{{14, 0}, {11, 0}, {8, 0}, {5, 0}, {3, 0}, {2, 1}, {2, 2}}, "同花"},
		{[]Card{{14, 0}, {2, 1}, {3, 2}, {4, 0}, {5, 1}, {9, 2}, {10, 1}}, "顺子"},
		{[]Card{{7, 0}, {7, 1}, {7, 2}, {2, 0}, {5, 1}}, "三条"},
		{[]Card{{7, 0}, {7, 1}, {5, 2}, {5, 0}, {14, 1}}, "两对"},
		{[]Card{{7, 0}, {7, 1}, {5, 2}, {3, 0}, {14, 1}}, "一对"},
		{[]Card{{7, 0}, {9, 1}, {5, 2}, {3, 0}, {14, 1}}, "高牌"},
	}
	last := 1 << 30
	for _, c := range cases {
		v, n := Evaluate(c.cards)
		if n != c.name || v >= last {
			t.Fatalf("%s got %s / %d", c.name, n, v)
		}
		last = v
	}
	wheel, _ := Evaluate([]Card{{14, 0}, {2, 1}, {3, 2}, {4, 0}, {5, 1}})
	six, _ := Evaluate([]Card{{2, 0}, {3, 1}, {4, 2}, {5, 0}, {6, 1}})
	if wheel >= six {
		t.Fatal("wheel outranks six")
	}
}
