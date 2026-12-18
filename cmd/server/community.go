package main

import (
	"encoding/json"
	"net/http"
	"strings"
)

type accountInput struct {
	Balance   *float64 `json:"balance"`
	Username  string   `json:"username"`
	Password  string   `json:"password"`
	Name      string   `json:"name"`
	Avatar    int      `json:"avatar"`
	Signature string   `json:"signature"`
	UserID    string   `json:"userId"`
	Kind      string   `json:"kind"`
}

func (s *server) community(w http.ResponseWriter, r *http.Request) bool {
	path := r.URL.Path
	if !strings.HasPrefix(path, "/api/auth/") && path != "/api/me" && path != "/api/me/balance" && !strings.HasPrefix(path, "/api/users") && path != "/api/friends" {
		return false
	}
	var in accountInput
	if r.Method == "POST" {
		if e := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8192)).Decode(&in); e != nil {
			fail(w, "请求格式无效")
			return true
		}
	}
	if s.authenticate(w, r, in) {
		return true
	}
	a := s.current(r)
	if a == nil {
		w.WriteHeader(http.StatusUnauthorized)
		reply(w, map[string]string{"error": "请先登录"})
		return true
	}
	if path == "/api/auth/logout" && r.Method == "POST" {
		delete(s.db.Sessions, strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer "))
		_ = s.save()
		reply(w, map[string]bool{"ok": true})
		return true
	}
	if s.playerProfiles(w, r, a, in) {
		return true
	}
	if s.friendships(w, r, a, in) {
		return true
	}
	http.NotFound(w, r)
	return true
}
