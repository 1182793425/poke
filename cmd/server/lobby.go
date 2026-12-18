package main

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"net/http"
	"sort"
	"strings"
	"time"
)

func roomSecret(roomID, password string) string {
	sum := sha256.Sum256([]byte(roomID + ":" + password))
	return hex.EncodeToString(sum[:])
}
func (s *server) roomDirectory(w http.ResponseWriter, r *http.Request, a *account) {
	rows := []map[string]any{}
	q := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("q")))
	kind := r.URL.Query().Get("type")
	mode := r.URL.Query().Get("mode")
	for _, rm := range s.rooms {
		g := rm.Game
		if !rm.Public || g.Phase != "lobby" || g.Host == "" || len(g.Players) >= 5 {
			continue
		}
		if kind != "" && kind != rm.Type {
			continue
		}
		if mode != "" && mode != g.Gameplay {
			continue
		}
		if q != "" && !strings.Contains(strings.ToLower(rm.Name+" "+g.ID), q) {
			continue
		}
		rows = append(rows, map[string]any{"id": g.ID, "name": rm.Name, "type": rm.Type, "players": len(g.Players), "capacity": 5, "locked": rm.PasswordHash != "", "startingChips": g.StartingChips, "minimumBet": g.MinimumBet, "gameplay": g.Gameplay, "rules": g.Rules, "actionSeconds": g.ActionSeconds})
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i]["id"].(string) < rows[j]["id"].(string) })
	reply(w, rows)
}
func (s *server) canJoin(rm *room, a *account, password, inviteID string) bool {
	if invite, ok := s.invites[inviteID]; ok && invite.To == a.ID && invite.Room == rm.Game.ID && invite.Expires >= time.Now().UnixMilli() {
		return true
	}
	if rm.PasswordHash == "" {
		return true
	}
	given := roomSecret(rm.Game.ID, password)
	return subtle.ConstantTimeCompare([]byte(given), []byte(rm.PasswordHash)) == 1
}
