package main

import (
	"fmt"
	"github.com/cillian-work/roblox-go/pkg/violet"
)

type HUDController struct{}

func (c *HUDController) OnStart() {
	coinAdded := violet.NewEvent[int]("CoinAdded")
	buyItem := violet.NewFunction[string, bool]("BuyItem")

	coinAdded.OnClient(func(amount int) {
		fmt.Println("Coins updated:", amount)
	})

	ok := buyItem.InvokeServer("GoldenSword")
	fmt.Println("Purchase ok:", ok)
}

func main() {
	violet.RegisterController("HUDController", &HUDController{})
	violet.Start()
}
