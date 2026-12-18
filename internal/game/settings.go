package game

import "fmt"

func (g *Game) Configure(chips, seconds int) error {
	if g.Phase != "lobby" {
		return fmt.Errorf("只能在准备阶段修改房间设置")
	}
	if chips == 0 {
		chips = g.StartingChips
	}
	if seconds == 0 {
		seconds = g.ActionSeconds
	}
	if chips < 10 || chips > 1000000 {
		return fmt.Errorf("起始筹码范围为10–1000000")
	}
	if seconds < 15 || seconds > 300 {
		return fmt.Errorf("行动倒计时范围为15–300秒")
	}
	g.StartingChips = chips
	g.ActionSeconds = seconds
	for _, p := range g.Players {
		p.Chips = float64(chips)
	}
	return nil
}

func (g *Game) ConfigureOpening(minimum int, gameplay string) error {
	if g.Phase != "lobby" {
		return fmt.Errorf("只能在准备阶段修改设置")
	}
	if minimum == 0 {
		minimum = g.MinimumBet
	}
	if minimum < 1 || minimum > g.StartingChips {
		return fmt.Errorf("最小起注必须在1与初始积分之间")
	}
	if gameplay == "" {
		gameplay = g.Gameplay
	}
	if gameplay != "skills" && gameplay != "classic" {
		return fmt.Errorf("不支持的玩法")
	}
	g.MinimumBet = minimum
	g.Gameplay = gameplay
	return nil
}
