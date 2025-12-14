// You can edit this code!
// Click here and start typing.
package main

import (
	"fmt"
	"sync"
	"time"
)

type RateLimiter struct {
	capacity int
	tokens   float64
	rate     float64
	mu       sync.Mutex
	last     time.Time
}

func NewrateLimiter(rate float64, capacity int) *RateLimiter {
	return &RateLimiter{
		capacity: capacity,
		rate:     rate,
		tokens:   float64(capacity),
		last:     time.Now(),
	}

}

func (rl *RateLimiter) Allow() bool {

	rl.mu.Lock()
	defer rl.mu.Unlock()

	//
	now := time.Now()
	elapsed := now.Sub(rl.last).Seconds()

	rl.tokens += rl.rate * elapsed
	if rl.tokens > float64(rl.capacity) {
		rl.tokens = float64(rl.capacity)
	}
	if rl.tokens >= 1 {
		rl.tokens -= 1
		return true
	}
	return false
}

func main() {
	rl := NewrateLimiter(5, 10)
	for i := 0; i <= 20; i++ {

		if rl.Allow() {
			fmt.Println("Alllow", i, time.Now())
		} else {
			fmt.Println("notAllow", i, time.Now())

		}
		time.Sleep(100 * time.Millisecond)

	}

	fmt.Println("Hello, 世界")
}
