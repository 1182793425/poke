package game

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"sort"
)

type SkillCard struct {
	ID   int    `json:"id"`
	Kind string `json:"kind"`
}

//go:embed skill_catalog.json
var skillCatalogJSON []byte

type SkillDefinition struct {
	Name       string `json:"name"`
	Cost       int    `json:"cost"`
	TargetMode string `json:"targetMode"`
	Passive    bool   `json:"passive"`
	Private    bool   `json:"private"`
	Animation  struct {
		Style    string `json:"style"`
		Duration int    `json:"duration"`
	} `json:"animation"`
}

var SkillDefinitions map[string]SkillDefinition
var SkillNames = map[string]string{}
var SkillCosts = map[string]int{}
var skillKinds []string
var normalSkillKinds []string

func init() {
	if err := json.Unmarshal(skillCatalogJSON, &SkillDefinitions); err != nil {
		panic(err)
	}
	for kind, def := range SkillDefinitions {
		SkillNames[kind] = def.Name
		SkillCosts[kind] = def.Cost
		skillKinds = append(skillKinds, kind)
	}
	sort.Strings(skillKinds)
	for _, kind := range skillKinds {
		if kind != "board_refresh" {
			normalSkillKinds = append(normalSkillKinds, kind)
		}
	}
}
func (g *Game) dealSkills(p *Player, n int) {
	for i := 0; i < n && len(p.SkillCards) < 8; i++ {
		g.SkillSerial++
		kind := "board_refresh"
		if g.Street != "river" || g.RNG.Intn(10) != 0 {
			kind = normalSkillKinds[g.RNG.Intn(len(normalSkillKinds))]
		}
		p.SkillCards = append(p.SkillCards, SkillCard{g.SkillSerial, kind})
	}
}

// A carried guardian reacts outside the owner's turn and consumes itself once.
func (g *Game) defend(p *Player, attacker string) bool {
	if p.Shield {
		p.Shield = false
		g.effect(p.ID, attacker, "ward", p.Name+" 的护盾抵消了技能")
		return true
	}
	for i, c := range p.SkillCards {
		if c.Kind == "aegis" {
			p.SkillCards = append(p.SkillCards[:i], p.SkillCards[i+1:]...)
			g.effect(p.ID, attacker, "aegis", p.Name+" 的守护符自动抵消了技能")
			return true
		}
	}
	return false
}
func (g *Game) playSkill(p *Player, a Action) error {
	idx := -1
	kind := ""
	for i, c := range p.SkillCards {
		if c.ID == a.CardID {
			idx = i
			kind = c.Kind
			break
		}
	}
	if idx < 0 {
		return fmt.Errorf("技能牌不在手牌中")
	}
	if g.Gameplay == "classic" {
		return fmt.Errorf("当前玩法不使用技能")
	}
	def, known := SkillDefinitions[kind]
	if !known || def.Passive {
		return fmt.Errorf("此技能由系统被动触发")
	}
	if p.LimitsActive && p.SkillLimited && p.SkillUses >= 1 {
		return fmt.Errorf("禁咒生效：本回合最多使用1张主动技能")
	}
	cost := SkillCosts[kind]
	if p.LimitsActive && p.ComboTax && p.SkillUses >= 1 {
		cost += 2
	}
	if p.Points < cost {
		return fmt.Errorf("技能点不足")
	}
	var t *Player
	if def.TargetMode == "enemy-card" || def.TargetMode == "enemy-player" {
		t = g.Player(a.Target)
		if t == nil || t == p || t.Folded || t.Out || len(t.Hole) != 2 {
			return fmt.Errorf("请选择未弃牌的对手")
		}
	}
	if (def.TargetMode == "own-card" || kind == "exchange" || kind == "peek") && (a.Index < 0 || a.Index > 1) {
		return fmt.Errorf("请选择第 1 或第 2 张牌")
	}
	if kind == "suit" && (a.Suit < 0 || a.Suit > 3) {
		return fmt.Errorf("花色无效")
	}
	if kind == "exchange" && a.TargetIndex != nil && (*a.TargetIndex < 0 || *a.TargetIndex > 1) {
		return fmt.Errorf("目标符文位置无效")
	}
	if kind == "rollback" && p.Rollback {
		return fmt.Errorf("回溯已准备，无需重复使用")
	}
	if kind == "ward" && p.Shield {
		return fmt.Errorf("护盾已准备，无需重复使用")
	}
	if (kind == "disarm" || kind == "steal") && len(t.SkillCards) == 0 {
		return fmt.Errorf("对手没有可拆解的技能")
	}
	if kind == "draw" && len(p.SkillCards) > 7 {
		return fmt.Errorf("技能库已满")
	}
	if kind == "rank" && (a.Rank < 2 || a.Rank > 14) {
		return fmt.Errorf("数字必须为2至14的整数")
	}
	if kind == "board_refresh" && (g.Street != "river" || len(g.Board) != 5) {
		return fmt.Errorf("只能在最终轮刷新五张公共符文")
	}
	p.Points -= cost
	p.SkillUses++
	p.SkillCards = append(p.SkillCards[:idx], p.SkillCards[idx+1:]...)
	if t != nil && g.defend(t, p.ID) {
		g.effect(p.ID, t.ID, kind, p.Name+" 的「"+def.Name+"」被防守抵消")
		g.Events[len(g.Events)-1].Blocked = true
		g.Events[len(g.Events)-1].Cost = cost
		return nil
	}
	text := p.Name + " 使用「" + SkillNames[kind] + "」"
	target := p.ID
	changes := []CardChange{}
	text, target, changes = skillEffects[kind](g, p, t, a, text)
	if t != nil && t.Rollback {
		slot := -1
		for _, c := range changes {
			if c.Player == t.ID && c.Before != nil && c.After != nil && *c.Before != *c.After {
				slot = c.Index
				break
			}
		}
		if slot >= 0 {
			t.Rollback = false
			// Reverse the entire exchange transaction, so a card cannot remain in both hands.
			for _, c := range changes {
				if owner := g.Player(c.Player); owner != nil && c.Before != nil && c.Index >= 0 && c.Index < len(owner.Hole) {
					owner.Hole[c.Index] = *c.Before
				}
			}
			g.effect(p.ID, t.ID, kind, text+"，已被回溯恢复")
			g.Events[len(g.Events)-1].Reverted = true
			g.Events[len(g.Events)-1].Cost = cost
			g.effect(t.ID, t.ID, "rollback", t.Name+" 的回溯触发，手牌已恢复")
			g.Events[len(g.Events)-1].Slot = &slot
			return nil
		}
	}
	g.effect(p.ID, target, kind, text)
	g.Events[len(g.Events)-1].Changes = changes
	g.Events[len(g.Events)-1].Cost = cost
	if kind == "peek" {
		slot := a.Index
		g.Events[len(g.Events)-1].Slot = &slot
	}
	return nil
}

