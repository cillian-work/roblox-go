package shared

import "math"

func WaveHeight(x, z, t float64) float64 {
	w1 := math.Sin(x*0.45+t*1.8) * 1.4
	w2 := math.Cos(z*0.35-t*1.2) * 1.1
	w3 := math.Sin((x+z)*0.25+t) * 0.6
	return w1 + w2 + w3
}

func SmoothStep(edge0, edge1, x float64) float64 {
	t := (x - edge0) / (edge1 - edge0)
	if t < 0 {
		t = 0
	} else if t > 1 {
		t = 1
	}
	return t * t * (3 - 2*t)
}

func Normalize01(val, minVal, maxVal float64) float64 {
	t := (val - minVal) / (maxVal - minVal)
	if t < 0 {
		return 0
	}
	if t > 1 {
		return 1
	}
	return t
}
