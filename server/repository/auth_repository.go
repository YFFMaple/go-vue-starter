package repository

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"starter/model"
)

type AuthRepository struct{ DB *gorm.DB }

func lookup(err error) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return model.ErrDenied
	}
	return err
}

func (r AuthRepository) FindUser(ctx context.Context, name string) (model.Credentials, error) {
	var u model.Credentials
	err := r.DB.WithContext(ctx).Table("sys_user").Where("username = ?", name).Take(&u).Error
	return u, lookup(err)
}

func (r AuthRepository) RecordFailure(ctx context.Context, entry model.LoginLog) error {
	return r.DB.WithContext(ctx).Table("sys_login_log").Create(&entry).Error
}

func (r AuthRepository) Create(ctx context.Context, s model.Session, t model.RefreshToken, verifiedHash string, entry model.LoginLog) error {
	return r.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// bcrypt 校验在事务外完成，持锁复核后才能创建会话。
		u, err := (SystemRepository{DB: tx}).LockCredentials(ctx, s.UserID)
		if err != nil {
			return lookup(err)
		}
		if u.Status != 1 || u.Password != verifiedHash {
			return model.ErrDenied
		}
		if err := tx.Table("sys_session").Create(&s).Error; err != nil {
			return err
		}
		if err := tx.Table("sys_refresh_token").Create(&t).Error; err != nil {
			return err
		}
		entry.Success = true
		return tx.Table("sys_login_log").Create(&entry).Error
	})
}

func revokeSession(tx *gorm.DB, id string, now time.Time) error {
	return tx.Table("sys_session").Where("id = ? AND revoked_at IS NULL", id).Update("revoked_at", now).Error
}

func (r AuthRepository) Rotate(ctx context.Context, old, next string, now time.Time) (model.Session, error) {
	var s model.Session
	var denied bool
	err := r.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		lock := clause.Locking{Strength: "UPDATE"}
		var t model.RefreshToken
		if err := tx.Table("sys_refresh_token").Clauses(lock).Where("token_hash = ?", old).Take(&t).Error; err != nil {
			return lookup(err)
		}
		// 与改密、禁用一致，先锁用户，再锁会话。
		var u model.Credentials
		if err := tx.Table("sys_user").Select("status").Clauses(lock).Where("id = (SELECT user_id FROM sys_session WHERE id = ?)", t.SessionID).Take(&u).Error; err != nil {
			return lookup(err)
		}
		if err := tx.Table("sys_session").Clauses(lock).Where("id = ?", t.SessionID).Take(&s).Error; err != nil {
			return lookup(err)
		}
		if !s.Active(now) {
			return model.ErrDenied
		}
		if t.RequiresRevocation(u) {
			// Commit revocation before reporting the authentication failure.
			denied = true
			return revokeSession(tx, s.ID, now)
		}
		if err := tx.Table("sys_refresh_token").Where("token_hash = ?", old).Update("used_at", now).Error; err != nil {
			return err
		}
		return tx.Table("sys_refresh_token").Create(&model.RefreshToken{TokenHash: next, SessionID: s.ID}).Error
	})
	if err == nil && denied {
		err = model.ErrDenied
	}
	return s, err
}

func (r AuthRepository) Revoke(ctx context.Context, digest string, now time.Time) error {
	db := r.DB.WithContext(ctx)
	var t model.RefreshToken
	err := db.Table("sys_refresh_token").Where("token_hash = ?", digest).Take(&t).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	return revokeSession(db, t.SessionID, now)
}

func (r AuthRepository) Active(ctx context.Context, sid string, id uint64, now time.Time) error {
	var s model.Session
	return lookup(activeSessions(r.DB.WithContext(ctx), now).Select("s.id").Where("s.id = ? AND s.user_id = ?", sid, id).Take(&s).Error)
}
