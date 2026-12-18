package main

import (
	"bufio"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestLiveAuthorizationAndTargeting(t *testing.T) {
	s := &server{}
	w := httptest.NewRecorder()
	s.ServeHTTP(w, httptest.NewRequest("GET", "/api/live?scope=lobby", nil))
	if w.Code != 401 {
		t.Fatal(w.Code)
	}
	a := registerClient(t, s, "live_alice")
	b := registerClient(t, s, "live_bob")
	path := a.create(`{}`)
	// A room stream cannot be subscribed to using another account's seat.
	req := httptest.NewRequest("GET", "/api/live?scope=room&room="+strings.TrimPrefix(path, "/api/rooms/"), nil)
	req.Header.Set("Authorization", "Bearer "+b.auth)
	req.Header.Set("X-Player-Token", a.seat)
	w = httptest.NewRecorder()
	s.ServeHTTP(w, req)
	if w.Code != 403 {
		t.Fatal(w.Code)
	}
	one := &liveClient{user: a.userID, scope: "social", events: make(chan string, 1)}
	two := &liveClient{user: b.userID, scope: "social", events: make(chan string, 1)}
	s.clients = map[*liveClient]bool{one: true, two: true}
	s.notify("social", "", a.userID)
	s.notify("social", "", a.userID)
	if len(one.events) != 1 || len(two.events) != 0 {
		t.Fatal("notification leaked or did not coalesce")
	}
	s.clients = map[*liveClient]bool{}
}
func TestLiveRoomPushAndCleanup(t *testing.T) {
	s := &server{}
	a := registerClient(t, s, "live_player")
	path := a.create(`{}`)
	ts := httptest.NewServer(s)
	defer ts.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, "GET", ts.URL+"/api/live?scope=room&room="+strings.TrimPrefix(path, "/api/rooms/"), nil)
	req.Header.Set("Authorization", "Bearer "+a.auth)
	req.Header.Set("X-Player-Token", a.seat)
	res, e := http.DefaultClient.Do(req)
	if e != nil {
		t.Fatal(e)
	}
	defer res.Body.Close()
	if res.StatusCode != 200 || res.Header.Get("Content-Type") != "text/event-stream" {
		t.Fatal(res.Status)
	}
	reader := bufio.NewReader(res.Body)
	read := func() map[string]any {
		t.Helper()
		for {
			line, e := reader.ReadString('\n')
			if e != nil {
				t.Fatal(e)
			}
			if strings.HasPrefix(line, "data: ") {
				var data map[string]any
				if e = json.Unmarshal([]byte(strings.TrimSpace(strings.TrimPrefix(line, "data: "))), &data); e != nil {
					t.Fatal(e)
				}
				return data
			}
		}
	}
	if read()["id"] != strings.TrimPrefix(path, "/api/rooms/") {
		t.Fatal("missing initial state")
	}
	a.call("POST", path+"/bot", `{}`, 200)
	if len(read()["players"].([]any)) != 2 {
		t.Fatal("room state was not pushed")
	}
	res.Body.Close()
	cancel()
	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		s.mu.Lock()
		n := len(s.clients)
		s.mu.Unlock()
		if n == 0 {
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatal("stream subscription leaked")
}

func TestBoardLivePushIncludesCommittedMove(t *testing.T) {
	s := &server{}
	a, b := registerClient(t, s, "push_board_a"), registerClient(t, s, "push_board_b")
	d := a.call("POST", "/api/boards", `{"kind":"gomoku"}`, 200)
	id := d["id"].(string)
	b.call("POST", "/api/boards/"+id, `{"action":"join"}`, 200)
	ts := httptest.NewServer(s)
	defer ts.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, "GET", ts.URL+"/api/live?scope=board&room="+id, nil)
	req.Header.Set("Authorization", "Bearer "+a.auth)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	reader := bufio.NewReader(res.Body)
	read := func() map[string]any {
		for {
			line, e := reader.ReadString('\n')
			if e != nil {
				t.Fatal(e)
			}
			if strings.HasPrefix(line, "data: ") {
				var out map[string]any
				if e = json.Unmarshal([]byte(strings.TrimSpace(strings.TrimPrefix(line, "data: "))), &out); e != nil {
					t.Fatal(e)
				}
				return out
			}
		}
	}
	if read()["version"] != float64(2) {
		t.Fatal("missing initial board snapshot")
	}
	a.call("POST", "/api/boards/"+id, `{"action":"move","to":0,"version":2}`, 200)
	next := read()
	if next["game"].(map[string]any)["cells"].([]any)[0] != float64(1) {
		t.Fatal("move not pushed")
	}
}

func TestBoardLiveSignalsExpiryWhenEveryoneLeaves(t *testing.T) {
	s := &server{}
	a, b, v := registerClient(t, s, "expire_a"), registerClient(t, s, "expire_b"), registerClient(t, s, "expire_v")
	d := a.call("POST", "/api/boards", `{"kind":"gomoku"}`, 200)
	id := d["id"].(string)
	path := "/api/boards/" + id
	b.call("POST", path, `{"action":"join"}`, 200)
	ts := httptest.NewServer(s)
	defer ts.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, "GET", ts.URL+"/api/live?scope=board&room="+id, nil)
	req.Header.Set("Authorization", "Bearer "+v.auth)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	reader := bufio.NewReader(res.Body)
	read := func() map[string]any {
		for {
			line, e := reader.ReadString('\n')
			if e != nil {
				t.Fatal(e)
			}
			if strings.HasPrefix(line, "data: ") {
				var out map[string]any
				if e = json.Unmarshal([]byte(strings.TrimSpace(strings.TrimPrefix(line, "data: "))), &out); e != nil {
					t.Fatal(e)
				}
				return out
			}
		}
	}
	if read()["id"] != id {
		t.Fatal("no initial board snapshot")
	}
	a.call("POST", path, `{"action":"leave"}`, 200)
	b.call("POST", path, `{"action":"leave"}`, 200)
	for {
		if d := read(); d["type"] == "expired" {
			if d["status"] != float64(404) {
				t.Fatal(d)
			}
			break
		}
	}
}
