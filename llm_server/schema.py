from pydantic import BaseModel


# 1. LLM Query
class Query(BaseModel):
    query: str


# 2. LLM Response
class Response(BaseModel):
    content: str
    tokens: int

