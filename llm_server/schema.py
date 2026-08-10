from datetime import datetime
from typing import TypedDict, Optional

from pydantic import BaseModel


# LLM Query
class Query(BaseModel):
    query: str


# LLM Response
class Response(BaseModel):
    content: str
    tokens: int


# User Data Table Schema
class UserData(TypedDict):
    username: str
    email: str
    password_hash : str
    created_at: Optional[datetime]
    updated_at: Optional[datetime]