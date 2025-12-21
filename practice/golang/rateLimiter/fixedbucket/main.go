package main

import (
	"fmt"
	"sync"
	"time"
)

type rateLimiter struct {
	Counter uint64
	Window time.Duration
	Capacity uint64
	mu sync.Mutex
	last time.Time

}

func NewRateLimiter(window time.Duration, capacity uint64) *rateLimiter{
	return&rateLimiter{
	 Window: window,
	 Capacity: capacity,
	 last:time.Now(),
	}
}

func (r *rateLimiter) allow() bool{
r.mu.Lock()
defer r.mu.Unlock()


if time.Since(r.last)>=r.Window{
r.Counter=0
r.last=time.Now()
}


if r.Counter<r.Capacity{
	r.Counter+=1
	return true

}else{
	return false
}
}


func main(){
	ratelimitter:=NewRateLimiter(1*time.Hour,3)


	for i:=range 5{
		func (i int){
        allowed:=ratelimitter.allow()
		fmt.Println(allowed, "called accpetd or rejected: ",i)
		}(i)
       
	}
	

}