import os
from datetime import datetime, timedelta, timezone

import jwt
from database import DB
from dotenv import load_dotenv
from fastapi import APIRouter, Depends, HTTPException
from fastapi.security import OAuth2PasswordBearer
from schema import Token, UserData, UserSignIn, UserTokenData

# Loading System Variables
load_dotenv()

host = os.getenv("HOST","")
port = int(os.getenv("PORT",""))
database = os.getenv("DATABASE","")
user = os.getenv("USER","")
password = os.getenv("PASSWORD","")


SECRET_KEY = os.getenv("SECRET_KEY", "your-super-secret-key-change-this")
ALGORITHM = "HS256"

# OAUTH scheme
oauth2scheme = OAuth2PasswordBearer(tokenUrl="/login")

# Connecting the Database
db = DB(host, port, database, user, password)

# Setting up the router
auth_router = APIRouter()

# Utility Function for Verifying Incoming string data
def verify_string(string: str):
    return string.strip() != ""

def verify_email(email: str) -> bool:
    cleaned = email.strip()
    return bool(cleaned and "@" in cleaned and cleaned.endswith(".com"))

# Sign up endpoint
@auth_router.post("/signup", tags=['authenticaion'])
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
@auth_router.post("/login", tags=['authentication'])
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
        return Token(**{"access_token": access_token, "token_type": "bearer"})

    finally:
        await db.close_connection()
    
    return None



# Token Creation
def create_token(data: UserTokenData, expires: timedelta = timedelta(days=1)):
    to_encode = data
    expire = datetime.now(timezone.utc) + expires
    to_encode.update({"exp": expire})
    return jwt.encode(to_encode, SECRET_KEY, algorithm=ALGORITHM)

# Token Verification
async def verify_tokens(token: str = Depends(oauth2scheme)) -> str | None:
    try:
        payload = jwt.decode(token, SECRET_KEY, algorithms=[ALGORITHM])
        email: str = payload.get("email")
        if email is None or not verify_email(email):
            return 
        return email
    except jwt.PyJWTError:
        raise HTTPException(status_code=401, detail="Token Verification failed or expired")
    