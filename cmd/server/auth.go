package main

import (
	"crypto/pbkdf2"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"net/http"
	"regexp"
	"strings"
	"time"
)

func (s *server) current(r *http.Request) *account {
	token := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
	session, ok := s.db.Sessions[token]
	if !ok || session.Expires < time.Now().Unix() {
		return nil
	}
	return s.db.Accounts[session.UserID]
}
func (s *server) loginReply(w http.ResponseWriter, a *account) {
	token := uid() + uid()
	s.db.Sessions[token] = loginSession{a.ID, time.Now().Add(30 * 24 * time.Hour).Unix()}
	if e := s.save(); e != nil {
		fail(w, "账户保存失败，请检查磁盘权限")
		return
	}
	reply(w, map[string]any{"token": token, "user": s.publicAccount(a)})
}

var usernamePattern = regexp.MustCompile(`^[a-z0-9_]{3,32}$`)

func (s *server) authenticate(w http.ResponseWriter, r *http.Request, in accountInput) bool {
	path := r.URL.Path
	if path == "/api/auth/register" && r.Method == "POST" {
		username := strings.ToLower(strings.TrimSpace(in.Username))
		name := strings.TrimSpace(in.Name)
		if !usernamePattern.MatchString(username) || len(in.Password) < 8 || len(in.Password) > 128 {
			fail(w, "账号为3–32位字母数字下划线，密码8–128位")
			return true
		}
		for _, a := range s.db.Accounts {
			if a.Username == username {
				fail(w, "账号已存在")
				return true
			}
		}
		if name == "" {
			name = username
		}
		if len([]rune(name)) > 20 || in.Avatar < 0 || in.Avatar >= 16 {
			fail(w, "昵称最多20字，请选择预设头像")
			return true
		}
		salt := uid() + uid()
		hash, e := pbkdf2.Key(sha256.New, in.Password, []byte(salt), 120000, 32)
		if e != nil {
			fail(w, "无法创建密码")
			return true
		}
		a := &account{ID: uid(), Username: username, Name: name, Avatar: in.Avatar, Balance: 100000, Salt: salt, Hash: hex.EncodeToString(hash), Friends: map[string]bool{}, Requests: map[string]bool{}, History: []result{}, Created: time.Now().UnixMilli()}
		s.db.Accounts[a.ID] = a
		s.loginReply(w, a)
		return true
	}
	if path == "/api/auth/login" && r.Method == "POST" {
		username := strings.ToLower(strings.TrimSpace(in.Username))
		for _, a := range s.db.Accounts {
			if a.Username == username {
				hash, e := pbkdf2.Key(sha256.New, in.Password, []byte(a.Salt), 120000, 32)
				if e == nil && subtle.ConstantTimeCompare([]byte(hex.EncodeToString(hash)), []byte(a.Hash)) == 1 {
					s.loginReply(w, a)
					return true
				}
				break
			}
		}
		fail(w, "账号或密码错误")
		return true
	}
	return false
}
