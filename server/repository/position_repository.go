package repository

import (
	"context"
	"strings"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"starter/common/query"
	"starter/model"
)

func (s SystemRepository) Positions(ctx context.Context, q model.Query) (model.PositionPage[model.Position], error) {
	db := s.DB.WithContext(ctx).Table("sys_position")
	db = query.Contains(db, strings.TrimSpace(q.Keyword), "code", "name")
	return query.Paginate[model.Position](db, q, "id,code,name,sort_order,version", "sort_order,id")
}

func (s SystemRepository) Position(ctx context.Context, id uint64) (model.Position, error) {
	var p model.Position
	err := s.DB.WithContext(ctx).Table("sys_position").Where("id=?", id).Take(&p).Error
	return p, err
}

func (s SystemRepository) PositionMembers(ctx context.Context, id uint64, q model.Query) (model.PositionPage[model.PositionMember], error) {
	db := s.DB.WithContext(ctx).Table("sys_user_position up").Joins("JOIN sys_user u ON u.id=up.user_id").Where("up.position_id=?", id)
	db = query.Contains(db, strings.TrimSpace(q.Keyword), "u.username", "u.nickname")
	return query.Paginate[model.PositionMember](db, q, "u.id,u.username,u.nickname,u.status", "up.user_id")
}

func (s SystemRepository) SavePosition(ctx context.Context, p *model.Position) error {
	db := s.DB.WithContext(ctx).Table("sys_position")
	if p.ID == 0 {
		p.Version = 1
		return db.Create(p).Error
	}
	return relationResult(db.Where("id=? AND version=?", p.ID, p.Version).Updates(map[string]any{"code": p.Code, "name": p.Name, "sort_order": p.SortOrder, "version": gorm.Expr("version+1")}))
}

func (s SystemRepository) DeletePosition(ctx context.Context, id uint64, version uint32) error {
	return relationResult(s.DB.WithContext(ctx).Exec("DELETE FROM sys_position WHERE id=? AND version=?", id, version))
}

func (s SystemRepository) UserPositions(ctx context.Context, id uint64) (model.UserPositions, error) {
	var p model.UserPositions
	db := s.DB.WithContext(ctx)
	if err := db.Table("sys_user").Select("position_version").Where("id=?", id).Take(&p).Error; err != nil {
		return p, err
	}
	err := db.Table("sys_user_position").Where("user_id=?", id).Order("position_id").Pluck("position_id", &p.PositionIDs).Error
	return p, err
}

func (s SystemRepository) ReplacePositions(ctx context.Context, userID uint64, version uint32, ids []uint64) error {
	db := s.DB.WithContext(ctx)
	// 集合为空时也通过用户行串行化同一用户的分配
	result := db.Exec("UPDATE sys_user SET position_version=position_version+1 WHERE id=? AND position_version=?", userID, version)
	if err := relationResult(result); err != nil {
		return err
	}
	if len(ids) > 0 {
		var found []uint64
		if err := db.Table("sys_position").Clauses(clause.Locking{Strength: "SHARE"}).Where("id IN ?", ids).Order("id").Pluck("id", &found).Error; err != nil {
			return err
		}
		if len(found) != len(ids) {
			return model.Missing
		}
	}
	if err := db.Exec("DELETE FROM sys_user_position WHERE user_id=?", userID).Error; err != nil {
		return err
	}
	if len(ids) == 0 {
		return nil
	}
	type link struct{ UserID, PositionID uint64 }
	rows := make([]link, len(ids))
	for i, id := range ids {
		rows[i] = link{userID, id}
	}
	return db.Table("sys_user_position").Create(&rows).Error
}
