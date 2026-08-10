import os
from datetime import datetime, timedelta, timezone

import jwt
from fastapi import Depends, HTTPException
from fastapi.security import OAuth2PasswordBearer
from schemas.schemas import UserTokenData

SECRET_KEY = os.getenv("SECRET_KEY", "your-super-secret-key-change-this")
ALGORITHM = os.getenv("ALGORITHM", "HS256")

# OAUTH scheme
oauth2scheme = OAuth2PasswordBearer(tokenUrl="/login")


# Utility Function for Verifying Incoming string data
def verify_string(string: str):
    return string.strip() != ""

def verify_email(email: str) -> bool:
    cleaned = email.strip()
    return bool(cleaned and "@" in cleaned and cleaned.endswith(".com"))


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
    