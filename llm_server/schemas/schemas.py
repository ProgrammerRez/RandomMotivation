from typing_extensions import List
from typing import Literal
from datetime import datetime
from typing import Optional, TypedDict

from pydantic import BaseModel


# Available Models
class AvailModels(BaseModel):
    local_models: List[str]
    online_models: List[str]

# Model Change
class ModelChange(BaseModel):
    model: str
    offload: Literal['online', 'local']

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

# Used for Signing In
class UserSignIn(TypedDict):
    email: str
    password_hash: str

# Used for Token Data
class UserTokenData(TypedDict):
    email: str
    exp: Optional[datetime]

# Token Object
class Token(BaseModel):
    access_token: str
    token_type: str = "bearer"

# Health Info
class HealthReply:
    health: Literal["good", "bad"]
    database_status: str
    local_offload_status: str
    online_offload_status: str