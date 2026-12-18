package main

import (
	"math"
	"net/http"
	"poke/internal/game"
	"strings"
	"time"
)

func level(v float64) string {
	switch {
	case v >= 1000000:
		return "博弈宗师"
	case v >= 300000:
		return "策略大师"
	case v >= 100000:
		return "博弈新星"
	case v >= 30000:
		return "谋略进阶"
	default:
		return "策略学徒"
	}
}
func (s *server) publicAccount(a *account) map[string]any {
	locked := 0.0
	for _, entry := range s.db.Escrows {
		locked += entry[a.ID]
	}
	total := a.Balance + locked
	// A monotonic snapshot stamp lets independent profile/wallet requests reject old replies.
	stamp := time.Now().UnixMicro()
	if stamp <= s.projectionStamp {
		stamp = s.projectionStamp + 1
	}
	s.projectionStamp = stamp
	var currentMatch any
matches:
	for _, rm := range s.rooms {
		if rm.Settled {
			continue
		}
		for _, p := range rm.Game.Players {
			if p.UserID == a.ID && !p.Withdrawn {
				currentMatch = map[string]any{"id": rm.Game.ID, "name": rm.Name, "phase": rm.Game.Phase}
				if rm.Committed {
					break matches
				}
			}
		}
	}
	return map[string]any{"snapshotAt": stamp, "currentMatch": currentMatch, "locked": locked, "total": total, "id": a.ID, "username": a.Username, "name": a.Name, "avatar": a.Avatar, "signature": a.Signature, "balance": a.Balance, "level": level(total), "stats": a.Stats, "history": a.History, "created": a.Created}
}
func (s *server) playerProfiles(w http.ResponseWriter, r *http.Request, a *account, in accountInput) bool {
	path := r.URL.Path
	if path == "/api/me/balance" {
		if r.Method != "POST" {
			w.WriteHeader(http.StatusMethodNotAllowed)
			reply(w, map[string]string{"error": "请使用POST修改积分"})
			return true
		}
		if in.Balance == nil || math.IsNaN(*in.Balance) || math.IsInf(*in.Balance, 0) || *in.Balance < 0 || *in.Balance > 9007199254740991 {
			fail(w, "请输入有效的非负积分数值")
			return true
		}
		previous := a.Balance
		a.Balance = *in.Balance
		if err := s.save(); err != nil {
			a.Balance = previous
			fail(w, "积分保存失败，请重试")
			return true
		}
		s.notify("social", "", a.ID)
		reply(w, s.publicAccount(a))
		return true
	}
	if path == "/api/me" {
		if r.Method == "POST" {
			name := strings.TrimSpace(in.Name)
			if name == "" || len([]rune(name)) > 20 || len([]rune(in.Signature)) > 80 || in.Avatar < 0 || in.Avatar >= 16 {
				fail(w, "昵称1–20字，签名最多80字，头像请选择预设")
				return true
			}
			a.Name = name
			a.Avatar = in.Avatar
			a.Signature = strings.TrimSpace(in.Signature)
			for _, rm := range s.rooms {
				if rm.Game.Phase == "lobby" || rm.Game.Phase == "confirming" || rm.Game.Phase == "finished" {
					for _, p := range rm.Game.Players {
						if p.UserID == a.ID {
							p.Name = a.Name
							p.Avatar = a.Avatar
							p.Signature = a.Signature
						}
					}
				}
			}
			if e := s.save(); e != nil {
				fail(w, "资料保存失败")
				return true
			}
		}
		reply(w, s.publicAccount(a))
		return true
	}
	if path == "/api/users" && r.Method == "GET" {
		q := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("q")))
		items := []map[string]any{}
		if q != "" {
			for _, u := range s.db.Accounts {
				if u.ID != a.ID && (strings.Contains(strings.ToLower(u.Name), q) || strings.Contains(u.Username, q) || u.ID == q) {
					items = append(items, s.publicAccount(u))
					if len(items) == 20 {
						break
					}
				}
			}
		}
		reply(w, items)
		return true
	}
	if strings.HasPrefix(path, "/api/users/") && r.Method == "GET" {
		u := s.db.Accounts[strings.TrimPrefix(path, "/api/users/")]
		if u == nil {
			fail(w, "玩家不存在")
		} else {
			reply(w, s.publicAccount(u))
		}
		return true
	}
	return false
}

// Add public account rank to each per-player projection; never expose wallet details.
func (s *server) gameView(g *game.Game, id string) *game.Game {
	view := g.View(id)
	for _, p := range view.Players {
		if p.Bot {
			p.Level = "练习人机"
			continue
		}
		a := s.db.Accounts[p.UserID]
		if a == nil {
			continue
		}
		total := a.Balance
		for _, entry := range s.db.Escrows {
			total += entry[a.ID]
		}
		p.Level = level(total)
	}
	return view
}
