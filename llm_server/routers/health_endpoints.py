import os

from dotenv import load_dotenv
from fastapi import APIRouter, status

from database.database import DB
from schemas.schemas import HealthReply

load_dotenv()

host = os.getenv("HOST", "")
port = int(os.getenv("PORT", "8000"))  
database = os.getenv("DATABASE", "")
user = os.getenv("USER", "")
password = os.getenv("PASSWORD", "")


HealthRouter = APIRouter()

@HealthRouter.get("/health", tags=['diagnostics'])
async def health():

    health_status: HealthReply = {
        "health": "good",
        "database_status": "disconnected",
        "local_offload_status": "available",
        "online_offload_status": "disconnected"
    }

    status_code = status.HTTP_200_OK

    db = DB(host, port, database, user, password)
    try:
        await db.connect()
    # Optional: Execute a lightweight query if your DB class supports it, e.g., await db.ping()
        health_status["database_status"] = "connected"
    except Exception as e:
        health_status["health"] = "bad"
        health_status["database_status"] = f"error: {str(e)}"
        status_code = status.HTTP_503_SERVICE_UNAVAILABLE
    
    finally:
        try:
            await db.close_connection()
        except Exception:
            pass

    # 2. Check Online LLM Configuration
    if os.getenv("GROQ_API_KEY", default="") != "":
        health_status["online_offload_status"] = "available"

    return health_status