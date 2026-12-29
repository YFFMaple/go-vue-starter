ALTER TABLE sys_dictionary ADD COLUMN options_revision BIGINT UNSIGNED NOT NULL DEFAULT 1 COMMENT '字典条目缓存版本，独立于分类编辑版本';
