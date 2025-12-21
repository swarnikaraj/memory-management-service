package main

import (
	"fmt"
	"sync"
	"time"
)


type SlidingWindow struct{
	Mu sync.Mutex
	Timestamps []time.Time
	WindowSize time.Duration
    Capcity int
}

func NewSlidingWindow(capacity int,windowsize time.Duration) *SlidingWindow{
  return&SlidingWindow{
    Timestamps: make([]time.Time, 0),
	WindowSize: windowsize,
	Capcity: capacity,
  }
}
func (s *SlidingWindow) Allow() bool{
      s.Mu.Lock()
     defer s.Mu.Unlock()
      now:=time.Now()
	  cutoff:=now.Add(-s.WindowSize)
	idx:=0
		for _,ts:=range s.Timestamps{
			if ts.After(cutoff){
              s.Timestamps[idx]=ts
			  idx++
			}
			
		}
		s.Timestamps=s.Timestamps[:idx]
	 
	if len(s.Timestamps)<s.Capcity{
       s.Timestamps = append(s.Timestamps, now)
	   return true
	}else{
		return false
	}
  
}
func main(){
var wg sync.WaitGroup
  ratelimmiter:=NewSlidingWindow(8,1*time.Minute)
//wg.Add(1)
for i := 0; i < 10; i++ {
		wg.Add(1)
		go func (i int){
			defer wg.Done()
       isAllowed:=ratelimmiter.Allow()
	   fmt.Println("is allowed or reject  request number: ", i, isAllowed)
		}(i)
	}
wg.Wait()
}