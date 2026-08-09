from datetime import datetime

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

# 4. Token
class Token(BaseModel):
    access_token: str
    token_type: str

# 5. User Data Table Schema
class UserData(BaseModel):
    username: str
    expires_at: datetime
    token: str