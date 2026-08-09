import os

import uvicorn as uv
from authentication import router as login_router
from authentication import verify_tokens
from dotenv import load_dotenv
from fastapi import APIRouter, Depends, FastAPI
from langchain_groq import ChatGroq
from langchain_ollama import ChatOllama
from schema import Query, Response

load_dotenv()


router = APIRouter()

# Step 1: Declaring the llm sessions to avoid hogging up resources
local_llm = ChatOllama(model="tinyllama:latest")

if os.getenv("GROQ_API_KEY", default="") != "":
    online_llm = ChatGroq(model='llama-3.1-8b-instant',
    api_key=os.getenv("GROQ_API_KEY", default=""))



# Step 2 : Defining the Endpoints

# 1. Local Endpoint 
@router.post("/local_chat/", tags=['chat_session'])
async def local_chat(query: Query, user=Depends(verify_tokens)) -> Response:
    result = await local_llm.ainvoke(query.query)
    response = Response(**{  # noqa: PIE804
                        "content":result.content, 
                        "tokens":result.usage_metadata['total_tokens']
                        })
    return response

# 2. Online Endpoint (# TODO: Add a way to include API Key)
@router.post("/online_chat", tags=['chat_session'], )
async def online_chat(query: Query, user=Depends(verify_tokens)) -> Response:
    result = await online_llm.ainvoke(query.query)
    response = Response(**{  # noqa: PIE804
                        "content":result.content, 
                        "tokens":result.usage_metadata['total_tokens']
                        })
    
    return response



if __name__=='__main__':
    
    app = FastAPI()
    app.include_router(router)
    app.include_router(login_router)
    uv.run(app=app)