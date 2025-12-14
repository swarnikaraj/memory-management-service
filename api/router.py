from fastapi import APIRouter
from api.routes.search import router as search_router
from api.routes.upload import router as upload_router
from api.routes.metrics import router as metrics_router

api_router=APIRouter(prefix="/api/v1")
api_router.include_router(search_router)
api_router.include_router(upload_router)
api_router.include_router(metrics_router)