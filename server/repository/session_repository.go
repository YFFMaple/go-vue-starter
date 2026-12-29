package repository

import (
	"context"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"starter/common/query"
	"starter/model"
)

func activeSessions(db *gorm.DB, now time.Time) *gorm.DB {
	return db.Table("sys_session AS s").Joins("JOIN sys_user u ON u.id = s.user_id").
		Where("s.revoked_at IS NULL AND s.expires_at > ? AND u.status = 1", now)
}

func (r SystemRepository) Sessions(ctx context.Context, q model.Query, now time.Time) (model.SessionPage, error) {
	db := activeSessions(r.DB.WithContext(ctx), now)
	if q.Keyword != "" {
		db = db.Where("u.username = ?", q.Keyword)
	}
	return query.Paginate[model.OnlineSession](db, q, "s.id, s.user_id, u.username, u.nickname, s.expires_at", "s.expires_at DESC, s.id DESC")
}

func (r SystemRepository) RevokeSession(ctx context.Context, id string, now time.Time) (uint64, error) {
	db := r.DB.WithContext(ctx)
	var session model.Session
	err := activeSessions(db, now).Select("s.user_id").Where("s.id = ?", id).
		Clauses(clause.Locking{Strength: "UPDATE"}).Take(&session).Error
	if err != nil {
		return 0, err
	}
	return session.UserID, revokeSession(db, id, now)
}

func revokeUserSessions(db *gorm.DB, id uint64) error {
	return db.Table("sys_session").Where("user_id=? AND revoked_at IS NULL", id).Update("revoked_at", time.Now().UTC()).Error
}
