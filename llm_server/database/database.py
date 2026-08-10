import mariadb
from schemas.schemas import UserData


# Creating a Portable object for the database
class DB:
    # Initializing Database Connection
    def __init__(self, host, port, database, user, password) -> None:
        self.host = host
        self.port = port
        self.database = database
        self.user = user
        self.password = password

    
    async def connect(self):
        try: 
            uri = f"mariadb://{self.user}:{self.password}@{self.host}:{self.port}/{self.database}"
            
            # Establish async connection
            self.conn = await mariadb.asyncConnect(uri)
            self.cursor = self.conn.cursor()
            print("Async Database Connection Established")
        except mariadb.Error as e:
            raise("Unable to establish connection with database: " + e)
        

    # Adds user data in the database
    async def add_user_data(self, data: UserData) -> bool:
        try:
            await self.cursor.execute("""
                INSERT INTO users (username, email, password_hash)
                VALUES (?,?,?)
                """, 
                (data['username'], data['email'], data['password_hash'])
                )
            await self.conn.commit()
            print(f"Successfully added {data['username']} to the database")
            return True
        except (mariadb.Error) as e:
            raise Exception(f"Unable to add user data: {e}")  # noqa: TRY002
        return False
    
    # Update User Data
    async def update_user_data(self, old_data: UserData, new_data: UserData) -> bool:
        try: 
            await self.cursor.execute("""
                UPDATE users
                SET username = ?,
                    email = ?,
                    password_hash = ?
                WHERE username = ?
            """,
            (new_data['username'], new_data['email'], new_data['password_hash'], old_data['username'])
            )
            await self.conn.commit()
            print(f"Updated user {old_data['username']} to {new_data['username']}")
            return True
        except (mariadb.Error) as e:
            raise Exception(f"Unable to update user data: {e}")  # noqa: TRY002
        return False

    # Deletes User Data
    async def delete_user_data(self, data: UserData) -> bool:
        try:
            await self.cursor.execute("""
                DELETE FROM users
                WHERE username = ?
                """, 
                ([data['username']])
                )
            await self.conn.commit()
            print(f"Successfully deleted {data['username']} from the database")
            return True
        except (mariadb.Error) as e:
            raise Exception(f"Unable to add user data: {e}")  # noqa: TRY002
        return False

    # Find Users to Log them in
    async def find_users(self, email: str) -> UserData | None:
        try:
            await self.cursor.execute("""
                SELECT * FROM users
                WHERE email = ?
                """, 
                ([email])
                )
            data = await self.cursor.fetchone()
            print(f"Successfully retrived {email} from the database")
            return data
        except (mariadb.Error) as e:
            raise Exception(f"Unable to find user data: {e}")  # noqa: TRY002
        return None

    # Closes all active connections to the database
    async def close_connection(self):
        if self.cursor and self.conn:
            await self.cursor.close()
            await self.conn.close()
            print("All active connections closed")
        else:
            print("No active connections")
        


