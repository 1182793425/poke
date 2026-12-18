package main

import "time"

const boardReconnectGrace = int64(60_000)

func (rm *boardRoom) presentHumans() int {
	n := 0
	for _, p := range rm.Players {
		if !p.Left && !p.Bot {
			n++
		}
	}
	return n
}

func boardView(rm *boardRoom) boardRoom {
	v := *rm
	v.ServerNow = time.Now().UnixMilli()
	return v
}

func (rm *boardRoom) presentPlayers() int {
	n := 0
	for _, p := range rm.Players {
		if !p.Left {
			n++
		}
	}
	return n
}

func (rm *boardRoom) startClock(now int64) {
	if rm.StartedAt == 0 && !rm.Game.Finished && rm.presentPlayers() == 2 {
		rm.StartedAt, rm.TurnStartedAt = now, now
		rm.TurnSerial++
	}
}

func (rm *boardRoom) accrueThink(seat int, now int64) {
	if rm.TurnStartedAt == 0 || seat < 1 || seat > 2 {
		return
	}
	elapsed := max(int64(0), now-rm.TurnStartedAt)
	rm.ThinkMillis[seat-1] += elapsed
	rm.TurnMillis += elapsed
	rm.TurnStartedAt = 0
}

func (rm *boardRoom) completeTurn(seat int, now int64) {
	rm.accrueThink(seat, now)
	rm.LastThinkMillis[seat-1] = rm.TurnMillis
	rm.TurnMillis = 0
	rm.TurnSerial++
	if rm.Game.Finished {
		rm.EndedAt = now
	} else {
		rm.TurnStartedAt = now
	}
}

func (rm *boardRoom) finishClock(now int64) {
	if rm.EndedAt != 0 {
		return
	}
	rm.accrueThink(rm.Game.Turn, now)
	rm.EndedAt = now
}

// Explicit departure and expired disconnections share the same state transition.
// Keep finished-game seat indices intact so names, winner and timing stay correct.
func (s *server) leaveBoard(rm *boardRoom, user string, now int64) {
	delete(rm.Viewers, user)
	delete(rm.AbsentSince, user)
	for i := range rm.Players {
		if rm.Players[i].ID != user || rm.Players[i].Left {
			continue
		}
		rm.UndoOffer, rm.UndoCount, rm.DrawOffer, rm.Rematch = "", 0, "", nil
		if !rm.Game.Finished && rm.Game.Moves == 0 {
			rm.Players = append(rm.Players[:i], rm.Players[i+1:]...)
			rm.StartedAt, rm.TurnStartedAt, rm.TurnMillis = 0, 0, 0
			rm.ThinkMillis, rm.LastThinkMillis = [2]int64{}, [2]int64{}
		} else {
			if !rm.Game.Finished {
				rm.Game.Finished, rm.Game.Winner = true, 2-i
				rm.finishClock(now)
			}
			rm.Players[i].Left = true
		}
		break
	}
	if rm.presentHumans() == 0 {
		delete(s.boardRooms, rm.ID)
	}
	rm.Version++
	s.notify("board", rm.ID)
	s.notify("lobby", "")
}

func (s *server) boardConnected(roomID, user string) bool {
	for c := range s.clients {
		if c.scope == "board" && c.room == roomID && c.user == user {
			return true
		}
	}
	return false
}

func (s *server) trackBoardPresence(rm *boardRoom, user string, now int64) {
	member := false
	for _, p := range rm.Players {
		if p.ID == user && !p.Left && !p.Bot {
			member = true
		}
	}
	if !member {
		delete(rm.AbsentSince, user)
		if !s.boardConnected(rm.ID, user) {
			delete(rm.Viewers, user)
		}
		return
	}
	if rm.AbsentSince == nil {
		rm.AbsentSince = map[string]int64{}
	}
	if s.boardConnected(rm.ID, user) {
		delete(rm.AbsentSince, user)
	} else if _, exists := rm.AbsentSince[user]; !exists {
		rm.AbsentSince[user] = now
	}
}

// Called under server.mu by the existing server ticker, never by HTTP polling.
func (s *server) cleanupBoards(now int64) {
	for _, rm := range s.boardRooms {
		if rm.presentHumans() == 0 {
			delete(s.boardRooms, rm.ID)
			s.notify("board", rm.ID)
			s.notify("lobby", "")
			continue
		}
		departures := []string{}
		for _, p := range rm.Players {
			if p.Left || p.Bot {
				continue
			}
			s.trackBoardPresence(rm, p.ID, now)
			if since, ok := rm.AbsentSince[p.ID]; ok && now-since >= boardReconnectGrace {
				departures = append(departures, p.ID)
			}
		}
		for _, user := range departures {
			s.leaveBoard(rm, user, now)
		}
	}
}
