ALTER TABLE attributes  
  MODIFY COLUMN data_type ENUM('TEXT','TEXTAREA','NUMBER','DECIMAL','BOOLEAN',  
                               'DATE','DATETIME','SELECT','MULTI_SELECT') NOT NULL;