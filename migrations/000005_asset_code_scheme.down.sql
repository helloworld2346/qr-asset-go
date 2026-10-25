ALTER TABLE departments DROP INDEX uk_departments_prefix;  
ALTER TABLE departments DROP COLUMN code_seq, DROP COLUMN code_prefix;  
ALTER TABLE assets MODIFY COLUMN code CHAR(12) NOT NULL;