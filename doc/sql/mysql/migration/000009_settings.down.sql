DELETE FROM sys_menu WHERE path IN ('/dictionaries','/parameters');
DELETE FROM sys_role_permission WHERE permission IN ('system:dictionary:list','system:dictionary:manage','system:parameter:list','system:parameter:manage');
DELETE FROM sys_permission WHERE code IN ('system:dictionary:list','system:dictionary:manage','system:parameter:list','system:parameter:manage');
DROP TABLE sys_parameter;
DROP TABLE sys_dictionary_item;
DROP TABLE sys_dictionary;
