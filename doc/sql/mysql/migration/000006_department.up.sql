CREATE TABLE sys_department (
  id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY COMMENT '部门编号',
  parent_id BIGINT UNSIGNED NULL COMMENT '上级部门，空为顶级',
  name VARCHAR(64) NOT NULL COMMENT '部门名称',
  sort_order INT UNSIGNED NOT NULL DEFAULT 0 COMMENT '显示顺序',
  version INT UNSIGNED NOT NULL DEFAULT 1 COMMENT '并发编辑版本',
  UNIQUE KEY uk_department_sibling ((COALESCE(parent_id, 0)), name),
  KEY idx_department_parent (parent_id, sort_order),
  CONSTRAINT fk_department_parent FOREIGN KEY (parent_id) REFERENCES sys_department(id)
) COMMENT='部门';
ALTER TABLE sys_user ADD COLUMN department_id BIGINT UNSIGNED NULL COMMENT '所属部门',
  ADD INDEX idx_user_department (department_id),
  ADD CONSTRAINT fk_user_department FOREIGN KEY (department_id) REFERENCES sys_department(id);
INSERT INTO sys_permission(code,name,assignable) VALUES
  ('system:department:list','查看部门',0),
  ('system:department:manage','管理部门',0),
  ('system:user:department','调整用户部门',0);
INSERT INTO sys_role_permission(role_id,permission,scope)
SELECT r.id,p.code,'ALL' FROM sys_role r CROSS JOIN sys_permission p
WHERE r.code='admin' AND p.code IN ('system:department:list','system:department:manage','system:user:department');
