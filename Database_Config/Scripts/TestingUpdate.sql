USE user_data;

SELECT * FROM users;

UPDATE users
SET username = 'user2'
WHERE ID = 1;

SELECT * FROM users;
