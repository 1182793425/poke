package main

import (
	"encoding/json"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func listAPI(t *testing.T, c *apiClient, path string) []map[string]any {
	t.Helper()
	r := httptest.NewRequest("GET", path, nil)
	r.Header.Set("Authorization", "Bearer "+c.auth)
	w := httptest.NewRecorder()
	c.s.ServeHTTP(w, r)
	if w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	var rows []map[string]any
	if e := json.Unmarshal(w.Body.Bytes(), &rows); e != nil {
		t.Fatal(e)
	}
	return rows
}
func TestLobbyVisibilityFiltersPasswordsAndFriendInvites(t *testing.T) {
	s := &server{db: newDatabase()}
	a := registerClient(t, s, "alice")
	b := registerClient(t, s, "bobby")
	c := registerClient(t, s, "carol")
	path := a.create(`{"roomName":"欢乐测试","startingChips":1000,"minimumBet":25,"gameplay":"classic","password":"secret","type":"free","public":true}`)
	rows := listAPI(t, b, "/api/rooms?type=free&mode=classic&q=欢乐")
	if len(rows) != 1 || rows[0]["minimumBet"] != float64(25) || rows[0]["locked"] != true {
		t.Fatal("room filters or config", rows)
	}
	if _, ok := rows[0]["password"]; ok {
		t.Fatal("directory leaks password")
	}
	if len(listAPI(t, b, "/api/rooms?mode=skills")) != 0 {
		t.Fatal("gameplay filter ignored")
	}
	b.call("POST", path+"/join", `{"password":"wrong"}`, 400)
	a.call("POST", "/api/friends", `{"userId":"`+b.userID+`","kind":"request"}`, 200)
	b.call("POST", "/api/friends", `{"userId":"`+a.userID+`","kind":"accept"}`, 200)
	// Invitation endpoint returns a list, including an empty sender inbox.
	r := httptest.NewRequest("POST", "/api/invitations", strings.NewReader(`{"userId":"`+b.userID+`","room":"`+strings.TrimPrefix(path, "/api/rooms/")+`"}`))
	r.Header.Set("Authorization", "Bearer "+a.auth)
	w := httptest.NewRecorder()
	s.ServeHTTP(w, r)
	if w.Code != 200 {
		t.Fatal(w.Body.String())
	}
	inbox := listAPI(t, b, "/api/invitations")
	if len(inbox) != 1 {
		t.Fatal("missing invitation")
	}
	id := inbox[0]["id"].(string)
	c.call("POST", path+"/join", `{"invitation":"`+id+`"}`, 400)
	b.call("POST", path+"/join", `{"invitation":"`+id+`"}`, 200)
	c.create(`{"roomName":"私密","public":false}`)
	if len(listAPI(t, b, "/api/rooms")) != 1 {
		t.Fatal("private room listed")
	}
}
func TestDailyChatAccessPersistenceAndMidnightExpiry(t *testing.T) {
	path := filepath.Join(t.TempDir(), "accounts.json")
	s := &server{db: newDatabase(), dataPath: path}
	a := registerClient(t, s, "alice")
	b := registerClient(t, s, "bobby")
	c := registerClient(t, s, "carol")
	a.call("POST", "/api/chats", `{"userId":"`+b.userID+`","text":"尚未成为好友"}`, 400)
	a.call("POST", "/api/friends", `{"userId":"`+b.userID+`","kind":"request"}`, 200)
	b.call("POST", "/api/friends", `{"userId":"`+a.userID+`","kind":"accept"}`, 200)
	a.call("POST", "/api/chats", `{"userId":"`+b.userID+`","text":"今天的测试消息"}`, 200)
	inbox := b.call("GET", "/api/chats?userId="+a.userID, "", 200)
	if len(inbox["messages"].([]any)) != 1 {
		t.Fatal("missing message")
	}
	c.call("GET", "/api/chats?userId="+a.userID, "", 400)
	db, e := loadDatabase(path)
	if e != nil || len(db.Chats) != 1 {
		t.Fatal("same day chat not persisted", e)
	}
	now := time.Date(2026, 10, 19, 23, 59, 59, 0, gameZone)
	db.ChatDay = chatDay(now)
	s.db = db
	if s.clearOldChats(now) {
		t.Fatal("cleared before midnight")
	}
	if !s.clearOldChats(now.Add(time.Second)) || len(s.db.Chats) != 0 {
		t.Fatal("midnight did not clear every conversation")
	}
	if e := s.save(); e != nil {
		t.Fatal(e)
	}
	db, e = loadDatabase(path)
	if e != nil || len(db.Chats) != 0 {
		t.Fatal("cleared messages returned on restart", e)
	}
}
