package main

import (
	"fmt"
	"log"
	"poke/internal/game"
	"time"
)

func (s *server) activeRoom(user string, except *room) bool {
	return s.occupiedRoom(user, except, nil) != nil
}
func (s *server) record(rm *room, p *game.Player, reason string, payout float64) {
	a := s.db.Accounts[p.UserID]
	if a == nil {
		return
	}
	entry, ok := rm.Paid[p.ID]
	if !ok {
		return
	}
	key := rm.EntryKey
	for _, h := range a.History {
		if h.ID == key {
			return
		}
	}
	a.Balance += payout
	net := payout - entry
	opponents := []string{}
	for _, q := range rm.Game.Players {
		if q != p {
			opponents = append(opponents, q.Name)
		}
	}
	a.History = append([]result{{ID: key, Room: rm.Game.ID, Time: time.Now().UnixMilli(), Entry: entry, Exit: payout, Net: net, Rounds: p.Stats.Hands, Wins: p.Stats.Wins, Reason: reason, Opponents: opponents}}, a.History...)
	a.Stats.Matches++
	a.Stats.Rounds += p.Stats.Hands
	a.Stats.Wins += p.Stats.Wins
	a.Stats.Decisions += p.Stats.Decisions
	a.Stats.ThinkMillis += p.Stats.ThinkMillis
	if net > 0 {
		a.Stats.Gain += net
	} else {
		a.Stats.Loss -= net
	}
	delete(s.db.Escrows[key], a.ID)
}
func (s *server) snapshot(rm *room) error {
	if !rm.Committed || rm.Settled {
		return nil
	}
	values := map[string]float64{}
	for _, p := range rm.Game.Players {
		if p.Bot || p.Withdrawn {
			continue
		}
		v := p.Chips
		if rm.Game.Phase != "showdown" && rm.Game.Phase != "finished" {
			v += p.Total
		}
		values[p.UserID] = v
	}
	s.db.Escrows[rm.EntryKey] = values
	return s.save()
}
func (s *server) finishRoom(rm *room) {
	if !rm.Committed || rm.Settled || rm.Game.Phase != "finished" {
		return
	}
	for _, p := range rm.Game.Players {
		if !p.Withdrawn {
			s.record(rm, p, rm.Game.FinishReason, p.Chips)
		}
	}
	delete(s.db.Escrows, rm.EntryKey)
	delete(s.db.Entries, rm.EntryKey)
	rm.Settled = true
	if e := s.save(); e != nil {
		log.Printf("账户存档保存失败: %v", e)
	}
}
func (s *server) commit(rm *room) error {
	g := rm.Game
	if len(g.Players) < 2 {
		return fmt.Errorf("至少两名玩家才能开赛")
	}
	for _, p := range g.Players {
		if !p.Ready {
			return nil
		}
		if !p.Bot {
			a := s.db.Accounts[p.UserID]
			if a == nil || a.Balance < float64(g.StartingChips) {
				p.Ready = false
				return fmt.Errorf("%s 的账户积分不足入场", p.Name)
			}
			if s.activeRoom(a.ID, rm) {
				p.Ready = false
				return fmt.Errorf("%s 尚在另一场比赛", p.Name)
			}
		}
	}
	rm.EntryKey = g.ID + "-" + uid()
	rm.Paid = map[string]float64{}
	s.db.Escrows[rm.EntryKey] = map[string]float64{}
	s.db.Entries[rm.EntryKey] = map[string]float64{}
	for _, p := range g.Players {
		if !p.Bot {
			a := s.db.Accounts[p.UserID]
			a.Balance -= float64(g.StartingChips)
			rm.Paid[p.ID] = float64(g.StartingChips)
			s.db.Escrows[rm.EntryKey][a.ID] = float64(g.StartingChips)
			s.db.Entries[rm.EntryKey][a.ID] = float64(g.StartingChips)
		}
	}
	if e := s.save(); e != nil {
		for _, p := range g.Players {
			if !p.Bot {
				s.db.Accounts[p.UserID].Balance += rm.Paid[p.ID]
			}
		}
		delete(s.db.Escrows, rm.EntryKey)
		delete(s.db.Entries, rm.EntryKey)
		rm.Paid = map[string]float64{}
		return fmt.Errorf("无法保存入场记录，未扣除积分")
	}
	g.Phase = "lobby"
	g.ServerNow = time.Now().UnixMilli()
	if e := g.Start(); e != nil {
		return e
	}
	rm.Committed = true
	rm.Settled = false
	return nil
}
