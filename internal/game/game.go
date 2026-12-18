package game

import (
	"fmt"
	"math/rand"
	"sort"
	"strings"
)

const MaxPlayers = 5
const MaxHands = 5
const OpeningBet = 10
const RuleVersion = "happy-tournament-0.7"

type Prediction struct {
	Target string `json:"target"`
	Kind   string `json:"kind"`
	Stake  int    `json:"stake"`
	Status string `json:"status"`
}
type Intel struct {
	Target string `json:"target"`
	Card   Card   `json:"card"`
	Note   string `json:"note"`
}
type Player struct {
	Level         string      `json:"level"`
	LastBlind     bool        `json:"lastBlind"`
	ShieldReady   bool        `json:"shieldReady"`
	Shield        bool        `json:"-"`
	UserID        string      `json:"userId,omitempty"`
	Avatar        int         `json:"avatar"`
	Signature     string      `json:"signature"`
	Ready         bool        `json:"ready"`
	Withdrawn     bool        `json:"withdrawn"`
	PointStart    int         `json:"-"`
	Stats         MatchStats  `json:"stats"`
	ID            string      `json:"id"`
	Name          string      `json:"name"`
	Bot           bool        `json:"bot"`
	Strategy      string      `json:"strategy"`
	Chips         float64     `json:"chips"`
	Points        int         `json:"points"`
	Hole          []Card      `json:"hole"`
	Seen          bool        `json:"seen"`
	Mode          string      `json:"mode"`
	Folded        bool        `json:"folded"`
	AllIn         bool        `json:"allIn"`
	Out           bool        `json:"out"`
	Acted         bool        `json:"-"`
	Bet           float64     `json:"bet"`
	Total         float64     `json:"total"`
	Bid           int         `json:"bid"`
	Last          string      `json:"last"`
	SkillCards    []SkillCard `json:"skillCards"`
	FlowBlocked   bool        `json:"flowBlocked,omitempty"`
	SkillLimited  bool        `json:"skillLimited,omitempty"`
	ComboTax      bool        `json:"comboTax,omitempty"`
	LimitsActive  bool        `json:"limitsActive,omitempty"`
	SkillUses     int         `json:"skillUses,omitempty"`
	SkillCount    int         `json:"skillCount"`
	Counter       bool        `json:"-"`
	Rollback      bool        `json:"-"`
	RollbackReady bool        `json:"rollbackReady"`
	CounterReady  bool        `json:"counterReady"`
	Disguised     bool        `json:"disguised"`
	Fake          []Card      `json:"-"`
	Prediction    *Prediction `json:"prediction,omitempty"`
	Intel         []Intel     `json:"intel"`
	Message       string      `json:"message"`
	Revealed      bool        `json:"revealed"`
	HandName      string      `json:"handName"`
	Won           float64     `json:"won"`
	Choice        string      `json:"choice,omitempty"`
	ChoiceReady   bool        `json:"choiceReady"`
}
type Action struct {
	TargetIndex *int   `json:"targetIndex,omitempty"`
	Kind        string `json:"kind"`
	Target      string `json:"target"`
	PredictKind string `json:"predictKind"`
	Stake       int    `json:"stake"`
	Index       int    `json:"index"`
	CardID      int    `json:"cardId"`
	Suit        int    `json:"suit"`
	Rank        int    `json:"rank"`
	Text        string `json:"text"`
	Amount      int    `json:"amount"`
	Color       string `json:"color"`
}
type Event struct {
	Cost     int           `json:"cost,omitempty"`
	Reverted bool          `json:"reverted,omitempty"`
	Blocked  bool          `json:"blocked,omitempty"`
	Slot     *int          `json:"slot,omitempty"`
	Amount   float64       `json:"amount,omitempty"`
	Declared int           `json:"declared,omitempty"`
	Pool     float64       `json:"pool,omitempty"`
	Changes  []CardChange  `json:"changes,omitempty"`
	Contest  *ContestRound `json:"contest,omitempty"`
	ID       int           `json:"id"`
	Hand     int           `json:"hand"`
	Street   string        `json:"street"`
	Text     string        `json:"text"`
	Actor    string        `json:"actor,omitempty"`
	Target   string        `json:"target,omitempty"`
	Effect   string        `json:"effect,omitempty"`
}
type PotResult struct {
	Amount  float64  `json:"amount"`
	Winners []string `json:"winners"`
}
type Summary struct {
	Hand  int         `json:"hand"`
	Board []Card      `json:"board"`
	Pots  []PotResult `json:"pots"`
}
type ContestRound struct {
	Mode      string            `json:"mode"`
	Number    int               `json:"number"`
	Choices   map[string]string `json:"choices"`
	Qualified []string          `json:"qualified"`
	Note      string            `json:"note"`
}
type Game struct {
	MinimumBet        int            `json:"minimumBet"`
	Gameplay          string         `json:"gameplay"`
	Rules             MatchRules     `json:"rules"`
	MatchStartedAt    int64          `json:"matchStartedAt"`
	FinishReason      string         `json:"finishReason"`
	Showdown          []Standing     `json:"showdown"`
	TurnStarted       int64          `json:"-"`
	ThinkExcluded     int64          `json:"-"`
	PauseStarted      int64          `json:"-"`
	StartingChips     int            `json:"startingChips"`
	ActionSeconds     int            `json:"actionSeconds"`
	ID                string         `json:"id"`
	Host              string         `json:"host"`
	Phase             string         `json:"phase"`
	Hand              int            `json:"hand"`
	Street            string         `json:"street"`
	Dealer            int            `json:"dealer"`
	Turn              string         `json:"turn"`
	Players           []*Player      `json:"players"`
	Board             []Card         `json:"board"`
	Pot               float64        `json:"pot"`
	CurrentBet        int            `json:"currentBet"`
	Events            []Event        `json:"events"`
	History           []Summary      `json:"history"`
	Version           string         `json:"version"`
	Deck              []Card         `json:"-"`
	RNG               *rand.Rand     `json:"-"`
	DealerRevealUntil int64          `json:"dealerRevealUntil,omitempty"`
	Deadline          int64          `json:"deadline"`
	ServerNow         int64          `json:"serverNow"`
	TurnSeq           int            `json:"turnSeq"`
	Paused            bool           `json:"paused"`
	Remaining         int64          `json:"-"`
	TalkQueue         []string       `json:"-"`
	SkillSerial       int            `json:"-"`
	Candidates        []string       `json:"candidates"`
	Contest           []ContestRound `json:"contest"`
}

