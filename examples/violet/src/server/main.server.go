package main

import (
	"fmt"
	"github.com/cillian-work/roblox-go/pkg/violet"
	"github.com/cillian-work/roblox-go/pkg/rbx"
)

type CoinService struct {
	Balances map[int64]int
}

func (s *CoinService) OnInit() {
	s.Balances = make(map[int64]int)
	fmt.Println("[CoinService] initialized")
}

func (s *CoinService) OnStart() {
	coinAdded := violet.NewEvent[int]("CoinAdded")
	buyItem := violet.NewFunction[string, bool]("BuyItem")

	buyItem.OnServer(func(player *rbx.Player, item string) bool {
		fmt.Println(player.DisplayName, "buying:", item)
		coinAdded.Fire(player, 10)
		return true
	})

	fmt.Println("[CoinService] started")
}

type SpinComponent struct {
	Target *rbx.Instance
}

func (c *SpinComponent) OnStart() {
	fmt.Println("SpinComponent attached to:", c.Target.Name)
}

func (c *SpinComponent) Destroy() {
	fmt.Println("SpinComponent detached from:", c.Target.Name)
}

func main() {
	violet.RegisterService("CoinService", &CoinService{})
	violet.RegisterComponent("SpinningCoin", func(inst *rbx.Instance) any {
		return &SpinComponent{Target: inst}
	})
	violet.Start()
}
