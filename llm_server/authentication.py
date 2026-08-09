import asyncio
import os
from datetime import datetime, timedelta, timezone

import jwt
from database import add_user_data, user_exists
from dotenv import load_dotenv
from fastapi import APIRouter, Depends, HTTPException
from fastapi.security import OAuth2PasswordBearer, OAuth2PasswordRequestForm
from schema import Token, User, UserData

load_dotenv(".env")

# Loading Environment Variables
SECRET_KEY = os.getenv("SECRET_KEY", "")
ALGORITHM = os.getenv("ALGORITHM","")
ACCESS_TOKEN_MINUTES = int(os.getenv("ACCESS_TOKEN_MINUTES",30))

# Starting the Router
router = APIRouter()

# Setting up the password bearer on the login url
oauth_2_schema = OAuth2PasswordBearer(tokenUrl='login')

# Creates tokens for users
async def create_tokens(data: User) -> Token:

    to_encode = data.model_dump()

    expire = datetime.now(timezone.utc) + timedelta(minutes=ACCESS_TOKEN_MINUTES)
    print(expire)
    print(datetime.now(timezone.utc))

    to_encode["exp"] = int(expire.timestamp())
    print(datetime.now(timezone.utc).timestamp())
    print(to_encode['exp'])



    encoded_token = jwt.encode(to_encode, SECRET_KEY, ALGORITHM)
    
    await add_user_data(UserData(
        username = data.username,
        expires_at = expire,
        token = encoded_token
    ))

    return {
        "access_token":encoded_token,
        "expiry": expire
        }

# Verifies tokens for users
async def verify_tokens(token: str = Depends(oauth_2_schema)):
    try: 
        payload = jwt.decode(token, SECRET_KEY, ALGORITHM)
        return payload
    except Exception as e:
        raise HTTPException(status_code=401, detail="Invalid Token: " + e)


# Login endpoint used to verify users
@router.post("/login", tags=['authentication'])
async def login(user: OAuth2PasswordRequestForm = Depends()):
    
    exists = await user_exists(User(username=user.username))

    if exists:
        token = await create_tokens(User(username=user.username))
        return {
            "access_token": token['access_token'],
            "token_type": "bearer"
        }
    else:
        raise HTTPException(status_code=403, detail="Unidentified Request")


if __name__=='__main__':
    test_user = User(username="test_user")
    data = asyncio.run(login(OAuth2PasswordRequestForm(username='user1', password='')))

    # print(asyncio.run(verify_tokens(data['access_token'])))
