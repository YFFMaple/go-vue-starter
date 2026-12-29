DELETE FROM sys_role_permission WHERE permission='system:audit:list';
DELETE FROM sys_permission WHERE code='system:audit:list';
DROP TABLE sys_audit_log;
