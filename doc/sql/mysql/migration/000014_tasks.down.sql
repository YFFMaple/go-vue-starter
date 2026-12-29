DELETE FROM sys_menu WHERE path='/tasks';
DELETE FROM sys_role_permission WHERE permission IN ('system:task:list','system:task:manage');
DELETE FROM sys_permission WHERE code IN ('system:task:list','system:task:manage');
DROP TABLE sys_task_run;
DROP TABLE sys_task;
