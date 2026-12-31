package shared

import "math"

func Clamp(v, min, max float64) float64 {
	return math.Max(min, math.Min(max, v))
}

func Greeting(name string) string {
	return "Welcome, " + name + "!"
}
