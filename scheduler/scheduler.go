package scheduler

import (
	"crypto/rand"
	"fmt"
	"math/big"
)

// RandomWeeklyCron returns a random cron expression for weekly scheduling.
func RandomWeeklyCron() string {
	minute, _ := rand.Int(rand.Reader, big.NewInt(60))
	hour, _ := rand.Int(rand.Reader, big.NewInt(24))
	weekday, _ := rand.Int(rand.Reader, big.NewInt(7))
	return fmt.Sprintf("%d %d * * %d", minute.Int64(), hour.Int64(), weekday.Int64())
}
