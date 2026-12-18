package main

import (
	"encoding/json"
	"net/http"
	"poke/internal/board"
	"sort"
	"strings"
	"time"
)

type boardSeat struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Left bool   `json:"left,omitempty"`
	Bot  bool   `json:"bot,omitempty"`
}
type boardRoom struct {
	ID              string           `json:"id"`
	Name            string           `json:"name"`
	Game            *board.Game      `json:"game"`
	Players         []boardSeat      `json:"players"`
	Viewers         map[string]bool  `json:"-"`
	Version         int              `json:"version"`
	DrawOffer       string           `json:"drawOffer,omitempty"`
	UndoOffer       string           `json:"undoOffer,omitempty"`
	UndoCount       int              `json:"undoCount,omitempty"`
	Rematch         map[string]bool  `json:"rematch,omitempty"`
	Round           int              `json:"round"`
	StartedAt       int64            `json:"startedAt"`
	EndedAt         int64            `json:"endedAt"`
	TurnStartedAt   int64            `json:"turnStartedAt"`
	TurnMillis      int64            `json:"turnMillis"`
	ThinkMillis     [2]int64         `json:"thinkMillis"`
	LastThinkMillis [2]int64         `json:"lastThinkMillis"`
	TurnSerial      int              `json:"turnSerial"`
	ServerNow       int64            `json:"serverNow"`
	AbsentSince     map[string]int64 `json:"-"`
	botPending      bool
}

