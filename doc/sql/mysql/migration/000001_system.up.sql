CREATE TABLE sys_user (
  id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY COMMENT '用户编号',
  username VARCHAR(64) NOT NULL UNIQUE COMMENT '登录名',
  nickname VARCHAR(64) NOT NULL COMMENT '显示名称',
  password VARCHAR(255) NOT NULL COMMENT 'bcrypt 摘要',
  status TINYINT NOT NULL DEFAULT 1 COMMENT '1 正常 0 停用',
  create_time DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
  CONSTRAINT chk_user_status CHECK(status IN (0,1))
) COMMENT='用户';
CREATE TABLE sys_role (
  id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY COMMENT '角色编号',
  code VARCHAR(64) COLLATE utf8mb4_bin NOT NULL UNIQUE COMMENT '固定标识',
  name VARCHAR(64) NOT NULL COMMENT '显示名称',
  version INT UNSIGNED NOT NULL DEFAULT 1 COMMENT '并发编辑版本'
) COMMENT='角色';
CREATE TABLE sys_permission (
  code VARCHAR(96) COLLATE utf8mb4_bin PRIMARY KEY COMMENT '操作标识',
  name VARCHAR(64) NOT NULL COMMENT '权限名称',
  assignable BOOLEAN NOT NULL DEFAULT TRUE COMMENT '允许分配给自定义角色'
) COMMENT='可分配权限';
CREATE TABLE sys_user_role (
  user_id BIGINT UNSIGNED NOT NULL COMMENT '用户编号',
  role_id BIGINT UNSIGNED NOT NULL COMMENT '角色编号',
  PRIMARY KEY(user_id,role_id),
  FOREIGN KEY(user_id) REFERENCES sys_user(id),
  FOREIGN KEY(role_id) REFERENCES sys_role(id)
) COMMENT='用户角色';
CREATE TABLE sys_role_permission (
  role_id BIGINT UNSIGNED NOT NULL COMMENT '角色编号',
  permission VARCHAR(96) COLLATE utf8mb4_bin NOT NULL COMMENT '操作标识',
  scope ENUM('SELF','ALL') NOT NULL COMMENT '本人或全部',
  PRIMARY KEY(role_id,permission),
  FOREIGN KEY(role_id) REFERENCES sys_role(id),
  FOREIGN KEY(permission) REFERENCES sys_permission(code)
) COMMENT='按操作授权的数据范围';
CREATE TABLE sys_session (
  id CHAR(36) PRIMARY KEY COMMENT '会话编号',
  user_id BIGINT UNSIGNED NOT NULL COMMENT '用户编号',
  expires_at DATETIME(3) NOT NULL COMMENT '过期时间',
  revoked_at DATETIME(3) NULL COMMENT '撤销时间',
  FOREIGN KEY(user_id) REFERENCES sys_user(id)
) COMMENT='登录会话';
CREATE TABLE sys_refresh_token (
  token_hash CHAR(64) PRIMARY KEY COMMENT '令牌摘要',
  session_id CHAR(36) NOT NULL COMMENT '所属会话',
  used_at DATETIME(3) NULL COMMENT '轮换时间',
  FOREIGN KEY(session_id) REFERENCES sys_session(id) ON DELETE CASCADE
) COMMENT='刷新记录';
INSERT INTO sys_role(code,name) VALUES ('admin','系统管理员'),('member','普通成员');
INSERT INTO sys_permission(code,name) VALUES ('system:user:list','查看用户'),('system:role:list','查看角色');
INSERT INTO sys_permission(code,name,assignable) VALUES
 ('system:user:create','新增用户',0),('system:user:status','启停用户',0),('system:user:assign-role','分配角色',0),
 ('system:role:create','新增角色',0),('system:role:update','编辑角色',0);
INSERT INTO sys_role_permission SELECT r.id,p.code,'ALL' FROM sys_role r CROSS JOIN sys_permission p WHERE r.code='admin';
INSERT INTO sys_role_permission SELECT id,'system:user:list','SELF' FROM sys_role WHERE code='member';
