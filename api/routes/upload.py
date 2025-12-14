from fastapi import APIRouter

router=APIRouter(prefix="/upload",tags=["/upload"])


@router.get("/")
async def upload_file():
    return {"upload":True}
      
@router.get("/{doc_id}")
async def get_doc(doc_id: int):
    return {"doc_id":doc_id}