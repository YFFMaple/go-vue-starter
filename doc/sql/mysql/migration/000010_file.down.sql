DELETE FROM sys_role_permission WHERE permission IN ('system:file:list','system:file:upload','system:file:download','system:file:delete');
DELETE FROM sys_permission WHERE code IN ('system:file:list','system:file:upload','system:file:download','system:file:delete');
DROP TABLE sys_file;
