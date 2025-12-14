from pydantic import BaseModel
from typing import List, Optional

class SearchRequest(BaseModel):
    query :str
    doc_id:Optional[str]=None



class SearchResponse(BaseModel):
    query:str
    context:List[str]
    result: str