func (s *server) boardGames(w http.ResponseWriter, r *http.Request, a *account) bool {
	if r.URL.Path == "/api/spectate" && r.Method == "GET" {
		list := []map[string]any{}
		for _, rm := range s.rooms {
			if rm.Public && rm.PasswordHash == "" {
				list = append(list, map[string]any{"id": rm.Game.ID, "name": rm.Name, "phase": rm.Game.Phase})
			}
		}
		reply(w, list)
		return true
	}
	if strings.HasPrefix(r.URL.Path, "/api/spectate/") && r.Method == "GET" {
		rm := s.rooms[strings.TrimPrefix(r.URL.Path, "/api/spectate/")]
		if rm == nil || !rm.Public || rm.PasswordHash != "" {
			fail(w, "该房间不开放观战")
			return true
		}
		reply(w, s.gameView(rm.Game, ""))
		return true
	}
	if !strings.HasPrefix(r.URL.Path, "/api/boards") {
		return false
	}
	if s.boardRooms == nil {
		s.boardRooms = map[string]*boardRoom{}
	}
	if r.URL.Path == "/api/boards" && r.Method == "GET" {
		list := []boardRoom{}
		for _, rm := range s.boardRooms {
			if rm.Game.Finished {
				own := false
				for _, p := range rm.Players {
					if p.ID == a.ID && !p.Left {
						own = true
					}
				}
				if !own {
					continue
				}
			}
			list = append(list, boardView(rm))
		}
		sort.Slice(list, func(i, j int) bool { return list[i].ID < list[j].ID })
		reply(w, list)
		return true
	}
	if r.Method != "POST" && r.Method != "GET" {
		w.WriteHeader(405)
		return true
	}
	var in struct {
		Kind    string `json:"kind"`
		Name    string `json:"name"`
		Action  string `json:"action"`
		From    int    `json:"from"`
		To      int    `json:"to"`
		Version int    `json:"version"`
		Size    int    `json:"size"`
	}
	if r.Method == "POST" {
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&in) != nil {
			fail(w, "请求格式错误")
			return true
		}
	}
	if r.URL.Path == "/api/boards" {
		if s.rejectOccupied(w, a.ID) {
			return true
		}
		g, e := board.NewSized(in.Kind, in.Size)
		if e != nil {
			fail(w, e.Error())
			return true
		}
		name := strings.TrimSpace(in.Name)
		if name == "" {
			name = a.Name + "的棋局"
		}
		if len([]rune(name)) > 30 {
			fail(w, "房名最多30字")
			return true
		}
		id := uid()[:6]
		for s.boardRooms[id] != nil {
			id = uid()[:6]
		}
		rm := &boardRoom{ID: id, Name: name, Game: g, Players: []boardSeat{{ID: a.ID, Name: a.Name}}, Viewers: map[string]bool{}, Version: 1, Round: 1}
		s.boardRooms[id] = rm
		s.trackBoardPresence(rm, a.ID, time.Now().UnixMilli())
		s.notify("lobby", "")
		reply(w, boardView(rm))
		return true
	}
	id := strings.TrimPrefix(r.URL.Path, "/api/boards/")
	rm := s.boardRooms[id]
	if rm == nil {
		w.WriteHeader(404)
		reply(w, map[string]string{"error": "棋局不存在"})
		return true
	}
	if r.Method == "GET" {
		reply(w, boardView(rm))
		return true
	}
	seat := 0
	for i, p := range rm.Players {
		if p.ID == a.ID && !p.Left {
			seat = i + 1
		}
	}
	now := time.Now().UnixMilli()
	switch in.Action {
	case "bot":
		if seat == 0 || len(rm.Players) != 1 || rm.Game.Moves != 0 || rm.Game.Finished {
			fail(w, "只能由在座玩家在空位上加入人机")
			return true
		}
		if in.Version != rm.Version {
			fail(w, "棋盘已更新，请根据最新棋盘重试")
			return true
		}
		name := map[string]string{"gomoku": "连珠人机", "go": "围地人机", "xiangqi": "弈客人机"}[rm.Game.Kind]
		rm.Players = append(rm.Players, boardSeat{ID: "bot:" + rm.ID, Name: name, Bot: true})
		rm.startClock(now)
	case "unwatch":
		delete(rm.Viewers, a.ID)
	case "watch":
		if seat == 0 {
			rm.Viewers[a.ID] = true
		}
	case "join":
		if seat == 0 {
			if s.rejectOccupied(w, a.ID) {
				return true
			}
			if len(rm.Players) >= 2 || rm.Game.Moves > 0 || rm.Game.Finished {
				fail(w, "座位已满，请选择观战")
				return true
			}
			rm.Players = append(rm.Players, boardSeat{ID: a.ID, Name: a.Name})
			delete(rm.Viewers, a.ID)
		}
		s.trackBoardPresence(rm, a.ID, now)
		rm.startClock(now)
	case "leave":
		s.leaveBoard(rm, a.ID, now)
		reply(w, boardView(rm))
		return true
	default:
		if seat == 0 || len(rm.Players) != 2 {
			fail(w, "观战者不能操作，且需要两位玩家入座")
			return true
		}
		if in.Version != rm.Version {
			fail(w, "棋盘已更新，请根据最新棋盘重试")
			return true
		}
		if in.Action == "rematch" || in.Action == "rematch_cancel" {
			if !rm.Game.Finished || rm.presentPlayers() != 2 {
				fail(w, "双方需要留在已结束的棋局中，才能再来一把")
				return true
			}
			if in.Action == "rematch_cancel" {
				delete(rm.Rematch, a.ID)
			} else {
				for _, p := range rm.Players {
					if s.occupiedRoom(p.ID, nil, rm) != nil {
						fail(w, "有玩家已进入其他房间，无法再来一把")
						return true
					}
				}
				if rm.Rematch == nil {
					rm.Rematch = map[string]bool{}
				}
				rm.Rematch[a.ID] = true
				for _, p := range rm.Players {
					if p.Bot {
						rm.Rematch[p.ID] = true
					}
				}
				if len(rm.Rematch) == 2 {
					fresh, err := board.NewSized(rm.Game.Kind, rm.Game.Size)
					if err != nil {
						fail(w, err.Error())
						return true
					}
					rm.Game = fresh
					rm.Players[0], rm.Players[1] = rm.Players[1], rm.Players[0]
					rm.Round = max(1, rm.Round) + 1
					rm.Rematch, rm.UndoOffer, rm.UndoCount, rm.DrawOffer = nil, "", 0, ""
					rm.StartedAt, rm.EndedAt, rm.TurnStartedAt, rm.TurnMillis = 0, 0, 0, 0
					rm.ThinkMillis, rm.LastThinkMillis = [2]int64{}, [2]int64{}
					rm.startClock(now)
				}
			}
			rm.Version++
			s.notify("board", rm.ID)
			s.notify("lobby", "")
			reply(w, boardView(rm))
			return true
		}
		if rm.Game.Finished {
			fail(w, "本局已结束")
			return true
		}
		switch in.Action {
		case "undo":
			if rm.UndoOffer != "" {
				fail(w, "请先处理当前悔棋申请")
				return true
			}
			count := 1
			if rm.Game.Turn == seat {
				count = 2
			}
			if rm.Game.Moves < count {
				fail(w, "你还没有可以撤回的落子")
				return true
			}
			rm.UndoOffer, rm.UndoCount, rm.DrawOffer = a.ID, count, ""
			rm.accrueThink(rm.Game.Turn, now)
			if rm.Players[2-seat].Bot {
				if e := rm.Game.Undo(count); e != nil {
					fail(w, e.Error())
					return true
				}
				rm.UndoOffer, rm.UndoCount = "", 0
				rm.TurnMillis = 0
				rm.TurnSerial++
				rm.TurnStartedAt = now
			}
		case "undo_accept", "undo_reject", "undo_cancel":
			if rm.UndoOffer == "" || (in.Action == "undo_cancel") != (rm.UndoOffer == a.ID) {
				fail(w, "只能由对手答复悔棋申请，申请者可以取消")
				return true
			}
			if in.Action == "undo_accept" {
				if e := rm.Game.Undo(rm.UndoCount); e != nil {
					fail(w, e.Error())
					return true
				}
				rm.TurnMillis = 0
				rm.TurnSerial++
			}
			rm.UndoOffer, rm.UndoCount = "", 0
			rm.TurnStartedAt = now
		case "resign":
			rm.UndoOffer, rm.UndoCount = "", 0
			rm.Game.Finished = true
			rm.Game.Winner = 3 - seat
			rm.finishClock(now)
		case "draw":
			if rm.UndoOffer != "" {
				fail(w, "请先处理悔棋申请")
				return true
			}
			if (rm.DrawOffer != "" && rm.DrawOffer != a.ID) || rm.Players[2-seat].Bot {
				rm.Game.Finished = true
				rm.Game.Winner = 0
				rm.finishClock(now)
			} else {
				rm.DrawOffer = a.ID
			}
		case "move", "pass":
			if rm.UndoOffer != "" {
				fail(w, "等待对手答复悔棋申请")
				return true
			}
			if rm.Game.Turn != seat {
				fail(w, "尚未轮到你")
				return true
			}
			if e := rm.Game.Move(in.From, in.To, in.Action == "pass"); e != nil {
				fail(w, e.Error())
				return true
			}
			rm.DrawOffer = ""
			rm.completeTurn(seat, now)
		default:
			fail(w, "未知操作")
			return true
		}
	}
	rm.Version++
	s.notify("board", rm.ID)
	if (in.Action != "move" && in.Action != "pass") || rm.Game.Finished {
		s.notify("lobby", "")
	}
	reply(w, boardView(rm))
	return true
}
