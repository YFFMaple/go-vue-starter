UPDATE sys_role SET version=version+1 WHERE id IN (SELECT role_id FROM sys_role_permission WHERE scope NOT IN ('SELF','ALL'));
DELETE FROM sys_role_permission WHERE scope NOT IN ('SELF','ALL');
DROP TABLE sys_role_department;
ALTER TABLE sys_role_permission MODIFY scope ENUM('SELF','ALL') NOT NULL COMMENT '本人或全部';
