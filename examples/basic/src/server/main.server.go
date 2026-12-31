package main

import (
	"fmt"
	"github.com/cillian-work/roblox-go/pkg/rbx"
)

type PlayerData struct {
	Name  string
	Score int
}

func (p *PlayerData) AddScore(points int) int {
	p.Score += points
	return p.Score
}

func worker(label string) {
	rbx.Wait(0.5)
	fmt.Println("background task:", label)
}

func main() {
	fmt.Println("roblox-go server started!")

	p := &PlayerData{Name: "Builder", Score: 10}
	p.AddScore(25)
	fmt.Println(p.Name, "score:", p.Score)

	part := rbx.NewInstance("Part")
	part.Name = "GoPart"
	part.Parent = &rbx.Workspace.Instance

	players := rbx.GetService("Players")
	fmt.Println("Players service:", players.Name)

	go worker("init-map")

	scores := []int{10, 20, 30}
	scores = append(scores, 40)
	for i, s := range scores {
		fmt.Println(i, s)
	}
}
