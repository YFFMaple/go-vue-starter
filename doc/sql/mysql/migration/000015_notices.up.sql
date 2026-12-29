CREATE TABLE sys_notice (
  id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  title VARCHAR(120) NOT NULL,
  content TEXT NOT NULL,
  publisher_id BIGINT UNSIGNED NOT NULL,
  created_at DATETIME(6) NOT NULL COMMENT 'UTC 发布时间',
  FOREIGN KEY (publisher_id) REFERENCES sys_user(id)
) COMMENT='全员站内通知';
CREATE TABLE sys_notice_read (
  notice_id BIGINT UNSIGNED NOT NULL,
  user_id BIGINT UNSIGNED NOT NULL,
  PRIMARY KEY (notice_id,user_id),
  FOREIGN KEY (notice_id) REFERENCES sys_notice(id),
  FOREIGN KEY (user_id) REFERENCES sys_user(id)
) COMMENT='个人已读通知';
INSERT INTO sys_permission(code,name,assignable) VALUES
  ('system:notice:list','查看站内通知',1),
  ('system:notice:publish','发布站内通知',0);
INSERT INTO sys_role_permission(role_id,permission,scope)
SELECT id,'system:notice:list','ALL' FROM sys_role WHERE code IN ('admin','member');
INSERT INTO sys_role_permission(role_id,permission,scope)
SELECT id,'system:notice:publish','ALL' FROM sys_role WHERE code='admin';
INSERT INTO sys_menu(parent_id,title,sort_order,path,permission)
SELECT parent_id,'站内通知',90,'/notices','system:notice:list' FROM sys_menu WHERE path='/menus';
