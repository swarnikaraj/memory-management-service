import uvicorn
from fastapi import FastAPI
from api.middleware.rate_limiter import rate_limit_middleware
from fastapi.middleware.cors import CORSMiddleware
from  core.cors import (CORS_ALLOW_ORIGINS ,CORS_ALLOW_METHODS ,CORS_ALLOW_HEADERS ,CORS_ALLOW_CREDENTIALS, )
from api.router import api_router

app=FastAPI(
    title="Memory Management Service",
    description="API for vector-based memory",
    version="1.0.0",
    docs_url="/api/docs",
    redoc_url="/api/redoc",
    openapi_url="/api/openapi.json",
)
app.middleware("http")(rate_limit_middleware)
app.add_middleware(
    CORSMiddleware,
    allow_origins=CORS_ALLOW_ORIGINS,
    allow_credentials=CORS_ALLOW_CREDENTIALS,
    allow_headers=CORS_ALLOW_HEADERS,
    allow_methods=CORS_ALLOW_METHODS
)
app.include_router(api_router)

@app.get("/")
def health_check():
    return {"status":"ok"}


if __name__=="__main__":
    uvicorn.run("main:app",host="0.0.0.0",port=8000, reload=True)


    
