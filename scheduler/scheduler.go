package scheduler

import (
	"fmt"
	"math/rand"
)

// RandomWeeklyCron returns a random cron expression for weekly scheduling.
func RandomWeeklyCron() string {
	minute := rand.Intn(60)
	hour := rand.Intn(24)
	weekday := rand.Intn(7)
	return fmt.Sprintf("%d %d * * %d", minute, hour, weekday)
}
