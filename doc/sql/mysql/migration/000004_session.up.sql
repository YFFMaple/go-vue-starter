INSERT INTO sys_permission(code,name,assignable) VALUES
 ('system:session:list','查看在线会话',0),('system:session:revoke','撤销会话',0);
INSERT INTO sys_role_permission SELECT r.id,p.code,'ALL' FROM sys_role r CROSS JOIN sys_permission p
 WHERE r.code='admin' AND p.code IN ('system:session:list','system:session:revoke');
INSERT INTO sys_menu(parent_id,title,sort_order,path,permission)
 SELECT parent_id,'在线会话',20,'/sessions','system:session:list' FROM sys_menu WHERE path='/audit';
