ALTER TABLE users MODIFY COLUMN role ENUM('admin','user','editor','viewer') NOT NULL;  
UPDATE users SET role = 'user' WHERE role IN ('editor','viewer');  
ALTER TABLE users MODIFY COLUMN role ENUM('admin','user') NOT NULL;