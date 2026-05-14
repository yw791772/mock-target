package scheduler

import (
	"crypto/rand"
	"fmt"
	"math/big"
)

// RandomWeeklyCron returns a random cron expression for weekly scheduling.
func RandomWeeklyCron() string {
	minute, err := rand.Int(rand.Reader, big.NewInt(60))
	if err != nil {
		panic(err)
	}
	hour, err := rand.Int(rand.Reader, big.NewInt(24))
	if err != nil {
		panic(err)
	}
	weekday, err := rand.Int(rand.Reader, big.NewInt(7))
	if err != nil {
		panic(err)
	}
	return fmt.Sprintf("%d %d * * %d", minute.Int64(), hour.Int64(), weekday.Int64())
}
