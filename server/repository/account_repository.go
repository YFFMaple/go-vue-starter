package repository

import (
	"context"

	"gorm.io/gorm/clause"

	"starter/common/query"
	"starter/model"
)

func (r SystemRepository) UpdateNickname(ctx context.Context, id uint64, nickname string) (bool, error) {
	result := r.DB.WithContext(ctx).Table("sys_user").
		Where("id=? AND status=1 AND CAST(nickname AS BINARY)<>?", id, nickname).
		Update("nickname", nickname)
	return result.RowsAffected > 0, result.Error
}

func (r SystemRepository) LockCredentials(ctx context.Context, id uint64) (model.Credentials, error) {
	var u model.Credentials
	err := r.DB.WithContext(ctx).Table("sys_user").Select("id,password,status").Clauses(clause.Locking{Strength: "UPDATE"}).Where("id=?", id).Take(&u).Error
	return u, err
}

func (r SystemRepository) SetPassword(ctx context.Context, id uint64, digest string) error {
	db := r.DB.WithContext(ctx)
	if err := db.Table("sys_user").Where("id=?", id).Update("password", digest).Error; err != nil {
		return err
	}
	return revokeUserSessions(db, id)
}

func (r SystemRepository) LoginLogs(ctx context.Context, q model.LoginQuery) (model.LoginPage, error) {
	db := r.DB.WithContext(ctx).Table("sys_login_log")
	if q.Keyword != "" {
		db = db.Where("username = ?", q.Keyword)
	}
	if q.Success != nil {
		db = db.Where("success = ?", *q.Success)
	}
	return query.Paginate[model.LoginLog](db, q.Query, "*", "id DESC")
}
