CREATE TABLE sys_dictionary (
  id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  code VARCHAR(64) COLLATE utf8mb4_bin NOT NULL UNIQUE,
  name VARCHAR(64) NOT NULL,
  sort_order INT UNSIGNED NOT NULL CHECK (sort_order <= 9999),
  enabled BOOLEAN NOT NULL CHECK (enabled IN (0,1)),
  version INT UNSIGNED NOT NULL DEFAULT 1,
  INDEX idx_dictionary_sort (sort_order,id)
) COMMENT='字典分类';
CREATE TABLE sys_dictionary_item (
  id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  dictionary_id BIGINT UNSIGNED NOT NULL,
  label VARCHAR(64) NOT NULL,
  value VARCHAR(128) COLLATE utf8mb4_bin NOT NULL,
  sort_order INT UNSIGNED NOT NULL CHECK (sort_order <= 9999),
  enabled BOOLEAN NOT NULL CHECK (enabled IN (0,1)),
  version INT UNSIGNED NOT NULL DEFAULT 1,
  UNIQUE KEY uk_dictionary_value (dictionary_id,value),
  INDEX idx_dictionary_item_sort (dictionary_id,sort_order,id),
  FOREIGN KEY (dictionary_id) REFERENCES sys_dictionary(id)
) COMMENT='字典条目';
CREATE TABLE sys_parameter (
  id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  param_key VARCHAR(64) COLLATE utf8mb4_bin NOT NULL UNIQUE,
  name VARCHAR(64) NOT NULL,
  value_type ENUM('string','integer','number','boolean') NOT NULL,
  value VARCHAR(1024) NOT NULL,
  version INT UNSIGNED NOT NULL DEFAULT 1
) COMMENT='非敏感业务参数';
INSERT INTO sys_permission(code,name,assignable) VALUES
 ('system:dictionary:list','查看字典',1),('system:dictionary:manage','管理字典',1),
 ('system:parameter:list','查看参数',1),('system:parameter:manage','管理参数',1);
INSERT INTO sys_role_permission(role_id,permission,scope)
SELECT r.id,p.code,'ALL' FROM sys_role r CROSS JOIN sys_permission p
WHERE r.code='admin' AND p.code IN ('system:dictionary:list','system:dictionary:manage','system:parameter:list','system:parameter:manage');
INSERT INTO sys_menu(parent_id,title,sort_order,path,permission)
SELECT parent_id,'数据字典',60,'/dictionaries','system:dictionary:list' FROM sys_menu WHERE path='/menus';
INSERT INTO sys_menu(parent_id,title,sort_order,path,permission)
SELECT parent_id,'系统参数',70,'/parameters','system:parameter:list' FROM sys_menu WHERE path='/menus';
