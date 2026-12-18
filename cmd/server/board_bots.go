package main

import (
	"poke/internal/board"
	"time"
)

const boardBotThinkDelay = int64(1200)

type boardBotJob struct {
	room         *boardRoom
	game         *board.Game
	position     *board.Game
	serial, seat int
}

// Called under s.mu. At most two finite searches run at once, and never under
// the server lock. No per-room timers or HTTP polling are required.
func (s *server) scheduleBoardBots(now int64) {
	if s.boardBotSlots == nil {
		s.boardBotSlots = make(chan struct{}, 2)
	}
	for _, rm := range s.boardRooms {
		g := rm.Game
		if g.Finished || rm.botPending || rm.UndoOffer != "" || rm.presentPlayers() != 2 || rm.presentHumans() == 0 || rm.TurnStartedAt == 0 || now-rm.TurnStartedAt < boardBotThinkDelay {
			continue
		}
		seat := g.Turn
		if seat < 1 || seat > len(rm.Players) || !rm.Players[seat-1].Bot || rm.Players[seat-1].Left {
			continue
		}
		select {
		case s.boardBotSlots <- struct{}{}:
		default:
			return
		}
		rm.botPending = true
		job := boardBotJob{room: rm, game: g, position: g.AnalysisCopy(), serial: rm.TurnSerial, seat: seat}
		go func() {
			defer func() { <-s.boardBotSlots }()
			move, ok := job.position.ChooseBotMove()
			s.mu.Lock()
			defer s.mu.Unlock()
			s.applyBoardBot(job, move, ok, time.Now().UnixMilli())
		}()
	}
}

// Revalidate the original turn: leave, undo, rematch or another action may have
// invalidated a search while it was running.
func (s *server) applyBoardBot(job boardBotJob, move board.BotMove, found bool, now int64) {
	rm := s.boardRooms[job.room.ID]
	if rm != job.room {
		return
	}
	rm.botPending = false
	if rm.Game != job.game || rm.TurnSerial != job.serial || rm.Game.Turn != job.seat || rm.Game.Finished || rm.UndoOffer != "" || rm.presentHumans() == 0 {
		return
	}
	if !found {
		rm.Game.Finished = true
		if rm.Game.Kind == "xiangqi" {
			rm.Game.Winner = 3 - job.seat
		}
		rm.finishClock(now)
	} else {
		if err := rm.Game.Move(move.From, move.To, move.Pass); err != nil {
			return
		}
		rm.DrawOffer = ""
		rm.completeTurn(job.seat, now)
	}
	rm.Version++
	s.notify("board", rm.ID)
	if rm.Game.Finished {
		s.notify("lobby", "")
	}
}
