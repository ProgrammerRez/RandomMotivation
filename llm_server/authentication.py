import asyncio
from datetime import datetime, timedelta, timezone

import jwt
from database import add_user_data, init_database, user_exists
from fastapi import APIRouter, Depends, HTTPException
from fastapi.security import OAuth2PasswordBearer, OAuth2PasswordRequestForm
from schema import Token, User, UserData

SECRET_KEY = "68ecc2c2f3535928e6ff17b4a96046e80b56a06b8baba45ee2d967a247611f76"
ALGORITHM = "HS256"
ACCESS_TOKEN_MINUTES = 30

router = APIRouter()

conn, cursor = init_database()

oauth_2_schema = OAuth2PasswordBearer(tokenUrl='login')

async def create_tokens(data: User) -> Token:

    to_encode = dict(data.model_dump(mode='json'))

    expire = datetime.now(timezone.utc) + timedelta(minutes=ACCESS_TOKEN_MINUTES)

    to_encode["exp"] = int(expire.timestamp())

    encoded_token = jwt.encode(to_encode, SECRET_KEY, ALGORITHM)
    
    await add_user_data(UserData(
        username = data.username,
        expires_at = expire,
        token = encoded_token
    ), cursor, conn)

    return {
        "access_token":encoded_token,
        "expiry": expire
        }


async def verify_tokens(token: str = Depends(oauth_2_schema)):
    try: 
        payload = jwt.decode(token, SECRET_KEY, ALGORITHM)
        return payload
    except Exception as e:
        raise HTTPException(status_code=401, detail="Invalid Token: " + e)


@router.post("/login", tags=['authentication'])
async def login(user: OAuth2PasswordRequestForm = Depends()):
    
    exists = await user_exists(User(username=user.username), cursor)

    if exists:
        token = await create_tokens(User(username=user.username))
        return {
            "access_token": token['access_token'],
            "token_type": "bearer"
        }
    else:
        raise HTTPException(status_code=403, detail="Unidentified Request")


if __name__=='__main__':
    test_user = UserData(
        username="user1",
        email="email2",
        expires_at = datetime.now(timezone.utc),
        token="test_token 1"
    )
    print(dict(test_user.model_dump()))

    data = asyncio.run(login(OAuth2PasswordRequestForm(username='user1', password='')))

    # print(asyncio.run(verify_tokens(data['access_token'])))
