package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

type liveClient struct {
	user, scope, room string
	events            chan string
}

// Called only under s.mu. Notifications are bounded/coalesced, never block a transaction.
func (s *server) notify(scope, room string, users ...string) {
	if scope == "lobby" {
		s.directoryVersion++
	}
	for c := range s.clients {
		if c.scope != scope || ((scope == "room" || scope == "board") && c.room != room) {
			continue
		}
		allowed := len(users) == 0
		for _, u := range users {
			if c.user == u {
				allowed = true
			}
		}
		if allowed {
			select {
			case c.events <- "change":
			default:
			}
		}
	}
}
func (s *server) live(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		w.WriteHeader(405)
		return
	}
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "stream unavailable", 500)
		return
	}
	s.mu.Lock()
	if s.db == nil {
		s.mu.Unlock()
		http.Error(w, "unauthorized", 401)
		return
	}
	a := s.current(r)
	if a == nil {
		s.mu.Unlock()
		http.Error(w, "unauthorized", 401)
		return
	}
	scope := r.URL.Query().Get("scope")
	roomID := r.URL.Query().Get("room")
	if scope != "room" && scope != "lobby" && scope != "social" && scope != "board" {
		s.mu.Unlock()
		http.Error(w, "invalid scope", 400)
		return
	}
	if scope == "board" && s.boardRooms[roomID] == nil {
		s.mu.Unlock()
		http.Error(w, "board missing", 404)
		return
	}
	if scope == "room" {
		rm := s.rooms[roomID]
		if rm == nil {
			s.mu.Unlock()
			http.Error(w, "room missing", 404)
			return
		}
		p := rm.Game.Player(rm.Tokens[r.Header.Get("X-Player-Token")])
		if (p == nil || p.UserID != a.ID) && !(r.Header.Get("X-Player-Token") == "spectator" && rm.Public && rm.PasswordHash == "") {
			s.mu.Unlock()
			http.Error(w, "forbidden", 403)
			return
		}
	}
	count := 0
	for c := range s.clients {
		if c.user == a.ID {
			count++
		}
	}
	if count >= 12 {
		s.mu.Unlock()
		http.Error(w, "too many streams", 429)
		return
	}
	c := &liveClient{a.ID, scope, roomID, make(chan string, 1)}
	if s.clients == nil {
		s.clients = map[*liveClient]bool{}
	}
	s.clients[c] = true
	if scope == "board" {
		delete(s.boardRooms[roomID].AbsentSince, a.ID)
	}
	s.mu.Unlock()
	defer func() {
		s.mu.Lock()
		delete(s.clients, c)
		if scope == "board" {
			if rm := s.boardRooms[roomID]; rm != nil {
				s.trackBoardPresence(rm, c.user, time.Now().UnixMilli())
			}
		}
		s.mu.Unlock()
	}()
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache, no-transform")
	w.Header().Set("X-Accel-Buffering", "no")
	send := func(event string) bool {
		controller := http.NewResponseController(w)
		_ = controller.SetWriteDeadline(time.Now().Add(10 * time.Second))
		// Room snapshots are projected separately for this authenticated player.
		payload := []byte(`{"type":"change"}`)
		expired := false
		if scope == "room" {
			s.mu.Lock()
			rm := s.rooms[roomID]
			current := s.current(r)
			if current == nil || rm == nil {
				s.mu.Unlock()
				return false
			}
			p := rm.Game.Player(rm.Tokens[r.Header.Get("X-Player-Token")])
			if (p == nil || p.UserID != current.ID) && !(r.Header.Get("X-Player-Token") == "spectator" && rm.Public && rm.PasswordHash == "") {
				s.mu.Unlock()
				return false
			}
			viewer := ""
			if p != nil && p.UserID == current.ID && r.Header.Get("X-Player-Token") != "spectator" {
				viewer = p.ID
			}
			payload, _ = json.Marshal(s.gameView(rm.Game, viewer))
			s.mu.Unlock()
		} else if scope == "board" {
			s.mu.Lock()
			current := s.current(r)
			rm := s.boardRooms[roomID]
			if current == nil {
				s.mu.Unlock()
				return false
			}
			if rm == nil {
				payload = []byte(`{"type":"expired","status":404}`)
				expired = true
			} else {
				payload, _ = json.Marshal(boardView(rm))
			}
			s.mu.Unlock()
		} else {
			s.mu.Lock()
			valid := s.current(r) != nil
			s.mu.Unlock()
			if !valid {
				return false
			}
		}
		if _, err := fmt.Fprintf(w, "event: %s\ndata: %s\n\n", event, strings.ReplaceAll(string(payload), "\n", "")); err != nil {
			return false
		}
		flusher.Flush()
		return !expired
	}
	if !send("ready") {
		return
	}
	heartbeat := time.NewTicker(25 * time.Second)
	defer heartbeat.Stop()
	for {
		select {
		case <-r.Context().Done():
			return
		case <-c.events:
			if !send("change") {
				return
			}
		case <-heartbeat.C:
			s.mu.Lock()
			valid := s.current(r) != nil
			s.mu.Unlock()
			if !valid {
				return
			}
			_ = http.NewResponseController(w).SetWriteDeadline(time.Now().Add(10 * time.Second))
			if _, err := fmt.Fprint(w, ": keepalive\n\n"); err != nil {
				return
			}
			flusher.Flush()
		}
	}
}
