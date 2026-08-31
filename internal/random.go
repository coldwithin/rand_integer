package internal

import (
	"math/rand"
)

func Rand(n int) int {
	if n <= 0 {
		return 0
	}

	return rand.Intn(n)
}
