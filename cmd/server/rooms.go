package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"poke/internal/game"
	"strings"
	"time"
)

func (s *server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/api/live" {
		s.live(w, r)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if r.Method == "POST" && strings.HasPrefix(r.URL.Path, "/api/rooms") {
		defer func() {
			parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
			if len(parts) >= 3 {
				s.notify("room", parts[2])
			}
			if len(parts) < 4 || parts[3] != "action" {
				s.notify("lobby", "")
			}
		}()
	}
	if s.db == nil {
		s.db = newDatabase()
	}
	if s.rooms == nil {
		s.rooms = map[string]*room{}
	}
	if r.URL.Path == "/api/health" {
		reply(w, map[string]string{"status": "ok", "version": game.RuleVersion})
		return
	}
	if s.social(w, r) {
		return
	}
	if s.community(w, r) {
		return
	}
	a := s.current(r)
	if a == nil {
		w.WriteHeader(http.StatusUnauthorized)
		reply(w, map[string]string{"error": "请先注册或登录"})
		return
	}
	if s.boardGames(w, r, a) {
		return
	}
	if r.URL.Path == "/api/rooms" && r.Method == "GET" {
		if s.cache == nil {
			s.cache = &memoryCache{items: map[string]cacheItem{}}
		}
		if s.cacheNamespace == "" {
			s.cacheNamespace = uid()
		}
		key := fmt.Sprintf("poke:%s:lobby:%d:%s", s.cacheNamespace, s.directoryVersion, r.URL.RawQuery)
		if data, ok := s.cache.Get(key); ok {
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			_, _ = w.Write(data)
			return
		}
		recorder := httptest.NewRecorder()
		s.roomDirectory(recorder, r, a)
		if recorder.Code == 200 {
			s.cache.Set(key, recorder.Body.Bytes(), 5*time.Second)
		}
		for k, v := range recorder.Header() {
			w.Header()[k] = v
		}
		w.WriteHeader(recorder.Code)
		_, _ = w.Write(recorder.Body.Bytes())
		return
	}
	var in struct {
		MinimumBet    int             `json:"minimumBet"`
		Gameplay      string          `json:"gameplay"`
		RoomName      string          `json:"roomName"`
		Type          string          `json:"type"`
		Public        *bool           `json:"public"`
		Password      string          `json:"password"`
		Invitation    string          `json:"invitation"`
		StartingChips int             `json:"startingChips"`
		ActionSeconds int             `json:"actionSeconds"`
		Rules         game.MatchRules `json:"rules"`
		Name          string          `json:"name"`
		Strategy      string          `json:"strategy"`
		All           bool            `json:"all"`
		Value         bool            `json:"value"`
		Action        game.Action     `json:"action"`
	}
	if r.Method == "POST" {
		if e := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8192)).Decode(&in); e != nil {
			fail(w, "请求内容无效")
			return
		}
	}
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(parts) < 2 || parts[0] != "api" || parts[1] != "rooms" {
		http.NotFound(w, r)
		return
	}
	if len(parts) == 2 && r.Method == "POST" {
		if s.rejectOccupied(w, a.ID) {
			return
		}
		id := uid()[:6]
		for s.rooms[id] != nil {
			id = uid()[:6]
		}
		g := game.New(id, time.Now().UnixNano())
		if e := g.Configure(in.StartingChips, in.ActionSeconds); e != nil {
			fail(w, e.Error())
			return
		}
		if e := g.ConfigureOpening(in.MinimumBet, in.Gameplay); e != nil {
			fail(w, e.Error())
			return
		}
		if e := g.ConfigureMatch(in.Rules); e != nil {
			fail(w, e.Error())
			return
		}
		if a.Balance < float64(g.StartingChips) {
			fail(w, "账户积分不足入场")
			return
		}
		p, _ := g.Add(a.Name, false, "random")
		p.UserID = a.ID
		p.Avatar = a.Avatar
		p.Signature = a.Signature
		token := uid()
		roomName := strings.TrimSpace(in.RoomName)
		if roomName == "" {
			roomName = a.Name + "的房间"
		}
		if len([]rune(roomName)) > 30 || len(in.Password) > 64 {
			fail(w, "房名最多30字，密码最多64字")
			return
		}
		kind := in.Type
		if kind != "bot" && kind != "free" {
			kind = "custom"
		}
		public := true
		if in.Public != nil {
			public = *in.Public
		}
		rm := &room{Name: roomName, Type: kind, Public: public, Game: g, Tokens: map[string]string{token: p.ID}, Paid: map[string]float64{}}
		if in.Password != "" {
			rm.PasswordHash = roomSecret(id, in.Password)
		}
		s.rooms[id] = rm
		reply(w, map[string]any{"room": s.gameView(g, p.ID), "playerId": p.ID, "token": token})
		return
	}
	if len(parts) < 3 {
		http.NotFound(w, r)
		return
	}
	rm := s.rooms[parts[2]]
	if rm == nil {
		fail(w, "房间不存在；未完成比赛按最后保存的比赛资产退回账户")
		return
	}
	g := rm.Game
	op := ""
	if len(parts) == 4 {
		op = parts[3]
	}
	if op == "join" && r.Method == "POST" {
		for _, p := range g.Players {
			if p.UserID == a.ID && !p.Withdrawn {
				token := uid()
				rm.Tokens[token] = p.ID
				reply(w, map[string]any{"room": s.gameView(g, p.ID), "playerId": p.ID, "token": token})
				return
			}
		}
		if !s.canJoin(rm, a, in.Password, in.Invitation) {
			fail(w, "房间密码不正确，需要密码或有效好友邀请")
			return
		}
		if s.rejectOccupied(w, a.ID) {
			return
		}
		if a.Balance < float64(g.StartingChips) {
			fail(w, "账户积分不足入场")
			return
		}
		p, e := g.Add(a.Name, false, "random")
		if e != nil {
			fail(w, e.Error())
			return
		}
		p.UserID = a.ID
		p.Avatar = a.Avatar
		p.Signature = a.Signature
		token := uid()
		rm.Tokens[token] = p.ID
		reply(w, map[string]any{"room": s.gameView(g, p.ID), "playerId": p.ID, "token": token})
		return
	}
	id := rm.Tokens[r.Header.Get("X-Player-Token")]
	p := g.Player(id)
	if p == nil || p.UserID != a.ID {
		fail(w, "请使用当前账户重新加入房间")
		return
	}
	if r.Method == "GET" && op == "" {
		before := len(g.Events)
		g.Tick(time.Now().UnixMilli())
		s.finishRoom(rm)
		if len(g.Events) != before {
			_ = s.snapshot(rm)
		}
		reply(w, s.gameView(g, id))
		return
	}
	if r.Method != "POST" {
		http.NotFound(w, r)
		return
	}
	if op != "action" && op != "ready" && op != "leave" && id != g.Host {
		fail(w, "只有房主可以调整比赛或控制人机")
		return
	}
	var err error
	switch op {
	case "bot":
		_, err = g.Add(botName(len(g.Players)), true, in.Strategy)
	case "fill":
		for len(g.Players) < game.MaxPlayers && g.Phase == "lobby" {
			_, err = g.Add(botName(len(g.Players)), true, []string{"careful", "aggressive", "random"}[len(g.Players)%3])
		}
	case "settings":
		scratch := game.New("validation", 0)
		scratch.StartingChips = g.StartingChips
		scratch.ActionSeconds = g.ActionSeconds
		scratch.MinimumBet = g.MinimumBet
		scratch.Gameplay = g.Gameplay
		if g.Phase != "lobby" {
			err = fmt.Errorf("只能在准备阶段修改比赛设置")
			break
		}
		err = scratch.Configure(in.StartingChips, in.ActionSeconds)
		if err == nil {
			err = scratch.ConfigureOpening(in.MinimumBet, in.Gameplay)
			if err == nil {
				err = scratch.ConfigureMatch(in.Rules)
			}
		}
		if err == nil {
			_ = g.Configure(scratch.StartingChips, scratch.ActionSeconds)
			g.Rules = scratch.Rules
			g.MinimumBet = scratch.MinimumBet
			g.Gameplay = scratch.Gameplay
		}
	case "start":
		if g.Phase != "lobby" || len(g.Players) < 2 {
			err = fmt.Errorf("请在准备阶段确保至少两名玩家")
			break
		}
		if g.Rules.Mode == "target" && g.Rules.Target > float64(g.StartingChips*len(g.Players)) {
			err = fmt.Errorf("目标积分超过全部入场积分，请调整胜法或邀请更多玩家")
			break
		}
		g.Phase = "confirming"
		for _, q := range g.Players {
			q.Ready = q.Bot
		}
	case "ready":
		if g.Phase != "confirming" {
			err = fmt.Errorf("当前不在入场确认阶段")
			break
		}
		if !in.Value {
			g.Phase = "lobby"
			for _, q := range g.Players {
				q.Ready = false
			}
			break
		}
		p.Ready = true
		err = s.commit(rm)
	case "reset":
		if rm.Committed && !rm.Settled {
			err = fmt.Errorf("请先结束比赛，不能重置已入场积分")
			break
		}
		players := []*game.Player{}
		for _, q := range g.Players {
			if !q.Withdrawn {
				if !q.Bot && s.activeRoom(q.UserID, rm) {
					err = fmt.Errorf("%s 已在其他房间，不能重新开局", q.Name)
					break
				}
				players = append(players, q)
			}
		}
		if err != nil {
			break
		}
		g.Players = players
		g.Reset()
		rm.Committed = false
		rm.Settled = false
		rm.Paid = map[string]float64{}
	case "leave":
		if !rm.Committed {
			players := []*game.Player{}
			for _, q := range g.Players {
				if q != p {
					players = append(players, q)
				}
			}
			g.Players = players
			if len(players) == 0 {
				g.Host = ""
			}
			g.Phase = "lobby"
			if id == g.Host && len(players) > 0 {
				g.Host = players[0].ID
				for _, q := range players {
					if !q.Bot {
						g.Host = q.ID
						break
					}
				}
			}
			for _, q := range players {
				q.Ready = false
			}
		}
		if rm.Committed && !rm.Settled && !p.Withdrawn {
			err = g.Withdraw(id)
			if err == nil {
				s.record(rm, p, "中途强制退出，剩余比赛资产已分给在场玩家", 0)
				err = s.save()
			}
		}
		if err != nil {
			break
		}
		humans := 0
		for _, q := range g.Players {
			if !q.Bot && !q.Withdrawn {
				humans++
			}
		}
		if rm.Committed && !rm.Settled && humans == 0 {
			g.Phase = "finished"
			g.Turn = ""
			g.Deadline = 0
			g.FinishReason = "所有真人玩家已离场"
		}
		s.finishRoom(rm)
		if err := s.snapshot(rm); err != nil {
			fail(w, "比赛快照保存失败")
			return
		}
		if !rm.Committed && humans == 0 {
			delete(s.rooms, g.ID)
		}
		reply(w, map[string]any{"left": true, "user": s.publicAccount(a)})
		return
	case "action":
		err = g.Submit(id, in.Action)
	case "next":
		err = g.Next()
	case "pause":
		g.SetPaused(in.Value, time.Now().UnixMilli())
	case "step", "simulate":
		humans := 0
		for _, q := range g.Players {
			if !q.Bot && !q.Withdrawn {
				humans++
			}
		}
		if humans > 1 && (op == "simulate" || in.All) {
			err = fmt.Errorf("多人比赛不能替其他真人操作")
			break
		}
		if op == "step" {
			g.Step(in.All)
		} else {
			for i := 0; i < 100000; i++ {
				// Fast simulation advances virtual time instead of bypassing reveal protection.
				if g.DealerRevealUntil > 0 {
					g.Tick(g.DealerRevealUntil)
				}
				if g.Rules.Mode == "duration" {
					g.ServerNow += 5000
				}
				if g.Phase == "showdown" {
					_ = g.Next()
				} else if !g.Step(true) {
					break
				}
			}
		}
	default:
		fail(w, "未知操作")
		return
	}
	if err != nil {
		fail(w, err.Error())
		return
	}
	g.Tick(time.Now().UnixMilli())
	s.finishRoom(rm)
	if e := s.snapshot(rm); e != nil {
		fail(w, "比赛快照保存失败")
		return
	}
	reply(w, s.gameView(g, id))
}
