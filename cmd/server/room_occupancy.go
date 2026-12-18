package main

import (
	"fmt"
	"net/http"
)

type roomOccupancy struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Kind string `json:"kind"`
}

// All callers hold server.mu: checking and reserving a seat is one operation,
// including concurrent requests from different tabs and different game types.
func (s *server) occupiedRoom(user string, exceptRune *room, exceptBoard *boardRoom) *roomOccupancy {
	for _, rm := range s.rooms {
		if rm == exceptRune || rm.Settled || rm.Game.Phase == "finished" {
			continue
		}
		for _, p := range rm.Game.Players {
			if !p.Bot && p.UserID == user && !p.Withdrawn {
				return &roomOccupancy{rm.Game.ID, rm.Name, "rune"}
			}
		}
	}
	for _, rm := range s.boardRooms {
		if rm == exceptBoard || (rm.Game.Finished && !rm.Rematch[user]) {
			continue
		}
		for _, p := range rm.Players {
			if p.ID == user && !p.Left && !p.Bot {
				return &roomOccupancy{rm.ID, rm.Name, rm.Game.Kind}
			}
		}
	}
	return nil
}

func (s *server) rejectOccupied(w http.ResponseWriter, user string) bool {
	if current := s.occupiedRoom(user, nil, nil); current != nil {
		message := fmt.Sprintf("请先返回棋类大厅，完成或离开房间“%s”（%s）", current.Name, current.ID)
		if current.Kind == "rune" {
			// Preserve the existing rune client's recovery trigger.
			message = fmt.Sprintf("请先完成或退出当前比赛“%s”（%s）", current.Name, current.ID)
		}
		w.WriteHeader(http.StatusBadRequest)
		reply(w, map[string]any{
			"error":       message,
			"currentRoom": current,
		})
		return true
	}
	return false
}
