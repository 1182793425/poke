package main

import (
	"encoding/json"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
)

type apiClient struct {
	t      *testing.T
	s      *server
	auth   string
	seat   string
	userID string
}

func (c *apiClient) call(method, path, body string, status int) map[string]any {
	c.t.Helper()
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	r.Header.Set("Authorization", "Bearer "+c.auth)
	r.Header.Set("X-Player-Token", c.seat)
	w := httptest.NewRecorder()
	c.s.ServeHTTP(w, r)
	if w.Code != status {
		c.t.Fatalf("%s %s: %d %s", method, path, w.Code, w.Body.String())
	}
	var d map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &d); err != nil {
		c.t.Fatal(err)
	}
	return d
}
func registerClient(t *testing.T, s *server, name string) *apiClient {
	c := &apiClient{t: t, s: s}
	d := c.call("POST", "/api/auth/register", `{"username":"`+name+`","password":"test-password-123","name":"`+name+`"}`, 200)
	c.auth = d["token"].(string)
	c.userID = d["user"].(map[string]any)["id"].(string)
	return c
}
func (c *apiClient) create(body string) string {
	d := c.call("POST", "/api/rooms", body, 200)
	c.seat = d["token"].(string)
	return "/api/rooms/" + d["room"].(map[string]any)["id"].(string)
}
func (c *apiClient) balance() float64 { return c.call("GET", "/api/me", "", 200)["balance"].(float64) }
func TestAccountsFriendsAndPersistence(t *testing.T) {
	path := filepath.Join(t.TempDir(), "accounts.json")
	s := &server{db: newDatabase(), rooms: map[string]*room{}, dataPath: path}
	a := registerClient(t, s, "alice")
	b := registerClient(t, s, "bob")
	if a.balance() != 100000 {
		t.Fatal("initial grant incorrect")
	}
	a.call("POST", "/api/auth/register", `{"username":"alice","password":"another-pass"}`, 400)
	a.call("POST", "/api/auth/login", `{"username":"alice","password":"wrong-password"}`, 400)
	a.call("POST", "/api/me", `{"name":"Alice新昵称","avatar":12,"signature":"先思考再行动"}`, 200)
	a.call("POST", "/api/friends", `{"userId":"`+b.userID+`","kind":"request"}`, 200)
	inbox := b.call("GET", "/api/friends", "", 200)
	if len(inbox["requests"].([]any)) != 1 {
		t.Fatal("friend request missing")
	}
	b.call("POST", "/api/friends", `{"userId":"`+a.userID+`","kind":"accept"}`, 200)
	if len(a.call("GET", "/api/friends", "", 200)["friends"].([]any)) != 1 {
		t.Fatal("friendship not mutual")
	}
	db, err := loadDatabase(path)
	if err != nil {
		t.Fatal(err)
	}
	s2 := &server{db: db, rooms: map[string]*room{}, dataPath: path}
	a.s = s2
	profile := a.call("GET", "/api/me", "", 200)
	if profile["name"] != "Alice新昵称" || profile["balance"] != float64(100000) || profile["avatar"] != float64(12) {
		t.Fatal("profile not durable")
	}
	if _, ok := profile["Hash"]; ok {
		t.Fatal("password hash exposed")
	}
	if len(a.call("GET", "/api/friends", "", 200)["friends"].([]any)) != 1 {
		t.Fatal("friendship not durable")
	}
}
func TestEveryoneConfirmsBeforeDebitAndExitSettlesOnce(t *testing.T) {
	s := &server{db: newDatabase(), rooms: map[string]*room{}}
	a := registerClient(t, s, "alice")
	b := registerClient(t, s, "bob")
	path := a.create(`{"startingChips":1000,"rules":{"mode":"rounds","rounds":3}}`)
	joined := b.call("POST", path+"/join", `{}`, 200)
	b.seat = joined["token"].(string)
	a.call("POST", path+"/start", `{}`, 200)
	d := a.call("POST", path+"/ready", `{"value":true}`, 200)
	if d["phase"] != "confirming" || a.balance() != 100000 || b.balance() != 100000 {
		t.Fatal("debited before everyone agreed")
	}
	b.call("POST", path+"/ready", `{"value":true}`, 200)
	if a.balance() != 99000 || b.balance() != 99000 {
		t.Fatal("entry not reserved")
	}
	// The other account cannot use Alice's room credential.
	seat := b.seat
	b.seat = a.seat
	b.call("GET", path, "", 400)
	b.seat = seat
	a.call("POST", path+"/simulate", `{}`, 400)
	b.call("POST", path+"/leave", `{}`, 200)
	if a.balance() != 101000 || b.balance() != 99000 {
		t.Fatalf("wrong forced exit split: %g/%g", a.balance(), b.balance())
	}
	b.call("POST", path+"/leave", `{}`, 200)
	if a.balance()+b.balance() != 200000 {
		t.Fatal("duplicate settlement minted points")
	}
	if len(b.call("GET", "/api/me", "", 200)["history"].([]any)) != 1 {
		t.Fatal("exit history missing or duplicated")
	}
}
func TestPendingMatchRecoveryRefundsSnapshotOnce(t *testing.T) {
	pathDB := filepath.Join(t.TempDir(), "accounts.json")
	s := &server{db: newDatabase(), rooms: map[string]*room{}, dataPath: pathDB}
	a := registerClient(t, s, "alice")
	path := a.create(`{"startingChips":1000}`)
	a.call("POST", path+"/fill", `{}`, 200)
	a.call("POST", path+"/start", `{}`, 200)
	a.call("POST", path+"/ready", `{"value":true}`, 200)
	rm := s.rooms[strings.TrimPrefix(path, "/api/rooms/")]
	rm.Game.Players[0].Chips -= 100
	rm.Game.Players[1].Chips += 100
	if err := s.snapshot(rm); err != nil {
		t.Fatal(err)
	}
	db, err := loadDatabase(pathDB)
	if err != nil {
		t.Fatal(err)
	}
	s2 := &server{db: db, rooms: map[string]*room{}, dataPath: pathDB}
	if err = s2.save(); err != nil {
		t.Fatal(err)
	}
	a.s = s2
	if a.balance() != 99900 {
		t.Fatal("recovery did not refund last asset snapshot")
	}
	db, err = loadDatabase(pathDB)
	if err != nil {
		t.Fatal(err)
	}
	if db.Accounts[a.userID].Balance != 99900 {
		t.Fatal("recovery refund repeated")
	}
}
func TestEntryBalanceAndAuthenticationAreAuthoritative(t *testing.T) {
	s := &server{db: newDatabase(), rooms: map[string]*room{}}
	anon := &apiClient{t: t, s: s}
	anon.call("POST", "/api/rooms", `{}`, 401)
	a := registerClient(t, s, "alice")
	a.create(`{"startingChips":1000}`)
	a.call("POST", "/api/rooms", `{"startingChips":100001}`, 400)
}

func TestSelfServiceBalanceIsAuthenticatedAndDurable(t *testing.T) {
	path := filepath.Join(t.TempDir(), "accounts.json")
	s := &server{rooms: map[string]*room{}, db: newDatabase(), dataPath: path}
	a, b := registerClient(t, s, "balance_a"), registerClient(t, s, "balance_b")
	a.call("POST", "/api/me/balance", `{"balance":12345.5,"userId":"`+b.userID+`"}`, 200)
	if a.balance() != 12345.5 || b.balance() != 100000 {
		t.Fatal("balance edit affected wrong account")
	}
	for _, body := range []string{`{}`, `{"balance":-1}`, `{"balance":null}`, `{"balance":9007199254740992}`} {
		a.call("POST", "/api/me/balance", body, 400)
	}
	if a.balance() != 12345.5 {
		t.Fatal("invalid input mutated balance")
	}
	a.call("POST", "/api/me/balance", `{"balance":0}`, 200)
	db, err := loadDatabase(path)
	if err != nil || db.Accounts[a.userID].Balance != 0 {
		t.Fatal("balance not persisted")
	}
	anonymous := &apiClient{t: t, s: s}
	anonymous.call("POST", "/api/me/balance", `{"balance":999}`, 401)
}
