package repository

import (
	"context"

	"starter/common/query"
	"starter/model"
)

func (r SystemRepository) Dictionaries(ctx context.Context, q model.Query) (model.SettingsPage[model.Dictionary], error) {
	db := r.DB.WithContext(ctx).Table("sys_dictionary")
	db = query.Contains(db, q.Keyword, "name", "code")
	return query.Paginate[model.Dictionary](db, q, "*", "sort_order,id")
}

func (r SystemRepository) DictionaryItems(ctx context.Context, parent uint64, q model.Query) (model.SettingsPage[model.DictionaryItem], error) {
	db := r.DB.WithContext(ctx).Table("sys_dictionary_item").Where("dictionary_id=?", parent)
	db = query.Contains(db, q.Keyword, "label", "value")
	return query.Paginate[model.DictionaryItem](db, q, "*", "sort_order,id")
}

type OptionKey struct {
	ID              uint64
	OptionsRevision uint64
}

func (r SystemRepository) OptionKey(ctx context.Context, code string) (OptionKey, error) {
	var key OptionKey
	err := r.DB.WithContext(ctx).Table("sys_dictionary").Select("id, options_revision").Where("code=? AND enabled=1", code).Scan(&key).Error
	return key, err
}

func (r SystemRepository) DictionaryOptions(ctx context.Context, id uint64) ([]model.DictionaryOption, error) {
	rows := []model.DictionaryOption{}
	err := r.DB.WithContext(ctx).Table("sys_dictionary_item").Select("label,value").Where("dictionary_id=? AND enabled=1", id).Order("sort_order,id").Find(&rows).Error
	return rows, err
}

// 写操作都在授权事务内，先锁定分类，条目冲突或审计失败时版本一并回滚
func (r SystemRepository) bumpOptions(ctx context.Context, id uint64) error {
	return relationResult(r.DB.WithContext(ctx).Exec("UPDATE sys_dictionary SET options_revision=options_revision+1 WHERE id=?", id))
}

func (r SystemRepository) Parameters(ctx context.Context, q model.Query) (model.SettingsPage[model.Parameter], error) {
	db := r.DB.WithContext(ctx).Table("sys_parameter")
	db = query.Contains(db, q.Keyword, "name", "param_key")
	return query.Paginate[model.Parameter](db, q, "*", "param_key")
}

func (r SystemRepository) Parameter(ctx context.Context, key string) (model.Parameter, error) {
	var p model.Parameter
	err := r.DB.WithContext(ctx).Table("sys_parameter").Where("param_key=?", key).Take(&p).Error
	return p, err
}

func (r SystemRepository) SaveDictionary(ctx context.Context, d *model.Dictionary) error {
	db := r.DB.WithContext(ctx)
	if d.ID == 0 {
		d.Version = 1
		return db.Table("sys_dictionary").Create(d).Error
	}
	return relationResult(db.Exec(`UPDATE sys_dictionary SET code=?,name=?,sort_order=?,enabled=?,version=version+1 WHERE id=? AND version=?`, d.Code, d.Name, d.SortOrder, d.Enabled, d.ID, d.Version))
}

func (r SystemRepository) SaveDictionaryItem(ctx context.Context, i *model.DictionaryItem) error {
	if err := r.bumpOptions(ctx, i.DictionaryID); err != nil {
		return err
	}
	db := r.DB.WithContext(ctx)
	if i.ID == 0 {
		i.Version = 1
		return relationResult(db.Table("sys_dictionary_item").Create(i))
	}
	return relationResult(db.Exec(`UPDATE sys_dictionary_item SET label=?,value=?,sort_order=?,enabled=?,version=version+1 WHERE dictionary_id=? AND id=? AND version=?`, i.Label, i.Value, i.SortOrder, i.Enabled, i.DictionaryID, i.ID, i.Version))
}

func (r SystemRepository) SaveParameter(ctx context.Context, p *model.Parameter) error {
	db := r.DB.WithContext(ctx)
	if p.ID == 0 {
		p.Version = 1
		return db.Table("sys_parameter").Create(p).Error
	}
	return relationResult(db.Exec(`UPDATE sys_parameter SET name=?,value=?,version=version+1 WHERE id=? AND param_key=? AND value_type=? AND version=?`, p.Name, p.Value, p.ID, p.Key, p.Type, p.Version))
}

func (r SystemRepository) DeleteDictionary(ctx context.Context, id uint64, v uint32) error {
	return relationResult(r.DB.WithContext(ctx).Exec("DELETE FROM sys_dictionary WHERE id=? AND version=?", id, v))
}

func (r SystemRepository) DeleteDictionaryItem(ctx context.Context, parent, id uint64, v uint32) error {
	if err := r.bumpOptions(ctx, parent); err != nil {
		return err
	}
	return relationResult(r.DB.WithContext(ctx).Exec("DELETE FROM sys_dictionary_item WHERE dictionary_id=? AND id=? AND version=?", parent, id, v))
}

func (r SystemRepository) DeleteParameter(ctx context.Context, id uint64, v uint32) error {
	return relationResult(r.DB.WithContext(ctx).Exec("DELETE FROM sys_parameter WHERE id=? AND version=?", id, v))
}
