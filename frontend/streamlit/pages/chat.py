import os
from typing import List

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

if not "access_token" in st.session_state or not st.session_state['access_token']:
    st.switch_page(st.session_state['nav_map'].get('auth', 'pages/auth.py'))


# Gets all available models from `/get_available_models` endpoint
def get_avail_models(offload: str) -> List[str]:
    with httpx.Client(base_url = BASE_URL, timeout=120.0) as client:
        token = st.session_state.get("access_token", "")
        try:
            result = client.post(
                                "/available_models", 
                                json={},
                                headers={"Authorization": f"Bearer {token}"}
                                )
            if result.status_code == 200:
                data = result.json()
                if offload.strip().lower() == "online":
                    return data.get("online_models", [])
                elif offload.strip().lower() == "local":
                    return data.get("local_models", [])
            else:
                st.error(f"Failed Model List Fetch ({result.status_code}): {result.text}")
                return []
        except Exception as e:
            st.error(f"Connection error fetching models: {str(e)}")
            return []

        return []

# Changes Models
def change_model(offload: str, model: str):
    try:
        with httpx.Client(base_url = BASE_URL, timeout=120.0) as client:
            if offload:
                result = client.post(
                                    "/change_model", 
                                    json={
                                        "model": model,
                                        "offload": offload
                                        },
                                    headers={"Authorization": f"Bearer {st.session_state['access_token']}"}
                                    )
                if result.status_code == 200:
                    return result.json()
                else:
                    st.error("Failed Model Change: " + result.text)
                return None
        
    except Exception as e:
        st.error(f"Connection error: {str(e)}")
        return None

    st.warning("Can't offload online. Provide API Key for Groq")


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
    mode = st.selectbox("Select Offloading Mode", ['local', "online"])
    models_list = get_avail_models(mode)
    if models_list:
        selected_model = st.selectbox(label="Model", options=models_list)
        if st.button("Change Model"):
            res = change_model(offload=mode, model=selected_model)
            if res:
                st.success(res.get("message", "Model swapped successfully!"))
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