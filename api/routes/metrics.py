from fastapi import APIRouter


router=APIRouter(prefix="/metrics",tags=["Metrics"])

@router.get("/")
async def get_topk():
    return ["item1", "item2","item3","item4","item5"]