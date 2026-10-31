-- Khôi phục giá trị tạm cho các row đã bị NULL trước khi NOT NULL lại  
UPDATE departments SET code     = CONCAT('DEL-', id) WHERE code IS NULL;  
UPDATE users       SET username = CONCAT('DEL-', id) WHERE username IS NULL;  
UPDATE categories  SET code     = CONCAT('DEL-', id) WHERE code IS NULL;  
UPDATE attributes  SET code     = CONCAT('DEL-', id) WHERE code IS NULL;  
UPDATE assets      SET code     = CONCAT('DEL', id)  WHERE code IS NULL;  
  
ALTER TABLE departments MODIFY code     VARCHAR(32) NOT NULL;  
ALTER TABLE users       MODIFY username VARCHAR(64) NOT NULL;  
ALTER TABLE categories  MODIFY code     VARCHAR(32) NOT NULL;  
ALTER TABLE attributes  MODIFY code     VARCHAR(64) NOT NULL;  
ALTER TABLE assets      MODIFY code     CHAR(12)    NOT NULL;