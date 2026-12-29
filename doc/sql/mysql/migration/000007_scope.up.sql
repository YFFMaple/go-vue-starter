ALTER TABLE sys_role_permission MODIFY scope ENUM('SELF','ALL','DEPT','DEPT_TREE','CUSTOM') NOT NULL COMMENT '本人、全部、本部门、本部门及下级、指定部门';
CREATE TABLE sys_role_department (
  role_id BIGINT UNSIGNED NOT NULL,
  department_id BIGINT UNSIGNED NOT NULL,
  PRIMARY KEY (role_id,department_id),
  FOREIGN KEY (role_id) REFERENCES sys_role(id) ON DELETE CASCADE,
  FOREIGN KEY (department_id) REFERENCES sys_department(id)
) COMMENT='角色指定的直属部门';
