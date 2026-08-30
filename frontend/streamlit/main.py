import os
import time
from datetime import datetime, timezone

import httpx
import streamlit as st
from dotenv import load_dotenv

load_dotenv(".env")

BASE_URL = os.getenv("BASE_URL", "")

st.set_page_config(
    page_title='Auth Page',
    layout="wide"
)

if 'nav_map' not in st.session_state:
    st.session_state['nav_map'] = {'chat': 'pages/chat.py', 'auth': 'main.py'}

nav_map = st.session_state['nav_map']

st.title("Welcome to the UI for the LLM Server")
st.info("Choose from the options below:")

if "active_dialog" not in st.session_state:
    st.session_state.active_dialog = None


# Handles the Auth Submission 
def handle_submission(auth_type, data):
    try:
        with httpx.Client(base_url=BASE_URL, timeout=10.0) as client:
            if auth_type == "login":
                login_res = client.post("/login", json=data)
                if login_res.status_code != 200:
                    st.error(f"Login Failed ({login_res.status_code}): {login_res.text}")
                    return None, None
                
                res_json = login_res.json()
                token = res_json['access_token']
                
                if not token:
                    st.error("Login response did not contain an access token.")
                    return None, None

                headers = {"Authorization": f"Bearer {token}"}
                user_data_res = client.post("/find_users", json=data, headers=headers)
                
                if user_data_res.status_code != 200:
                    st.error(f"Data Retrieval Failed ({user_data_res.status_code}): {user_data_res.text}")
                    return None, None

                st.success("Log In Successful!")
                return token, user_data_res.json()

            elif auth_type == "signup":
                signup_res = client.post("/signup", json=data) 
                if signup_res.status_code != 200:
                    st.error(f"Sign Up Failed ({signup_res.status_code}): {signup_res.text}")
                    return False
                
                st.success("Sign Up Successful!")
                return True
                
    except httpx.ConnectError:
        st.error(f"Could not connect to backend server at {BASE_URL}. Is FastAPI running?")
    except Exception as e:
        st.error(f"Connection Error: {str(e)}")

    if auth_type == "login":
        return None, None
    return False


@st.dialog("Account Details")
def show_auth_dialog():
    auth_type = st.session_state.active_dialog
    
    if auth_type == "login":
        st.subheader("Log In to your account")
        email = st.text_input("Email", key="login_email")
        password = st.text_input("Password", type='password', key="login_password")
        
        if st.button("Submit Login"):
            token, user_data = handle_submission(
                auth_type, 
                {"email": email, "password_hash": password}
            )
            
            # Safe truthy check for string token and dict user_data
            if token and user_data:
                st.session_state['access_token'] = token
                st.session_state['user_data'] = user_data
                st.session_state.active_dialog = None
                st.switch_page(nav_map.get('chat', 'pages/chat.py'))

    elif auth_type == "signup":
        st.subheader("Create a new account")
        username = st.text_input("Username", key="signup_username")
        email = st.text_input("Email", key="signup_email")
        password = st.text_input("Password", type='password', key="signup_password")
        
        if st.button("Submit Sign Up"):
            now_iso: str = datetime.now(timezone.utc).isoformat()
            data: dict[str, str] = {
                "username": username,
                "email": email,
                "password_hash": password,
                "created_at": now_iso,
                "updated_at": now_iso
            }
            success = handle_submission(auth_type, data)
            if success:
                st.info("Account created! Please log in.")
                time.sleep(1.5)
                st.session_state.active_dialog = "login"
                st.rerun()


col1, col2 = st.columns(2)

with col1:
    if st.button("Login", use_container_width=True):
        st.session_state.active_dialog = "login"
        st.rerun()

with col2:
    if st.button("Sign Up", use_container_width=True):
        st.session_state.active_dialog = "signup"
        st.rerun()

if st.session_state.active_dialog is not None:
    show_auth_dialog()