func New(id string, seed int64) *Game {
	return &Game{MinimumBet: OpeningBet, Gameplay: "skills", Rules: DefaultMatchRules(), StartingChips: 200, ActionSeconds: 60, ID: id, Phase: "lobby", Dealer: -1, Players: []*Player{}, Board: []Card{}, Events: []Event{}, History: []Summary{}, Contest: []ContestRound{}, Candidates: []string{}, Version: RuleVersion, RNG: rand.New(rand.NewSource(seed))}
}
func (g *Game) Player(id string) *Player {
	for _, p := range g.Players {
		if p.ID == id {
			return p
		}
	}
	return nil
}
func (g *Game) index(id string) int {
	for i, p := range g.Players {
		if p.ID == id {
			return i
		}
	}
	return -1
}
func (g *Game) log(s string) { g.effect("", "", "", s) }
func (g *Game) effect(actor, target, kind, text string) {
	g.Events = append(g.Events, Event{ID: len(g.Events) + 1, Hand: g.Hand, Street: g.Street, Text: text, Actor: actor, Target: target, Effect: kind})
}
func (g *Game) Add(name string, bot bool, strategy string) (*Player, error) {
	if g.Phase != "lobby" || len(g.Players) >= MaxPlayers {
		return nil, fmt.Errorf("准备阶段最多加入五人")
	}
	if strategy != "careful" && strategy != "aggressive" {
		strategy = "random"
	}
	id := len(g.Players) + 1
	for g.Player(fmt.Sprintf("p%d", id)) != nil {
		id++
	}
	p := &Player{Avatar: len(g.Players) % 16, ID: fmt.Sprintf("p%d", id), Name: name, Bot: bot, Strategy: strategy, Chips: float64(g.StartingChips), Points: 0, Hole: []Card{}, Intel: []Intel{}, SkillCards: []SkillCard{}}
	g.Players = append(g.Players, p)
	if g.Host == "" || (!bot && g.Player(g.Host) != nil && g.Player(g.Host).Bot) {
		// A new human takes ownership when a waiting room contains only bots.
		g.Host = p.ID
	}
	return p, nil
}
func (g *Game) Start() error {
	if g.Phase != "lobby" || len(g.Players) < 2 {
		return fmt.Errorf("至少需要两名玩家")
	}
	g.MatchStartedAt = g.ServerNow
	g.begin()
	return nil
}
func (g *Game) Reset() {
	for _, p := range g.Players {
		*p = Player{UserID: p.UserID, Avatar: p.Avatar, Signature: p.Signature, ID: p.ID, Name: p.Name, Bot: p.Bot, Strategy: p.Strategy, Chips: float64(g.StartingChips), Points: 0, Hole: []Card{}, Intel: []Intel{}, SkillCards: []SkillCard{}}
	}
	g.Phase = "lobby"
	g.MatchStartedAt = 0
	g.FinishReason = ""
	g.Hand = 0
	g.Dealer = -1
	g.Turn = ""
	g.Board = []Card{}
	g.Pot = 0
	g.CurrentBet = 0
	g.Street = ""
	g.Events = []Event{}
	g.History = []Summary{}
	g.Deck = nil
	g.Deadline = 0
	g.DealerRevealUntil = 0
	g.Paused = false
	g.Remaining = 0
	g.TalkQueue = nil
	g.Contest = []ContestRound{}
	g.Candidates = []string{}
}
func (g *Game) draw() Card {
	if len(g.Deck) == 0 {
		occupied := map[Card]bool{}
		for _, c := range g.Board {
			occupied[c] = true
		}
		for _, p := range g.Players {
			for _, c := range p.Hole {
				occupied[c] = true
			}
		}
		for suit := 0; suit < 4; suit++ {
			for rank := 2; rank <= 14; rank++ {
				c := Card{rank, suit}
				if !occupied[c] {
					g.Deck = append(g.Deck, c)
				}
			}
		}
		g.RNG.Shuffle(len(g.Deck), func(i, j int) { g.Deck[i], g.Deck[j] = g.Deck[j], g.Deck[i] })
	}
	c := g.Deck[0]
	g.Deck = g.Deck[1:]
	return c
}
func (g *Game) begin() {
	if g.Hand > 0 && g.CheckFinish() {
		return
	}
	active := 0
	for _, p := range g.Players {
		if !p.Withdrawn && p.Chips > 0 {
			active++
		}
	}
	if active < 2 {
		g.finish("仅剩一名玩家可以继续")
		return
	}
	previousDealer := g.Dealer
	g.Hand++
	g.Phase = "dealer"
	g.Street = "opening"
	g.Dealer = -1
	g.Board = []Card{}
	g.Pot = 0
	g.CurrentBet = g.MinimumBet
	g.Deck = []Card{}
	g.Candidates = []string{}
	g.Contest = []ContestRound{}
	for s := 0; s < 4; s++ {
		for r := 2; r <= 14; r++ {
			g.Deck = append(g.Deck, Card{r, s})
		}
	}
	g.RNG.Shuffle(len(g.Deck), func(i, j int) { g.Deck[i], g.Deck[j] = g.Deck[j], g.Deck[i] })
	for _, p := range g.Players {
		*p = Player{UserID: p.UserID, Avatar: p.Avatar, Signature: p.Signature, Ready: p.Ready, Withdrawn: p.Withdrawn, PointStart: 0, Stats: p.Stats, ID: p.ID, Name: p.Name, Bot: p.Bot, Strategy: p.Strategy, Chips: p.Chips, Points: 0, Hole: []Card{}, Intel: []Intel{}, SkillCards: []SkillCard{}, Out: p.Withdrawn || p.Chips == 0, Folded: p.Withdrawn || p.Chips == 0}
		if !p.Out {
			p.Hole = []Card{g.draw(), g.draw()}
			g.Candidates = append(g.Candidates, p.ID)
		}
	}
	if g.Hand > 1 {
		for n := 1; n <= len(g.Players); n++ {
			i := (previousDealer + n + len(g.Players)) % len(g.Players)
			if !g.Players[i].Out {
				g.Dealer = i
				g.Phase = "playing"
				g.Candidates = []string{}
				g.log(g.Players[i].Name + " 轮值先手")
				g.setTurn(g.Players[i].ID)
				return
			}
		}
	}
	g.log(fmt.Sprintf("第 %d 手：每人两张暗牌，黑白配选庄；首圈下注前禁止任何看牌或窥探", g.Hand))
	g.setTurn(g.Candidates[0])
}
func (g *Game) pay(p *Player, n float64) {
	p.LastBlind = g.Street != "opening" && !p.Seen
	p.Chips -= n
	p.Bet = n
	p.Total += n
	g.Pot += n
	if p.Chips == 0 {
		p.AllIn = true
	}
}
func (g *Game) Price(p *Player, amount int) float64 {
	v := float64(amount)
	if g.Street != "opening" && !p.Seen {
		v /= 2
	}
	return v
}
func (g *Game) advance(after int) {
	live := []*Player{}
	able := 0
	for _, p := range g.Players {
		if !p.Folded {
			live = append(live, p)
			if !p.AllIn {
				able++
			}
		}
	}
	if len(live) == 1 {
		g.settle(false)
		return
	}
	if len(live) == 0 {
		g.settle(false)
		return
	}
	if able == 0 {
		for len(g.Board) < 5 {
			g.Board = append(g.Board, g.draw())
		}
		g.settle(true)
		return
	}
	for n := 1; n <= len(g.Players); n++ {
		p := g.Players[(after+n)%len(g.Players)]
		if !p.Folded && !p.AllIn && !p.Acted {
			g.setTurn(p.ID)
			return
		}
	}
	if g.Street == "river" {
		g.settle(true)
		return
	}
	switch g.Street {
	case "opening":
		g.Street = "flop"
		g.Board = append(g.Board, g.draw(), g.draw(), g.draw())
	case "flop":
		g.Street = "turn"
		g.Board = append(g.Board, g.draw())
	case "turn":
		g.Street = "river"
		g.Board = append(g.Board, g.draw())
	}
	for _, p := range g.Players {
		p.Acted = false
		p.Bid = 0
		p.Mode = ""
		if p.Seen {
			p.Mode = "seen"
		}
	}
	draw := 2
	g.log("本圈下注完成，揭示公共牌；前面的玩家不补注")
	g.startRound(draw)
}
func (g *Game) Submit(id string, a Action) error {

	p := g.Player(id)
	if p == nil {
		return fmt.Errorf("玩家不存在")
	}
	if a.Kind == "choose" {
		return g.choose(id, a.Color)
	}
	if a.Kind == "speak" {
		return g.Speak(id, a.Text)
	}
	if g.DealerRevealUntil > g.ServerNow {
		return fmt.Errorf("请先查看本轮揭晓结果")
	}
	if g.Phase != "playing" || g.Turn != id || p.Folded || p.AllIn {
		return fmt.Errorf("请等待你的行动回合")
	}
	if a.Kind == "look" || a.Kind == "blind" {
		if g.Street == "opening" {
			return fmt.Errorf("首圈下注前不允许看牌，也没有蒙牌折扣")
		}
		if a.Kind == "look" {
			p.Seen = true
			p.Mode = "seen"
			g.effect(p.ID, "", "look", p.Name+" 选择看牌，本手后续按全价下注")
		} else {
			if p.Seen {
				return fmt.Errorf("本手已经看过牌，不能恢复蒙牌半价")
			}
			p.Mode = "blind"
			g.effect(p.ID, "", "blind", p.Name+" 继续蒙牌，按声明注额的一半付款")
		}
		return nil
	}
	if a.Kind == "fold" {
		g.recordThinking(p)
		p.Folded = true
		p.Acted = true
		p.Last = "弃牌"
		g.effect(p.ID, "", "fold", p.Name+" 弃牌")
		g.resolvePredictions(id, "fold")
		g.advance(g.index(id))
		return nil
	}
	if g.Street != "opening" && p.Mode == "" {
		return fmt.Errorf("请先选择看牌或蒙牌")
	}
	switch a.Kind {
	case "skill":
		if g.Street == "opening" {
			return fmt.Errorf("首圈禁止使用技能牌")
		}
		return g.playSkill(p, a)
	case "predict":
		if g.Street == "opening" {
			return fmt.Errorf("翻出三张公共牌后才能读心")
		}
		t := g.Player(a.Target)
		if p.Prediction != nil || t == nil || t == p || t.Folded || t.AllIn {
			return fmt.Errorf("每手一次，请选仍可行动的对手")
		}
		if a.PredictKind != "fold" && a.PredictKind != "bet" && a.PredictKind != "allin" {
			return fmt.Errorf("预测类型无效")
		}
		if a.Stake != 0 {
			return fmt.Errorf("预测不消耗资源，请勿提交押注数值")
		}
		p.Prediction = &Prediction{a.Target, a.PredictKind, 0, "pending"}
		return nil
	case "bet":
		if a.Amount < g.CurrentBet || a.Amount > 2*g.CurrentBet {
			return fmt.Errorf("本次声明注额必须在 %d–%d 之间", g.CurrentBet, 2*g.CurrentBet)
		}
		cost := g.Price(p, a.Amount)
		if cost > p.Chips {
			return fmt.Errorf("资金不足；若不足最低注，可选择梭哈")
		}
		g.pay(p, cost)
		p.Bid = a.Amount
		g.CurrentBet = a.Amount
		p.Last = fmt.Sprintf("下注 %g（声明 %d）", cost, a.Amount)
		if g.Street != "opening" && !p.Seen {
			p.Last = fmt.Sprintf("蒙牌付 %g（声明 %d）", cost, a.Amount)
		}
	case "allin":
		minimum := g.Price(p, g.CurrentBet)
		if p.Chips > minimum {
			return fmt.Errorf("只有余额不超过当前最低实付注额 %g 时，才需要梭哈", minimum)
		}
		cost := p.Chips
		g.pay(p, cost)
		p.Last = fmt.Sprintf("梭哈 %g", cost)
	default:
		return fmt.Errorf("只能下注、弃牌或资金不足时梭哈，没有过牌")
	}
	g.recordThinking(p)
	p.Acted = true
	g.effect(p.ID, "", a.Kind, p.Name+" · "+p.Last)
	last := &g.Events[len(g.Events)-1]
	last.Amount = p.Bet
	last.Declared = p.Bid
	last.Pool = g.Pot
	g.resolvePredictions(id, a.Kind)
	g.advance(g.index(id))
	return nil
}
func (g *Game) resolvePredictions(target, kind string) {
	for _, p := range g.Players {
		pr := p.Prediction
		if pr == nil || pr.Status != "pending" || pr.Target != target {
			continue
		}
		if pr.Kind == kind {
			g.addEnergy(p, 1)
			pr.Status = "hit"
			g.effect(p.ID, target, "predict_hit", p.Name+" 读心命中，获得洞察")
		} else {
			pr.Status = "miss"
			g.effect(p.ID, target, "predict_miss", p.Name+" 读心失误")
		}
	}
}
func (g *Game) settle(show bool) {
	g.endSkillTurn()
	g.Turn = ""
	g.Deadline = 0
	g.Phase = "showdown"
	winners := []*Player{}
	best := -1
	for _, p := range g.Players {
		if p.Folded {
			continue
		}
		score := 0
		if show {
			p.Revealed = true
			score, p.HandName = Evaluate(append(append([]Card{}, p.Hole...), g.Board...))
		}
		if score > best {
			best = score
			winners = []*Player{p}
		} else if score == best {
			winners = append(winners, p)
		}
	}
	pots := []PotResult{}
	ids := []string{}
	if len(winners) == 0 {
		for _, p := range g.Players {
			if !p.Withdrawn {
				p.Chips += p.Total
				p.Won = p.Total
			}
		}
	} else {
		sort.Slice(winners, func(i, j int) bool {
			return (g.index(winners[i].ID)-g.Dealer+len(g.Players))%len(g.Players) < (g.index(winners[j].ID)-g.Dealer+len(g.Players))%len(g.Players)
		})
		units := int64(g.Pot * 2)
		for i, p := range winners {
			award := units / int64(len(winners))
			if int64(i) < units%int64(len(winners)) {
				award++
			}
			p.Won = float64(award) / 2
			p.Chips += p.Won
			ids = append(ids, p.ID)
			g.log(fmt.Sprintf("%s 赢得本局积分池 %g · %s", p.Name, p.Won, p.HandName))
		}
		pots = append(pots, PotResult{g.Pot, ids})
	}
	for _, p := range g.Players {
		if p.Prediction != nil && p.Prediction.Status == "pending" {
			p.Prediction.Status = "refund"
		}
	}
	g.recordHand(winners)
	g.History = append(g.History, Summary{g.Hand, append([]Card{}, g.Board...), pots})
	g.log("本局结束：胜者收取整个积分池，并列胜者平分")
	g.CheckFinish()
}
func (g *Game) Next() error {

	if g.Phase != "showdown" {
		return fmt.Errorf("本手尚未结束")
	}
	g.begin()
	return nil
}
func (g *Game) View(id string) *Game {
	v := *g
	v.Deck = nil
	v.Showdown = g.standings()
	v.RNG = nil
	v.Players = []*Player{}
	// Bound polling payloads while keeping the complete authoritative log in memory.
	events := g.Events
	if len(events) > 256 {
		events = events[len(events)-256:]
	}
	if len(v.History) > 20 {
		v.History = v.History[len(v.History)-20:]
	}
	v.Events = make([]Event, 0, len(events))
	for _, e := range events {
		if (SkillDefinitions[e.Effect].Private || e.Effect == "predict_hit" || e.Effect == "predict_miss") && e.Actor != id {
			continue
		}
		// Old anonymous prediction logs have no safe audience metadata; omit them.
		if e.Actor == "" && (strings.HasSuffix(e.Text, "读心命中，获得洞察") || strings.HasSuffix(e.Text, "读心失误")) {
			continue
		}
		if e.Actor != id {
			e.Cost = 0
		}
		e.Changes = append([]CardChange(nil), e.Changes...)
		for j, c := range e.Changes {
			if c.Player != "board" && (c.Player != id || !c.SeenAt) {
				c.Before = nil
				c.After = nil
			}
			e.Changes[j] = c
		}
		v.Events = append(v.Events, e)
	}
	for _, p := range g.Players {
		q := *p
		q.SkillCount = len(p.SkillCards)
		q.ChoiceReady = p.Choice != ""
		q.Fake = nil
		q.Counter = false
		q.Rollback = false
		q.RollbackReady = p.ID == id && p.Rollback
		q.Shield = false
		q.ShieldReady = p.ID == id && p.Shield
		q.CounterReady = p.ID == id && p.Counter
		// Even the owner never receives unopened cards. Skills cannot bypass this view.
		if !p.Revealed && !(p.ID == id && (p.Seen || g.Phase == "showdown" || g.Phase == "finished")) {
			q.Hole = []Card{}
		}
		if p.Folded {
			q.Hole = []Card{}
		}
		if p.ID != id {
			q.SkillCount = 0
			q.SkillUses = 0
			q.Points = 0
			q.PointStart = 0
			q.Disguised = false
			q.SkillCards = []SkillCard{}
			q.Intel = []Intel{}
			q.Prediction = nil
			q.Choice = ""
		}
		v.Players = append(v.Players, &q)
	}
	return &v
}
