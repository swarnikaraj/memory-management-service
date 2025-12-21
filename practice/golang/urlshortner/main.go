package main

import (
	"fmt"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

type Entry struct {
	longUrl string
	expiresAt time.Time

}

type URLShorter struct {
	store map[string]Entry
	id uint64
	ttl time.Duration
	mu sync.RWMutex
}

func encodeBase62(num uint64) string{

	var chars string="mnopqraijk34567lstwxyzABCDEFGHIZKLMNOPbcdefghQRSTWXYZ1289"

	result:=""

	if num==0{
		result=string(chars[0])

	}

	for num>0{
	
		index:=num%uint64(len(chars))
		result=string(chars[index])+result
		num/=uint64(len(chars))

	}

	return result

}

func (u *URLShorter) Shorten(longurl string)string{
   id:=atomic.AddUint64(&u.id,1)
   code:=encodeBase62(id)
   

   expiresAt:=time.Now().Add(u.ttl)

   u.mu.Lock()

   u.store[code]=Entry{expiresAt: expiresAt, longUrl: longurl}
   u.mu.Unlock()

  return "https://short.com/" + code
}
//short url:= https://short.com/cbdchsdj

func (u *URLShorter) resolve(shorturl string) (string ,bool) {
     code:=shorturl[strings.LastIndex(shorturl,"/")+1:]

	
	  u.mu.RLock()
	  entry,ok:=u.store[code]
	  u.mu.RUnlock()

	  if !ok{
		return "",false
	  }
       result:=entry.longUrl
	   //update expiry if  lazy cleanup
	//    if time.Now().After(entry.expiresAt){
	// 	  u.mu.Lock()
    //       delete(u.store,code)
	// 	  u.mu.Unlock()

	// 	  return "",false

	//    }
	  u.mu.Lock()
      u.store[code]=Entry{longUrl: entry.longUrl, expiresAt: time.Now().Add(u.ttl)}
	  u.mu.Unlock()
	 return result,true
}
func  NewUrlShorter(ttl time.Duration) *URLShorter{
	return &URLShorter{
        ttl:ttl*time.Hour,
		store:make(map[string]Entry),
	}
	
}

func (u *URLShorter) startCleanup(interval time.Duration){
	ticker:=time.NewTicker(interval)

	go func(){
		now:=time.Now()
		for range ticker.C{
            u.mu.Lock()
			for code,entry:= range u.store{
               if now.After(entry.expiresAt){
				delete(u.store,code)
			   }

			}
			u.mu.Unlock()
		}

	}()

}

func (u *URLShorter) redirectHandler( w http.ResponseWriter, r *http.Request){
    shorturl:=r.URL.Path
	longUrl,exist:=u.resolve(shorturl)
	if !exist{
		http.NotFound(w,r)
		return
	}
	http.Redirect(w,r,longUrl,http.StatusFound)

}
func main(){
	shortener := NewUrlShorter(5)

	shorturl:=shortener.Shorten("http://some-really-long-url.com/?some=somequery")

	fmt.Println(shorturl)

	if longul,ok:=shortener.resolve(shorturl);ok{
    fmt.Println(longul)
	}
	shortener.startCleanup(1*time.Minute)

   http.HandleFunc("/",shortener.redirectHandler)
	http.ListenAndServe(":8080",nil)
	
	

}