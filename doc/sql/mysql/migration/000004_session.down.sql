DELETE FROM sys_menu WHERE path='/sessions';
DELETE FROM sys_role_permission WHERE permission IN ('system:session:list','system:session:revoke');
DELETE FROM sys_permission WHERE code IN ('system:session:list','system:session:revoke');
