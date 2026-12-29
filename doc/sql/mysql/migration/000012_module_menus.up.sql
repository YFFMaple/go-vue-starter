INSERT INTO sys_menu(parent_id,title,sort_order,path,permission)
SELECT parent_id,'部门管理',40,'/departments','system:department:list' FROM sys_menu WHERE path='/menus';
INSERT INTO sys_menu(parent_id,title,sort_order,path,permission)
SELECT parent_id,'岗位管理',50,'/positions','system:position:list' FROM sys_menu WHERE path='/menus';
INSERT INTO sys_menu(parent_id,title,sort_order,path,permission)
SELECT parent_id,'文件管理',80,'/files','system:file:list' FROM sys_menu WHERE path='/menus';
