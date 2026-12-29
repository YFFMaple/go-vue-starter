CREATE TABLE sys_menu (
  id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  parent_id BIGINT UNSIGNED NULL COMMENT '一级目录为空',
  title VARCHAR(32) NOT NULL COMMENT '菜单名称',
  sort_order INT UNSIGNED NOT NULL DEFAULT 0,
  path VARCHAR(128) UNIQUE COMMENT '前端路由，目录为空',
  permission VARCHAR(96) COLLATE utf8mb4_bin NULL COMMENT '页面读取权限',
  version INT UNSIGNED NOT NULL DEFAULT 1,
  FOREIGN KEY (parent_id) REFERENCES sys_menu(id),
  FOREIGN KEY (permission) REFERENCES sys_permission(code),
  CHECK ((parent_id IS NULL AND path IS NULL AND permission IS NULL)
      OR (parent_id IS NOT NULL AND path IS NOT NULL AND permission IS NOT NULL))
) COMMENT='模块目录与页面菜单';
INSERT INTO sys_permission(code,name,assignable) VALUES
 ('system:menu:list','查看菜单配置',0),('system:menu:manage','管理菜单',0);
INSERT INTO sys_role_permission SELECT r.id,p.code,'ALL' FROM sys_role r CROSS JOIN sys_permission p
 WHERE r.code='admin' AND p.code IN ('system:menu:list','system:menu:manage');
INSERT INTO sys_menu(id,title,sort_order) VALUES (1,'系统管理',10),(2,'系统监控',20);
INSERT INTO sys_menu(parent_id,title,sort_order,path,permission) VALUES
 (1,'用户管理',10,'/users','system:user:list'),
 (1,'角色管理',20,'/roles','system:role:list'),
 (1,'菜单管理',30,'/menus','system:menu:list'),
 (2,'操作日志',10,'/audit','system:audit:list');
