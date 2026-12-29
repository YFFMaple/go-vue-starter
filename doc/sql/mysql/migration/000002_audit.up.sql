CREATE TABLE sys_audit_log (
  id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  actor_id BIGINT UNSIGNED NOT NULL COMMENT '操作人编号',
  username VARCHAR(64) NOT NULL COMMENT '操作时的账号',
  action VARCHAR(96) NOT NULL COMMENT '操作权限码',
  target_id BIGINT UNSIGNED NOT NULL COMMENT '用户或角色编号',
  detail VARCHAR(128) NOT NULL COMMENT '操作摘要',
  created_at DATETIME(3) NOT NULL COMMENT 'UTC 时间',
  INDEX idx_audit_username (username,id)
) COMMENT='管理操作记录';
INSERT INTO sys_permission(code,name,assignable) VALUES ('system:audit:list','查看操作日志',0);
INSERT INTO sys_role_permission SELECT id,'system:audit:list','ALL' FROM sys_role WHERE code='admin';
