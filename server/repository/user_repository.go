package repository

import (
	"context"
	"strconv"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"starter/common/collection"
	"starter/common/query"
	"starter/model"
)

func (s SystemRepository) Profile(ctx context.Context, id uint64) (model.Profile, error) {
	var p model.Profile
	db := s.DB.WithContext(ctx)
	err := db.Table("sys_user").Where("id=? AND status=1", id).Take(&p.User).Error
	if err != nil {
		return p, err
	}
	var grants []model.Grant
	err = db.Table("sys_user_role ur").Select("rp.permission, rp.scope").
		Joins("JOIN sys_role_permission rp ON rp.role_id=ur.role_id").Where("ur.user_id=?", id).Scan(&grants).Error
	p.Apply(grants)
	return p, err
}

func (s SystemRepository) Users(ctx context.Context, q model.UserQuery, actor model.Profile) (model.Page, error) {
	db := s.DB.WithContext(ctx)
	p, err := query.Paginate[model.User](filteredUsers(db, q, actor, model.Users), q.Query, "id,username,nickname,status,department_id", "id DESC")
	if err != nil || len(p.Records) == 0 {
		return p, err
	}
	byID := collection.IndexBy(p.Records, func(u model.User) uint64 { return u.ID })
	ids := make([]uint64, len(p.Records))
	for i := range p.Records {
		ids[i] = p.Records[i].ID
		p.Records[i].RoleIDs = []string{}
	}
	var links []struct{ UserID, RoleID uint64 }
	err = db.Table("sys_user_role").Where("user_id IN ?", ids).Find(&links).Error
	for _, l := range links {
		u := byID[l.UserID]
		u.RoleIDs = append(u.RoleIDs, strconv.FormatUint(l.RoleID, 10))
	}
	return p, err
}

func lockUser(db *gorm.DB, id uint64) error {
	return db.Table("sys_user").Clauses(clause.Locking{Strength: "UPDATE"}).Select("id").Where("id=?", id).Take(&model.User{}).Error
}

func insertUserRoles(tx *gorm.DB, id uint64, roles []uint64) error {
	if len(roles) == 0 {
		return nil
	}
	type userRole struct{ UserID, RoleID uint64 }
	links := make([]userRole, len(roles))
	for i, role := range roles {
		links[i] = userRole{id, role}
	}
	return tx.Table("sys_user_role").CreateInBatches(&links, query.BatchSize).Error
}

func (s SystemRepository) Create(ctx context.Context, u *model.User, hash string, roles []uint64) error {
	tx := s.DB.WithContext(ctx)
	row := struct {
		ID                           uint64
		Username, Nickname, Password string
	}{0, u.Username, u.Nickname, hash}
	if err := tx.Table("sys_user").Create(&row).Error; err != nil {
		return err
	}
	u.ID = row.ID
	return insertUserRoles(tx, row.ID, roles)
}

func (s SystemRepository) Assign(ctx context.Context, id uint64, roles []uint64) error {
	tx := s.DB.WithContext(ctx)
	if err := lockUser(tx, id); err != nil {
		return err
	}
	if err := tx.Exec("DELETE FROM sys_user_role WHERE user_id=?", id).Error; err != nil {
		return err
	}
	return insertUserRoles(tx, id, roles)
}

func (s SystemRepository) SetStatus(ctx context.Context, id uint64, status int) error {
	tx := s.DB.WithContext(ctx)
	if err := lockUser(tx, id); err != nil {
		return err
	}
	if err := tx.Table("sys_user").Where("id=?", id).Update("status", status).Error; err != nil {
		return err
	}
	if status == 0 {
		return revokeUserSessions(tx, id)
	}
	return nil
}

func filteredUsers(db *gorm.DB, q model.UserQuery, actor model.Profile, permission string) *gorm.DB {
	query := WithDataScope(db.Table("sys_user"), actor, permission, ScopeColumns{Owner: "id", Department: "department_id"})
	if q.DepartmentID != nil {
		query = query.Where("department_id=?", *q.DepartmentID)
	}
	if q.Keyword != "" {
		term := "%" + q.Keyword + "%"
		query = query.Where("(username LIKE ? OR nickname LIKE ?)", term, term)
	}
	return query
}

func (s SystemRepository) ExportUsers(ctx context.Context, q model.UserQuery, actor model.Profile, limit int) ([]model.UserExport, error) {
	rows := []model.UserExport{}
	err := filteredUsers(s.DB.WithContext(ctx), q, actor, model.ExportUsers).Select("username,nickname,status").Order("id DESC").Limit(limit).Find(&rows).Error
	return rows, err
}
