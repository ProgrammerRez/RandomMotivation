import asyncio
from datetime import datetime, timedelta, timezone

import jwt
from fastapi import APIRouter, Depends, HTTPException
from fastapi.security import OAuth2PasswordBearer
from schema import Token, User

SECRET_KEY = "68ecc2c2f3535928e6ff17b4a96046e80b56a06b8baba45ee2d967a247611f76"
ALGORITHM = "HS256"
ACCESS_TOKEN_MINUTES = 30

router = APIRouter()

db = {}

oauth_2_schema = OAuth2PasswordBearer(tokenUrl='login')

async def create_tokens(data: User) -> Token:

    to_encode = dict(data.model_dump())

    expire = datetime.now(timezone.utc) + timedelta(minutes=ACCESS_TOKEN_MINUTES)

    to_encode["exp"] = expire

    return {
        "access_token":jwt.encode(to_encode, SECRET_KEY, ALGORITHM),
        "token_type": "bearer"
        }


async def verify_tokens(token: str = Depends(oauth_2_schema)):
    try: 
        payload = jwt.decode(token, SECRET_KEY, ALGORITHM)
        return payload
    except Exception as e:
        raise HTTPException(status_code=401, detail="Invalid Token: " + e)


@router.post("/login", tags=['authentication'])
async def login(user: User):
    
    if user.email in db:
        token = await create_tokens(user)
        return {
            "access_token": token,
            "token_type": "bearer"       
        }
    else:
        raise HTTPException(status_code=403, detail="Unidentified Request")


if __name__=='__main__':
    test_user = User(username="user", email="email")
    print(dict(test_user.model_dump()))

    print(asyncio.run(create_tokens(test_user)))
