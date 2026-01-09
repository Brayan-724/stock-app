package backend

import "math"

func LogBase(base, x float64) float64 {
	return math.Log(x) / math.Log(base)
}
