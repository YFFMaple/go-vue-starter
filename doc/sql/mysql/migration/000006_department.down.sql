DELETE FROM sys_role_permission WHERE permission IN ('system:department:list','system:department:manage','system:user:department');
DELETE FROM sys_permission WHERE code IN ('system:department:list','system:department:manage','system:user:department');
ALTER TABLE sys_user DROP FOREIGN KEY fk_user_department, DROP INDEX idx_user_department, DROP COLUMN department_id;
DROP TABLE sys_department;
