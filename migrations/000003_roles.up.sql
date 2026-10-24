ALTER TABLE users MODIFY COLUMN role ENUM('admin','user','editor','viewer') NOT NULL;  
UPDATE users SET role = 'editor' WHERE role = 'user';  
ALTER TABLE users MODIFY COLUMN role ENUM('admin','editor','viewer') NOT NULL;