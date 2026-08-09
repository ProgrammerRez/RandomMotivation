
from pydantic import BaseModel


# 1. LLM Query
class Query(BaseModel):
    query: str


# 2. LLM Response
class Response(BaseModel):
    content: str
    tokens: int


# 3. User Data
class User(BaseModel):
    username: str
    email: str 

# 4. Token
class Token(BaseModel):
    access_token: str
    token_type: str