DROP TABLE sys_menu;
DELETE FROM sys_role_permission WHERE permission IN ('system:menu:list','system:menu:manage');
DELETE FROM sys_permission WHERE code IN ('system:menu:list','system:menu:manage');
