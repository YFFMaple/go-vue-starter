package query

import (
	"strings"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// Contains 在仓储指定的任一列中匹配 MySQL 子串，空关键词跳过筛选
func Contains(db *gorm.DB, keyword string, columns ...string) *gorm.DB {
	if keyword == "" {
		return db
	}
	conditions := make([]string, len(columns))
	args := make([]any, 0, 2*len(columns))
	for i, column := range columns {
		conditions[i] = "INSTR(?, ?) > 0"
		args = append(args, clause.Column{Name: column}, keyword)
	}
	return db.Where("("+strings.Join(conditions, " OR ")+")", args...)
}
