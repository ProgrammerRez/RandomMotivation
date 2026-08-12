import uvicorn as uv
from fastapi import FastAPI
from routers.auth_endpoints import AuthRouter
from routers.chat_endpoints import ChatRouter
from routers.health_endpoints import HealthRouter

app = FastAPI()
app.include_router(ChatRouter)
app.include_router(AuthRouter)
app.include_router(HealthRouter)

if __name__=='__main__':
    uv.run(app=app)