# import threading
import time
import asyncio
class RateLimitter:
    def __init__(self, rate, capacity):
        self.rate=rate
        self.capacity=capacity
        self.tokens=float(capacity)
        self.last=time.monotonic()
        self.lock=asyncio.Lock()
    
    async def allow(self):
        async with self.lock:
            now=time.monotonic()
            elapsed=now-self.last
            self.tokens+=self.rate*elapsed
            self.tokens=min(self.capacity,
            self.tokens + self.rate*elapsed)
            self.last=now
        # check if the request can be allowed
            if self.tokens>=1:
                self.tokens-=1
                return True
            return False    
          
       