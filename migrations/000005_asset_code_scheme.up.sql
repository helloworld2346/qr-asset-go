-- Mã tài sản mới: prefix chữ cái + 6 số -> cần đủ độ dài  
ALTER TABLE assets MODIFY COLUMN code VARCHAR(16) NOT NULL;  
  
-- Prefix cố định + bộ đếm riêng theo phòng  
ALTER TABLE departments  
  ADD COLUMN code_prefix VARCHAR(8) NOT NULL DEFAULT '' AFTER code,  
  ADD COLUMN code_seq    INT        NOT NULL DEFAULT 0  AFTER code_prefix;  
  
-- Backfill phòng hiện có theo thứ tự tạo: A, B, C... (tối đa 26 ký tự đơn)  
SET @i := -1;  
UPDATE departments  
SET code_prefix = CHAR(65 + (@i := @i + 1))  
ORDER BY created_at;  
  
-- Chống trùng/tái dùng prefix  
ALTER TABLE departments ADD UNIQUE KEY uk_departments_prefix (code_prefix);