import asyncio
import os

from dotenv import load_dotenv
from fastapi import APIRouter
from langchain_groq import ChatGroq
from langchain_ollama import ChatOllama
from schema import Query, Response

load_dotenv()


router = APIRouter()

# Step 1: Declaring the llm sessions to avoid hogging up resources
local_llm = ChatOllama(model="tinyllama:latest")

if os.getenv("GROQ_API_KEY", default="") != "":
    online_llm = ChatGroq(model='llama-3.1-8b-instant',
    api=os.getenv("GROQ_API_KEY", default=""))



# Step 2 : Defining the Endpoints

# 1. Local Endpoint 
@router.post("/local_chat/", tags=['chat_session'])
async def local_chat(query: Query) -> Response:
    result = await local_llm.ainvoke(query.query)
    response = Response(**{  # noqa: PIE804
                        "content":result.content, 
                        "tokens":result.usage_metadata['total_tokens']
                        })
    return response

# 2. Online Endpoint
@router.post("/online_chat", tags=['chat_session'])
async def online_chat(query: Query) -> Response:
    result = await online_llm.ainvoke(query.query)
    response = Response(**{  # noqa: PIE804
                        "content":result.content, 
                        "tokens":result.usage_metadata['total_tokens']
                        })
    
    return response



if __name__=='__main__':
    test_query = Query(**{"query":"Hello"})  # noqa: PIE804
    print(asyncio.run(local_chat(test_query)))