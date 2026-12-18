package main

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"poke/internal/game"
	"sync"
	"time"
)

type room struct {
	Name         string
	Type         string
	Public       bool
	PasswordHash string
	Game         *game.Game
	Tokens       map[string]string
	Paid         map[string]float64
	EntryKey     string
	Committed    bool
	Settled      bool
}
type server struct {
	boardBotSlots    chan struct{}
	boardRooms       map[string]*boardRoom
	cacheNamespace   string
	clients          map[*liveClient]bool
	directoryVersion uint64
	cache            Cache

	projectionStamp int64
	invites         map[string]invitation
	mu              sync.Mutex
	rooms           map[string]*room
	db              *database
	dataPath        string
}

func uid() string {
	b := make([]byte, 16)
	if _, e := rand.Read(b); e != nil {
		panic(e)
	}
	return hex.EncodeToString(b)
}
func reply(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(v)
}
func fail(w http.ResponseWriter, msg string) {
	w.WriteHeader(400)
	reply(w, map[string]string{"error": msg})
}
func botName(n int) string { return []string{"阿澄", "小桃", "老墨", "阿岚", "小满"}[n%5] }
func main() {
	dir := os.Getenv("POKE_DATA_DIR")
	if dir == "" {
		dir = "data"
	}
	path := filepath.Join(dir, "accounts.json")
	db, e := loadDatabase(path)
	if e != nil {
		log.Fatal("无法读取账户存档，请保留文件并检查：", e)
	}
	s := &server{rooms: map[string]*room{}, db: db, dataPath: path}
	s.cache = cacheFromEnvironment()
	s.clearOldChats(time.Now())
	if e = s.save(); e != nil {
		log.Fatal(e)
	}
	go func() {
		ticker := time.NewTicker(200 * time.Millisecond)
		defer ticker.Stop()
		var boardCleanupAt int64
		for now := range ticker.C {
			s.mu.Lock()
			if now.UnixMilli()-boardCleanupAt >= 5000 {
				s.cleanupBoards(now.UnixMilli())
				boardCleanupAt = now.UnixMilli()
			}
			for _, rm := range s.rooms {
				before := len(rm.Game.Events)
				rm.Game.Tick(now.UnixMilli())
				s.finishRoom(rm)
				if len(rm.Game.Events) != before {
					s.notify("room", rm.Game.ID)
					if e := s.snapshot(rm); e != nil {
						log.Print(e)
					}
				}
			}
			s.scheduleBoardBots(now.UnixMilli())
			s.mu.Unlock()
		}
	}()
	go s.runChatCleanup()
	log.Println("Go API ready: http://127.0.0.1:8080")
	log.Fatal(http.ListenAndServe("127.0.0.1:8080", s))
}
