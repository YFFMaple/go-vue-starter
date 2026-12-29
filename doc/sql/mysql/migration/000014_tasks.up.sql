CREATE TABLE sys_task (
  id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  code VARCHAR(64) COLLATE utf8mb4_bin NOT NULL UNIQUE,
  name VARCHAR(64) NOT NULL,
  enabled BOOLEAN NOT NULL DEFAULT FALSE,
  interval_seconds INT UNSIGNED NOT NULL DEFAULT 3600,
  next_run_at DATETIME(3) NULL,
  last_run_at DATETIME(3) NULL,
  last_success BOOLEAN NULL,
  last_result VARCHAR(255) NOT NULL DEFAULT '',
  version INT UNSIGNED NOT NULL DEFAULT 1,
  CHECK (interval_seconds BETWEEN 10 AND 86400),
  CHECK ((enabled=1 AND next_run_at IS NOT NULL) OR (enabled=0 AND next_run_at IS NULL)),
  INDEX idx_task_due (enabled,next_run_at,id)
) COMMENT='内置定时任务，时间为 UTC';
CREATE TABLE sys_task_run (
  id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  task_id BIGINT UNSIGNED NOT NULL,
  source VARCHAR(16) NOT NULL,
  username VARCHAR(64) NOT NULL,
  finished_at DATETIME(3) NOT NULL,
  success BOOLEAN NOT NULL,
  result VARCHAR(255) NOT NULL,
  INDEX idx_task_history (task_id,id),
  FOREIGN KEY (task_id) REFERENCES sys_task(id)
) COMMENT='任务执行历史';
INSERT INTO sys_task(code,name) VALUES ('user_counts','账号统计');
INSERT INTO sys_permission(code,name,assignable) VALUES
 ('system:task:list','查看定时任务',0),('system:task:manage','管理定时任务',0);
INSERT INTO sys_role_permission(role_id,permission,scope)
 SELECT r.id,p.code,'ALL' FROM sys_role r CROSS JOIN sys_permission p
 WHERE r.code='admin' AND p.code IN ('system:task:list','system:task:manage');
INSERT INTO sys_menu(parent_id,title,sort_order,path,permission)
 SELECT parent_id,'定时任务',40,'/tasks','system:task:list' FROM sys_menu WHERE path='/audit';
