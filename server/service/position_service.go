package service

import (
	"context"
	"fmt"

	"starter/model"
)

func (s SystemService) Positions(ctx context.Context, q model.Query) (model.PositionPage[model.Position], error) {
	return s.repo.Positions(ctx, q)
}

func (s SystemService) PositionMembers(ctx context.Context, id uint64, q model.Query) (model.PositionPage[model.PositionMember], error) {
	if _, err := s.repo.Position(ctx, id); err != nil {
		return model.PositionPage[model.PositionMember]{}, err
	}
	return s.repo.PositionMembers(ctx, id, q)
}

func (s SystemService) SavePosition(ctx context.Context, p model.Position) (model.Position, error) {
	action := "新增岗位："
	editing := p.ID != 0
	if editing {
		if _, err := s.repo.Position(ctx, p.ID); err != nil {
			return p, err
		}
		action = "更新岗位："
	}
	if err := s.repo.SavePosition(ctx, &p); err != nil {
		return p, err
	}
	if editing {
		p.Version++
	}
	return p, s.audit(ctx, model.PositionManage, p.ID, action+p.Name)
}

func (s SystemService) DeletePosition(ctx context.Context, id uint64, version uint32) error {
	p, err := s.repo.Position(ctx, id)
	if err != nil {
		return err
	}
	if err = s.repo.DeletePosition(ctx, id, version); err != nil {
		return err
	}
	return s.audit(ctx, model.PositionManage, id, "删除岗位："+p.Name)
}

func (s SystemService) UserPositions(ctx context.Context, id uint64) (model.UserPositions, error) {
	return s.repo.UserPositions(ctx, id)
}

func (s SystemService) AssignPositions(ctx context.Context, userID uint64, version uint32, ids []uint64) (model.UserPositions, error) {
	current, err := s.repo.UserPositions(ctx, userID)
	if err != nil {
		return current, err
	}
	if current.Version != version {
		return current, model.Conflict
	}
	if err = s.repo.ReplacePositions(ctx, userID, version, ids); err != nil {
		return current, err
	}
	if err = s.audit(ctx, model.AssignPosition, userID, fmt.Sprintf("用户岗位从 %d 项调整为 %d 项", len(current.PositionIDs), len(ids))); err != nil {
		return current, err
	}
	return s.repo.UserPositions(ctx, userID)
}
