import uvicorn as uv
from fastapi import FastAPI
from routers.auth_endpoints import AuthRouter
from routers.chat_endpoints import ChatRouter

app = FastAPI()
app.include_router(ChatRouter)
app.include_router(AuthRouter)

if __name__=='__main__':
    uv.run(app=app)