from datetime import datetime, timezone

import httpx

# Update this if your server is running on a different port/host
BASE_URL = "http://127.0.0.1:8000"

# Current UTC timestamp formatted as ISO-8601 string
now_iso = datetime.now(timezone.utc).isoformat()

# Test user credentials (including required created_at and updated_at fields)
USER_DATA = {
    "username": "testuser",
    "email": "testuser@example.com",
    "password_hash": "supersecret123",
    "created_at": now_iso,
    "updated_at": now_iso
}

LOGIN_DATA = {
    "email": "testuser@example.com",
    "password_hash": "supersecret123"
}

def test_full_flow():
    with httpx.Client(base_url=BASE_URL, timeout=10.0) as client:
        print("1. Testing Signup...")
        signup_res = client.post("/signup", json=USER_DATA)
        print(f"   Status: {signup_res.status_code}")
        print(f"   Response: {signup_res.json()}")
        
        # 409 means user already exists from a previous run, which is okay
        if signup_res.status_code not in (200, 409):
            print("   ⚠️ Signup failed. Aborting test.")
            return

        print("\n2. Testing JSON Login...")
        login_res = client.post("/login", json=LOGIN_DATA)
        print(f"   Status: {login_res.status_code}")
        
        if login_res.status_code != 200:
            print(f"   ❌ Login failed: {login_res.text}")
            return
            
        token_data = login_res.json()
        access_token = token_data.get("access_token")
        token_type = token_data.get("token_type")
        
        print(f"   Received Token Type: {token_type}")
        print(f"   Received Token: {access_token[:25]}...")

        print("\n3. Testing Protected Route without Token (Should Fail with 401)...")
        unauth_res = client.post("/local_chat", json={"query": "Hello!"})
        print(f"   Status: {unauth_res.status_code} (Expected 401)")

        print("\n4. Testing Protected Route WITH Bearer Token...")
        headers = {
            "Authorization": f"Bearer {access_token}"
        }
        
        chat_res = client.post(
            "/local_chat", 
            json={"query": "Explain tokens in 1 sentence."}, 
            headers=headers
        )
        
        print(f"   Status: {chat_res.status_code}")
        if chat_res.status_code == 200:
            print("   ✅ Protected route response:")
            print(f"   {chat_res.json()}")
        else:
            print(f"   ❌ Protected route call failed: {chat_res.text}")

if __name__ == "__main__":
    test_full_flow()