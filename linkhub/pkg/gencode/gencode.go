package gencode

import (
	"math/rand/v2"
)

const alphapet = "qwertyuiopasdfghjklzxcvbnm1234567890"

func Generate(n int) string {
	var result = make([]byte, n)

	for i := 0; i < n; i++ {
		result[i] = alphapet[rand.IntN(len(alphapet))]
	}
	return string(result)
}
