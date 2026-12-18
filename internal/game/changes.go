package game

type CardChange struct {
	Player string `json:"player"`
	Index  int    `json:"index"`
	Kind   string `json:"kind"`
	Before *Card  `json:"before,omitempty"`
	After  *Card  `json:"after,omitempty"`
	SeenAt bool   `json:"-"`
	Suit   *int   `json:"suit,omitempty"`
}

func change(p *Player, index int, kind string, before, after Card) CardChange {
	return CardChange{Player: p.ID, Index: index, Kind: kind, Before: &before, After: &after, SeenAt: p.Seen}
}
