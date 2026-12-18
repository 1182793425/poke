package main

import (
	"fmt"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

func TestOneRoomAcrossBoardAndRuneLobbies(t *testing.T) {
	s := &server{}
	a, b := registerClient(t, s, "one_a"), registerClient(t, s, "one_b")
	first := a.call("POST", "/api/boards", `{"kind":"gomoku"}`, 200)
	id := first["id"].(string)
	path := "/api/boards/" + id
	conflict := a.call("POST", "/api/boards", `{"kind":"go"}`, 400)
	if conflict["currentRoom"].(map[string]any)["id"] != id {
		t.Fatal("missing recovery room")
	}
	a.call("POST", "/api/rooms", `{}`, 400)
	other := b.create(`{}`)
	a.call("POST", other+"/join", `{}`, 400)
	b.call("POST", path, `{"action":"join"}`, 400)
	a.call("POST", path, `{"action":"join"}`, 200) // reload / another tab resumes the same seat
	a.call("POST", path, `{"action":"watch"}`, 200)
	a.call("POST", path, `{"action":"unwatch"}`, 200)
	if len(s.boardRooms[id].Players) != 1 {
		t.Fatal("rejoin duplicated a seat")
	}
	a.call("POST", path, `{"action":"leave"}`, 200)
	if s.boardRooms[id] != nil {
		t.Fatal("empty board room retained")
	}
	joined := a.call("POST", other+"/join", `{}`, 200)
	a.seat = joined["token"].(string)
	a.call("POST", "/api/rooms", `{}`, 400) // lobby, not yet committed
	a.call("POST", "/api/boards", `{"kind":"xiangqi"}`, 400)
	profile := a.call("GET", "/api/me", "", 200)
	if profile["currentMatch"].(map[string]any)["id"] != strings.TrimPrefix(other, "/api/rooms/") {
		t.Fatal("reload lost room association")
	}
	a.call("POST", other+"/leave", `{}`, 200)
	a.call("POST", "/api/boards", `{"kind":"go"}`, 200)
}

func TestConcurrentCreationReservesExactlyOneRoom(t *testing.T) {
	s := &server{}
	a := registerClient(t, s, "parallel_owner")
	const count = 24
	codes := make(chan int, count)
	var wg sync.WaitGroup
	for i := 0; i < count; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			path, body := "/api/boards", `{"kind":"gomoku"}`
			if i%2 == 0 {
				path, body = "/api/rooms", `{}`
			}
			r := httptest.NewRequest("POST", path, strings.NewReader(body))
			r.Header.Set("Authorization", "Bearer "+a.auth)
			w := httptest.NewRecorder()
			s.ServeHTTP(w, r)
			codes <- w.Code
		}(i)
	}
	wg.Wait()
	close(codes)
	success := 0
	for code := range codes {
		if code == 200 {
			success++
		} else if code != 400 {
			t.Fatalf("unexpected response %d", code)
		}
	}
	if success != 1 || len(s.rooms)+len(s.boardRooms) != 1 {
		t.Fatalf("created %d rooms with %d successes", len(s.rooms)+len(s.boardRooms), success)
	}
}

func TestEmptyRuneLobbyRemovedIncludingBots(t *testing.T) {
	s := &server{}
	a := registerClient(t, s, "empty_rune")
	path := a.create(`{}`)
	a.call("POST", path+"/fill", `{}`, 200)
	a.call("POST", path+"/leave", `{}`, 200)
	if len(s.rooms) != 0 {
		t.Fatal("bot-only lobby leaked after last human left")
	}
	a.create(`{}`)
}

func TestFinishedRoomReleasesSeatAndResetCannotStealItBack(t *testing.T) {
	s := &server{}
	a, b := registerClient(t, s, "release_a"), registerClient(t, s, "release_b")
	r := a.call("POST", "/api/boards", `{"kind":"xiangqi"}`, 200)
	path := "/api/boards/" + r["id"].(string)
	joined := b.call("POST", path, `{"action":"join"}`, 200)
	a.call("POST", path, fmt.Sprintf(`{"action":"resign","version":%.0f}`, joined["version"]), 200)
	rune := a.create(`{}`)
	b.call("POST", "/api/boards", `{"kind":"go"}`, 200)
	// A finished rune match may be viewed, but cannot reset participants into a second room.
	rm := s.rooms[strings.TrimPrefix(rune, "/api/rooms/")]
	rm.Game.Phase = "finished"
	a.call("POST", "/api/boards", `{"kind":"gomoku"}`, 200)
	a.call("POST", rune+"/reset", `{}`, 400)
	if rm.Game.Phase != "finished" {
		t.Fatal("reset reacquired a player from another room")
	}
}
