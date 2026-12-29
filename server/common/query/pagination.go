package query

import (
	"gorm.io/gorm"

	"starter/common/pagination"
)

// Paginate 对已授权和筛选的查询分页，columns 和 order 由仓储指定，selectArgs 只绑定到列表投影
func Paginate[T any](db *gorm.DB, q pagination.Query, columns, order string, selectArgs ...any) (pagination.Page[T], error) {
	page := pagination.Page[T]{Records: []T{}, PageNum: q.PageNum, PageSize: q.PageSize}
	if err := db.Count(&page.Total).Error; err != nil {
		return page, err
	}
	offset := (q.PageNum - 1) * q.PageSize
	if int64(offset) >= page.Total {
		return page, nil
	}
	err := db.Select(columns, selectArgs...).Order(order).Offset(offset).Limit(q.PageSize).Find(&page.Records).Error
	return page, err
}
