package main

import (
	"fmt"
	"poke/internal/game"
	"testing"
)

func TestBoardSeatsSpectatorsAndStaleMoves(t *testing.T) {
	s := &server{}
	a, b, v := registerClient(t, s, "board_a"), registerClient(t, s, "board_b"), registerClient(t, s, "board_v")
	r := a.call("POST", "/api/boards", `{"kind":"gomoku"}`, 200)
	path := "/api/boards/" + r["id"].(string)
	b.call("POST", path, `{"action":"join"}`, 200)
	v.call("POST", path, `{"action":"watch"}`, 200)
	v.call("POST", path, `{"action":"move","to":0,"version":3}`, 400)
	a.call("POST", path, `{"action":"move","to":0,"version":3}`, 200)
	b.call("POST", path, `{"action":"move","to":1,"version":3}`, 400)
	b.call("POST", path, `{"action":"move","to":1,"version":4}`, 200)
	v.call("POST", path, `{"action":"resign","version":5}`, 400)
}
func TestCardSpectatorProjectionHidesPrivateState(t *testing.T) {
	s := &server{}
	a := registerClient(t, s, "spectator")
	g := game.New("public", 2)
	_, _ = g.Add("one", false, "")
	_, _ = g.Add("two", false, "")
	_ = g.Start()
	g.Players[0].SkillCards = []game.SkillCard{{ID: 5, Kind: "peek"}}
	s.rooms = map[string]*room{"public": {Public: true, Game: g, Tokens: map[string]string{}}}
	r := a.call("GET", "/api/spectate/public", "", 200)
	for _, raw := range r["players"].([]any) {
		p := raw.(map[string]any)
		if len(p["hole"].([]any)) != 0 || len(p["skillCards"].([]any)) != 0 {
			t.Fatal("spectator leaked private cards")
		}
	}
	s.rooms["public"].Public = false
	a.call("GET", "/api/spectate/public", "", 400)
}

func TestBoardUndoConsentAndPermissions(t *testing.T) {
	s := &server{}
	a, b, v := registerClient(t, s, "undo_a"), registerClient(t, s, "undo_b"), registerClient(t, s, "undo_v")
	a.call("POST", "/api/boards", `{"kind":"gomoku","size":26}`, 400)
	r := a.call("POST", "/api/boards", `{"kind":"gomoku","size":9}`, 200)
	id := r["id"].(string)
	path := "/api/boards/" + id
	rm := s.boardRooms[id]
	if rm.Game.Size != 9 {
		t.Fatal("size ignored")
	}
	b.call("POST", path, `{"action":"join"}`, 200)
	body := func(action string, to int) string {
		return fmt.Sprintf(`{"action":%q,"to":%d,"version":%d}`, action, to, rm.Version)
	}
	b.call("POST", path, body("undo", 0), 400)
	a.call("POST", path, body("move", 0), 200)
	b.call("POST", path, body("move", 1), 200)
	v.call("POST", path, body("undo", 0), 400)
	a.call("POST", path, body("undo", 0), 200)
	if rm.UndoCount != 2 {
		t.Fatal("must return to requester's last turn")
	}
	a.call("POST", path, body("undo_accept", 0), 400)
	v.call("POST", path, body("undo_accept", 0), 400)
	a.call("POST", path, body("move", 2), 400)
	b.call("POST", path, body("undo_reject", 0), 200)
	if rm.Game.Moves != 2 || rm.UndoOffer != "" {
		t.Fatal("rejection changed board")
	}
	a.call("POST", path, body("undo", 0), 200)
	a.call("POST", path, body("undo_cancel", 0), 200)
	a.call("POST", path, body("undo", 0), 200)
	stale := body("undo_accept", 0)
	b.call("POST", path, body("undo_accept", 0), 200)
	b.call("POST", path, stale, 400)
	if rm.Game.Moves != 0 || rm.Game.Turn != 1 || rm.Game.Cells[0] != 0 || rm.Game.Cells[1] != 0 {
		t.Fatal("undo did not restore board")
	}
	a.call("POST", path, body("move", 0), 200)
	a.call("POST", path, body("undo", 0), 200)
	if rm.UndoCount != 1 {
		t.Fatal("pending opponent turn should undo one move")
	}
	b.call("POST", path, body("undo_accept", 0), 200)
	a.call("POST", path, body("move", 0), 200)
	a.call("POST", path, `{"action":"unwatch"}`, 200)
	if rm.Game.Finished || len(rm.Players) != 2 {
		t.Fatal("leaving spectator view resigned seated player")
	}
	b.call("POST", path, body("resign", 0), 200)
	a.call("POST", path, body("undo", 0), 400)
}
