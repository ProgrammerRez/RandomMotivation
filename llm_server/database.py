"""

# TODO: 1. Fix the database calls
# TODO: 2. Add a sign in endpoint
# TODO: 3. Work on Making Consistent Schema changes.

"""



import asyncio
from datetime import datetime, timezone

import mariadb
from schema import User, UserData


# 1. Connects to the Maria DB Database
def init_database():
    try:
        conn = mariadb.connect(
            host = "localhost",
            port = 3306,
            database = "llm_server_data",
            user = "programmerrez",
            password = "23185212",
        )
        return conn, conn.cursor()
    except mariadb.Error:
        print("Unable to connect to database")
        return None, None

# 2. Adds user data to the database
async def add_user_data(data: UserData):

    conn, cursor = init_database()

    try:
        cursor.execute("""
        INSERT INTO user_data (username, expires_at, token)
        VALUES (?,?,?)""", (data.username, data.expires_at, data.token))

        conn.commit()

        print("Added User Data to DB")
    except mariadb.Error as e:
        print(e)
    
    cursor.close()
    conn.close()

# 3. Checks if user exists in the database
async def user_exists(data: User):

    conn, cursor = init_database()

    try:

        cursor.execute("SELECT * FROM user_data WHERE username = (?)",
        [data.username])
        data = cursor.fetchone()
        if data:
            return True

    except mariadb.Error as e:
        print(e)

    cursor.close()
    conn.close()

    return False




if __name__ == '__main__':
    conn, cursor = init_database()

    test_user = UserData(
        username="user1",
        email="email2",
        expires_at = datetime.now(timezone.utc),
        token="test_token 1"
    )

    asyncio.run(add_user_data(test_user, cursor, conn))

    
    print(asyncio.run(user_exists(test_user, cursor)))


    cursor.close()
    conn.close()