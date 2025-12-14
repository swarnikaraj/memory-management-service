

from core.rate_limiter import RateLimitter
from fastapi import Request
from fastapi.responses import JSONResponse

from core.config import settings
rate_limitter=RateLimitter(rate=settings.rate_limit,capacity=settings.capacity)

async def rate_limit_middleware(request:Request,call_next):
    

    allowed=await rate_limitter.allow()

    if not allowed:
        return JSONResponse(status_code=429,content={"msg":"limit exceeded"})
    
    response=await call_next(request)
    return response
    