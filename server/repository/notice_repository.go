package repository

import (
	"context"
	"strings"

	"starter/common/query"
	"starter/model"
)

func (r SystemRepository) Notices(ctx context.Context, userID uint64, q model.Query) (model.NoticePage, error) {
	db := r.DB.WithContext(ctx).Table("sys_notice n")
	db = query.Contains(db, strings.TrimSpace(q.Keyword), "n.title", "n.content")
	const columns = `n.id,n.title,n.content,n.publisher_id,n.created_at,
		EXISTS (SELECT 1 FROM sys_notice_read WHERE notice_id=n.id AND user_id=?) AS is_read`
	return query.Paginate[model.Notice](db, q, columns, "n.id DESC", userID)
}

func (r SystemRepository) CreateNotice(ctx context.Context, notice *model.Notice) error {
	return r.DB.WithContext(ctx).Table("sys_notice").Create(notice).Error
}

func (r SystemRepository) MarkNoticeRead(ctx context.Context, id, userID uint64) error {
	db := r.DB.WithContext(ctx)
	var notice model.Notice
	if err := db.Table("sys_notice").Select("id").Where("id=?", id).Take(&notice).Error; err != nil {
		return err
	}
	return db.Exec("INSERT INTO sys_notice_read(notice_id,user_id) VALUES (?,?) ON DUPLICATE KEY UPDATE user_id=user_id", id, userID).Error
}
