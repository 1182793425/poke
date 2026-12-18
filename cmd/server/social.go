package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"
	"time"
)

// All social handlers run under the server transaction mutex, like account saves.
type chatMessage struct {
	ID   string `json:"id"`
	From string `json:"from"`
	To   string `json:"to"`
	Text string `json:"text"`
	Time int64  `json:"time"`
}
type invitation struct {
	ID      string `json:"id"`
	From    string `json:"from"`
	To      string `json:"to"`
	Room    string `json:"room"`
	Name    string `json:"name"`
	Expires int64  `json:"expires"`
}

var gameZone = time.FixedZone("Asia/Shanghai", 8*60*60)

func chatDay(now time.Time) string { return now.In(gameZone).Format("2006-01-02") }
func (s *server) clearOldChats(now time.Time) bool {
	day := chatDay(now)
	if s.db.ChatDay == day {
		return false
	}
	s.db.ChatDay = day
	s.db.Chats = []chatMessage{}
	return true
}
func (s *server) runChatCleanup() {
	for {
		now := time.Now().In(gameZone)
		next := time.Date(now.Year(), now.Month(), now.Day()+1, 0, 0, 0, 0, gameZone)
		timer := time.NewTimer(time.Until(next))
		<-timer.C
		s.mu.Lock()
		s.clearOldChats(time.Now())
		s.notify("social", "")
		if e := s.save(); e != nil {
			log.Print("聊天清理保存失败: ", e)
		}
		s.mu.Unlock()
	}
}
func (s *server) social(w http.ResponseWriter, r *http.Request) bool {
	path := r.URL.Path
	if path != "/api/chats" && path != "/api/invitations" {
		return false
	}
	a := s.current(r)
	if a == nil {
		w.WriteHeader(401)
		reply(w, map[string]string{"error": "请先登录"})
		return true
	}
	if s.clearOldChats(time.Now()) {
		_ = s.save()
	}
	var in struct {
		UserID string `json:"userId"`
		Text   string `json:"text"`
		Room   string `json:"room"`
	}
	if r.Method == "POST" {
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 2048)).Decode(&in) != nil {
			fail(w, "请求内容无效")
			return true
		}
	}
	if r.Method == "POST" {
		defer s.notify("social", "", a.ID, in.UserID)
	}
	if path == "/api/chats" {
		other := r.URL.Query().Get("userId")
		if r.Method == "POST" {
			other = in.UserID
		}
		b := s.db.Accounts[other]
		if b == nil || !a.Friends[other] || !b.Friends[a.ID] {
			fail(w, "只能与当前好友交流")
			return true
		}
		if r.Method == "POST" {
			text := strings.TrimSpace(in.Text)
			if len([]rune(text)) < 1 || len([]rune(text)) > 300 {
				fail(w, "消息长度为1–300字")
				return true
			}
			s.db.Chats = append(s.db.Chats, chatMessage{uid(), a.ID, other, text, time.Now().UnixMilli()})
			if e := s.save(); e != nil {
				fail(w, "消息保存失败")
				return true
			}
		}
		rows := []chatMessage{}
		for _, m := range s.db.Chats {
			if (m.From == a.ID && m.To == other) || (m.From == other && m.To == a.ID) {
				rows = append(rows, m)
			}
		}
		reply(w, map[string]any{"day": s.db.ChatDay, "messages": rows})
		return true
	}
	if r.Method == "POST" {
		b := s.db.Accounts[in.UserID]
		rm := s.rooms[in.Room]
		member := false
		if rm != nil {
			for _, p := range rm.Game.Players {
				if p.UserID == a.ID && !p.Withdrawn {
					member = true
				}
			}
		}
		if b == nil || !a.Friends[b.ID] || !b.Friends[a.ID] || rm == nil || !member || rm.Game.Phase != "lobby" {
			fail(w, "只能从准备中的房间邀请好友")
			return true
		}
		if s.invites == nil {
			s.invites = map[string]invitation{}
		}
		id := uid()
		s.invites[id] = invitation{id, a.ID, b.ID, in.Room, a.Name + " 邀请你加入 " + rm.Name, time.Now().Add(30 * time.Minute).UnixMilli()}
	}
	rows := []invitation{}
	for id, v := range s.invites {
		if v.Expires < time.Now().UnixMilli() {
			delete(s.invites, id)
			continue
		}
		rm := s.rooms[v.Room]
		if v.To == a.ID && rm != nil && rm.Game.Phase == "lobby" {
			rows = append(rows, v)
		}
	}
	reply(w, rows)
	return true
}
