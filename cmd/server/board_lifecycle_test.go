package main

import (
	"fmt"
	"poke/internal/board"
	"testing"
	"time"
)

func TestBoardFinishedDepartureDeletesRoomAndHidesHistory(t *testing.T) {
	s := &server{}
	a, b, v := registerClient(t, s, "gone_a"), registerClient(t, s, "gone_b"), registerClient(t, s, "gone_v")
	d := a.call("POST", "/api/boards", `{"kind":"xiangqi"}`, 200)
	id := d["id"].(string)
	path := "/api/boards/" + id
	b.call("POST", path, `{"action":"join"}`, 200)
	a.call("POST", path, `{"action":"resign","version":2}`, 200)
	if len(listAPI(t, v, "/api/boards")) != 0 || len(listAPI(t, a, "/api/boards")) != 1 {
		t.Fatal("finished rooms leaked into public directory or owner cannot return")
	}
	a.call("POST", path, `{"action":"leave"}`, 200)
	rm := s.boardRooms[id]
	if rm == nil || !rm.Players[0].Left || rm.Game.Winner != 2 || rm.Players[1].ID != b.userID {
		t.Fatal("departure changed winner/seat identity")
	}
	b.call("POST", path, fmt.Sprintf(`{"action":"rematch","version":%d}`, rm.Version), 400)
	a.call("POST", path, `{"action":"join"}`, 400)
	b.call("POST", path, `{"action":"leave"}`, 200)
	if s.boardRooms[id] != nil {
		t.Fatal("finished empty room not removed")
	}
	v.call("GET", path, "", 404)
}

func TestBoardRematchNeedsTwoSeatsAndResetsClock(t *testing.T) {
	s := &server{}
	a, b, v := registerClient(t, s, "again_a"), registerClient(t, s, "again_b"), registerClient(t, s, "again_v")
	d := a.call("POST", "/api/boards", `{"kind":"gomoku","size":22}`, 200)
	id := d["id"].(string)
	path := "/api/boards/" + id
	rm := s.boardRooms[id]
	b.call("POST", path, `{"action":"join"}`, 200)
	body := func(action string) string { return fmt.Sprintf(`{"action":%q,"version":%d}`, action, rm.Version) }
	a.call("POST", path, body("rematch"), 400)
	a.call("POST", path, body("resign"), 200)
	rm.ThinkMillis = [2]int64{6000, 9000}
	v.call("POST", path, body("rematch"), 400)
	a.call("POST", path, body("rematch"), 200)
	if !rm.Game.Finished {
		t.Fatal("single vote restarted")
	}
	a.call("POST", path, body("rematch"), 200)
	if !rm.Game.Finished {
		t.Fatal("duplicate vote restarted")
	}
	a.call("POST", "/api/boards", `{"kind":"go"}`, 400)
	a.call("POST", path, body("rematch_cancel"), 200)
	if s.occupiedRoom(a.userID, nil, nil) != nil {
		t.Fatal("cancel did not release reservation")
	}
	a.call("POST", path, body("rematch"), 200)
	old := body("rematch")
	b.call("POST", path, old, 200)
	b.call("POST", path, old, 400)
	if rm.Game.Finished || rm.Game.Size != 22 || rm.Game.Moves != 0 || rm.Round != 2 || rm.Players[0].ID != b.userID {
		t.Fatal("rematch did not reset/swap seats")
	}
	if rm.StartedAt == 0 || rm.TurnStartedAt == 0 || rm.EndedAt != 0 || rm.ThinkMillis != [2]int64{} || rm.LastThinkMillis != [2]int64{} {
		t.Fatal("rematch clock not reset")
	}
}

