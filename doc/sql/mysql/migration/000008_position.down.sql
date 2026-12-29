DELETE FROM sys_role_permission WHERE permission IN ('system:position:list','system:position:manage','system:position:members','system:user:position');
DELETE FROM sys_permission WHERE code IN ('system:position:list','system:position:manage','system:position:members','system:user:position');
DROP TABLE sys_user_position;
ALTER TABLE sys_user DROP COLUMN position_version;
DROP TABLE sys_position;
