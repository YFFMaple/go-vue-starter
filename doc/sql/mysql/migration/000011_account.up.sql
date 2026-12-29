CREATE TABLE sys_login_log (
  id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  username VARCHAR(64) NOT NULL,
  ip VARCHAR(45) NOT NULL,
  success BOOLEAN NOT NULL,
  created_at DATETIME(3) NOT NULL,
  INDEX idx_login_username (username,id),
  INDEX idx_login_success (success,id)
) COMMENT='登录日志';
INSERT INTO sys_permission(code,name,assignable) VALUES
 ('system:user:reset-password','重置密码',0),('system:login-log:list','查看登录日志',0);
INSERT INTO sys_role_permission SELECT r.id,p.code,'ALL' FROM sys_role r CROSS JOIN sys_permission p
 WHERE r.code='admin' AND p.code IN ('system:user:reset-password','system:login-log:list');
INSERT INTO sys_menu(parent_id,title,sort_order,path,permission)
 SELECT parent_id,'登录日志',30,'/login-logs','system:login-log:list' FROM sys_menu WHERE path='/audit';
