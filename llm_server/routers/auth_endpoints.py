import os

from database.database import DB
from dotenv import load_dotenv
from fastapi import APIRouter, HTTPException
from schemas.schemas import Token, UserData, UserSignIn, UserTokenData
from services.auth import create_token, verify_email, verify_string

# Loading System Variables
load_dotenv()

host = os.getenv("HOST","")
port = int(os.getenv("PORT",""))
database = os.getenv("DATABASE","")
user = os.getenv("USER","")
password = os.getenv("PASSWORD","")

# Setting up auth router
AuthRouter = APIRouter()

# Setting up Database
db = DB(host, port, database, user, password)

# Sign up endpoint
@AuthRouter.post("/signup", tags=['authentication'])
async def signup(data: UserData) -> bool:
    try:
    # Connecting to the database
        await db.connect()

        if not (
                verify_string(data['username']) and 
                verify_email(data['email']) and 
                verify_string(data['password_hash'])
                ):

            raise HTTPException(status_code=403, detail="Bad Field Input")

        existing_user = await db.find_users(data['email'])
        if existing_user:
            raise HTTPException(status_code=409, detail="Already have an account")
        
        _ = await db.add_user_data(data)

    finally:
        await db.close_connection()
    
    return True



# Login Endpoint 
@AuthRouter.post("/login", tags=['authentication'])
async def login(data: UserSignIn) -> Token | None:
    try:
        # Connecting to the database
        await db.connect()

        if not(
            verify_email(data['email']) and 
            verify_string(data['password_hash'])
            ):

            raise HTTPException(status_code=403, detail="Bad Field Input")
        
        stored_data = await db.find_users(data['email'])
        password = data['password_hash'].strip()

        if not stored_data or password != stored_data[3]:
            raise HTTPException(status_code=401, detail="Invalid Credentials")
        
        access_token = create_token(data=UserTokenData({"email":stored_data[2]}))
        return Token(**{"access_token": access_token, "token_type": "bearer"})  # noqa: PIE804

    except Exception as e:
        print(e)
    
    finally:
        await db.close_connection()
    
    return None 



# Find Users Endpoint
@AuthRouter.post("/find_users", tags=['authentication'])
async def find_users(data: UserSignIn) -> UserData | None:
    try:
        # Connecting to the database
        await db.connect()

        print(data)
        if not(
            verify_email(data['email']) and 
            verify_string(data['password_hash'])
            ):

            raise HTTPException(status_code=403, detail="Bad Field Input")
        
        stored_data = await db.find_users(data['email'])
        password = data['password_hash'].strip()

        if not stored_data or password != stored_data[3]:
            raise HTTPException(status_code=401, detail="Invalid Credentials")
        
        return {
            "username": stored_data[1],
            "email": stored_data[2],
            "password_hash": stored_data[3],
            "created_at": stored_data[4],
            "updated_at": stored_data[5]
            }

    finally:
        await db.close_connection()
    
    return None
