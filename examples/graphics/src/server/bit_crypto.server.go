package main

import (
	"fmt"
)

const (
	FlagNone     = 0
	FlagCanMove  = 1 << 0
	FlagCanJump  = 1 << 1
	FlagCanBuild = 1 << 2
	FlagAdmin    = 1 << 3
	FlagGodMode  = 1 << 4
)

func HasFlag(mask, flag int) bool {
	return (mask & flag) != 0
}

func ToggleFlag(mask, flag int) int {
	return mask ^ flag
}

func ClearFlag(mask, flag int) int {
	return mask &^ flag
}

func PackRGBA(r, g, b, a int) int {
	return ((r & 0xFF) << 24) | ((g & 0xFF) << 16) | ((b & 0xFF) << 8) | (a & 0xFF)
}

func UnpackRGBA(packed int) (r int, g int, b int, a int) {
	r = (packed >> 24) & 0xFF
	g = (packed >> 16) & 0xFF
	b = (packed >> 8) & 0xFF
	a = packed & 0xFF
	return
}

func XorShift32(state int) int {
	x := state
	x ^= x << 13
	x ^= x >> 17
	x ^= x << 5
	return x & 0x7FFFFFFF
}

func HashString(s string) int {
	h := 2166136261
	for _, r := range s {
		h ^= int(r)
		h = (h * 16777619) & 0x7FFFFFFF
	}
	return h
}

func main() {

	perms := FlagCanMove | FlagCanJump | FlagCanBuild
	fmt.Println("[BitTest] initial CanBuild:", HasFlag(perms, FlagCanBuild), "Admin:", HasFlag(perms, FlagAdmin))

	perms = ToggleFlag(perms, FlagAdmin)
	fmt.Println("[BitTest] after toggle Admin:", HasFlag(perms, FlagAdmin))

	perms = ClearFlag(perms, FlagCanBuild)
	fmt.Println("[BitTest] after clear CanBuild:", HasFlag(perms, FlagCanBuild))

	packed := PackRGBA(80, 210, 255, 255)
	r, g, b, a := UnpackRGBA(packed)
	fmt.Printf("[BitTest] PackRGBA -> %d | Unpack -> (%d, %d, %d, %d)\n", packed, r, g, b, a)

	seed := 1337
	seq := []int{}
	for range 5 {
		seed = XorShift32(seed)
		seq = append(seq, seed)
	}
	fmt.Println("[BitTest] XorShift32:", seq[0], seq[1], seq[2], seq[3], seq[4])

	fmt.Println("[BitTest] Hash('roblox-go'):", HashString("roblox-go"))
}
