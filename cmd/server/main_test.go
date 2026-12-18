package main

import (
	"encoding/json"
	"net/http/httptest"
	"poke/internal/game"
	"strings"
	"testing"
)

func TestPlayableRoom(t *testing.T) {
	s := &server{rooms: map[string]*room{}}
	authToken := ""
	call := func(path, token, body string) []byte {
		r := httptest.NewRequest("POST", path, strings.NewReader(body))
		r.Header.Set("X-Player-Token", token)
		r.Header.Set("Authorization", "Bearer "+authToken)
		w := httptest.NewRecorder()
		s.ServeHTTP(w, r)
		if w.Code != 200 {
			t.Fatalf("%s: %s", path, w.Body.String())
		}
		return w.Body.Bytes()
	}
	var login struct {
		Token string `json:"token"`
	}
	_ = json.Unmarshal(call("/api/auth/register", "", `{"username":"tester","password":"test-pass-123","name":"tester"}`), &login)
	authToken = login.Token
	var entry struct {
		Room  game.Game `json:"room"`
		Token string    `json:"token"`
	}
	_ = json.Unmarshal(call("/api/rooms", "", `{"name":"tester"}`), &entry)
	path := "/api/rooms/" + entry.Room.ID
	call(path+"/fill", entry.Token, `{}`)
	call(path+"/start", entry.Token, `{}`)
	call(path+"/ready", entry.Token, `{"value":true}`)

	var final game.Game
	_ = json.Unmarshal(call(path+"/simulate", entry.Token, `{}`), &final)
	if final.Phase != "finished" {
		t.Fatal("match did not finish")
	}
	total := 0.0
	for _, p := range final.Players {
		total += p.Chips
	}
	if total != 1000 {
		t.Fatal("energy accounting mismatch")
	}
	call(path+"/reset", entry.Token, `{}`)
}
