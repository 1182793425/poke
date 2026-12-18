package main

import (
	"net/http"
	"sort"
)

func (s *server) friendships(w http.ResponseWriter, r *http.Request, a *account, in accountInput) bool {
	path := r.URL.Path
	if path == "/api/friends" {
		if r.Method == "POST" {
			defer s.notify("social", "", a.ID, in.UserID)
			u := s.db.Accounts[in.UserID]
			if u == nil || u == a {
				fail(w, "请选择其他玩家")
				return true
			}
			switch in.Kind {
			case "request":
				if !a.Friends[u.ID] {
					u.Requests[a.ID] = true
				}
			case "accept":
				if !a.Requests[u.ID] {
					fail(w, "好友申请不存在")
					return true
				}
				a.Friends[u.ID] = true
				u.Friends[a.ID] = true
				delete(a.Requests, u.ID)
				delete(u.Requests, a.ID)
			case "decline":
				delete(a.Requests, u.ID)
			case "remove":
				delete(a.Friends, u.ID)
				delete(u.Friends, a.ID)
			default:
				fail(w, "好友操作无效")
				return true
			}
			if e := s.save(); e != nil {
				fail(w, "好友信息保存失败")
				return true
			}
		}
		friends, requests := []map[string]any{}, []map[string]any{}
		for id := range a.Friends {
			if u := s.db.Accounts[id]; u != nil {
				friends = append(friends, s.publicAccount(u))
			}
		}
		for id := range a.Requests {
			if u := s.db.Accounts[id]; u != nil {
				requests = append(requests, s.publicAccount(u))
			}
		}
		sort.Slice(friends, func(i, j int) bool { return friends[i]["name"].(string) < friends[j]["name"].(string) })
		reply(w, map[string]any{"friends": friends, "requests": requests})
		return true
	}
	return false
}
