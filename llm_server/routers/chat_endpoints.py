import os

from dotenv import load_dotenv
from fastapi import APIRouter, Depends
from langchain_groq import ChatGroq
from langchain_ollama import ChatOllama
from schemas.schemas import Query, Response
from services.auth import verify_tokens

load_dotenv()

LOCAL_MODEL: str = os.getenv("LOCAL_MODEL", "")
ONLINE_MODEL: str = os.getenv("ONLINE_MODEL", "")

ChatRouter = APIRouter()

# Step 1: Declaring the llm sessions to avoid hogging up resources
local_llm = ChatOllama(model=LOCAL_MODEL)

if os.getenv("GROQ_API_KEY", default="") != "":
    online_llm = ChatGroq(model=ONLINE_MODEL,
    api_key=os.getenv("GROQ_API_KEY", default=""))



# Step 2 : Defining the Endpoints

# 1. Local Endpoint 
@ChatRouter.post("/local_chat", tags=['chat_session'])
async def local_chat(query: Query, username:str = Depends(verify_tokens)) -> Response:
    result = await local_llm.ainvoke(query.query)
    response = Response(**{  # noqa: PIE804
                        "content":result.content, 
                        "tokens":result.usage_metadata['total_tokens']
                        })
    return response

# 2. Online Endpoint 
@ChatRouter.post("/online_chat", tags=['chat_session'])
async def online_chat(query: Query, username:str = Depends(verify_tokens)) -> Response:
    if online_llm:
        result = await online_llm.ainvoke(query.query)
        response = Response(**{  # noqa: PIE804
                            "content":result.content, 
                            "tokens":result.usage_metadata['total_tokens']
                            })
    return response

