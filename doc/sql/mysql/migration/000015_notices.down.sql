DELETE FROM sys_menu WHERE path='/notices';
DELETE FROM sys_role_permission WHERE permission IN ('system:notice:list','system:notice:publish');
DELETE FROM sys_permission WHERE code IN ('system:notice:list','system:notice:publish');
DROP TABLE sys_notice_read;
DROP TABLE sys_notice;
