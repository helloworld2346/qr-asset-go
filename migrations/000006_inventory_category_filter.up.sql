ALTER TABLE inventory_sessions  
  ADD COLUMN filter_category_id CHAR(26) NULL AFTER scope_id;