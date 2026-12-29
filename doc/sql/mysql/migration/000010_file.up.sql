CREATE TABLE sys_file (
  id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  name VARCHAR(255) NOT NULL,
  size BIGINT UNSIGNED NOT NULL,
  uploader_id BIGINT UNSIGNED NOT NULL,
  created_at DATETIME(6) NOT NULL,
  object_key CHAR(36) CHARACTER SET ascii NOT NULL,
  state ENUM('pending','ready','removed') NOT NULL,
  UNIQUE KEY uk_file_object (object_key),
  KEY idx_file_page (state,id),
  KEY idx_file_cleanup (state,created_at)
) COMMENT='文件与待清理对象';
INSERT INTO sys_permission(code,name,assignable) VALUES
  ('system:file:list','查看文件',0),
  ('system:file:upload','上传文件',0),
  ('system:file:download','下载文件',0),
  ('system:file:delete','删除文件',0);
INSERT INTO sys_role_permission(role_id,permission,scope)
SELECT r.id,p.code,'ALL' FROM sys_role r CROSS JOIN sys_permission p
WHERE r.code='admin' AND p.code IN ('system:file:list','system:file:upload','system:file:download','system:file:delete');
