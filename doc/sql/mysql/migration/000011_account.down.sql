DELETE FROM sys_menu WHERE path='/login-logs';
DELETE FROM sys_role_permission WHERE permission IN ('system:user:reset-password','system:login-log:list');
DELETE FROM sys_permission WHERE code IN ('system:user:reset-password','system:login-log:list');
DROP TABLE sys_login_log;
