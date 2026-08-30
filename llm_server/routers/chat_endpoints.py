from ast import Tuple
import os

from dotenv import load_dotenv
from fastapi import APIRouter, Depends, HTTPException
from langchain_groq import ChatGroq
from langchain_ollama import ChatOllama
from schemas.schemas import Query, Response, ModelChange, AvailModels
from services.auth import verify_tokens

load_dotenv()

LOCAL_MODEL: str = os.getenv("LOCAL_MODEL", "")
ONLINE_MODEL: str = os.getenv("ONLINE_MODEL", "")

ChatRouter = APIRouter()

current_models: dict = {}


# Step 1: Declaring the llm sessions to avoid hogging up resources
current_models['local_llm'] = ChatOllama(model=LOCAL_MODEL)

GROQ_KEY: str = os.getenv("GROQ_API_KEY", default="")
if  GROQ_KEY != "":
    current_models['online_llm'] = ChatGroq(model=ONLINE_MODEL,
    api_key=GROQ_KEY)


@ChatRouter.post("/available_models", tags=['model_change'])
async def get_available_models_list(username: str = Depends(verify_tokens)) -> AvailModels:
    if current_models['local_llm']:
        llm_list = current_models['local_llm']._client.list()
        local_list= [model_obj.model for item in llm_list for model_obj in item[1]]
    
    if current_models['online_llm'] and GROQ_KEY != "":
        groq_list = current_models['online_llm'].client._client.models.list()
        models_list = groq_list.data

        online_list = [
            m.id for m in models_list 
            if getattr(m, 'input_modalities', None) == ['text'] 
            and getattr(m, 'output_modalities', None) == ['text']
        ]
        return {
            "local_models":local_list, 
            "online_models": online_list
            }


# Step 2 : Defining the Endpoints

# 1. Local Endpoint 
@ChatRouter.post("/local_chat", tags=['chat_session'])
async def local_chat(query: Query, username:str = Depends(verify_tokens)) -> Response:
    result = await current_models['local_llm'].ainvoke(query.query)
    response = Response(**{  # noqa: PIE804
                        "content":result.content, 
                        "tokens":result.usage_metadata['total_tokens']
                        })
    return response

# 2. Online Endpoint 
@ChatRouter.post("/online_chat", tags=['chat_session'])
async def online_chat(query: Query, username:str = Depends(verify_tokens)) -> Response:
    if current_models['online_llm']:
        result = await current_models['online_llm'].ainvoke(query.query)
        response = Response(**{  # noqa: PIE804
                            "content":result.content, 
                            "tokens":result.usage_metadata['total_tokens']
                            })
    return response

# 3.Model Change Endpoint 
@ChatRouter.post("/change_model", tags=['model_change'])
async def model_change(request: ModelChange, username: str = Depends(verify_tokens)) -> str :
    avail_models= await get_available_models_list(username=username)
    ollama_models = avail_models.get("local_models",[])
    groq_models = avail_models.get("online_models",[])
    
    if request.offload == "online":
        if os.getenv("GROQ_API_KEY", default="") != "" and request.model in groq_models:
            current_models['online_llm'] = ChatGroq(model=request.model,
            api_key=os.getenv("GROQ_API_KEY", default=""))
            return f"Model Change Sucessful: {request.model}"
        raise HTTPException(status_code=404, detail=f"Model Not Found. Available online models: {groq_models}")
    
    elif request.offload == "local":
        if request.model in ollama_models:
            current_models['local_llm'] = ChatOllama(model=LOCAL_MODEL)
            return f"Model Change Sucessful: {request.model}"
        raise HTTPException(status_code=404, detail=f"Model Not Found. Available online models: {ollama_models}")

    raise HTTPException(status_code=404, detail=f"Model Not Found. Here are the available models: {suggesstions}")
