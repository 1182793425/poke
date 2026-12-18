package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type lifetimeStats struct {
	Matches     int     `json:"matches"`
	Rounds      int     `json:"rounds"`
	Wins        int     `json:"wins"`
	Decisions   int     `json:"decisions"`
	ThinkMillis int64   `json:"thinkMillis"`
	Gain        float64 `json:"gain"`
	Loss        float64 `json:"loss"`
}
type result struct {
	ID        string   `json:"id"`
	Room      string   `json:"room"`
	Time      int64    `json:"time"`
	Entry     float64  `json:"entry"`
	Exit      float64  `json:"exit"`
	Net       float64  `json:"net"`
	Rounds    int      `json:"rounds"`
	Wins      int      `json:"wins"`
	Reason    string   `json:"reason"`
	Opponents []string `json:"opponents"`
}
type account struct {
	ID        string
	Username  string
	Name      string
	Avatar    int
	Signature string
	Balance   float64
	Salt      string
	Hash      string
	Stats     lifetimeStats
	History   []result
	Friends   map[string]bool
	Requests  map[string]bool
	Created   int64
}
type loginSession struct {
	UserID  string
	Expires int64
}
type database struct {
	ChatDay  string
	Chats    []chatMessage
	Accounts map[string]*account
	Sessions map[string]loginSession
	Entries  map[string]map[string]float64
	Escrows  map[string]map[string]float64
}

func newDatabase() *database {
	return &database{Accounts: map[string]*account{}, Sessions: map[string]loginSession{}, Escrows: map[string]map[string]float64{}, Entries: map[string]map[string]float64{}}
}
func loadDatabase(path string) (*database, error) {
	d := newDatabase()
	b, e := os.ReadFile(path)
	if os.IsNotExist(e) {
		return d, nil
	}
	if e != nil {
		return nil, e
	}
	if e = json.Unmarshal(b, d); e != nil {
		return nil, e
	}
	if d.Accounts == nil || d.Sessions == nil || d.Escrows == nil {
		return nil, fmt.Errorf("账户存档格式无效，拒绝覆盖")
	}
	for _, a := range d.Accounts {
		if a.Friends == nil {
			a.Friends = map[string]bool{}
		}
		if a.Requests == nil {
			a.Requests = map[string]bool{}
		}
	}
	if d.Entries == nil {
		d.Entries = map[string]map[string]float64{}
	}
	// Active rooms are ephemeral; refund the last saved asset snapshot exactly once.
	for key, entry := range d.Escrows {
		for id, amount := range entry {
			if a := d.Accounts[id]; a != nil {
				a.Balance += amount
				entry := d.Entries[key][id]
				if entry == 0 {
					entry = amount
				}
				exists := false
				for _, h := range a.History {
					if h.ID == key {
						exists = true
					}
				}
				if !exists {
					a.History = append([]result{{ID: key, Room: strings.SplitN(key, "-", 2)[0], Time: time.Now().UnixMilli(), Entry: entry, Exit: amount, Net: amount - entry, Reason: "服务中断，按最后保存的比赛资产退回"}}, a.History...)
					a.Stats.Matches++
					if amount >= entry {
						a.Stats.Gain += amount - entry
					} else {
						a.Stats.Loss += entry - amount
					}
				}
			}
		}
	}
	d.Escrows = map[string]map[string]float64{}
	d.Entries = map[string]map[string]float64{}
	return d, nil
}
func (s *server) save() error {
	if s.dataPath == "" {
		return nil
	}
	if e := os.MkdirAll(filepath.Dir(s.dataPath), 0700); e != nil {
		return e
	}
	b, e := json.MarshalIndent(s.db, "", "  ")
	if e != nil {
		return e
	}
	p := s.dataPath + ".tmp"
	f, e := os.OpenFile(p, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0600)
	if e != nil {
		return e
	}
	_, e = f.Write(b)
	if e == nil {
		e = f.Sync()
	}
	ce := f.Close()
	if e != nil {
		return e
	}
	if ce != nil {
		return ce
	}
	return os.Rename(p, s.dataPath)
}
