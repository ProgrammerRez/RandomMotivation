import streamlit as st

# 1. Define your pages
auth_page = st.Page("pages/auth.py", title="Auth")
chat_page = st.Page("pages/chat.py", title="Chat")

# 2. Store them in session state if needed elsewhere
if "nav_map" not in st.session_state:
    st.session_state['nav_map'] = {
        "auth": auth_page,
        "chat": chat_page
    }

# 3. Determine the navigation structure based on auth state
if "user_data" not in st.session_state:
    pg = st.navigation([auth_page])
else:
    pg = st.navigation([chat_page])

# 4. CRITICAL: Always run the router so the page actually renders
pg.run()