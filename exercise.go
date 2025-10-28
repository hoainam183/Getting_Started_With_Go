package main

import (
	"fmt"
	"math"
)

func Sqrt(x float64) float64 {
	z := 1.0
	for i := 0; i < 1000; i++ {
		prev := z
		z -= (z*z - x) / (2 * z)
		if math.Abs(z-prev) < 1e-9 {
			break
		}
	}
	return z
}

func main() {
	fmt.Println(Sqrt(2))
}
