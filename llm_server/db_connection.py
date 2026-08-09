import mariadb
import sys

try:
    # Establish the connection using your database credentials
    conn = mariadb.connect(
        host="localhost",
        port=3306,
        user="programmerrez",
        password="23185212",
        database="llm_server_data"
    )
    print("Successfully connected to MariaDB!")

except mariadb.Error as e:
    print(f"Error connecting to MariaDB: {e}")
    sys.exit(1)