func TestBoardCleanupHonorsReconnectAndOtherTabs(t *testing.T) {
	g, _ := board.New("gomoku")
	rm := &boardRoom{ID: "idle", Game: g, Players: []boardSeat{{ID: "a"}, {ID: "b"}}, AbsentSince: map[string]int64{}, Viewers: map[string]bool{}}
	s := &server{boardRooms: map[string]*boardRoom{"idle": rm}, clients: map[*liveClient]bool{}}
	one := &liveClient{user: "a", scope: "board", room: "idle"}
	two := &liveClient{user: "a", scope: "board", room: "idle"}
	other := &liveClient{user: "b", scope: "board", room: "idle"}
	s.clients[one] = true
	s.clients[two] = true
	s.clients[other] = true
	s.cleanupBoards(1000)
	delete(s.clients, one)
	s.trackBoardPresence(rm, "a", 2000)
	s.cleanupBoards(100000)
	if len(rm.AbsentSince) != 0 || s.boardRooms["idle"] == nil {
		t.Fatal("one tab closing evicted another")
	}
	delete(s.clients, two)
	s.trackBoardPresence(rm, "a", 100000)
	s.cleanupBoards(159999)
	if len(rm.Players) != 2 {
		t.Fatal("refresh grace not honored")
	}
	s.clients[two] = true
	s.trackBoardPresence(rm, "a", 159999)
	s.cleanupBoards(190000)
	if len(rm.Players) != 2 {
		t.Fatal("reconnection lost seat")
	}
	delete(s.clients, two)
	delete(s.clients, other)
	s.trackBoardPresence(rm, "a", 190000)
	s.trackBoardPresence(rm, "b", 190000)
	s.cleanupBoards(250000)
	if s.boardRooms["idle"] != nil {
		t.Fatal("abandoned room not deleted after grace")
	}
}

func TestBoardThinkingClockPauseAndNoRefund(t *testing.T) {
	g, _ := board.New("gomoku")
	rm := &boardRoom{Game: g, Players: []boardSeat{{ID: "a"}, {ID: "b"}}}
	rm.startClock(1000)
	rm.startClock(2000) // repeated joins must not reset clocks
	if rm.StartedAt != 1000 {
		t.Fatal("join reset start time")
	}
	_ = g.Move(-1, 0, false)
	rm.completeTurn(1, 6000)
	if rm.ThinkMillis[0] != 5000 || rm.LastThinkMillis[0] != 5000 {
		t.Fatal("move time missing")
	}
	rm.accrueThink(2, 9000)
	if rm.TurnMillis != 3000 || rm.TurnStartedAt != 0 {
		t.Fatal("pause clock failed")
	}
	rm.TurnStartedAt = 20000 // reject undo: resume the same turn without charging the pause
	_ = g.Move(-1, 1, false)
	rm.completeTurn(2, 22000)
	if rm.ThinkMillis[1] != 5000 || rm.LastThinkMillis[1] != 5000 {
		t.Fatal("pause charged to thinking")
	}
	rm.accrueThink(1, 23000)
	_ = g.Undo(2)
	rm.TurnMillis = 0
	rm.TurnStartedAt = 24000
	if rm.ThinkMillis[0] != 6000 || rm.ThinkMillis[1] != 5000 {
		t.Fatal("undo refunded real thinking time")
	}
	g.Finished = true
	rm.finishClock(27000)
	if rm.EndedAt != 27000 || rm.ThinkMillis[0] != 9000 || rm.TurnStartedAt != 0 {
		t.Fatal("finished game clock running")
	}
	rm.finishClock(30000)
	if rm.EndedAt != 27000 {
		t.Fatal("result time changed")
	}
}

func TestBoardAPIMoveRecordsClockAndInvalidMoveDoesNot(t *testing.T) {
	s := &server{}
	a, b := registerClient(t, s, "clock_a"), registerClient(t, s, "clock_b")
	d := a.call("POST", "/api/boards", `{"kind":"gomoku"}`, 200)
	id := d["id"].(string)
	path := "/api/boards/" + id
	rm := s.boardRooms[id]
	b.call("POST", path, `{"action":"join"}`, 200)
	rm.TurnStartedAt = time.Now().UnixMilli() - 5000
	a.call("POST", path, `{"action":"move","to":-1,"version":2}`, 400)
	if rm.ThinkMillis[0] != 0 {
		t.Fatal("invalid move changed timing")
	}
	r := a.call("POST", path, `{"action":"move","to":0,"version":2}`, 200)
	if rm.ThinkMillis[0] < 5000 || rm.LastThinkMillis[0] < 5000 || r["serverNow"].(float64) == 0 {
		t.Fatal("server omitted move timing")
	}
}
