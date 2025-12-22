package main

import (
	"fmt"
	"sync"
	"time"
)
type BucketRateLimiter struct{
	
	mu sync.Mutex   //protect map
	clients map[string]*ClientBucket
    ttl time.Duration  // 5 second life of clientId
	capcity float64
	rate int 
}

type ClientBucket struct{
    tokens float64
	             //5 tokens per second
	last time.Time
	mu sync.Mutex // protects bucket
	expiresAt time.Time
}

func NewBucketRateLimitter(ttl time.Duration) *BucketRateLimiter{
	return &BucketRateLimiter{
		clients: make(map[string]*ClientBucket),
		ttl: ttl,
	}
}
// without client
// func (r *BucketRateLimiter) Allow() bool{
//     r.mu.Lock()
// 	defer r.mu.Unlock()
    
// 	timeElapsed:=time.Since(r.last)

// 	r.tokens=min(r.capcity, r.tokens + timeElapsed.Seconds()*float64(r.rate))

//     r.last=time.Now()
// 	if r.tokens>0{
// 		r.tokens-=1
// 		return true
// 	}else{
// 		return false
// 	}

// }
//with per client bucket
func (r *BucketRateLimiter) Allow( clientId string) bool{
    r.mu.Lock()
	bucket:=r.clients[clientId]
    
	if bucket==nil || time.Now().After(bucket.expiresAt){
		bucket=&ClientBucket{tokens:r.capcity,last:time.Now(), expiresAt: time.Now().Add(r.ttl)}
		r.clients[clientId]=bucket
	}
    r.mu.Unlock()



    var Allow bool
	bucket.mu.Lock()
	TimeElapse:=time.Since(bucket.last).Seconds()
    bucket.tokens=min(r.capcity, bucket.tokens + TimeElapse*float64(r.rate))
	if bucket.tokens>0{
		bucket.tokens-=1
		Allow= true
	}else{
		Allow=false
	}
	bucket.last=time.Now()
	bucket.mu.Unlock()


	if Allow{
		r.mu.Lock()
		bucket.expiresAt=time.Now().Add(r.ttl)
		r.mu.Unlock()
	}
   return Allow
}


func (r *BucketRateLimiter) backgroundClean(interval time.Duration){
	ticker:=time.NewTicker(interval)
   go func (){

	for range ticker.C{
		now:=time.Now()
		
		r.mu.Lock()
			for id, client :=range r.clients{
				if now.After(client.expiresAt){
					delete(r.clients,id)
				}
			}
      r.mu.Unlock()
	

	}
		}()
}

func main()  {
    var wg sync.WaitGroup
	rateLimitter:=NewBucketRateLimitter(5*time.Second)
	rateLimitter.backgroundClean(1*time.Minute)
    clients:=[]string{"user1", "user2","user3"}

	for _,clientId :=range clients{
		wg.Add(1)
		go func (clientId string){
			defer wg.Done()
		isAllowed:=rateLimitter.Allow(clientId)
		


      fmt.Printf("Request %v allowed nor not %v", clientId ,isAllowed)
		}(clientId)
		
	}
	wg.Wait()
	
}