package main

import (
	"fmt"
	"poke/internal/board"
	"testing"
	"time"
)

func TestBoardBotPermissionsUndoRematchAndCleanup(t *testing.T) {
	s := &server{}
	a, v := registerClient(t, s, "bot_owner"), registerClient(t, s, "bot_viewer")
	d := a.call("POST", "/api/boards", `{"kind":"gomoku","size":22}`, 200)
	id := d["id"].(string)
	path := "/api/boards/" + id
	rm := s.boardRooms[id]
	body := func(action string) string { return fmt.Sprintf(`{"action":%q,"version":%d}`, action, rm.Version) }
	v.call("POST", path, body("bot"), 400)
	a.call("POST", path, `{"action":"bot","version":0}`, 400)
	a.call("POST", path, body("bot"), 200)
	if len(rm.Players) != 2 || !rm.Players[1].Bot || rm.StartedAt == 0 {
		t.Fatal("bot did not take empty seat")
	}
	a.call("POST", path, body("bot"), 400)
	v.call("POST", path, `{"action":"join"}`, 400)
	a.call("POST", path, fmt.Sprintf(`{"action":"move","to":0,"version":%d}`, rm.Version), 200)
	// Undo before the bot answers returns one move and needs no phantom second account.
	a.call("POST", path, body("undo"), 200)
	if rm.Game.Moves != 0 || rm.Game.Turn != 1 || rm.UndoOffer != "" {
		t.Fatal("bot did not accept undo")
	}
	a.call("POST", path, fmt.Sprintf(`{"action":"move","to":0,"version":%d}`, rm.Version), 200)
	job := boardBotJob{room: rm, game: rm.Game, position: rm.Game.AnalysisCopy(), serial: rm.TurnSerial, seat: 2}
	move, ok := job.position.ChooseBotMove()
	s.applyBoardBot(job, move, ok, time.Now().UnixMilli())
	if rm.Game.Moves != 2 || rm.Game.Turn != 1 {
		t.Fatal("bot did not reply")
	}
	a.call("POST", path, body("undo"), 200)
	if rm.Game.Moves != 0 || rm.Game.Turn != 1 {
		t.Fatal("paired undo failed")
	}
	a.call("POST", path, body("draw"), 200)
	if !rm.Game.Finished {
		t.Fatal("bot did not accept draw")
	}
	a.call("POST", path, body("rematch"), 200)
	if rm.Game.Finished || !rm.Players[0].Bot || rm.Game.Size != 22 || rm.Round != 2 {
		t.Fatal("bot rematch did not swap/reset")
	}
	a.call("POST", path, `{"action":"leave"}`, 200)
	if s.boardRooms[id] != nil {
		t.Fatal("bot kept empty room alive")
	}
}

func TestBoardBotSearchResultRejectedAfterUndo(t *testing.T) {
	g, _ := board.New("gomoku")
	_ = g.Move(-1, 0, false)
	rm := &boardRoom{ID: "stale", Game: g, TurnSerial: 2, Players: []boardSeat{{ID: "a"}, {ID: "bot", Bot: true}}, botPending: true}
	s := &server{boardRooms: map[string]*boardRoom{"stale": rm}}
	job := boardBotJob{room: rm, game: g, position: g.AnalysisCopy(), serial: 2, seat: 2}
	m, ok := job.position.ChooseBotMove()
	_ = g.Undo(1)
	rm.TurnSerial++
	s.applyBoardBot(job, m, ok, 5000)
	if rm.botPending || g.Moves != 0 || g.Cells[m.To] != 0 {
		t.Fatal("stale bot response landed after undo")
	}
}

func TestBoardBotSchedulerPlaysAllKindsAndSkipsHumanTurns(t *testing.T) {
	for _, kind := range []string{"gomoku", "go", "xiangqi"} {
		t.Run(kind, func(t *testing.T) {
			g, _ := board.New(kind)
			// Bot starts, as on an alternating rematch.
			rm := &boardRoom{ID: kind, Game: g, Players: []boardSeat{{ID: "bot", Bot: true}, {ID: "human"}}, TurnStartedAt: time.Now().UnixMilli() - 2000}
			s := &server{boardRooms: map[string]*boardRoom{kind: rm}}
			s.mu.Lock()
			s.scheduleBoardBots(time.Now().UnixMilli())
			s.scheduleBoardBots(time.Now().UnixMilli())
			s.mu.Unlock()
			deadline := time.Now().Add(5 * time.Second)
			for {
				s.mu.Lock()
				pending := rm.botPending
				moves := g.Moves
				s.mu.Unlock()
				if !pending {
					if moves != 1 {
						t.Fatalf("expected exactly one reply, got %d", moves)
					}
					break
				}
				if time.Now().After(deadline) {
					t.Fatal("bot search did not finish")
				}
				time.Sleep(time.Millisecond)
			}
			s.mu.Lock()
			s.scheduleBoardBots(time.Now().UnixMilli() + 10000)
			pending := rm.botPending
			s.mu.Unlock()
			if pending || g.Moves != 1 {
				t.Fatal("bot moved on human turn")
			}
		})
	}
}

func TestBoardBotDoesNotExpireButAbsentHumanDoes(t *testing.T) {
	g, _ := board.New("gomoku")
	rm := &boardRoom{ID: "cleanup", Game: g, Players: []boardSeat{{ID: "human"}, {ID: "bot", Bot: true}}, AbsentSince: map[string]int64{}}
	s := &server{boardRooms: map[string]*boardRoom{"cleanup": rm}, clients: map[*liveClient]bool{}}
	client := &liveClient{user: "human", scope: "board", room: "cleanup"}
	s.clients[client] = true
	s.cleanupBoards(1000)
	s.cleanupBoards(100000)
	if len(rm.Players) != 2 || s.boardRooms[rm.ID] == nil {
		t.Fatal("bot was treated as disconnected")
	}
	delete(s.clients, client)
	s.cleanupBoards(100000)
	s.cleanupBoards(160000)
	if s.boardRooms[rm.ID] != nil {
		t.Fatal("abandoned human/bot room retained")
	}
}
