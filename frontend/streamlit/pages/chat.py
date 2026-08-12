import os
import httpx

import streamlit as st
from dotenv import load_dotenv

load_dotenv()


BASE_URL: str = os.getenv("BASE_URL", "")

st.set_page_config(
    page_title="Chat UI",
    layout="wide",
    initial_sidebar_state='expanded'
)

st.title("Chat UI")
st.divider()


def send_query(offload: str, data: str):
    with httpx.Client(base_url = BASE_URL, timeout=120.0) as client:

        if offload.strip().lower() == "online":
            result = client.post(
                                "/online_chat", 
                                json={"query": data},
                                headers={"Authorization": f"Bearer {st.session_state['access_token']}"}
                                )
            if result.status_code != 200:
                st.error("Failed Online Offloading: " + result.text)
            return result.json()
        
        if offload.strip().lower() == "local":
            result = client.post("/local_chat", 
                                json={"query": data},
                                headers={"Authorization": f"Bearer {st.session_state['access_token']}"})
            if result.status_code != 200:
                st.error("Failed Local Offloading: " + result.text)
            return result.json()
        
        st.warning("Can't offload online. Provide API Key for Groq")

if not "online_tokens" in st.session_state:
    st.session_state['online_tokens'] = 0

if not "offline_tokens" in st.session_state:
    st.session_state['offline_tokens'] = 0

with st.sidebar:
    mode = st.selectbox("Select Offloading Mode",
        ['local', "online"]
        )
    st.markdown(f"**Online Tokens**: {st.session_state['online_tokens']}")
    st.markdown(f"**Offline Tokens**: {st.session_state['offline_tokens']}")

state = st.session_state
if not "history" in st.session_state:
    st.session_state.history = {}

for msg in state.history:
    with st.chat_message(msg):
        st.markdown(state.history[msg])

if user_input := st.chat_input("Query Here: "):

    with st.chat_message("user"):
        st.markdown(user_input)
        state.history['user'] = user_input

    with st.chat_message("ai"):
        with st.spinner("Thinking...."):
            result = send_query(mode, user_input)
            state.history['ai'] = result['content']
            st.markdown(result['content'])
            
            # Fixed token counting logic matching the selectbox options ('online' vs 'local')
            if mode.strip().lower() == "online":
                state['online_tokens'] += result.get('tokens', 0)
            elif mode.strip().lower() == "local":
                state['offline_tokens'] += result.get('tokens', 0)