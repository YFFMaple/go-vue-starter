INSERT INTO sys_permission(code,name,assignable) VALUES ('system:user:export','导出用户',1);
INSERT INTO sys_role_permission(role_id,permission,scope)
SELECT id,'system:user:export','ALL' FROM sys_role WHERE code='admin';
