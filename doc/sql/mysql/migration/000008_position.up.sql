CREATE TABLE sys_position (
  id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY COMMENT '岗位编号',
  code VARCHAR(64) NOT NULL UNIQUE COMMENT '岗位编码',
  name VARCHAR(64) NOT NULL UNIQUE COMMENT '岗位名称',
  sort_order INT UNSIGNED NOT NULL DEFAULT 0 COMMENT '显示顺序',
  version INT UNSIGNED NOT NULL DEFAULT 1 COMMENT '岗位版本',
  KEY idx_position_order (sort_order,id)
) COMMENT='岗位';
ALTER TABLE sys_user ADD COLUMN position_version INT UNSIGNED NOT NULL DEFAULT 1 COMMENT '用户岗位集合版本';
CREATE TABLE sys_user_position (
  user_id BIGINT UNSIGNED NOT NULL COMMENT '用户编号',
  position_id BIGINT UNSIGNED NOT NULL COMMENT '岗位编号',
  PRIMARY KEY (user_id,position_id),
  KEY idx_position_member (position_id,user_id),
  CONSTRAINT fk_user_position_user FOREIGN KEY (user_id) REFERENCES sys_user(id),
  CONSTRAINT fk_user_position_position FOREIGN KEY (position_id) REFERENCES sys_position(id) ON DELETE RESTRICT
) COMMENT='用户岗位';
INSERT INTO sys_permission(code,name,assignable) VALUES
  ('system:position:list','查看岗位',0),
  ('system:position:manage','管理岗位',0),
  ('system:position:members','查看岗位成员',0),
  ('system:user:position','分配用户岗位',0);
INSERT INTO sys_role_permission(role_id,permission,scope)
SELECT r.id,p.code,'ALL' FROM sys_role r CROSS JOIN sys_permission p
WHERE r.code='admin' AND p.code IN ('system:position:list','system:position:manage','system:position:members','system:user:position');