// Each effect strategy receives validated targets. Presentation consumes events only.
type skillEffect func(*Game, *Player, *Player, Action, string) (string, string, []CardChange)

var skillEffects = map[string]skillEffect{
	"flow_block": func(g *Game, p, t *Player, a Action, text string) (string, string, []CardChange) {
		t.FlowBlocked = true
		return text, t.ID, nil
	},
	"skill_limit": func(g *Game, p, t *Player, a Action, text string) (string, string, []CardChange) {
		t.SkillLimited = true
		return text, t.ID, nil
	},
	"combo_tax": func(g *Game, p, t *Player, a Action, text string) (string, string, []CardChange) {
		t.ComboTax = true
		return text, t.ID, nil
	},
	"siphon": func(g *Game, p, t *Player, a Action, text string) (string, string, []CardChange) {
		amount := t.Points
		if amount > 4 {
			amount = 4
		}
		t.Points -= amount
		g.addEnergy(p, amount/2)
		return text, t.ID, nil
	},
	"rollback": func(g *Game, p, t *Player, a Action, text string) (string, string, []CardChange) {
		p.Rollback = true
		return text, p.ID, nil
	},
	"steal": func(g *Game, p, t *Player, a Action, text string) (string, string, []CardChange) {
		i := g.RNG.Intn(len(t.SkillCards))
		card := t.SkillCards[i]
		t.SkillCards = append(t.SkillCards[:i], t.SkillCards[i+1:]...)
		p.SkillCards = append(p.SkillCards, card)
		return text, t.ID, nil
	},
	"rank": func(g *Game, p, t *Player, a Action, text string) (string, string, []CardChange) {
		old := p.Hole[a.Index]
		p.Hole[a.Index].Rank = a.Rank
		return text, p.ID, []CardChange{change(p, a.Index, "rank", old, p.Hole[a.Index])}
	},
	"board_refresh": func(g *Game, p, t *Player, a Action, text string) (string, string, []CardChange) {
		changes := []CardChange{}
		for i := range g.Board {
			old := g.Board[i]
			g.Board[i] = g.draw()
			after := g.Board[i]
			changes = append(changes, CardChange{Player: "board", Index: i, Kind: "board_refresh", Before: &old, After: &after, SeenAt: true})
		}
		return text, "board", changes
	},
	"swap": func(g *Game, p, t *Player, a Action, text string) (string, string, []CardChange) {
		left, right := p.Hole[0], p.Hole[1]
		p.Hole[0], p.Hole[1] = right, left
		if len(p.Fake) == 2 {
			p.Fake[0], p.Fake[1] = p.Fake[1], p.Fake[0]
		}
		return text, p.ID, []CardChange{change(p, 0, "swap", left, right), change(p, 1, "swap", right, left)}
	},
	"ward": func(g *Game, p, t *Player, a Action, text string) (string, string, []CardChange) {
		target := p.ID
		changes := []CardChange{}
		p.Shield = true

		return text, target, changes
	},
	"draw": func(g *Game, p, t *Player, a Action, text string) (string, string, []CardChange) {
		target := p.ID
		changes := []CardChange{}
		g.dealSkills(p, 2)

		return text, target, changes
	},
	"disarm": func(g *Game, p, t *Player, a Action, text string) (string, string, []CardChange) {
		target := p.ID
		changes := []CardChange{}
		target = t.ID
		i := g.RNG.Intn(len(t.SkillCards))
		t.SkillCards = append(t.SkillCards[:i], t.SkillCards[i+1:]...)
		text += "，移除 " + t.Name + " 的一张技能"

		return text, target, changes
	},
	"suit": func(g *Game, p, t *Player, a Action, text string) (string, string, []CardChange) {
		target := p.ID
		changes := []CardChange{}
		old := p.Hole[a.Index]
		p.Hole[a.Index].Suit = a.Suit
		c := change(p, a.Index, "suit", old, p.Hole[a.Index])
		newSuit := a.Suit
		c.Suit = &newSuit
		changes = append(changes, c)
		text += fmt.Sprintf("，将自己的第 %d 张牌改为指定花色", a.Index+1) // Same-suit use succeeds too: unopened faces cannot be inferred via errors.

		return text, target, changes
	},
	"random": func(g *Game, p, t *Player, a Action, text string) (string, string, []CardChange) {
		target := p.ID
		changes := []CardChange{}
		i := a.Index
		old := p.Hole[i]
		p.Hole[i] = g.draw()
		changes = append(changes, change(p, i, "random", old, p.Hole[i]))
		text += fmt.Sprintf("，随机换掉自己的第 %d 张牌", i+1)

		return text, target, changes
	},
	"counter": func(g *Game, p, t *Player, a Action, text string) (string, string, []CardChange) {
		target := p.ID
		changes := []CardChange{}
		p.Counter = true

		return text, target, changes
	},
	"exchange": func(g *Game, p, t *Player, a Action, text string) (string, string, []CardChange) {
		target := p.ID
		changes := []CardChange{}
		target = t.ID
		i := g.RNG.Intn(2)
		if a.TargetIndex != nil {
			i = *a.TargetIndex
		}
		oldP, oldT := p.Hole[a.Index], t.Hole[i]
		p.Hole[a.Index], t.Hole[i] = t.Hole[i], p.Hole[a.Index]
		changes = append(changes, change(p, a.Index, "exchange", oldP, p.Hole[a.Index]), change(t, i, "exchange", oldT, t.Hole[i]))
		text += fmt.Sprintf("，自己的第 %d 张 ↔ %s 的第 %d 张", a.Index+1, t.Name, i+1)

		return text, target, changes
	},
	"disguise": func(g *Game, p, t *Player, a Action, text string) (string, string, []CardChange) {
		target := p.ID
		changes := []CardChange{}
		p.Disguised = true
		p.Fake = []Card{}
		for _, real := range p.Hole {
			fake := Card{2 + g.RNG.Intn(13), g.RNG.Intn(4)}
			if fake == real {
				fake.Rank = 2 + (fake.Rank-1)%13
			}
			p.Fake = append(p.Fake, fake)
		}

		return text, target, changes
	},
	"peek": func(g *Game, p, t *Player, a Action, text string) (string, string, []CardChange) {
		target := p.ID
		changes := []CardChange{}
		target = t.ID
		c := t.Hole[a.Index]
		if t.Disguised && len(t.Fake) == 2 {
			c = t.Fake[a.Index]
		}
		p.Intel = append(p.Intel, Intel{t.ID, c, "普通窥探所得：可能是伪装，且之后可能被换牌"})
		text += "，查看了 " + t.Name + " 的一张牌"
		if t.Counter {
			t.Counter = false
			counterIndex := g.RNG.Intn(2)
			truth := p.Hole[counterIndex]
			t.Intel = append(t.Intel, Intel{p.ID, truth, "反窥获得施术者的一张真牌（无视伪装）；仅代表当时牌面"})
			g.effect(t.ID, p.ID, "counter", t.Name+" 的反窥触发，获得施术者一张真牌")
			g.Events[len(g.Events)-1].Slot = &counterIndex
		}
		return text, target, changes
	},
}
