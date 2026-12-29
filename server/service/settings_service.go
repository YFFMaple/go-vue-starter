package service

import (
	"context"
	"slices"

	"starter/common/cache"
	"starter/model"
	"starter/repository"
)

func (s SystemService) Dictionaries(ctx context.Context, q model.Query) (model.SettingsPage[model.Dictionary], error) {
	return s.repo.Dictionaries(ctx, q)
}
func (s SystemService) DictionaryItems(ctx context.Context, parent uint64, q model.Query) (model.SettingsPage[model.DictionaryItem], error) {
	return s.repo.DictionaryItems(ctx, parent, q)
}

type optionCache = *cache.Local[repository.OptionKey, []model.DictionaryOption]

func (s SystemService) DictionaryOptions(ctx context.Context, code string) ([]model.DictionaryOption, error) {
	key, err := s.repo.OptionKey(ctx, code)
	if err != nil || key.ID == 0 {
		return []model.DictionaryOption{}, err
	}
	if rows, ok := s.options.Get(key); ok {
		return slices.Clone(rows), nil
	}
	rows, err := s.repo.DictionaryOptions(ctx, key.ID)
	if err == nil && len(rows) <= 256 {
		s.options.Set(key, slices.Clone(rows))
	}
	return rows, err
}
func (s SystemService) Parameters(ctx context.Context, q model.Query) (model.SettingsPage[model.Parameter], error) {
	return s.repo.Parameters(ctx, q)
}
func (s SystemService) Parameter(ctx context.Context, key string) (model.Parameter, error) {
	return s.repo.Parameter(ctx, key)
}

func settingsAction(edit bool, resource string, version *uint32) string {
	if edit {
		(*version)++
		return "更新" + resource
	}
	return "新增" + resource
}
func (s SystemService) SaveDictionary(ctx context.Context, d model.Dictionary) (model.Dictionary, error) {
	edit := d.ID != 0
	if err := s.repo.SaveDictionary(ctx, &d); err != nil {
		return d, err
	}
	detail := settingsAction(edit, "字典分类", &d.Version)
	return d, s.audit(ctx, model.DictionaryManage, d.ID, detail)
}
func (s SystemService) SaveDictionaryItem(ctx context.Context, i model.DictionaryItem) (model.DictionaryItem, error) {
	edit := i.ID != 0
	if err := s.repo.SaveDictionaryItem(ctx, &i); err != nil {
		return i, err
	}
	detail := settingsAction(edit, "字典条目", &i.Version)
	return i, s.audit(ctx, model.DictionaryManage, i.ID, detail)
}
func (s SystemService) SaveParameter(ctx context.Context, p model.Parameter) (model.Parameter, error) {
	edit := p.ID != 0
	if err := s.repo.SaveParameter(ctx, &p); err != nil {
		return p, err
	}
	detail := settingsAction(edit, "系统参数", &p.Version)
	return p, s.audit(ctx, model.ParameterManage, p.ID, detail)
}
func (s SystemService) DeleteDictionary(ctx context.Context, id uint64, v uint32) error {
	if err := s.repo.DeleteDictionary(ctx, id, v); err != nil {
		return err
	}
	return s.audit(ctx, model.DictionaryManage, id, "删除字典分类")
}
func (s SystemService) DeleteDictionaryItem(ctx context.Context, parent, id uint64, v uint32) error {
	if err := s.repo.DeleteDictionaryItem(ctx, parent, id, v); err != nil {
		return err
	}
	return s.audit(ctx, model.DictionaryManage, id, "删除字典条目")
}
func (s SystemService) DeleteParameter(ctx context.Context, id uint64, v uint32) error {
	if err := s.repo.DeleteParameter(ctx, id, v); err != nil {
		return err
	}
	return s.audit(ctx, model.ParameterManage, id, "删除系统参数")
}
