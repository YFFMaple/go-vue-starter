package repository

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"starter/model"
)

type SystemRepository struct{ DB *gorm.DB }

func (r SystemRepository) Transaction(ctx context.Context, lockAdmin bool, action func(SystemRepository) error) error {
	execute := func(tx *gorm.DB) error {
		// 先串行化授权变更，再读取操作者权限，避免管理员相互撤权
		if lockAdmin {
			if err := tx.Exec("SELECT id FROM sys_role WHERE code='admin' FOR UPDATE").Error; err != nil {
				return err
			}
		}
		return action(SystemRepository{DB: tx})
	}
	err := r.DB.WithContext(ctx).Session(&gorm.Session{DisableNestedTransaction: true}).Transaction(execute)
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		err = model.Missing
	case errors.Is(err, gorm.ErrDuplicatedKey):
		err = model.Conflict
	case errors.Is(err, gorm.ErrForeignKeyViolated):
		err = model.Invalid
	}
	return err
}

func versionResult(result *gorm.DB) error {
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return model.Conflict
	}
	return nil
}

func relationResult(result *gorm.DB) error {
	if errors.Is(result.Error, gorm.ErrForeignKeyViolated) {
		return model.Conflict
	}
	return versionResult(result)
}
