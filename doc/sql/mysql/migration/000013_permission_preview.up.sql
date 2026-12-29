INSERT INTO sys_permission(code,name,assignable) VALUES
 ('system:user:permissions','查看用户有效权限',0);
INSERT INTO sys_role_permission(role_id,permission,scope)
 SELECT id,'system:user:permissions','ALL' FROM sys_role WHERE code='admin';
