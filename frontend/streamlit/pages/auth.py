import os
import time
from datetime import datetime, timezone

import httpx
import streamlit as st
from dotenv import load_dotenv

load_dotenv(".env")

BASE_URL = os.getenv("BASE_URL","")

# Setting the main configuration
st.set_page_config(
    page_title='Auth Page',
    layout="wide"
)

nav_map = st.session_state['nav_map']

st.title("Welcome to the UI for the LLM Server")
st.info("Choose from the options below:")

# Initialize session state for dialog management
if "active_dialog" not in st.session_state:
    st.session_state.active_dialog = None

def handle_submission(auth_type, data):
    with httpx.Client(base_url=BASE_URL, timeout=10.0) as client:
        if auth_type == "login":
            login_res = client.post("/login", json=data)
            if login_res.status_code != 200:
                st.error(f"Login Failed {login_res.text}")
            else:
                st.success("Log In Successful!!!!!")
                user_data = client.post("/find_users", json=data)
                if user_data.status_code != 200:
                    st.error(f"Data Retrieval Failed {user_data.text}")
                return login_res.json()['access_token'], user_data.json()

            
            
        else:
            signup_res = client.post("/signup", json=data) 
            if signup_res.status_code != 200:
                st.error(f"Sign Up Failed {signup_res.text}")
            else:
                st.success("Sign In Successful!!!!!")
                return True
        return False


# Define the dialog using st.dialog
@st.dialog("Account Details")
def show_auth_dialog():
    auth_type = st.session_state.active_dialog
    
    if auth_type == "login":
        st.subheader("Log In to your account")
        email = st.text_input("Email", key="login_email")
        password = st.text_input("Password", type='password', key="login_password")
        
        if st.button("Submit Login"):
            st.session_state['access_token'], st.session_state['user_data'] = handle_submission(auth_type, 
                            {
                            "email": email,
                            "password_hash": password
                            }
            )
            if st.session_state['access_token'] != "" and st.session_state['user_data'] != {}:
                st.switch_page(nav_map['chat'])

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
                st.info("Now kindly login to the app")
                time.sleep(5)
            st.rerun()

# Main page buttons
col1, col2 = st.columns(2)

with col1:
    if st.button("Login", use_container_width=True):
        st.session_state.active_dialog = "login"
        st.rerun()

with col2:
    if st.button("Sign Up", use_container_width=True):
        st.session_state.active_dialog = "signup"
        st.rerun()

# Trigger the dialog to render if active state is set
if st.session_state.active_dialog is not None:
    show_auth_dialog()