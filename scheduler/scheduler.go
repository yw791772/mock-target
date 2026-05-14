package scheduler

import (
	"crypto/rand"
	"fmt"
	"math/big"
)

// RandomWeeklyCron returns a random cron expression for weekly scheduling.
func RandomWeeklyCron() string {
	minute := cryptoRandIntn(60)
	hour := cryptoRandIntn(24)
	weekday := cryptoRandIntn(7)
	return fmt.Sprintf("%d %d * * %d", minute, hour, weekday)
}

// cryptoRandIntn returns a cryptographically secure random integer in [0, max).
func cryptoRandIntn(max int64) int64 {
	n, err := rand.Int(rand.Reader, big.NewInt(max))
	if err != nil {
		return 0 // Safe fallback - 0 is valid for minute, hour, and weekday
	}
	return n.Int64()
}
