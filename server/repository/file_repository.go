package repository

import (
	"context"
	"time"

	"gorm.io/gorm/clause"

	"starter/common/query"
	"starter/model"
)

func (r SystemRepository) Files(ctx context.Context, q model.Query) (model.FilePage, error) {
	db := r.DB.WithContext(ctx).Table("sys_file").Where("state = ?", model.FileReady)
	db = query.Contains(db, q.Keyword, "name")
	return query.Paginate[model.File](db, q, "*", "id DESC")
}

func (r SystemRepository) ReserveFile(ctx context.Context, f *model.File) error {
	return r.DB.WithContext(ctx).Table("sys_file").Create(f).Error
}

func (r SystemRepository) ReadyFile(ctx context.Context, id uint64, write bool) (model.File, error) {
	var f model.File
	strength := "SHARE"
	if write {
		strength = "UPDATE"
	}
	err := r.DB.WithContext(ctx).Table("sys_file").Clauses(clause.Locking{Strength: strength}).Where("id = ? AND state = ?", id, model.FileReady).Take(&f).Error
	return f, err
}

func (r SystemRepository) ChangeFileState(ctx context.Context, id uint64, from, to string) error {
	res := r.DB.WithContext(ctx).Table("sys_file").Where("id = ? AND state = ?", id, from).Update("state", to)
	if res.Error == nil && res.RowsAffected != 1 {
		return model.Missing
	}
	return res.Error
}

func (r SystemRepository) RemovedFiles(ctx context.Context, before time.Time, after uint64) ([]model.File, error) {
	db := r.DB.WithContext(ctx).Table("sys_file")
	if err := db.Where("state = ? AND created_at < ?", model.FilePending, before).Update("state", model.FileRemoved).Error; err != nil {
		return nil, err
	}
	var files []model.File
	err := r.DB.WithContext(ctx).Table("sys_file").Where("state = ? AND id > ?", model.FileRemoved, after).Order("id").Limit(100).Find(&files).Error
	return files, err
}

func (r SystemRepository) ForgetFile(ctx context.Context, f model.File) error {
	return r.DB.WithContext(ctx).Table("sys_file").Where("state = ? AND object_key = ?", model.FileRemoved, f.ObjectKey).Delete(&f).Error
}
