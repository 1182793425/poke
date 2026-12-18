package game

import "testing"

func TestPublicChangesAndPrivateFaces(t *testing.T) {
	g := flop(t, 3)
	p, q := g.Player("p1"), g.Player("p2")
	p.Seen = true
	use(t, g, p.ID, "exchange", q.ID, 0, 0)
	original := g.Events[len(g.Events)-1]
	if len(original.Changes) != 2 {
		t.Fatal("both exchanged slots must be recorded")
	}
	for _, viewer := range []string{p.ID, q.ID, "p3"} {
		v := g.View(viewer)
		e := v.Events[len(v.Events)-1]
		for _, c := range e.Changes {
			expected := viewer == p.ID && c.Player == p.ID
			if (c.Before != nil) != expected || (c.After != nil) != expected {
				t.Fatal("card-change face privacy violated")
			}
		}
	}
	q.Seen = true
	v := g.View(q.ID)
	if v.Events[len(v.Events)-1].Changes[1].Before != nil {
		t.Fatal("looking later must not expose unknown historical faces")
	}
	if original.Changes[0].Before == nil || g.Events[len(g.Events)-1].Changes[1].After == nil {
		t.Fatal("filter mutated authoritative event")
	}
}
func TestDealerRevealEventContainsOnlyCompletedChoices(t *testing.T) {
	g := New("test", 1)
	_, _ = g.Add("one", false, "")
	_, _ = g.Add("two", false, "")
	_ = g.Start()
	_ = g.Submit("p1", Action{Kind: "choose", Color: "rock"})
	for _, e := range g.Events {
		if e.Contest != nil {
			t.Fatal("early contest reveal")
		}
	}
	_ = g.Submit("p2", Action{Kind: "choose", Color: "paper"})
	found := false
	for _, e := range g.Events {
		if e.Effect == "dealer_reveal" {
			found = true
			if e.Contest == nil || e.Contest.Choices["p1"] != "rock" || e.Contest.Qualified[0] != "p2" {
				t.Fatal("incomplete reveal metadata")
			}
		}
	}
	if !found {
		t.Fatal("missing public reveal event")
	}
}
