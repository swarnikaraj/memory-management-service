from fastapi import APIRouter
from models.search import SearchRequest, SearchResponse

router=APIRouter(prefix="/search",tags=["Search"])


@router.get("/", response_model=SearchResponse)
async def search_doc(payload:SearchRequest):
    return SearchResponse(
        query=payload.query,
        response="This is final response",
        context=[ "context chunk 1",
            "context chunk 2"]
    )